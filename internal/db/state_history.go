package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/stepbeta/jobwatch/internal/model"
)

// recordStateChange writes one application-state transition and the
// denormalized stage entry time in the caller's transaction. A write whose
// previous and next states are equal records nothing. Callers remain
// responsible for updating application_state and saved_at in that same
// transaction, so the column and the history cannot drift.
func recordStateChange(ctx context.Context, q Querier, offerID int64, from, to model.ApplicationState,
	occurredAt, recordedAt time.Time, source model.StateChangeSource, eventID *int64) error {
	if from == to {
		return nil
	}
	if !source.Valid() {
		return fmt.Errorf("record state change for offer %d: invalid source %q", offerID, source)
	}
	if _, err := q.ExecContext(ctx,
		`INSERT INTO state_changes(offer_id, from_state, to_state, occurred_at, recorded_at, source, event_id)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		offerID, string(from), string(to), model.FormatTime(occurredAt), model.FormatTime(recordedAt),
		string(source), nullInt(eventID)); err != nil {
		return fmt.Errorf("record state change for offer %d: %w", offerID, err)
	}
	if _, err := q.ExecContext(ctx,
		`UPDATE job_offers SET state_changed_at = ? WHERE id = ?`,
		model.FormatTime(occurredAt), offerID); err != nil {
		return fmt.Errorf("set state entry time of offer %d: %w", offerID, err)
	}
	return nil
}

// ListStateChanges returns an offer's application-state history ordered by
// effective time, then insertion order. Recorded times may differ from
// effective times when an event is backdated.
func ListStateChanges(ctx context.Context, q Querier, offerID int64) ([]model.StateChange, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT id, offer_id, from_state, to_state, occurred_at, recorded_at, source, event_id
		 FROM state_changes WHERE offer_id = ? ORDER BY occurred_at, id`, offerID)
	if err != nil {
		return nil, fmt.Errorf("list state changes of offer %d: %w", offerID, err)
	}
	defer rows.Close()
	out := []model.StateChange{}
	for rows.Next() {
		var c model.StateChange
		var from, to, occurred, recorded, source string
		var eventID sql.NullInt64
		if err := rows.Scan(&c.ID, &c.OfferID, &from, &to, &occurred, &recorded, &source, &eventID); err != nil {
			return nil, fmt.Errorf("list state changes of offer %d: %w", offerID, err)
		}
		c.From = model.ApplicationState(from)
		c.To = model.ApplicationState(to)
		c.OccurredAt = parseTime(occurred)
		c.RecordedAt = parseTime(recorded)
		c.Source = model.StateChangeSource(source)
		c.EventID = int64Ptr(eventID)
		out = append(out, c)
	}
	return out, rows.Err()
}

// BackfillStateHistory derives application-state history from recorded
// events for databases upgraded to migration 0020. It runs exactly once,
// when state_changes is empty, inside one transaction: a second call sees
// history and does nothing.
//
// For each offer it starts from saved (when the offer is saved and has a
// saved_at) or none, replays cv_sent, rejected and ghosted in occurrence
// order with model.NextApplicationState, and writes event-sourced rows at
// the event's effective time. A final state that the events do not explain
// gets one labelled migration row at the offer's last update time; the
// real transition time is never invented. state_changed_at comes from the
// last derived row, from saved_at for an untouched saved offer, and stays
// NULL for an offer with no history.
func BackfillStateHistory(ctx context.Context, sqlDB *sql.DB, now time.Time) error {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin state history backfill: %w", err)
	}
	defer tx.Rollback()

	var existing int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM state_changes`).Scan(&existing); err != nil {
		return fmt.Errorf("check state history backfill: %w", err)
	}
	if existing > 0 {
		return nil
	}

	type offerRow struct {
		id        int64
		state     model.ApplicationState
		savedAt   sql.NullString
		updatedAt sql.NullString
		lastSeen  sql.NullString
	}
	rows, err := tx.QueryContext(ctx,
		`SELECT id, application_state, saved_at, updated_at, last_seen_at
		 FROM job_offers ORDER BY id`)
	if err != nil {
		return fmt.Errorf("list offers for state history backfill: %w", err)
	}
	var offers []offerRow
	for rows.Next() {
		var o offerRow
		var state string
		if err := rows.Scan(&o.id, &state, &o.savedAt, &o.updatedAt, &o.lastSeen); err != nil {
			rows.Close()
			return fmt.Errorf("scan offer for state history backfill: %w", err)
		}
		o.state = model.ApplicationState(state)
		offers = append(offers, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list offers for state history backfill: %w", err)
	}

	for _, o := range offers {
		derived := model.AppNone
		if o.state == model.AppSaved && o.savedAt.Valid {
			derived = model.AppSaved
		}

		type eventRow struct {
			id       int64
			typ      model.EventType
			occurred string
		}
		evRows, err := tx.QueryContext(ctx,
			`SELECT id, type, occurred_at FROM events
			 WHERE offer_id = ? AND type IN ('cv_sent', 'rejected', 'ghosted')
			 ORDER BY occurred_at, id`, o.id)
		if err != nil {
			return fmt.Errorf("list events of offer %d for state history backfill: %w", o.id, err)
		}
		var events []eventRow
		for evRows.Next() {
			var ev eventRow
			var typ string
			if err := evRows.Scan(&ev.id, &typ, &ev.occurred); err != nil {
				evRows.Close()
				return fmt.Errorf("scan event of offer %d for state history backfill: %w", o.id, err)
			}
			ev.typ = model.EventType(typ)
			events = append(events, ev)
		}
		evRows.Close()
		if err := evRows.Err(); err != nil {
			return fmt.Errorf("list events of offer %d for state history backfill: %w", o.id, err)
		}

		var changedAt time.Time
		for _, ev := range events {
			next := model.NextApplicationState(derived, ev.typ)
			if next == derived {
				continue
			}
			occurred := parseTime(ev.occurred)
			if occurred.IsZero() {
				occurred = fallbackTransitionTime(o.updatedAt, o.savedAt, o.lastSeen)
			}
			eventID := ev.id
			if err := recordStateChange(ctx, tx, o.id, derived, next, occurred, now,
				model.StateSourceEvent, &eventID); err != nil {
				return err
			}
			derived = next
			changedAt = occurred
		}

		if derived != o.state {
			occurred := fallbackTransitionTime(o.updatedAt, o.savedAt, o.lastSeen)
			if err := recordStateChange(ctx, tx, o.id, derived, o.state, occurred, now,
				model.StateSourceMigration, nil); err != nil {
				return err
			}
			derived = o.state
			changedAt = occurred
		}

		if changedAt.IsZero() && derived == model.AppSaved && o.savedAt.Valid {
			changedAt = parseTime(o.savedAt.String)
		}
		if !changedAt.IsZero() {
			if _, err := tx.ExecContext(ctx,
				`UPDATE job_offers SET state_changed_at = ? WHERE id = ?`,
				model.FormatTime(changedAt), o.id); err != nil {
				return fmt.Errorf("set backfilled state entry time of offer %d: %w", o.id, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit state history backfill: %w", err)
	}
	return nil
}

// fallbackTransitionTime is the most honest known time for a reconciliation
// row: the last update, otherwise saved_at, otherwise the last sighting.
func fallbackTransitionTime(updatedAt, savedAt, lastSeen sql.NullString) time.Time {
	for _, n := range []sql.NullString{updatedAt, savedAt, lastSeen} {
		if n.Valid {
			if t := parseTime(n.String); !t.IsZero() {
				return t
			}
		}
	}
	return time.Time{}
}
