package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/stepbeta/jobwatch/internal/model"
)

// ErrInvalidAgeRule wraps every application-age rule validation failure so
// the API can answer 400 instead of 500.
var ErrInvalidAgeRule = errors.New("invalid application-age rule")

// applicationStateOrder is the display order of the eight states.
var applicationStateOrder = []model.ApplicationState{
	model.AppNone, model.AppSaved, model.AppApplied, model.AppInterview,
	model.AppOffer, model.AppAccepted, model.AppTurnedDown, model.AppNegative,
}

// ListApplicationAgeRules returns the eight stored rules in application
// lifecycle order.
func ListApplicationAgeRules(ctx context.Context, q Querier) ([]model.ApplicationAgeRule, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT state, clock, warn_after_days, stale_after_days, updated_at
		 FROM application_age_rules`)
	if err != nil {
		return nil, fmt.Errorf("list application-age rules: %w", err)
	}
	defer rows.Close()
	out := []model.ApplicationAgeRule{}
	for rows.Next() {
		var r model.ApplicationAgeRule
		var state, clock, updated string
		if err := rows.Scan(&state, &clock, &r.WarnAfterDays, &r.StaleAfterDays, &updated); err != nil {
			return nil, fmt.Errorf("list application-age rules: %w", err)
		}
		r.State = model.ApplicationState(state)
		r.Clock = model.AgeClock(clock)
		r.UpdatedAt = parseTime(updated)
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list application-age rules: %w", err)
	}
	rank := map[model.ApplicationState]int{}
	for i, state := range applicationStateOrder {
		rank[state] = i
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, iok := rank[out[i].State]
		rj, jok := rank[out[j].State]
		if !iok {
			ri = len(applicationStateOrder)
		}
		if !jok {
			rj = len(applicationStateOrder)
		}
		if ri != rj {
			return ri < rj
		}
		return out[i].State < out[j].State
	})
	return out, nil
}

// UpdateApplicationAgeRules validates and upserts the supplied rules in one
// transaction. A state omitted from the request keeps its stored rule.
func UpdateApplicationAgeRules(ctx context.Context, sqlDB *sql.DB, rules []model.ApplicationAgeRule, now time.Time) ([]model.ApplicationAgeRule, error) {
	if len(rules) == 0 {
		return nil, fmt.Errorf("%w: at least one rule is required", ErrInvalidAgeRule)
	}
	seen := map[model.ApplicationState]bool{}
	for _, r := range rules {
		if err := r.Validate(); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidAgeRule, err)
		}
		if seen[r.State] {
			return nil, fmt.Errorf("%w: duplicate rule for state %q", ErrInvalidAgeRule, r.State)
		}
		seen[r.State] = true
	}

	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin application-age rules update: %w", err)
	}
	defer tx.Rollback()
	for _, r := range rules {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO application_age_rules(state, clock, warn_after_days, stale_after_days, updated_at)
			 VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT(state) DO UPDATE SET
			   clock = excluded.clock,
			   warn_after_days = excluded.warn_after_days,
			   stale_after_days = excluded.stale_after_days,
			   updated_at = excluded.updated_at`,
			string(r.State), string(r.Clock), r.WarnAfterDays, r.StaleAfterDays, model.FormatTime(now)); err != nil {
			return nil, fmt.Errorf("update application-age rule %q: %w", r.State, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit application-age rules update: %w", err)
	}
	return ListApplicationAgeRules(ctx, sqlDB)
}
