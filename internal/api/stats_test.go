package api

import (
	"strings"
	"testing"
	"time"

	"github.com/stepbeta/jobwatch/internal/model"
)

type journeyMilestoneResp struct {
	At    string `json:"at"`
	Kind  string `json:"kind"`
	Round int    `json:"round"`
	Cause string `json:"cause"`
}

type journeyOfferResp struct {
	ID         int64                  `json:"id"`
	Title      string                 `json:"title"`
	Company    string                 `json:"company"`
	Milestones []journeyMilestoneResp `json:"milestones"`
}

type journeyResp struct {
	Cohort int                `json:"cohort"`
	Offers []journeyOfferResp `json:"offers"`
}

func TestJourneyEndpointEmptyCohort(t *testing.T) {
	ts := newTestServer(t)
	ts.Server.Location = time.UTC

	rec := ts.do(t, "GET", "/api/stats/journey", nil)
	wantCode(t, rec, 200)
	body := decodeBody[journeyResp](t, rec)
	if body.Cohort != 0 || len(body.Offers) != 0 {
		t.Errorf("cohort = %d, offers = %+v, want an empty list", body.Cohort, body.Offers)
	}
	if !strings.Contains(rec.Body.String(), `"offers":[]`) {
		t.Errorf("empty offers must encode as [], got %s", rec.Body.String())
	}
}

func TestJourneyEndpointValidatesDates(t *testing.T) {
	ts := newTestServer(t)
	ts.Server.Location = time.UTC

	for _, path := range []string{
		"/api/stats/journey?from=last-week",
		"/api/stats/journey?to=2026-13-01",
		"/api/stats/journey?from=2026-11-16T00:00",
		"/api/stats/journey?from=2026-11-20&to=2026-11-10",
	} {
		t.Run(path, func(t *testing.T) {
			wantErrorCode(t, ts.do(t, "GET", path, nil), 400, "validation_failed")
		})
	}
}

func TestJourneyEndpointRangeSelectsCohort(t *testing.T) {
	ts := newTestServer(t)
	ts.Server.Location = time.UTC
	acme := ts.seedCompany(t, "Acme")
	o := ts.seedOffer(t, acme, "Site Reliability Engineer", "Paris", model.AppApplied, model.RemoteFull)
	ts.seedEvent(t, o.ID, model.EventCVSent, time.Date(2026, 11, 10, 10, 30, 0, 0, time.UTC), "")

	rec := ts.do(t, "GET", "/api/stats/journey?from=2026-11-10&to=2026-11-10", nil)
	wantCode(t, rec, 200)
	body := decodeBody[journeyResp](t, rec)
	if body.Cohort != 1 || len(body.Offers) != 1 {
		t.Fatalf("cohort = %d, offers = %+v, want one offer", body.Cohort, body.Offers)
	}
	offer := body.Offers[0]
	if offer.ID != o.ID || offer.Title != "Site Reliability Engineer" || offer.Company != "Acme" {
		t.Errorf("offer identity = %+v", offer)
	}
	wantKinds := []string{"none", "applied"}
	if len(offer.Milestones) != len(wantKinds) {
		t.Fatalf("milestones = %+v, want kinds %v", offer.Milestones, wantKinds)
	}
	for i, kind := range wantKinds {
		if offer.Milestones[i].Kind != kind {
			t.Errorf("milestone %d = %q, want %q", i, offer.Milestones[i].Kind, kind)
		}
	}
	if offer.Milestones[1].At != "2026-11-10T10:30:00Z" {
		t.Errorf("applied at = %q", offer.Milestones[1].At)
	}

	// The application predates the cohort start.
	rec = ts.do(t, "GET", "/api/stats/journey?from=2026-11-11&to=2026-11-16", nil)
	wantCode(t, rec, 200)
	body = decodeBody[journeyResp](t, rec)
	if body.Cohort != 0 || len(body.Offers) != 0 {
		t.Errorf("cohort = %d, offers = %+v, want an empty list", body.Cohort, body.Offers)
	}
}

func TestJourneyEndpointScheduledRoundAfterToIsAbsent(t *testing.T) {
	ts := newTestServer(t)
	ts.Server.Location = time.UTC
	acme := ts.seedCompany(t, "Acme")
	o := ts.seedOffer(t, acme, "SRE", "Paris", model.AppInterview, model.RemoteFull)
	ts.seedEvent(t, o.ID, model.EventCVSent, time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC), "")
	ts.seedEvent(t, o.ID, model.EventInterview, time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC), "scheduled")

	rec := ts.do(t, "GET", "/api/stats/journey?to=2026-11-16", nil)
	wantCode(t, rec, 200)
	body := decodeBody[journeyResp](t, rec)
	if len(body.Offers) != 1 {
		t.Fatalf("offers = %+v, want one", body.Offers)
	}
	for _, m := range body.Offers[0].Milestones {
		if m.Kind == "interview" {
			t.Errorf("scheduled round after to must be absent, got %+v", m)
		}
	}

	rec = ts.do(t, "GET", "/api/stats/journey?to=2026-11-20", nil)
	wantCode(t, rec, 200)
	body = decodeBody[journeyResp](t, rec)
	rounds := 0
	for _, m := range body.Offers[0].Milestones {
		if m.Kind == "interview" && m.Round == 1 {
			rounds++
		}
	}
	if rounds != 1 {
		t.Errorf("interview round 1 count = %d, want 1 (milestones %+v)", rounds, body.Offers[0].Milestones)
	}
}

func TestJourneyEndpointUsesServerLocalDay(t *testing.T) {
	ts := newTestServer(t)
	ts.Server.Location = time.FixedZone("JST", 9*3600)
	acme := ts.seedCompany(t, "Acme")

	// Both events are UTC but land on different local days.
	early := ts.seedOffer(t, acme, "Early", "Paris", model.AppApplied, model.RemoteFull)
	ts.seedEvent(t, early.ID, model.EventCVSent, time.Date(2026, 11, 16, 20, 0, 0, 0, time.UTC), "")

	late := ts.seedOffer(t, acme, "Late", "Paris", model.AppApplied, model.RemoteFull)
	ts.seedEvent(t, late.ID, model.EventCVSent, time.Date(2026, 11, 17, 16, 0, 0, 0, time.UTC), "")

	// from is the start of the local day: Nov 17 00:00 JST includes the UTC
	// evening of Nov 16.
	rec := ts.do(t, "GET", "/api/stats/journey?from=2026-11-17&to=2026-11-20", nil)
	wantCode(t, rec, 200)
	body := decodeBody[journeyResp](t, rec)
	if body.Cohort != 2 {
		t.Errorf("from=2026-11-17 cohort = %d, want 2", body.Cohort)
	}

	rec = ts.do(t, "GET", "/api/stats/journey?from=2026-11-18&to=2026-11-20", nil)
	wantCode(t, rec, 200)
	body = decodeBody[journeyResp](t, rec)
	if body.Cohort != 1 || body.Offers[0].Title != "Late" {
		t.Errorf("from=2026-11-18 offers = %+v, want only Late", body.Offers)
	}

	// to is the end of the local day: Nov 17 ends at 14:59:59 UTC.
	rec = ts.do(t, "GET", "/api/stats/journey?to=2026-11-17", nil)
	wantCode(t, rec, 200)
	body = decodeBody[journeyResp](t, rec)
	if body.Cohort != 1 || body.Offers[0].Title != "Early" {
		t.Errorf("to=2026-11-17 offers = %+v, want only Early", body.Offers)
	}
}
