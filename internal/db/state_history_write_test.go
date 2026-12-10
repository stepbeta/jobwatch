package db

import (
	"context"
	"testing"
	"time"

	"github.com/stepbeta/jobwatch/internal/model"
)

func TestManualStateChangeRecordsHistory(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	o := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")

	applied := model.AppApplied
	if err := UpdateOfferFields(ctx, sqlDB, o.ID, OfferUpdate{ApplicationState: &applied}, now); err != nil {
		t.Fatal(err)
	}
	events, err := ListEvents(ctx, sqlDB, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 0 {
		t.Errorf("manual state change created timeline events: %+v", events)
	}
	changes, _ := ListStateChanges(ctx, sqlDB, o.ID)
	if len(changes) != 1 {
		t.Fatalf("manual changes = %+v, want one row", changes)
	}
	c := changes[0]
	if c.From != model.AppNone || c.To != model.AppApplied || c.Source != model.StateSourceManual ||
		c.EventID != nil || !c.OccurredAt.Equal(now) || !c.RecordedAt.Equal(now) {
		t.Errorf("manual change = %+v, want none -> applied manual at %v", c, now)
	}
	got, _ := GetOffer(ctx, sqlDB, o.ID)
	if got.StateChangedAt == nil || !got.StateChangedAt.Equal(now) {
		t.Errorf("state_changed_at = %v, want %v", got.StateChangedAt, now)
	}

	// Writing the same state again is not a transition.
	later := now.Add(time.Hour)
	if err := UpdateOfferFields(ctx, sqlDB, o.ID, OfferUpdate{ApplicationState: &applied}, later); err != nil {
		t.Fatal(err)
	}
	if changes, _ := ListStateChanges(ctx, sqlDB, o.ID); len(changes) != 1 {
		t.Errorf("no-op state write added history: %+v", changes)
	}
	got, _ = GetOffer(ctx, sqlDB, o.ID)
	if got.StateChangedAt == nil || !got.StateChangedAt.Equal(now) {
		t.Errorf("no-op moved state_changed_at to %v, want %v", got.StateChangedAt, now)
	}
}

func TestEventTransitionRecordsLinkedHistory(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	o := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")
	occurred := now.Add(-96 * time.Hour)

	ev, state, changed, err := InsertEventWithTransition(ctx, sqlDB, model.Event{
		OfferID: o.ID, Type: model.EventCVSent, OccurredAt: occurred,
	}, now)
	if err != nil || !changed || state != model.AppApplied {
		t.Fatalf("event transition = %q changed=%v err=%v", state, changed, err)
	}
	changes, _ := ListStateChanges(ctx, sqlDB, o.ID)
	if len(changes) != 1 {
		t.Fatalf("event changes = %+v, want one row", changes)
	}
	c := changes[0]
	if c.From != model.AppNone || c.To != model.AppApplied || c.Source != model.StateSourceEvent ||
		c.EventID == nil || *c.EventID != ev.ID || !c.OccurredAt.Equal(occurred) || !c.RecordedAt.Equal(now) {
		t.Errorf("event change = %+v, want linked none -> applied effective %v recorded %v", c, occurred, now)
	}
	got, _ := GetOffer(ctx, sqlDB, o.ID)
	if got.StateChangedAt == nil || !got.StateChangedAt.Equal(occurred) {
		t.Errorf("state_changed_at = %v, want event time %v", got.StateChangedAt, occurred)
	}

	// Deleting the event keeps the history row and clears only its link.
	if err := DeleteEvent(ctx, sqlDB, ev.ID); err != nil {
		t.Fatal(err)
	}
	changes, _ = ListStateChanges(ctx, sqlDB, o.ID)
	if len(changes) != 1 || changes[0].EventID != nil {
		t.Errorf("history after event delete = %+v, want the row with event_id nil", changes)
	}

	// A non-transition event records no history.
	if _, _, changed, err := InsertEventWithTransition(ctx, sqlDB, model.Event{
		OfferID: o.ID, Type: model.EventMessageReceived, OccurredAt: now,
	}, now); err != nil || changed {
		t.Fatalf("message event changed=%v err=%v", changed, err)
	}
	if changes, _ := ListStateChanges(ctx, sqlDB, o.ID); len(changes) != 1 {
		t.Errorf("non-transition event added history: %+v", changes)
	}
}

func TestInterviewTransitionClampsEffectiveTime(t *testing.T) {
	now := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		name          string
		occurredAt    time.Time
		wantEffective time.Time
	}{
		{"backdated keeps its date", now.Add(-48 * time.Hour), now.Add(-48 * time.Hour)},
		{"same day keeps its date", now.Add(-2 * time.Hour), now.Add(-2 * time.Hour)},
		{"present takes effect now", now, now},
		{"future takes effect when recorded", now.Add(72 * time.Hour), now},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sqlDB := openTest(t)
			ctx := context.Background()
			company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
			o := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")
			if _, err := sqlDB.ExecContext(ctx,
				`UPDATE job_offers SET application_state = 'applied' WHERE id = ?`, o.ID); err != nil {
				t.Fatal(err)
			}

			ev, state, changed, err := InsertEventWithTransition(ctx, sqlDB, model.Event{
				OfferID: o.ID, Type: model.EventInterview, OccurredAt: tc.occurredAt,
			}, now)
			if err != nil || !changed || state != model.AppInterview {
				t.Fatalf("interview transition = %q changed=%v err=%v", state, changed, err)
			}

			changes, _ := ListStateChanges(ctx, sqlDB, o.ID)
			if len(changes) != 1 {
				t.Fatalf("interview changes = %+v, want one row", changes)
			}
			c := changes[0]
			if c.From != model.AppApplied || c.To != model.AppInterview ||
				c.Source != model.StateSourceEvent || c.EventID == nil || *c.EventID != ev.ID ||
				!c.OccurredAt.Equal(tc.wantEffective) || !c.RecordedAt.Equal(now) {
				t.Errorf("interview change = %+v, want applied -> interview effective %v recorded %v",
					c, tc.wantEffective, now)
			}
			got, _ := GetOffer(ctx, sqlDB, o.ID)
			if got.StateChangedAt == nil || !got.StateChangedAt.Equal(tc.wantEffective) {
				t.Errorf("state_changed_at = %v, want %v", got.StateChangedAt, tc.wantEffective)
			}
			stored, _ := GetEvent(ctx, sqlDB, ev.ID)
			if !stored.OccurredAt.Equal(tc.occurredAt) {
				t.Errorf("stored occurred_at = %v, want the event's own %v", stored.OccurredAt, tc.occurredAt)
			}
		})
	}
}

func TestInterviewFromSavedClearsSavedAt(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	o := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")

	savedAt := now.Add(-48 * time.Hour)
	saved := model.AppSaved
	if err := UpdateOfferFields(ctx, sqlDB, o.ID, OfferUpdate{ApplicationState: &saved}, savedAt); err != nil {
		t.Fatal(err)
	}
	if got, _ := GetOffer(ctx, sqlDB, o.ID); got.SavedAt == nil || !got.SavedAt.Equal(savedAt) {
		t.Fatalf("seeded saved_at = %v, want %v", got.SavedAt, savedAt)
	}

	interviewAt := now.Add(-24 * time.Hour)
	_, state, changed, err := InsertEventWithTransition(ctx, sqlDB, model.Event{
		OfferID: o.ID, Type: model.EventInterview, OccurredAt: interviewAt,
	}, now)
	if err != nil || !changed || state != model.AppInterview {
		t.Fatalf("interview transition = %q changed=%v err=%v", state, changed, err)
	}

	got, _ := GetOffer(ctx, sqlDB, o.ID)
	if got.ApplicationState != model.AppInterview || got.SavedAt != nil {
		t.Errorf("offer after interview = state %q saved_at %v, want interview and nil",
			got.ApplicationState, got.SavedAt)
	}
	changes, _ := ListStateChanges(ctx, sqlDB, o.ID)
	last := changes[len(changes)-1]
	if last.From != model.AppSaved || last.To != model.AppInterview || !last.OccurredAt.Equal(interviewAt) {
		t.Errorf("last change = %+v, want saved -> interview at %v", last, interviewAt)
	}
}

func TestEditingEventIntoInterviewDoesNotTransition(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	o := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")
	if _, err := sqlDB.ExecContext(ctx,
		`UPDATE job_offers SET application_state = 'applied' WHERE id = ?`, o.ID); err != nil {
		t.Fatal(err)
	}

	ev, err := InsertEvent(ctx, sqlDB, model.Event{
		OfferID: o.ID, Type: model.EventMessageReceived, OccurredAt: now.Add(-time.Hour),
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if changes, _ := ListStateChanges(ctx, sqlDB, o.ID); len(changes) != 0 {
		t.Fatalf("plain event wrote history: %+v", changes)
	}

	interview := model.EventInterview
	if err := UpdateEvent(ctx, sqlDB, ev.ID, EventUpdate{Type: &interview}); err != nil {
		t.Fatal(err)
	}

	got, _ := GetOffer(ctx, sqlDB, o.ID)
	if got.ApplicationState != model.AppApplied {
		t.Errorf("state after editing event to interview = %q, want applied", got.ApplicationState)
	}
	if changes, _ := ListStateChanges(ctx, sqlDB, o.ID); len(changes) != 0 {
		t.Errorf("event edit wrote state history: %+v", changes)
	}
}

func TestGhostRecordsScanHistoryAtLastSeen(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	o := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")
	applied := model.AppApplied
	appliedAt := now.Add(-72 * time.Hour)
	if err := UpdateOfferFields(ctx, sqlDB, o.ID, OfferUpdate{ApplicationState: &applied}, appliedAt); err != nil {
		t.Fatal(err)
	}
	seenAt := now.Add(-48 * time.Hour)
	scanAt := now.Add(time.Hour)

	if err := GhostDisappearedOffer(ctx, sqlDB, o.ID, seenAt, scanAt); err != nil {
		t.Fatal(err)
	}
	changes, _ := ListStateChanges(ctx, sqlDB, o.ID)
	if len(changes) != 2 {
		t.Fatalf("ghost history = %+v, want manual + scan rows", changes)
	}
	c := changes[1]
	if c.From != model.AppApplied || c.To != model.AppNegative || c.Source != model.StateSourceScan ||
		c.EventID == nil || !c.OccurredAt.Equal(seenAt) || !c.RecordedAt.Equal(scanAt) {
		t.Errorf("ghost change = %+v, want applied -> negative scan effective %v", c, seenAt)
	}
	got, _ := GetOffer(ctx, sqlDB, o.ID)
	if got.StateChangedAt == nil || !got.StateChangedAt.Equal(seenAt) {
		t.Errorf("state_changed_at = %v, want last seen %v", got.StateChangedAt, seenAt)
	}
}

func TestMergeMovesHistoryAndAdoptsEntryTime(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	target := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")
	source := seedMergeOffer(t, sqlDB, company, "SRE - Platform", "Lyon")
	savedAt := now.Add(-20 * 24 * time.Hour)
	saved := model.AppSaved
	if err := UpdateOfferFields(ctx, sqlDB, target.ID, OfferUpdate{ApplicationState: &saved}, savedAt); err != nil {
		t.Fatal(err)
	}
	appliedAt := now.Add(-10 * 24 * time.Hour)
	applied := model.AppApplied
	if err := UpdateOfferFields(ctx, sqlDB, source.ID, OfferUpdate{ApplicationState: &applied}, appliedAt); err != nil {
		t.Fatal(err)
	}

	res, err := MergeOffers(ctx, sqlDB, source.ID, target.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if res.MovedStateChanges != 1 {
		t.Errorf("moved state changes = %d, want 1", res.MovedStateChanges)
	}
	changes, _ := ListStateChanges(ctx, sqlDB, target.ID)
	if len(changes) != 2 {
		t.Fatalf("kept history = %+v, want both offers' entries", changes)
	}
	seen := map[string]bool{}
	for _, c := range changes {
		if c.OfferID != target.ID {
			t.Errorf("history row still points at offer %d: %+v", c.OfferID, c)
		}
		if c.Source == model.StateSourceMerge {
			t.Errorf("merge added a synthetic row: %+v", c)
		}
		seen[string(c.From)+"->"+string(c.To)] = true
	}
	if !seen[string(model.AppNone)+"->"+string(model.AppSaved)] ||
		!seen[string(model.AppNone)+"->"+string(model.AppApplied)] {
		t.Errorf("kept history = %+v, want the target's saved and the absorbed applied entries", changes)
	}
	merged, _ := GetOffer(ctx, sqlDB, target.ID)
	if merged.ApplicationState != model.AppApplied {
		t.Fatalf("merged state = %q, want applied", merged.ApplicationState)
	}
	if merged.StateChangedAt == nil || !merged.StateChangedAt.Equal(appliedAt) {
		t.Errorf("merged state_changed_at = %v, want adopted %v", merged.StateChangedAt, appliedAt)
	}
}

func TestRecordStateChangeRollsBackWithTransaction(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	o := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")

	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := recordStateChange(ctx, tx, o.ID, model.AppNone, model.AppApplied, now, now,
		model.StateSourceManual, nil); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if changes, _ := ListStateChanges(ctx, sqlDB, o.ID); len(changes) != 0 {
		t.Errorf("aborted transaction left history: %+v", changes)
	}
	got, _ := GetOffer(ctx, sqlDB, o.ID)
	if got.StateChangedAt != nil {
		t.Errorf("aborted transaction left state_changed_at = %v", got.StateChangedAt)
	}
}
