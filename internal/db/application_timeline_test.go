package db

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stepbeta/jobwatch/internal/model"
)

func TestMigrationApplicationTimelineSchema(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()

	if !hasColumn(t, sqlDB, "job_offers", "state_changed_at") {
		t.Fatal("job_offers.state_changed_at is missing")
	}
	for _, table := range []string{"state_changes", "application_age_rules"} {
		if n := countRows(t, sqlDB,
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, table); n != 1 {
			t.Errorf("table %s missing", table)
		}
	}
	if n := countRows(t, sqlDB,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'idx_state_changes_offer'`); n != 1 {
		t.Errorf("idx_state_changes_offer index missing")
	}

	want := map[model.ApplicationState]struct {
		clock      model.AgeClock
		warn, dead int
	}{
		model.AppNone:       {model.AgeClockState, 0, 0},
		model.AppSaved:      {model.AgeClockState, 0, 0},
		model.AppApplied:    {model.AgeClockState, 14, 30},
		model.AppInterview:  {model.AgeClockActivity, 7, 14},
		model.AppOffer:      {model.AgeClockState, 5, 10},
		model.AppAccepted:   {model.AgeClockState, 0, 0},
		model.AppTurnedDown: {model.AgeClockState, 0, 0},
		model.AppNegative:   {model.AgeClockState, 0, 0},
	}
	rows, err := sqlDB.QueryContext(ctx,
		`SELECT state, clock, warn_after_days, stale_after_days FROM application_age_rules`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var state, clock string
		var warn, dead int
		if err := rows.Scan(&state, &clock, &warn, &dead); err != nil {
			t.Fatal(err)
		}
		w, ok := want[model.ApplicationState(state)]
		if !ok {
			t.Errorf("unexpected seeded rule for %q", state)
			continue
		}
		if model.AgeClock(clock) != w.clock || warn != w.warn || dead != w.dead {
			t.Errorf("rule %q = %s %d/%d, want %s %d/%d", state, clock, warn, dead, w.clock, w.warn, w.dead)
		}
		seen++
		delete(want, model.ApplicationState(state))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if seen != 8 || len(want) != 0 {
		t.Errorf("seeded rules = %d (missing %v), want 8", seen, want)
	}
}

// addHistoricalOffer inserts an offer whose state was set outside the
// history paths, as an upgraded database contains it.
func addHistoricalOffer(t *testing.T, sqlDB *sql.DB, company model.Company, title string,
	state model.ApplicationState, savedAt *time.Time, updatedAt time.Time) model.JobOffer {
	t.Helper()
	ctx := context.Background()
	o := seedMergeOffer(t, sqlDB, company, title, "")
	if _, err := sqlDB.ExecContext(ctx,
		`UPDATE job_offers SET application_state = ?, saved_at = ?, updated_at = ? WHERE id = ?`,
		string(state), nullStrTime(savedAt), model.FormatTime(updatedAt), o.ID); err != nil {
		t.Fatal(err)
	}
	return o
}

func nullStrTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return model.FormatTime(*t)
}

func TestBackfillStateHistoryEventChain(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	o := addHistoricalOffer(t, sqlDB, company, "SRE", model.AppNegative, nil, now.Add(48*time.Hour))
	cvAt := now.Add(1 * time.Hour)
	rejectedAt := now.Add(24 * time.Hour)
	for _, ev := range []struct {
		typ model.EventType
		at  time.Time
	}{
		{model.EventCVSent, cvAt},
		{model.EventRejected, rejectedAt},
		// The backfill predates the interview transition and must not replay
		// this event, so the stored negative state stays explained.
		{model.EventInterview, now.Add(2 * time.Hour)},
	} {
		if _, err := InsertEvent(ctx, sqlDB, model.Event{OfferID: o.ID, Type: ev.typ, OccurredAt: ev.at}, now); err != nil {
			t.Fatal(err)
		}
	}

	if err := BackfillStateHistory(ctx, sqlDB, now.Add(72*time.Hour)); err != nil {
		t.Fatal(err)
	}
	changes, err := ListStateChanges(ctx, sqlDB, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 2 {
		t.Fatalf("state changes = %d, want 2: %+v", len(changes), changes)
	}
	if changes[0].From != model.AppNone || changes[0].To != model.AppApplied ||
		!changes[0].OccurredAt.Equal(cvAt) || changes[0].Source != model.StateSourceEvent {
		t.Errorf("first change = %+v, want none -> applied at %v from event", changes[0], cvAt)
	}
	if changes[1].From != model.AppApplied || changes[1].To != model.AppNegative ||
		!changes[1].OccurredAt.Equal(rejectedAt) || changes[1].Source != model.StateSourceEvent {
		t.Errorf("second change = %+v, want applied -> negative at %v from event", changes[1], rejectedAt)
	}
	for _, c := range changes {
		if c.To == model.AppInterview {
			t.Errorf("backfill replayed an interview event: %+v", c)
		}
	}
	got, _ := GetOffer(ctx, sqlDB, o.ID)
	if got.ApplicationState != model.AppNegative {
		t.Errorf("backfilled state = %q, want the stored negative state", got.ApplicationState)
	}
	if got.StateChangedAt == nil || !got.StateChangedAt.Equal(rejectedAt) {
		t.Errorf("state_changed_at = %v, want %v", got.StateChangedAt, rejectedAt)
	}

	before := countRows(t, sqlDB, `SELECT COUNT(*) FROM state_changes`)
	if err := BackfillStateHistory(ctx, sqlDB, now.Add(96*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if after := countRows(t, sqlDB, `SELECT COUNT(*) FROM state_changes`); after != before {
		t.Errorf("second backfill added %d rows", after-before)
	}
}

func TestBackfillStateHistoryReconcilesManualState(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	updated := now.Add(30 * time.Hour)
	o := addHistoricalOffer(t, sqlDB, company, "SRE", model.AppInterview, nil, updated)
	cvAt := now.Add(time.Hour)
	if _, err := InsertEvent(ctx, sqlDB, model.Event{
		OfferID: o.ID, Type: model.EventCVSent, OccurredAt: cvAt,
	}, now); err != nil {
		t.Fatal(err)
	}

	if err := BackfillStateHistory(ctx, sqlDB, now.Add(72*time.Hour)); err != nil {
		t.Fatal(err)
	}
	changes, _ := ListStateChanges(ctx, sqlDB, o.ID)
	if len(changes) != 2 {
		t.Fatalf("state changes = %d, want 2: %+v", len(changes), changes)
	}
	last := changes[1]
	if last.From != model.AppApplied || last.To != model.AppInterview ||
		!last.OccurredAt.Equal(updated) || last.Source != model.StateSourceMigration || last.EventID != nil {
		t.Errorf("reconciliation = %+v, want applied -> interview at updated_at %v labelled migration", last, updated)
	}
	if !last.RecordedAt.After(last.OccurredAt) {
		t.Errorf("reconciliation recorded_at = %v, want the backfill time", last.RecordedAt)
	}
	got, _ := GetOffer(ctx, sqlDB, o.ID)
	if got.StateChangedAt == nil || !got.StateChangedAt.Equal(updated) {
		t.Errorf("state_changed_at = %v, want update time %v", got.StateChangedAt, updated)
	}
}

func TestBackfillStateHistorySavedOffer(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	savedAt := now.Add(-48 * time.Hour)
	o := addHistoricalOffer(t, sqlDB, company, "SRE", model.AppSaved, &savedAt, now)

	if err := BackfillStateHistory(ctx, sqlDB, now); err != nil {
		t.Fatal(err)
	}
	changes, _ := ListStateChanges(ctx, sqlDB, o.ID)
	if len(changes) != 0 {
		t.Errorf("untouched saved offer history = %+v, want none", changes)
	}
	got, _ := GetOffer(ctx, sqlDB, o.ID)
	if got.StateChangedAt == nil || !got.StateChangedAt.Equal(savedAt) {
		t.Errorf("state_changed_at = %v, want saved_at %v", got.StateChangedAt, savedAt)
	}
}

func TestBackfillStateHistoryEmptyDatabase(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	if err := BackfillStateHistory(ctx, sqlDB, time.Now()); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, sqlDB, `SELECT COUNT(*) FROM state_changes`); n != 0 {
		t.Errorf("empty database backfill created %d rows", n)
	}
}

func TestBackfillStateHistoryDoesNotInventTime(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	// No events explain an applied state: the only honest timestamp is the
	// offer's own update time, never the backfill run time.
	updated := now.Add(-5 * time.Hour)
	o := addHistoricalOffer(t, sqlDB, company, "SRE", model.AppApplied, nil, updated)
	runAt := now.Add(100 * time.Hour)

	if err := BackfillStateHistory(ctx, sqlDB, runAt); err != nil {
		t.Fatal(err)
	}
	changes, _ := ListStateChanges(ctx, sqlDB, o.ID)
	if len(changes) != 1 || !changes[0].OccurredAt.Equal(updated) {
		t.Fatalf("reconciliation = %+v, want occurred_at %v (not %v)", changes, updated, runAt)
	}
}
