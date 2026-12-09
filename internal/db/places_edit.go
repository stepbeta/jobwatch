package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/stepbeta/jobwatch/internal/model"
	"github.com/stepbeta/jobwatch/internal/places"
)

var (
	// ErrInvalidPlace wraps a rejected vocabulary edit so the API answers
	// 400.
	ErrInvalidPlace = errors.New("invalid place")
	// ErrPlaceHasChildren refuses deleting a non-leaf place.
	ErrPlaceHasChildren = errors.New("place has children")
	// ErrLastAlias refuses removing a place's only alias.
	ErrLastAlias = errors.New("place must keep at least one alias")
)

// CreatePlace inserts a child place and its first alias (the name) in one
// transaction. The parent must exist and its kind must allow the new kind.
func CreatePlace(ctx context.Context, sqlDB *sql.DB, parentID int64, name string, kind places.Kind) (places.Place, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return places.Place{}, fmt.Errorf("%w: place name is required", ErrInvalidPlace)
	}
	if !kind.Valid() {
		return places.Place{}, fmt.Errorf("%w: unknown kind %q", ErrInvalidPlace, kind)
	}
	normalized := model.NormalizeKeywords(name)
	if normalized == "" {
		return places.Place{}, fmt.Errorf("%w: place name is empty after normalization", ErrInvalidPlace)
	}

	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return places.Place{}, fmt.Errorf("begin place create: %w", err)
	}
	defer tx.Rollback()

	var parentKind string
	if err := tx.QueryRowContext(ctx,
		`SELECT kind FROM places WHERE id = ?`, parentID).Scan(&parentKind); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return places.Place{}, fmt.Errorf("%w: parent place %d does not exist", ErrInvalidPlace, parentID)
		}
		return places.Place{}, fmt.Errorf("read parent place %d: %w", parentID, err)
	}
	if !places.Kind(parentKind).AllowsChild(kind) {
		return places.Place{}, fmt.Errorf("%w: a %s cannot contain a %s", ErrInvalidPlace, parentKind, kind)
	}
	if err := aliasAvailable(ctx, tx, normalized, 0); err != nil {
		return places.Place{}, err
	}
	var sortOrder int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(sort_order), 0) + 10 FROM places WHERE parent_id = ?`, parentID).
		Scan(&sortOrder); err != nil {
		return places.Place{}, fmt.Errorf("next sort order under place %d: %w", parentID, err)
	}
	res, err := tx.ExecContext(ctx,
		`INSERT INTO places(parent_id, name, kind, sort_order) VALUES (?, ?, ?, ?)`,
		parentID, name, string(kind), sortOrder)
	if err != nil {
		return places.Place{}, fmt.Errorf("insert place %q: %w", name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return places.Place{}, fmt.Errorf("place id: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO place_aliases(place_id, alias, alias_normalized) VALUES (?, ?, ?)`,
		id, name, normalized); err != nil {
		return places.Place{}, fmt.Errorf("insert alias %q: %w", name, err)
	}
	if err := tx.Commit(); err != nil {
		return places.Place{}, fmt.Errorf("commit place create: %w", err)
	}
	parent := parentID
	return places.Place{ID: id, ParentID: &parent, Name: name, Kind: kind, SortOrder: sortOrder}, nil
}

// UpdatePlace renames a place and can change its parent or kind. It
// rejects an unknown parent, a kind the parent does not allow, a cycle,
// and a kind that would orphan the current children.
func UpdatePlace(ctx context.Context, sqlDB *sql.DB, id int64, name *string, parentID *int64, kind *places.Kind) (places.Place, error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return places.Place{}, fmt.Errorf("begin place update: %w", err)
	}
	defer tx.Rollback()

	var current places.Place
	var parent sql.NullInt64
	var currentKind, currentName string
	if err := tx.QueryRowContext(ctx,
		`SELECT id, parent_id, name, kind, sort_order FROM places WHERE id = ?`, id).
		Scan(&current.ID, &parent, &currentName, &currentKind, &current.SortOrder); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return places.Place{}, ErrNotFound
		}
		return places.Place{}, fmt.Errorf("read place %d: %w", id, err)
	}
	if parent.Valid {
		p := parent.Int64
		current.ParentID = &p
	}
	current.Name = currentName
	current.Kind = places.Kind(currentKind)

	newName := current.Name
	if name != nil {
		newName = strings.TrimSpace(*name)
		if newName == "" {
			return places.Place{}, fmt.Errorf("%w: place name is required", ErrInvalidPlace)
		}
	}
	newKind := current.Kind
	if kind != nil {
		if !kind.Valid() {
			return places.Place{}, fmt.Errorf("%w: unknown kind %q", ErrInvalidPlace, *kind)
		}
		newKind = *kind
	}
	newParent := current.ParentID
	if parentID != nil {
		if current.ParentID == nil {
			return places.Place{}, fmt.Errorf("%w: the root place cannot change parent", ErrInvalidPlace)
		}
		if *parentID == id {
			return places.Place{}, fmt.Errorf("%w: a place cannot be its own parent", ErrInvalidPlace)
		}
		var parentKind string
		if err := tx.QueryRowContext(ctx,
			`SELECT kind FROM places WHERE id = ?`, *parentID).Scan(&parentKind); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return places.Place{}, fmt.Errorf("%w: parent place %d does not exist", ErrInvalidPlace, *parentID)
			}
			return places.Place{}, fmt.Errorf("read parent place %d: %w", *parentID, err)
		}
		if !places.Kind(parentKind).AllowsChild(newKind) {
			return places.Place{}, fmt.Errorf("%w: a %s cannot contain a %s", ErrInvalidPlace, parentKind, newKind)
		}
		if err := checkNoCycle(ctx, tx, id, *parentID); err != nil {
			return places.Place{}, err
		}
		p := *parentID
		newParent = &p
	}

	if newKind != current.Kind {
		if current.ParentID == nil {
			return places.Place{}, fmt.Errorf("%w: the root place must stay a globe", ErrInvalidPlace)
		}
		rows, err := tx.QueryContext(ctx, `SELECT name, kind FROM places WHERE parent_id = ?`, id)
		if err != nil {
			return places.Place{}, fmt.Errorf("read children of place %d: %w", id, err)
		}
		var children []string
		for rows.Next() {
			var childName, childKind string
			if err := rows.Scan(&childName, &childKind); err != nil {
				rows.Close()
				return places.Place{}, fmt.Errorf("scan child of place %d: %w", id, err)
			}
			if !newKind.AllowsChild(places.Kind(childKind)) {
				children = append(children, childName)
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return places.Place{}, fmt.Errorf("read children of place %d: %w", id, err)
		}
		if len(children) > 0 {
			return places.Place{}, fmt.Errorf("%w: %s cannot contain %s", ErrInvalidPlace, newKind, strings.Join(children, ", "))
		}
	}
	if newParent != nil && newKind != current.Kind {
		var parentKind string
		if err := tx.QueryRowContext(ctx, `SELECT kind FROM places WHERE id = ?`, *newParent).Scan(&parentKind); err != nil {
			return places.Place{}, fmt.Errorf("read parent place %d: %w", *newParent, err)
		}
		if !places.Kind(parentKind).AllowsChild(newKind) {
			return places.Place{}, fmt.Errorf("%w: a %s cannot contain a %s", ErrInvalidPlace, parentKind, newKind)
		}
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE places SET name = ?, parent_id = ?, kind = ? WHERE id = ?`,
		newName, nullInt(newParent), string(newKind), id); err != nil {
		return places.Place{}, fmt.Errorf("update place %d: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return places.Place{}, fmt.Errorf("commit place update: %w", err)
	}
	current.Name = newName
	current.Kind = newKind
	current.ParentID = newParent
	return current, nil
}

// AddPlaceAlias adds an alias to a place. Aliases belong to the shared
// vocabulary, so this is independent of any profile.
func AddPlaceAlias(ctx context.Context, sqlDB *sql.DB, placeID int64, alias string) error {
	alias = strings.TrimSpace(alias)
	normalized := model.NormalizeKeywords(alias)
	if normalized == "" {
		return fmt.Errorf("%w: alias is required", ErrInvalidPlace)
	}
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin alias add: %w", err)
	}
	defer tx.Rollback()
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM places WHERE id = ?`, placeID).Scan(&exists); err != nil {
		return fmt.Errorf("read place %d: %w", placeID, err)
	}
	if exists == 0 {
		return ErrNotFound
	}
	if err := aliasAvailable(ctx, tx, normalized, 0); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO place_aliases(place_id, alias, alias_normalized) VALUES (?, ?, ?)`,
		placeID, alias, normalized); err != nil {
		return fmt.Errorf("insert alias %q of place %d: %w", alias, placeID, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit alias add: %w", err)
	}
	return nil
}

// DeletePlaceAlias removes one alias, refusing to leave the place without
// any alias.
func DeletePlaceAlias(ctx context.Context, sqlDB *sql.DB, placeID int64, alias string) error {
	normalized := model.NormalizeKeywords(alias)
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin alias delete: %w", err)
	}
	defer tx.Rollback()
	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM place_aliases WHERE place_id = ?`, placeID).Scan(&count); err != nil {
		return fmt.Errorf("count aliases of place %d: %w", placeID, err)
	}
	if count <= 1 {
		return ErrLastAlias
	}
	res, err := tx.ExecContext(ctx,
		`DELETE FROM place_aliases WHERE place_id = ? AND alias_normalized = ?`, placeID, normalized)
	if err != nil {
		return fmt.Errorf("delete alias %q of place %d: %w", alias, placeID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit alias delete: %w", err)
	}
	return nil
}

// DeletePlace removes a leaf place, its aliases and every profile value
// that references it, in one transaction. It refuses while children
// remain and never touches an offer row.
func DeletePlace(ctx context.Context, sqlDB *sql.DB, id int64) error {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin place delete: %w", err)
	}
	defer tx.Rollback()

	var parent sql.NullInt64
	if err := tx.QueryRowContext(ctx, `SELECT parent_id FROM places WHERE id = ?`, id).
		Scan(&parent); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("read place %d: %w", id, err)
	}
	if !parent.Valid {
		return fmt.Errorf("%w: the root place cannot be deleted", ErrInvalidPlace)
	}
	rows, err := tx.QueryContext(ctx, `SELECT name FROM places WHERE parent_id = ? ORDER BY sort_order, id`, id)
	if err != nil {
		return fmt.Errorf("read children of place %d: %w", id, err)
	}
	var children []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return fmt.Errorf("scan child of place %d: %w", id, err)
		}
		children = append(children, name)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read children of place %d: %w", id, err)
	}
	if len(children) > 0 {
		return fmt.Errorf("%w: remove %s first", ErrPlaceHasChildren, strings.Join(children, ", "))
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM place_aliases WHERE place_id = ?`, id); err != nil {
		return fmt.Errorf("delete aliases of place %d: %w", id, err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM search_profile_places WHERE place_id = ?`, id); err != nil {
		return fmt.Errorf("delete profile values of place %d: %w", id, err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM places WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete place %d: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit place delete: %w", err)
	}
	return nil
}

// aliasAvailable reports whether normalized is unused by any place.
func aliasAvailable(ctx context.Context, q Querier, normalized string, exceptPlace int64) error {
	var owner int64
	err := q.QueryRowContext(ctx,
		`SELECT place_id FROM place_aliases WHERE alias_normalized = ?`, normalized).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read alias %q: %w", normalized, err)
	}
	if owner == exceptPlace {
		return nil
	}
	return fmt.Errorf("%w: alias %q already belongs to place %d", ErrInvalidPlace, normalized, owner)
}

// checkNoCycle rejects moving place under one of its descendants.
func checkNoCycle(ctx context.Context, q Querier, placeID, newParent int64) error {
	cur := newParent
	for depth := 0; depth < 100; depth++ {
		if cur == placeID {
			return fmt.Errorf("%w: a place cannot become its own ancestor", ErrInvalidPlace)
		}
		var parent sql.NullInt64
		if err := q.QueryRowContext(ctx, `SELECT parent_id FROM places WHERE id = ?`, cur).Scan(&parent); err != nil {
			return fmt.Errorf("read parent of place %d: %w", cur, err)
		}
		if !parent.Valid {
			return nil
		}
		cur = parent.Int64
	}
	return fmt.Errorf("%w: place hierarchy is too deep", ErrInvalidPlace)
}
