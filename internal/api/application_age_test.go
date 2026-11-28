package api

import (
	"context"
	"testing"
	"time"

	"github.com/stepbeta/jobwatch/internal/db"
	"github.com/stepbeta/jobwatch/internal/model"
)

type ageRuleResponse struct {
	State          string  `json:"state"`
	Clock          string  `json:"clock"`
	WarnAfterDays  int     `json:"warn_after_days"`
	StaleAfterDays int     `json:"stale_after_days"`
	UpdatedAt      *string `json:"updated_at"`
}

type ageRulesResponse struct {
	Rules []ageRuleResponse `json:"rules"`
}

type offerStalenessResponse struct {
	Offer struct {
		Staleness struct {
			Level string `json:"level"`
			Days  int    `json:"days"`
			Clock string `json:"clock"`
		} `json:"staleness"`
	} `json:"offer"`
}

func getAgeRules(t *testing.T, ts *testServer) ageRulesResponse {
	t.Helper()
	rec := ts.do(t, "GET", "/api/settings/application-age", nil)
	wantCode(t, rec, 200)
	return decodeBody[ageRulesResponse](t, rec)
}

func TestApplicationAgeRuleDefaults(t *testing.T) {
	ts := newTestServer(t)
	body := getAgeRules(t, ts)
	if len(body.Rules) != 8 {
		t.Fatalf("rules = %d, want 8", len(body.Rules))
	}
	byState := map[string]ageRuleResponse{}
	for _, r := range body.Rules {
		byState[r.State] = r
	}
	want := map[string]struct {
		clock      string
		warn, dead int
	}{
		"applied":   {"state", 14, 30},
		"interview": {"activity", 7, 14},
		"offer":     {"state", 5, 10},
		"saved":     {"state", 0, 0},
		"none":      {"state", 0, 0},
		"accepted":  {"state", 0, 0},
	}
	for state, w := range want {
		got := byState[state]
		if got.Clock != w.clock || got.WarnAfterDays != w.warn || got.StaleAfterDays != w.dead {
			t.Errorf("rule %q = %s %d/%d, want %s %d/%d",
				state, got.Clock, got.WarnAfterDays, got.StaleAfterDays, w.clock, w.warn, w.dead)
		}
	}
}

func TestApplicationAgeRulesUpdateAndValidation(t *testing.T) {
	ts := newTestServer(t)
	applied := func(warn, dead int) map[string]any {
		return map[string]any{"rules": []map[string]any{
			{"state": "applied", "clock": "state", "warn_after_days": warn, "stale_after_days": dead},
		}}
	}

	rec := ts.do(t, "PUT", "/api/settings/application-age", applied(10, 20))
	wantCode(t, rec, 200)
	body := getAgeRules(t, ts)
	for _, r := range body.Rules {
		if r.State == "applied" && (r.WarnAfterDays != 10 || r.StaleAfterDays != 20) {
			t.Errorf("stored applied rule = %+v, want 10/20", r)
		}
	}

	rec = ts.do(t, "PUT", "/api/settings/application-age", applied(-1, 20))
	wantErrorCode(t, rec, 400, "validation_failed")
	rec = ts.do(t, "PUT", "/api/settings/application-age", applied(25, 20))
	wantErrorCode(t, rec, 400, "validation_failed")
	rec = ts.do(t, "PUT", "/api/settings/application-age", map[string]any{"rules": []map[string]any{
		{"state": "unknown", "clock": "state"},
	}})
	wantErrorCode(t, rec, 400, "validation_failed")
	rec = ts.do(t, "PUT", "/api/settings/application-age", map[string]any{"rules": []map[string]any{
		{"state": "applied", "clock": "calendar"},
	}})
	wantErrorCode(t, rec, 400, "validation_failed")
	rec = ts.do(t, "PUT", "/api/settings/application-age", map[string]any{"rules": []map[string]any{
		{"state": "applied", "clock": "state", "warn_after_days": 1.5, "stale_after_days": 20},
	}})
	wantErrorCode(t, rec, 400, "validation_failed")

	// A zero stale threshold is a valid disabled level that still warns.
	rec = ts.do(t, "PUT", "/api/settings/application-age", applied(7, 0))
	wantCode(t, rec, 200)
	body = getAgeRules(t, ts)
	for _, r := range body.Rules {
		if r.State == "applied" && (r.WarnAfterDays != 7 || r.StaleAfterDays != 0) {
			t.Errorf("disabled stale rule = %+v, want 7/0", r)
		}
	}
}

func TestOfferStalenessAppliedOfferAndTerminal(t *testing.T) {
	ts := newTestServer(t)
	ctx := context.Background()
	company := ts.seedCompany(t, "Acme")
	now := ts.clock.now()

	applied := ts.seedOffer(t, company, "Applied", "", model.AppNone, model.RemoteFull)
	appliedAt := now.Add(-14 * 24 * time.Hour)
	st := model.AppApplied
	if err := db.UpdateOfferFields(ctx, ts.db, applied.ID, db.OfferUpdate{ApplicationState: &st}, appliedAt); err != nil {
		t.Fatal(err)
	}
	offer := ts.seedOffer(t, company, "Offer", "", model.AppNone, model.RemoteFull)
	offerAt := now.Add(-10 * 24 * time.Hour)
	off := model.AppOffer
	if err := db.UpdateOfferFields(ctx, ts.db, offer.ID, db.OfferUpdate{ApplicationState: &off}, offerAt); err != nil {
		t.Fatal(err)
	}
	accepted := ts.seedOffer(t, company, "Accepted", "", model.AppNone, model.RemoteFull)
	acceptedAt := now.Add(-100 * 24 * time.Hour)
	acc := model.AppAccepted
	if err := db.UpdateOfferFields(ctx, ts.db, accepted.ID, db.OfferUpdate{ApplicationState: &acc}, acceptedAt); err != nil {
		t.Fatal(err)
	}

	check := func(id int64, level string, days int) {
		t.Helper()
		rec := ts.do(t, "GET", "/api/offers/"+itoa(id), nil)
		wantCode(t, rec, 200)
		body := decodeBody[offerStalenessResponse](t, rec)
		if body.Offer.Staleness.Level != level || body.Offer.Staleness.Days != days {
			t.Errorf("offer %d staleness = %+v, want %s %d days", id, body.Offer.Staleness, level, days)
		}
	}
	check(applied.ID, "warn", 14)
	check(offer.ID, "stale", 10)
	check(accepted.ID, "ok", 0)

	// The list computes the same values from one rules load.
	rec := ts.do(t, "GET", "/api/offers?has_application=true", nil)
	wantCode(t, rec, 200)
	list := decodeBody[struct {
		Offers []struct {
			ID        int64 `json:"id"`
			Staleness struct {
				Level string `json:"level"`
			} `json:"staleness"`
		} `json:"offers"`
	}](t, rec)
	if len(list.Offers) != 3 {
		t.Fatalf("listed offers = %d, want 3", len(list.Offers))
	}
}

func TestOfferStalenessActivityResetsInterview(t *testing.T) {
	ts := newTestServer(t)
	ctx := context.Background()
	company := ts.seedCompany(t, "Acme")
	now := ts.clock.now()
	offer := ts.seedOffer(t, company, "Interview", "", model.AppNone, model.RemoteFull)
	interviewAt := now.Add(-20 * 24 * time.Hour)
	state := model.AppInterview
	if err := db.UpdateOfferFields(ctx, ts.db, offer.ID, db.OfferUpdate{ApplicationState: &state}, interviewAt); err != nil {
		t.Fatal(err)
	}
	if _, err := db.InsertEvent(ctx, ts.db, model.Event{
		OfferID: offer.ID, Type: model.EventMessageReceived, OccurredAt: now.Add(-2 * 24 * time.Hour),
	}, now); err != nil {
		t.Fatal(err)
	}

	rec := ts.do(t, "GET", "/api/offers/"+itoa(offer.ID), nil)
	wantCode(t, rec, 200)
	body := decodeBody[offerStalenessResponse](t, rec)
	if body.Offer.Staleness.Level != "ok" || body.Offer.Staleness.Days != 2 ||
		body.Offer.Staleness.Clock != "activity" {
		t.Errorf("interview staleness = %+v, want ok, 2 days, activity", body.Offer.Staleness)
	}
}

func TestOfferStalenessDisabledRule(t *testing.T) {
	ts := newTestServer(t)
	ctx := context.Background()
	company := ts.seedCompany(t, "Acme")
	now := ts.clock.now()
	offer := ts.seedOffer(t, company, "Applied", "", model.AppNone, model.RemoteFull)
	appliedAt := now.Add(-100 * 24 * time.Hour)
	state := model.AppApplied
	if err := db.UpdateOfferFields(ctx, ts.db, offer.ID, db.OfferUpdate{ApplicationState: &state}, appliedAt); err != nil {
		t.Fatal(err)
	}
	rec := ts.do(t, "PUT", "/api/settings/application-age", map[string]any{"rules": []map[string]any{
		{"state": "applied", "clock": "state", "warn_after_days": 0, "stale_after_days": 0},
	}})
	wantCode(t, rec, 200)

	rec = ts.do(t, "GET", "/api/offers/"+itoa(offer.ID), nil)
	wantCode(t, rec, 200)
	body := decodeBody[offerStalenessResponse](t, rec)
	if body.Offer.Staleness.Level != "ok" {
		t.Errorf("disabled rule staleness = %+v, want ok", body.Offer.Staleness)
	}
}
