package db

import (
	"context"
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stepbeta/jobwatch/internal/model"
	"github.com/stepbeta/jobwatch/internal/places"
	"github.com/stepbeta/jobwatch/migrations"
)

// placeByAlias resolves a seeded alias to its place row.
func placeByAlias(t *testing.T, sqlDB *sql.DB, alias string) (id int64, name, kind string, parent sql.NullInt64) {
	t.Helper()
	if err := sqlDB.QueryRowContext(context.Background(),
		`SELECT p.id, p.name, p.kind, p.parent_id
		 FROM places p JOIN place_aliases a ON a.place_id = p.id
		 WHERE a.alias_normalized = ?`, model.NormalizeKeywords(alias)).
		Scan(&id, &name, &kind, &parent); err != nil {
		t.Fatalf("resolve alias %q: %v", alias, err)
	}
	return id, name, kind, parent
}

func profilePlaceValue(t *testing.T, sqlDB *sql.DB, placeID int64) (int, bool) {
	t.Helper()
	var value int
	err := sqlDB.QueryRowContext(context.Background(),
		`SELECT v.value FROM search_profile_places v
		 JOIN search_profiles p ON p.id = v.profile_id
		 WHERE p.is_default = 1 AND v.place_id = ?`, placeID).Scan(&value)
	if err == sql.ErrNoRows {
		return 0, false
	}
	if err != nil {
		t.Fatalf("read value of place %d: %v", placeID, err)
	}
	return value, true
}

// TestMigrationPlacesSchema checks the place tables on a fresh database:
// the single root, the kind check, the unique normalized alias and the
// single (profile, place) value rebuilt by 0025.
func TestMigrationPlacesSchema(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)

	for _, table := range []string{"places", "place_aliases", "search_profile_places"} {
		var n int
		if err := sqlDB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Errorf("table %s missing", table)
		}
	}
	var recorded int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM schema_migrations WHERE version = 25 AND name = 'single_fit_value'`).
		Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if recorded != 1 {
		t.Errorf("migration 0025 recorded %d times, want 1", recorded)
	}
	for table, columns := range map[string][]string{
		"places":                {"id", "parent_id", "name", "kind", "sort_order"},
		"place_aliases":         {"id", "place_id", "alias", "alias_normalized"},
		"search_profile_places": {"profile_id", "place_id", "value"},
	} {
		for _, column := range columns {
			if !hasColumn(t, sqlDB, table, column) {
				t.Errorf("column %s.%s missing", table, column)
			}
		}
	}

	// Exactly one root is allowed.
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO places(parent_id, name, kind) VALUES (NULL, 'Other root', 'globe')`); err == nil {
		t.Error("inserting a second root succeeded, want unique-index error")
	}

	// The kind vocabulary is checked in the schema.
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO places(parent_id, name, kind) VALUES (1, 'Planet X', 'planet')`); err == nil {
		t.Error("inserting an unknown kind succeeded, want CHECK error")
	}

	// An alias normalizes to one owner only.
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO place_aliases(place_id, alias, alias_normalized) VALUES (10, 'France', 'france')`); err == nil {
		t.Error("inserting a duplicate normalized alias succeeded, want unique error")
	}

	// One fit value per profile and place.
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO search_profile_places(profile_id, place_id, value)
		 SELECT id, 10, 10 FROM search_profiles WHERE is_default = 1`); err == nil {
		t.Error("inserting a duplicate profile/place value succeeded, want primary-key error")
	}

	// Values are bounded.
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO search_profile_places(profile_id, place_id, value)
		 SELECT id, 10, 101 FROM search_profiles WHERE is_default = 1`); err == nil {
		t.Error("inserting a value above 100 succeeded, want CHECK error")
	}
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO search_profile_places(profile_id, place_id, value)
		 SELECT id, 10, -101 FROM search_profiles WHERE is_default = 1`); err == nil {
		t.Error("inserting a value below -100 succeeded, want CHECK error")
	}
}

// TestMigrationPlacesSeed checks the seeded hierarchy, its values and its
// aliases on a fresh database.
func TestMigrationPlacesSeed(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)

	var roots int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM places WHERE parent_id IS NULL`).Scan(&roots); err != nil {
		t.Fatal(err)
	}
	if roots != 1 {
		t.Errorf("root places = %d, want 1", roots)
	}

	// Every place has at least one alias.
	var orphan int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM places p
		 WHERE NOT EXISTS (SELECT 1 FROM place_aliases a WHERE a.place_id = p.id)`).Scan(&orphan); err != nil {
		t.Fatal(err)
	}
	if orphan != 0 {
		t.Errorf("%d places have no alias", orphan)
	}

	// The parent chain is acyclic and ends at the single root.
	rows, err := sqlDB.QueryContext(ctx,
		`WITH RECURSIVE chain(start, current, depth) AS (
			SELECT id, parent_id, 0 FROM places
			UNION ALL
			SELECT chain.start, p.parent_id, chain.depth + 1
			FROM chain JOIN places p ON p.id = chain.current
			WHERE chain.depth < 100
		 )
		 SELECT start, MAX(depth) FROM chain GROUP BY start`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var depth int
		if err := rows.Scan(&id, &depth); err != nil {
			t.Fatal(err)
		}
		if depth > 10 {
			t.Errorf("place %d has a parent chain deeper than 10 (cycle or runaway)", id)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	// The default profile stores only the fit ladder's explicit values.
	for _, tc := range []struct {
		alias string
		value int
	}{
		{"france", 50},
		{"europe", 35},
		{"emea", 35},
		{"united kingdom", 25},
		{"switzerland", 25},
		{"worldwide", 20},
		{"apac", 0},
		{"latam", 0},
		{"north america", 0},
		{"asia", 0},
		{"oceania", 0},
		{"united states", 0},
		{"canada", 0},
	} {
		id, _, _, _ := placeByAlias(t, sqlDB, tc.alias)
		got, ok := profilePlaceValue(t, sqlDB, id)
		if !ok {
			t.Errorf("%s has no explicit value, want %d", tc.alias, tc.value)
			continue
		}
		if got != tc.value {
			t.Errorf("%s value = %d, want %d", tc.alias, got, tc.value)
		}
	}

	// Cities and timezones store no rows; every other country also inherits.
	var explicitPlaces int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM search_profile_places v
		 JOIN places p ON p.id = v.place_id
		 WHERE p.kind IN ('city', 'timezone')`).Scan(&explicitPlaces); err != nil {
		t.Fatal(err)
	}
	if explicitPlaces != 0 {
		t.Errorf("%d city/timezone rows store an explicit value, want 0", explicitPlaces)
	}
	for _, alias := range []string{"paris", "berlin", "london", "cet", "germany", "netherlands"} {
		id, _, _, _ := placeByAlias(t, sqlDB, alias)
		if value, ok := profilePlaceValue(t, sqlDB, id); ok {
			t.Errorf("%s stores an explicit value %d, want inheritance only", alias, value)
		}
	}

	vocab, err := places.Load(ctx, sqlDB)
	if err != nil {
		t.Fatalf("places.Load: %v", err)
	}
	var defaultID int64
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT id FROM search_profiles WHERE is_default = 1`).Scan(&defaultID); err != nil {
		t.Fatal(err)
	}
	profileValues, err := places.LoadValues(ctx, sqlDB, defaultID)
	if err != nil {
		t.Fatalf("places.LoadValues: %v", err)
	}
	for _, tc := range []struct {
		alias string
		want  int
	}{
		{"paris", 50},
		{"berlin", 35},
		{"london", 25},
		{"cet", 35},
		{"amsterdam", 35},
		{"tokyo", 0},
	} {
		id, _, _, _ := placeByAlias(t, sqlDB, tc.alias)
		got, ok := vocab.Value(profileValues, id)
		if !ok || got != tc.want {
			t.Errorf("%s inherited fit value = %d (present %v), want %d", tc.alias, got, ok, tc.want)
		}
	}

	// A representative part of the hierarchy.
	var rootID int64
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT id FROM places WHERE parent_id IS NULL`).Scan(&rootID); err != nil {
		t.Fatal(err)
	}
	type parentWant struct {
		alias  string
		parent string
	}
	for _, tc := range []parentWant{
		{"paris", "france"},
		{"berlin", "germany"},
		{"london", "united kingdom"},
		{"france", "europe"},
		{"germany", "europe"},
		{"united states", "north america"},
		{"india", "asia"},
		{"asia", "apac"},
	} {
		_, _, _, parent := placeByAlias(t, sqlDB, tc.alias)
		if !parent.Valid {
			t.Errorf("%s has no parent, want %s", tc.alias, tc.parent)
			continue
		}
		wantID, _, _, _ := placeByAlias(t, sqlDB, tc.parent)
		if parent.Int64 != wantID {
			t.Errorf("%s parent = %d, want %s (%d)", tc.alias, parent.Int64, tc.parent, wantID)
		}
	}

	// Timezones hang under Europe, so CET inherits the region's 35.
	_, _, _, cetParent := placeByAlias(t, sqlDB, "cet")
	europeID, _, _, _ := placeByAlias(t, sqlDB, "europe")
	if !cetParent.Valid || cetParent.Int64 != europeID {
		t.Errorf("cet parent = %v, want Europe (%d)", cetParent, europeID)
	}

	var places, aliases, values int
	for query, dst := range map[string]*int{
		`SELECT COUNT(*) FROM places`:                &places,
		`SELECT COUNT(*) FROM place_aliases`:         &aliases,
		`SELECT COUNT(*) FROM search_profile_places`: &values,
	} {
		if err := sqlDB.QueryRowContext(ctx, query).Scan(dst); err != nil {
			t.Fatal(err)
		}
	}
	if places != 71 {
		t.Errorf("seeded places = %d, want 71", places)
	}
	if aliases != 83 {
		t.Errorf("seeded aliases = %d, want 83", aliases)
	}
	if values != 13 {
		t.Errorf("seeded profile values = %d, want the 13-value ladder", values)
	}
}

// TestMigrationPlacesAliases checks that equivalent terms share one node,
// that the normalized alias constraint holds on the seeded graph, and
// that every legacy location and description term is covered.
func TestMigrationPlacesAliases(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)

	for _, group := range []struct {
		aliases []string
		name    string
		kind    string
	}{
		{[]string{"europe", "european union", "eu"}, "Europe", "region"},
		{[]string{"worldwide", "global", "anywhere"}, "Globe", "globe"},
		{[]string{"latam", "south america"}, "LATAM", "region"},
		{[]string{"central european time", "cet", "cest"}, "Central European Time", "timezone"},
		{[]string{"european time zones", "eu time zones", "paris time"}, "European time zones", "timezone"},
	} {
		var firstID int64
		for i, alias := range group.aliases {
			id, name, kind, _ := placeByAlias(t, sqlDB, alias)
			if i == 0 {
				firstID = id
				if name != group.name || kind != group.kind {
					t.Errorf("alias %q resolved to (%q, %q), want (%q, %q)",
						alias, name, kind, group.name, group.kind)
				}
				continue
			}
			if id != firstID {
				t.Errorf("alias %q resolved to place %d, want %d", alias, id, firstID)
			}
		}
	}

	var aliases, distinct int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*), COUNT(DISTINCT alias_normalized) FROM place_aliases`).
		Scan(&aliases, &distinct); err != nil {
		t.Fatal(err)
	}
	if aliases != distinct {
		t.Errorf("alias rows = %d, distinct normalized aliases = %d", aliases, distinct)
	}

	// Every term the legacy profile scored has a place alias, so the new
	// vocabulary covers the old configuration instead of dropping terms.
	rows, err := sqlDB.QueryContext(ctx,
		`SELECT term FROM search_profile_terms WHERE affinity IN ('location', 'description')`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	missing := []string{}
	for rows.Next() {
		var term string
		if err := rows.Scan(&term); err != nil {
			t.Fatal(err)
		}
		var n int
		if err := sqlDB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM place_aliases WHERE alias_normalized = ?`,
			model.NormalizeKeywords(term)).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			missing = append(missing, term)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(missing) > 0 {
		t.Errorf("legacy terms with no place alias: %v", missing)
	}
}

// TestMigrationPlacesDefaultValues checks that the default profile owns
// exactly the fit ladder, stores no city/timezone rows, and keeps every
// value inside −100..100.
func TestMigrationPlacesDefaultValues(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)

	var values int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM search_profile_places v
		 JOIN search_profiles p ON p.id = v.profile_id AND p.is_default = 1`).
		Scan(&values); err != nil {
		t.Fatal(err)
	}
	if values != 13 {
		t.Errorf("default profile fit values = %d, want the 13-value ladder", values)
	}

	// Values belong to the default profile only, and stay in range.
	var outside int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM search_profile_places v
		 LEFT JOIN search_profiles p ON p.id = v.profile_id
		 WHERE p.id IS NULL OR p.is_default = 0`).Scan(&outside); err != nil {
		t.Fatal(err)
	}
	if outside != 0 {
		t.Errorf("%d values belong to a non-default profile", outside)
	}
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM search_profile_places WHERE value < -100 OR value > 100`).
		Scan(&outside); err != nil {
		t.Fatal(err)
	}
	if outside != 0 {
		t.Errorf("%d values are outside −100..100", outside)
	}

	// No city or timezone stores a row.
	var derived int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM search_profile_places v
		 JOIN places p ON p.id = v.place_id
		 WHERE p.kind IN ('city', 'timezone')`).Scan(&derived); err != nil {
		t.Fatal(err)
	}
	if derived != 0 {
		t.Errorf("%d city/timezone rows store an explicit value", derived)
	}

	// The ladder is exactly the explicit set.
	want := map[string]int{
		"France": 50, "Europe": 35, "EMEA": 35, "United Kingdom": 25,
		"Switzerland": 25, "Globe": 20, "APAC": 0, "LATAM": 0,
		"North America": 0, "Asia": 0, "Oceania": 0, "United States": 0,
		"Canada": 0,
	}
	rows, err := sqlDB.QueryContext(ctx,
		`SELECT p.name, v.value FROM search_profile_places v
		 JOIN places p ON p.id = v.place_id
		 JOIN search_profiles s ON s.id = v.profile_id AND s.is_default = 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var name string
		var value int
		if err := rows.Scan(&name, &value); err != nil {
			t.Fatal(err)
		}
		seen[name] = true
		if want[name] != value {
			t.Errorf("%s value = %d, want %d", name, value, want[name])
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("ladder place %s has no explicit value", name)
		}
	}
}

func TestMigrationPlacesFromLegacyDatabase(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy.db")
	sqlDB, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	base := fstest.MapFS{}
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || e.Name() >= "0024_" {
			continue
		}
		body, err := migrations.FS.ReadFile(e.Name())
		if err != nil {
			t.Fatal(err)
		}
		base[e.Name()] = &fstest.MapFile{Data: body}
	}
	if err := Migrate(ctx, sqlDB, base); err != nil {
		t.Fatalf("apply pre-0024 migrations: %v", err)
	}

	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO companies(id, name, name_normalized) VALUES (1, 'Acme', 'acme')`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO job_offers(
			company_id, title, title_normalized, location, remote_policy, fingerprint,
			first_seen_at, last_seen_at)
		 VALUES (1, 'SRE', 'sre', 'Paris, France', 'hybrid', 'fp-1',
			'2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO search_profiles(name, bucket_scale, is_default, created_at, updated_at)
		 VALUES ('Contracting', 'three', 0, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	var customID int64
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT id FROM search_profiles WHERE name = 'Contracting'`).Scan(&customID); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO search_profile_terms(profile_id, affinity, bucket, term, weight, sort_order)
		 VALUES (?, 'location', 'mild_positive', 'france', 20, 0)`, customID); err != nil {
		t.Fatal(err)
	}

	if err := Migrate(ctx, sqlDB, migrations.FS); err != nil {
		t.Fatalf("upgrade with embedded migrations: %v", err)
	}

	var recorded int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM schema_migrations WHERE version = 24 AND name = 'place_hierarchy'`).
		Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if recorded != 1 {
		t.Errorf("migration 0024 recorded %d times, want 1", recorded)
	}

	// The offer row is untouched.
	var title, location, policy string
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT title, location, remote_policy FROM job_offers WHERE fingerprint = 'fp-1'`).
		Scan(&title, &location, &policy); err != nil {
		t.Fatal(err)
	}
	if title != "SRE" || location != "Paris, France" || policy != "hybrid" {
		t.Errorf("offer after migration = (%q, %q, %q)", title, location, policy)
	}

	// Legacy term rows stay in place for rollback; the classifier still
	// reads them until the classification step of the change.
	var legacyTerms int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM search_profile_terms`).Scan(&legacyTerms); err != nil {
		t.Fatal(err)
	}
	if legacyTerms != 130 {
		t.Errorf("legacy term rows after migration = %d, want 130 (129 default + 1 custom)", legacyTerms)
	}

	// Only the default profile receives the seeded place values.
	var defaultValues, customValues int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM search_profile_places v
		 JOIN search_profiles p ON p.id = v.profile_id AND p.is_default = 1`).
		Scan(&defaultValues); err != nil {
		t.Fatal(err)
	}
	if defaultValues != 13 {
		t.Errorf("default profile place values = %d, want 13", defaultValues)
	}
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM search_profile_places WHERE profile_id = ?`, customID).
		Scan(&customValues); err != nil {
		t.Fatal(err)
	}
	if customValues != 0 {
		t.Errorf("custom profile gained %d place values, want 0", customValues)
	}
}

// TestMigrationPlacesSortsTimezonesAfterCountries pins the 0026 data fix:
// Europe's country rows precede its timezone rows in tree order.
func TestMigrationPlacesSortsTimezonesAfterCountries(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)
	for id, want := range map[int64]int{300: 110, 301: 120, 302: 130, 303: 140} {
		var got int
		if err := sqlDB.QueryRowContext(ctx,
			`SELECT sort_order FROM places WHERE id = ?`, id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("timezone place %d sort_order = %d, want %d", id, got, want)
		}
	}
	var misplaced int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM places tz
		 JOIN places country
		   ON country.parent_id = tz.parent_id AND country.kind = 'country'
		 WHERE tz.kind = 'timezone' AND country.parent_id = 2
		   AND country.sort_order >= tz.sort_order`).Scan(&misplaced); err != nil {
		t.Fatal(err)
	}
	if misplaced != 0 {
		t.Errorf("%d country rows sort at/after a timezone under Europe", misplaced)
	}
}

// TestMigrationEMEAParentOfEurope pins the 0027 graph fix: Europe is a
// child of EMEA, the globe's remaining regions are ordered, and the fit
// inheritance is unchanged.
func TestMigrationEMEAParentOfEurope(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)
	_, _, _, europeParent := placeByAlias(t, sqlDB, "europe")
	emeaID, _, _, _ := placeByAlias(t, sqlDB, "emea")
	if !europeParent.Valid || europeParent.Int64 != emeaID {
		t.Errorf("Europe parent = %v, want EMEA (%d)", europeParent, emeaID)
	}
	rows, err := sqlDB.QueryContext(ctx,
		`SELECT name FROM places WHERE parent_id = (SELECT id FROM places WHERE parent_id IS NULL)
		 ORDER BY sort_order, id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var roots []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		roots = append(roots, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	wantRoots := []string{"EMEA", "APAC", "LATAM", "North America"}
	if len(roots) != len(wantRoots) {
		t.Fatalf("globe children = %v, want %v", roots, wantRoots)
	}
	for i := range wantRoots {
		if roots[i] != wantRoots[i] {
			t.Errorf("globe child %d = %q, want %q", i, roots[i], wantRoots[i])
		}
	}

	var defaultID int64
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT id FROM search_profiles WHERE is_default = 1`).Scan(&defaultID); err != nil {
		t.Fatal(err)
	}
	vocab, err := places.Load(ctx, sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	values, err := places.LoadValues(ctx, sqlDB, defaultID)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		alias string
		want  int
	}{{"paris", 50}, {"cet", 35}, {"berlin", 35}} {
		id, _, _, _ := placeByAlias(t, sqlDB, tc.alias)
		if got, ok := vocab.Value(values, id); !ok || got != tc.want {
			t.Errorf("%s fit after EMEA move = %d (present %v), want %d", tc.alias, got, ok, tc.want)
		}
	}
}
