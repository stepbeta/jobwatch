package api

import (
	"context"
	"testing"
	"time"

	"github.com/stepbeta/jobwatch/internal/db"
	"github.com/stepbeta/jobwatch/internal/model"
)

type stateChangeResponse struct {
	StateChanges []struct {
		ID              int64  `json:"id"`
		OfferID         int64  `json:"offer_id"`
		FromState       string `json:"from_state"`
		ToState         string `json:"to_state"`
		OccurredAt      string `json:"occurred_at"`
		RecordedAt      string `json:"recorded_at"`
		Source          string `json:"source"`
		EventID         *int64 `json:"event_id"`
		DurationSeconds *int64 `json:"duration_seconds"`
	} `json:"state_changes"`
}

func TestOfferStateChangesEndpointOrderAndDurations(t *testing.T) {
	ts := newTestServer(t)
	ctx := context.Background()
	company := ts.seedCompany(t, "Acme")
	offer := ts.seedOffer(t, company, "SRE", "Paris", model.AppNone, model.RemoteFull)

	first := ts.clock.now()
	applied := model.AppApplied
	if err := db.UpdateOfferFields(ctx, ts.db, offer.ID, db.OfferUpdate{ApplicationState: &applied}, first); err != nil {
		t.Fatal(err)
	}
	// A later-created event with an earlier effective date must sort first
	// and keep a recorded time different from its effective time.
	ts.clock.t = first.Add(20 * 24 * time.Hour)
	backdated := first.Add(-12 * time.Hour)
	if _, _, changed, err := db.InsertEventWithTransition(ctx, ts.db, model.Event{
		OfferID: offer.ID, Type: model.EventRejected, OccurredAt: backdated,
	}, ts.clock.now()); err != nil || !changed {
		t.Fatalf("backdated event changed=%v err=%v", changed, err)
	}

	rec := ts.do(t, "GET", "/api/offers/"+itoa(offer.ID)+"/state-changes", nil)
	wantCode(t, rec, 200)
	body := decodeBody[stateChangeResponse](t, rec)
	if len(body.StateChanges) != 2 {
		t.Fatalf("state changes = %+v, want 2", body.StateChanges)
	}
	if body.StateChanges[0].OccurredAt != model.FormatTime(backdated) ||
		body.StateChanges[0].DurationSeconds != nil {
		t.Errorf("first entry = %+v, want backdated entry with no duration", body.StateChanges[0])
	}
	if body.StateChanges[0].RecordedAt != model.FormatTime(ts.clock.now()) {
		t.Errorf("backdated recorded_at = %s, want %s", body.StateChanges[0].RecordedAt, model.FormatTime(ts.clock.now()))
	}
	second := body.StateChanges[1]
	if second.OccurredAt != model.FormatTime(first) {
		t.Errorf("second occurred_at = %s, want %s", second.OccurredAt, model.FormatTime(first))
	}
	wantSeconds := int64(first.Sub(backdated) / time.Second)
	if second.DurationSeconds == nil || *second.DurationSeconds != wantSeconds {
		t.Errorf("second duration_seconds = %v, want %d", second.DurationSeconds, wantSeconds)
	}

	// The offer detail carries the same history.
	detail := decodeBody[struct {
		StateChanges []struct {
			ToState string `json:"to_state"`
		} `json:"state_changes"`
	}](t, ts.do(t, "GET", "/api/offers/"+itoa(offer.ID), nil))
	if len(detail.StateChanges) != 2 || detail.StateChanges[0].ToState != string(model.AppNegative) {
		t.Errorf("detail state_changes = %+v", detail.StateChanges)
	}
}

func TestOfferStateChangesUnknownOffer(t *testing.T) {
	ts := newTestServer(t)
	rec := ts.do(t, "GET", "/api/offers/999/state-changes", nil)
	wantErrorCode(t, rec, 404, "not_found")
	rec = ts.do(t, "GET", "/api/offers/not-an-id/state-changes", nil)
	wantErrorCode(t, rec, 400, "invalid_id")
}
