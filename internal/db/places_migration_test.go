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

func profilePlaceValue(t *testing.T, sqlDB *sql.DB, placeID int64, axis string) (int, bool) {
	t.Helper()
	var value int
	err := sqlDB.QueryRowContext(context.Background(),
		`SELECT v.value FROM search_profile_places v
		 JOIN search_profiles p ON p.id = v.profile_id
		 WHERE p.is_default = 1 AND v.place_id = ? AND v.axis = ?`, placeID, axis).Scan(&value)
	if err == sql.ErrNoRows {
		return 0, false
	}
	if err != nil {
		t.Fatalf("read value of place %d on %s: %v", placeID, axis, err)
	}
	return value, true
}

// TestMigrationPlacesSchema checks the additive 0024 migration on a fresh
// database: the three tables and their columns, the single root, the kind
// check, the unique normalized alias and the unique
// (profile, place, axis) value.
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
	for table, columns := range map[string][]string{
		"places":                {"id", "parent_id", "name", "kind", "sort_order"},
		"place_aliases":         {"id", "place_id", "alias", "alias_normalized"},
		"search_profile_places": {"profile_id", "place_id", "axis", "value"},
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

	// One value per profile, place and axis.
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO search_profile_places(profile_id, place_id, axis, value)
		 SELECT id, 10, 'live', 10 FROM search_profiles WHERE is_default = 1`); err == nil {
		t.Error("inserting a duplicate profile/place/axis value succeeded, want primary-key error")
	}

	// Values and axes are bounded.
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO search_profile_places(profile_id, place_id, axis, value)
		 SELECT id, 10, 'live', 101 FROM search_profiles WHERE is_default = 1`); err == nil {
		t.Error("inserting a value above 100 succeeded, want CHECK error")
	}
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO search_profile_places(profile_id, place_id, axis, value)
		 SELECT id, 10, 'live', -101 FROM search_profiles WHERE is_default = 1`); err == nil {
		t.Error("inserting a value below -100 succeeded, want CHECK error")
	}
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO search_profile_places(profile_id, place_id, axis, value)
		 SELECT id, 10, 'remote', 10 FROM search_profiles WHERE is_default = 1`); err == nil {
		t.Error("inserting an unknown axis succeeded, want CHECK error")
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

	// Seeded values from the 0015 terms. Cities add their country's value;
	// countries, regions, timezones and the globe use their term weight.
	for _, tc := range []struct {
		alias string
		axis  string
		value int
	}{
		{"france", "live", 35},
		{"paris", "live", 60},
		{"berlin", "live", -40},
		{"london", "live", -40},
		{"new york", "live", -70},
		{"tokyo", "live", -70},
		{"cet", "window", 10},
		{"worldwide", "window", 10},
		{"europe", "live", 15},
		{"europe", "window", 15},
		{"emea", "window", 20},
		{"south america", "window", -35},
	} {
		id, _, _, _ := placeByAlias(t, sqlDB, tc.alias)
		got, ok := profilePlaceValue(t, sqlDB, id, tc.axis)
		if !ok {
			t.Errorf("%s has no %s value, want %d", tc.alias, tc.axis, tc.value)
			continue
		}
		if got != tc.value {
			t.Errorf("%s %s value = %d, want %d", tc.alias, tc.axis, got, tc.value)
		}
	}

	// Axes a kind does not use are not seeded.
	for _, tc := range []struct {
		alias string
		axis  string
	}{
		{"france", "window"},
		{"paris", "window"},
		{"cet", "live"},
		{"worldwide", "live"},
	} {
		id, _, _, _ := placeByAlias(t, sqlDB, tc.alias)
		if value, ok := profilePlaceValue(t, sqlDB, id, tc.axis); ok {
			t.Errorf("%s has an unexpected %s value %d", tc.alias, tc.axis, value)
		}
	}

	// Structural regions carry no explicit value; their normal inheritance
	// gives North America the globe's window and Asia/Oceania APAC's values.
	for _, alias := range []string{"north america", "asia", "oceania"} {
		id, _, _, _ := placeByAlias(t, sqlDB, alias)
		for _, axis := range []string{"live", "window"} {
			if value, ok := profilePlaceValue(t, sqlDB, id, axis); ok {
				t.Errorf("structural region %s has an explicit %s value %d, want none", alias, axis, value)
			}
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
		axis  places.Axis
		want  int
	}{
		{"north america", places.AxisWindow, 10},
		{"asia", places.AxisLive, -35},
		{"asia", places.AxisWindow, -35},
		{"oceania", places.AxisWindow, -35},
	} {
		id, _, _, _ := placeByAlias(t, sqlDB, tc.alias)
		got, ok := vocab.Value(profileValues, id, tc.axis)
		if !ok || got != tc.want {
			t.Errorf("%s inherited %s value = %d (present %v), want %d",
				tc.alias, tc.axis, got, ok, tc.want)
		}
	}
	naID, _, _, _ := placeByAlias(t, sqlDB, "north america")
	if got, ok := vocab.Value(profileValues, naID, places.AxisLive); ok {
		t.Errorf("north america inherited an unexpected live value %d", got)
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

	// Timezones hang directly from the globe so they never inherit a
	// country's value.
	_, _, _, cetParent := placeByAlias(t, sqlDB, "cet")
	if !cetParent.Valid || cetParent.Int64 != rootID {
		t.Errorf("cet parent = %v, want the globe (%d)", cetParent, rootID)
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
	if values != 72 {
		t.Errorf("seeded profile values = %d, want 72", values)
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
// every seeded value: live for countries and cities, window for timezones
// and the globe, and nothing outside −100..100.
func TestMigrationPlacesDefaultValues(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)

	countKindAxis := func(kind, axis string) (total, valued int) {
		t.Helper()
		if err := sqlDB.QueryRowContext(ctx,
			`SELECT COUNT(*),
			        COUNT(v.place_id)
			 FROM places p
			 LEFT JOIN search_profile_places v
			   ON v.place_id = p.id AND v.axis = ?
			 WHERE p.kind = ?`, axis, kind).Scan(&total, &valued); err != nil {
			t.Fatal(err)
		}
		return total, valued
	}

	for _, kind := range []string{"country", "city"} {
		total, valued := countKindAxis(kind, "live")
		if total == 0 || valued != total {
			t.Errorf("%s rows with live values = %d/%d, want all", kind, valued, total)
		}
		if _, window := countKindAxis(kind, "window"); window != 0 {
			t.Errorf("%d %s rows carry a window value, want none", window, kind)
		}
	}
	totalTZ, windowTZ := countKindAxis("timezone", "window")
	if totalTZ == 0 || windowTZ != totalTZ {
		t.Errorf("timezone rows with window values = %d/%d, want all", windowTZ, totalTZ)
	}
	if _, liveTZ := countKindAxis("timezone", "live"); liveTZ != 0 {
		t.Errorf("%d timezone rows carry a live value, want none", liveTZ)
	}
	globeID, _, _, _ := placeByAlias(t, sqlDB, "worldwide")
	if value, ok := profilePlaceValue(t, sqlDB, globeID, "window"); !ok || value != 10 {
		t.Errorf("globe window value = %d (present %v), want 10", value, ok)
	}
	if value, ok := profilePlaceValue(t, sqlDB, globeID, "live"); ok {
		t.Errorf("globe carries an unexpected live value %d", value)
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
		t.Errorf("%d seeded values are outside −100..100", outside)
	}

	var live, window int
	for axis, dst := range map[string]*int{"live": &live, "window": &window} {
		if err := sqlDB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM search_profile_places WHERE axis = ?`, axis).Scan(dst); err != nil {
			t.Fatal(err)
		}
	}
	if live != 63 || window != 9 {
		t.Errorf("seeded live/window values = %d/%d, want 63/9", live, window)
	}
}

// TestMigrationPlacesFromLegacyDatabase upgrades a database shaped like the
// live one before 0024: offers and legacy term rows are untouched, the new
// tables are created and only the default profile receives seeded values.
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
	if defaultValues != 72 {
		t.Errorf("default profile place values = %d, want 72", defaultValues)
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
