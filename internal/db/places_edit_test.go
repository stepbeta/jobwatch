package db

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/stepbeta/jobwatch/internal/places"
)

func placeRowCount(t *testing.T, sqlDB interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, query string, args ...any) int {
	t.Helper()
	var n int
	if err := sqlDB.QueryRowContext(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCreateAndUpdatePlace(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)
	franceID, _, _, _ := placeByAlias(t, sqlDB, "france")

	created, err := CreatePlace(ctx, sqlDB, franceID, "Lyon 2", places.KindCity)
	if err != nil {
		t.Fatalf("CreatePlace: %v", err)
	}
	if created.ParentID == nil || *created.ParentID != franceID || created.Kind != places.KindCity {
		t.Errorf("created place = %+v", created)
	}
	var alias string
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT alias FROM place_aliases WHERE place_id = ?`, created.ID).Scan(&alias); err != nil {
		t.Fatal(err)
	}
	if alias != "Lyon 2" {
		t.Errorf("first alias = %q, want the name", alias)
	}

	for _, tc := range []struct {
		name     string
		parentID int64
		place    string
		kind     places.Kind
	}{
		{"parent kind", 100, "Nope", places.KindCity},     // Paris is a city
		{"unknown parent", 9999, "Nope", places.KindCity}, // missing
		{"duplicate alias", franceID, "Paris", places.KindCity},
		{"invalid kind", franceID, "Nope", "planet"},
		{"empty name", franceID, "   ", places.KindCity},
	} {
		if _, err := CreatePlace(ctx, sqlDB, tc.parentID, tc.place, tc.kind); !errors.Is(err, ErrInvalidPlace) {
			t.Errorf("CreatePlace(%s) = %v, want ErrInvalidPlace", tc.name, err)
		}
	}

	// Rename keeps the alias and value.
	parisID, _, _, _ := placeByAlias(t, sqlDB, "paris")
	name := "Paris Centre"
	renamed, err := UpdatePlace(ctx, sqlDB, parisID, &name, nil, nil)
	if err != nil {
		t.Fatalf("UpdatePlace rename: %v", err)
	}
	if renamed.Name != name || renamed.ParentID == nil || *renamed.ParentID != franceID {
		t.Errorf("renamed place = %+v", renamed)
	}
	if got := placeRowCount(t, sqlDB,
		`SELECT COUNT(*) FROM place_aliases WHERE place_id = ? AND alias_normalized = 'paris'`, parisID); got != 1 {
		t.Errorf("Paris alias changed after rename: %d rows", got)
	}

	// Moving a place under its own descendant is a cycle.
	europeID, _, _, _ := placeByAlias(t, sqlDB, "europe")
	parisParent := parisID
	if _, err := UpdatePlace(ctx, sqlDB, europeID, nil, &parisParent, nil); !errors.Is(err, ErrInvalidPlace) {
		t.Errorf("UpdatePlace(cycle) = %v, want ErrInvalidPlace", err)
	}

	// A kind that cannot hold the current children is rejected.
	country := places.KindCountry
	if _, err := UpdatePlace(ctx, sqlDB, europeID, nil, nil, &country); !errors.Is(err, ErrInvalidPlace) {
		t.Errorf("UpdatePlace(kind with children) = %v, want ErrInvalidPlace", err)
	}

	// The root cannot change kind or parent.
	rootID, _, _, _ := placeByAlias(t, sqlDB, "worldwide")
	if _, err := UpdatePlace(ctx, sqlDB, rootID, nil, nil, &country); !errors.Is(err, ErrInvalidPlace) {
		t.Errorf("UpdatePlace(root kind) = %v, want ErrInvalidPlace", err)
	}
}

func TestPlaceAliasEditing(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)
	parisID, _, _, _ := placeByAlias(t, sqlDB, "paris")

	if err := AddPlaceAlias(ctx, sqlDB, parisID, "Ville Lumière"); err != nil {
		t.Fatalf("AddPlaceAlias: %v", err)
	}
	if err := AddPlaceAlias(ctx, sqlDB, parisID, "ville lumiere"); !errors.Is(err, ErrInvalidPlace) {
		t.Errorf("duplicate alias = %v, want ErrInvalidPlace", err)
	}
	if err := AddPlaceAlias(ctx, sqlDB, parisID, ""); !errors.Is(err, ErrInvalidPlace) {
		t.Errorf("empty alias = %v, want ErrInvalidPlace", err)
	}
	if err := DeletePlaceAlias(ctx, sqlDB, parisID, "ville lumiere"); err != nil {
		t.Fatalf("DeletePlaceAlias: %v", err)
	}
	if err := DeletePlaceAlias(ctx, sqlDB, parisID, "paris"); !errors.Is(err, ErrLastAlias) {
		t.Errorf("deleting the last alias = %v, want ErrLastAlias", err)
	}
}

func TestDeletePlaceIsGuardedAndContained(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)
	europeID, _, _, _ := placeByAlias(t, sqlDB, "europe")
	beforePlaces := placeRowCount(t, sqlDB, `SELECT COUNT(*) FROM places`)
	beforeAliases := placeRowCount(t, sqlDB, `SELECT COUNT(*) FROM place_aliases`)
	beforeValues := placeRowCount(t, sqlDB, `SELECT COUNT(*) FROM search_profile_places`)

	if err := DeletePlace(ctx, sqlDB, europeID); !errors.Is(err, ErrPlaceHasChildren) {
		t.Fatalf("DeletePlace(Europe) = %v, want ErrPlaceHasChildren", err)
	}
	if got := placeRowCount(t, sqlDB, `SELECT COUNT(*) FROM places`); got != beforePlaces {
		t.Errorf("refused delete changed places: %d -> %d", beforePlaces, got)
	}
	if got := placeRowCount(t, sqlDB, `SELECT COUNT(*) FROM place_aliases`); got != beforeAliases {
		t.Errorf("refused delete changed aliases: %d -> %d", beforeAliases, got)
	}
	if got := placeRowCount(t, sqlDB, `SELECT COUNT(*) FROM search_profile_places`); got != beforeValues {
		t.Errorf("refused delete changed values: %d -> %d", beforeValues, got)
	}

	// A leaf with an explicit profile value loses the value and aliases.
	parisID, _, _, _ := placeByAlias(t, sqlDB, "paris")
	var profileID int64
	if err := sqlDB.QueryRowContext(ctx, `SELECT id FROM search_profiles WHERE is_default = 1`).Scan(&profileID); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO search_profile_places(profile_id, place_id, value) VALUES (?, ?, 70)`,
		profileID, parisID); err != nil {
		t.Fatal(err)
	}
	if err := DeletePlace(ctx, sqlDB, parisID); err != nil {
		t.Fatalf("DeletePlace(Paris): %v", err)
	}
	if got := placeRowCount(t, sqlDB, `SELECT COUNT(*) FROM places WHERE id = ?`, parisID); got != 0 {
		t.Errorf("place row remains after delete")
	}
	if got := placeRowCount(t, sqlDB, `SELECT COUNT(*) FROM place_aliases WHERE place_id = ?`, parisID); got != 0 {
		t.Errorf("alias rows remain after delete")
	}
	if got := placeRowCount(t, sqlDB, `SELECT COUNT(*) FROM search_profile_places WHERE place_id = ?`, parisID); got != 0 {
		t.Errorf("profile value rows remain after delete")
	}

	// The root is never deletable.
	rootID, _, _, _ := placeByAlias(t, sqlDB, "worldwide")
	if err := DeletePlace(ctx, sqlDB, rootID); !errors.Is(err, ErrInvalidPlace) {
		t.Errorf("DeletePlace(root) = %v, want ErrInvalidPlace", err)
	}
}

func TestMovePlaceReplacesParentAndInherits(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)
	parisID, _, _, _ := placeByAlias(t, sqlDB, "paris")
	switzerlandID, _, _, _ := placeByAlias(t, sqlDB, "switzerland")

	var profileID int64
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT id FROM search_profiles WHERE is_default = 1`).Scan(&profileID); err != nil {
		t.Fatal(err)
	}
	vocab, err := places.Load(ctx, sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	before, err := places.LoadValues(ctx, sqlDB, profileID)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := vocab.Value(before, parisID); !ok || got != 50 {
		t.Fatalf("Paris fit before move = %d (present %v), want France's 50", got, ok)
	}

	if _, err := UpdatePlace(ctx, sqlDB, parisID, nil, &switzerlandID, nil); err != nil {
		t.Fatalf("UpdatePlace(move Paris under Switzerland): %v", err)
	}

	var rows int
	var parent int64
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*), MAX(parent_id) FROM places WHERE id = ?`, parisID).Scan(&rows, &parent); err != nil {
		t.Fatal(err)
	}
	if rows != 1 || parent != switzerlandID {
		t.Errorf("Paris after move = %d row(s), parent %d; want 1 row under %d", rows, parent, switzerlandID)
	}
	vocab, err = places.Load(ctx, sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	after, err := places.LoadValues(ctx, sqlDB, profileID)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := vocab.Value(after, parisID); !ok || got != 25 {
		t.Errorf("Paris fit after move = %d (present %v), want Switzerland's 25", got, ok)
	}
}

func TestRenameKeepsExplicitPlaceValue(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)
	parisID, _, _, _ := placeByAlias(t, sqlDB, "paris")
	var profileID int64
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT id FROM search_profiles WHERE is_default = 1`).Scan(&profileID); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO search_profile_places(profile_id, place_id, value) VALUES (?, ?, 70)`,
		profileID, parisID); err != nil {
		t.Fatal(err)
	}

	name := "Paris Centre"
	if _, err := UpdatePlace(ctx, sqlDB, parisID, &name, nil, nil); err != nil {
		t.Fatalf("UpdatePlace(rename): %v", err)
	}
	var value int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT value FROM search_profile_places WHERE profile_id = ? AND place_id = ?`,
		profileID, parisID).Scan(&value); err != nil {
		t.Fatalf("explicit value after rename: %v", err)
	}
	if value != 70 {
		t.Errorf("explicit place value after rename = %d, want 70 unchanged", value)
	}
	vocab, err := places.Load(ctx, sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	values, err := places.LoadValues(ctx, sqlDB, profileID)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := vocab.Value(values, parisID); !ok || got != 70 {
		t.Errorf("Paris fit after rename = %d (present %v), want explicit 70", got, ok)
	}
}
