package places

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/stepbeta/jobwatch/internal/model"
)

// Querier is the query surface Load and LoadValues need. *sql.DB and
// *sql.Tx satisfy it.
type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// Load reads the shared place graph and its aliases from the database.
// It performs the only I/O in this package besides LoadValues; the
// returned vocabulary is immutable and its resolution methods never
// query again.
func Load(ctx context.Context, q Querier) (*Vocabulary, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT id, parent_id, name, kind, sort_order FROM places ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("load places: %w", err)
	}
	ps := []Place{}
	for rows.Next() {
		var p Place
		var parent sql.NullInt64
		var kind string
		if err := rows.Scan(&p.ID, &parent, &p.Name, &kind, &p.SortOrder); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan place: %w", err)
		}
		if parent.Valid {
			id := parent.Int64
			p.ParentID = &id
		}
		p.Kind = Kind(kind)
		ps = append(ps, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("load places: %w", err)
	}

	aliasRows, err := q.QueryContext(ctx,
		`SELECT place_id, alias, alias_normalized FROM place_aliases ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("load place aliases: %w", err)
	}
	as := []Alias{}
	for aliasRows.Next() {
		var placeID int64
		var alias, normalized string
		if err := aliasRows.Scan(&placeID, &alias, &normalized); err != nil {
			aliasRows.Close()
			return nil, fmt.Errorf("scan place alias: %w", err)
		}
		if want := model.NormalizeKeywords(alias); want != normalized {
			aliasRows.Close()
			return nil, fmt.Errorf("alias %q of place %d is stored normalized as %q, want %q",
				alias, placeID, normalized, want)
		}
		as = append(as, Alias{PlaceID: placeID, Name: alias})
	}
	aliasRows.Close()
	if err := aliasRows.Err(); err != nil {
		return nil, fmt.Errorf("load place aliases: %w", err)
	}

	return NewVocabulary(ps, as)
}

// LoadValues reads one profile's absolute place values.
func LoadValues(ctx context.Context, q Querier, profileID int64) (Values, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT place_id, axis, value FROM search_profile_places
		 WHERE profile_id = ? ORDER BY place_id, axis`, profileID)
	if err != nil {
		return nil, fmt.Errorf("load place values of profile %d: %w", profileID, err)
	}
	defer rows.Close()
	values := []PlaceValue{}
	for rows.Next() {
		var v PlaceValue
		var axis string
		if err := rows.Scan(&v.PlaceID, &axis, &v.Value); err != nil {
			return nil, fmt.Errorf("scan place value: %w", err)
		}
		v.Axis = Axis(axis)
		values = append(values, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("load place values of profile %d: %w", profileID, err)
	}
	out, err := NewValues(values)
	if err != nil {
		return nil, fmt.Errorf("place values of profile %d: %w", profileID, err)
	}
	return out, nil
}
