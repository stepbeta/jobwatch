package api

import (
	"testing"

	"github.com/stepbeta/jobwatch/internal/model"
)

type placesResp struct {
	Places []placeJSON `json:"places"`
}

func findPlace(t *testing.T, roots []placeJSON, name string) placeJSON {
	t.Helper()
	var walk func([]placeJSON) (placeJSON, bool)
	walk = func(nodes []placeJSON) (placeJSON, bool) {
		for _, node := range nodes {
			if node.Name == name {
				return node, true
			}
			if found, ok := walk(node.Children); ok {
				return found, true
			}
		}
		return placeJSON{}, false
	}
	got, ok := walk(roots)
	if !ok {
		t.Fatalf("place %q not found in the tree", name)
	}
	return got
}

func countPlaces(nodes []placeJSON) int {
	n := len(nodes)
	for _, node := range nodes {
		n += countPlaces(node.Children)
	}
	return n
}

func TestPlacesEndpoint(t *testing.T) {
	ts := newTestServer(t)
	rec := ts.do(t, "GET", "/api/places", nil)
	wantCode(t, rec, 200)
	body := decodeBody[placesResp](t, rec)
	if len(body.Places) != 1 {
		t.Fatalf("places roots = %d, want 1", len(body.Places))
	}
	root := body.Places[0]
	if root.Name != "Globe" || root.Kind != "globe" || root.SortOrder != 0 {
		t.Errorf("root = %+v, want Globe globe", root)
	}
	if len(root.Aliases) != 3 {
		t.Errorf("globe aliases = %v, want worldwide/global/anywhere", root.Aliases)
	}
	if got := countPlaces(body.Places); got != 71 {
		t.Errorf("places in tree = %d, want 71", got)
	}

	europe := findPlace(t, body.Places, "Europe")
	if europe.Kind != "region" || len(europe.Aliases) != 3 {
		t.Errorf("Europe = %+v, want region with three aliases", europe)
	}
	france := findPlace(t, body.Places, "France")
	paris := findPlace(t, body.Places, "Paris")
	if paris.Kind != "city" {
		t.Errorf("Paris kind = %q, want city", paris.Kind)
	}
	if len(france.Children) != 13 {
		t.Errorf("France children = %d, want 13", len(france.Children))
	}
	cet := findPlace(t, body.Places, "Central European Time")
	if cet.Kind != "timezone" {
		t.Errorf("CET kind = %q, want timezone", cet.Kind)
	}
}

func TestSearchProfilePlaceValues(t *testing.T) {
	ts := newTestServer(t)

	rec := ts.do(t, "GET", "/api/search-profiles/1", nil)
	wantCode(t, rec, 200)
	before := decodeBody[profileResp](t, rec).Profile
	if len(before.Places) != 72 {
		t.Fatalf("seeded places = %d, want 72", len(before.Places))
	}
	if len(before.Terms) != 35 {
		t.Errorf("seeded terms = %d, want 35 title terms", len(before.Terms))
	}

	// A valid replace substitutes the place values; France is place 10.
	rec = ts.do(t, "PUT", "/api/search-profiles/1", map[string]any{
		"name": "Places", "bucket_scale": "five",
		"terms":  []map[string]any{},
		"remote": []map[string]any{{"policy": "remote", "accepted": true}},
		"places": []map[string]any{{"place_id": 10, "axis": "live", "value": 40}},
	})
	wantCode(t, rec, 200)
	updated := decodeBody[profileResp](t, rec).Profile
	if len(updated.Places) != 1 || updated.Places[0].PlaceID != 10 ||
		updated.Places[0].Axis != "live" || updated.Places[0].Value != 40 {
		t.Errorf("updated places = %+v, want France live 40", updated.Places)
	}

	// Omitting places on a later update keeps them.
	rec = ts.do(t, "PUT", "/api/search-profiles/1", map[string]any{
		"name": "Places kept", "bucket_scale": "five",
		"terms":  []map[string]any{},
		"remote": []map[string]any{{"policy": "remote", "accepted": true}},
	})
	wantCode(t, rec, 200)
	kept := decodeBody[profileResp](t, rec).Profile
	if len(kept.Places) != 1 || kept.Places[0].Value != 40 {
		t.Errorf("places after omitted field = %+v, want France live 40 kept", kept.Places)
	}

	// A city cannot carry a window value.
	rec = ts.do(t, "PUT", "/api/search-profiles/1", map[string]any{
		"name": "Bad axis", "bucket_scale": "five",
		"places": []map[string]any{{"place_id": 100, "axis": "window", "value": 10}},
	})
	wantErrorCode(t, rec, 400, "validation_failed")
	// Values stay inside −100..100.
	rec = ts.do(t, "PUT", "/api/search-profiles/1", map[string]any{
		"name": "Bad value", "bucket_scale": "five",
		"places": []map[string]any{{"place_id": 10, "axis": "live", "value": 101}},
	})
	wantErrorCode(t, rec, 400, "validation_failed")
	// The rejected updates left the stored places unchanged.
	rec = ts.do(t, "GET", "/api/search-profiles/1", nil)
	wantCode(t, rec, 200)
	if got := decodeBody[profileResp](t, rec).Profile.Places; len(got) != 1 || got[0].Value != 40 {
		t.Errorf("places after rejected updates = %+v, want France live 40", got)
	}
}

func TestChangingProfilePlaceValueChangesAffinity(t *testing.T) {
	ts := newTestServer(t)
	company := ts.seedCompany(t, "Acme")
	offer := ts.seedOffer(t, company, "Platform Engineer", "Paris, France", model.AppNone, model.RemoteFull)

	rec := ts.do(t, "GET", "/api/offers/"+itoa(offer.ID), nil)
	wantCode(t, rec, 200)
	if got := decodeBody[offerDetailResp](t, rec).Offer.LocationAffinity; got != 60 {
		t.Fatalf("location affinity before = %d, want 60", got)
	}

	rec = ts.do(t, "PUT", "/api/search-profiles/1", map[string]any{
		"name": "Places", "bucket_scale": "five",
		"terms":  []map[string]any{},
		"remote": []map[string]any{{"policy": "remote", "accepted": true}},
		"places": []map[string]any{{"place_id": 100, "axis": "live", "value": 80}},
	})
	wantCode(t, rec, 200)

	rec = ts.do(t, "GET", "/api/offers/"+itoa(offer.ID), nil)
	wantCode(t, rec, 200)
	got := decodeBody[offerDetailResp](t, rec).Offer
	if got.LocationAffinity != 80 {
		t.Errorf("location affinity after profile change = %d, want 80", got.LocationAffinity)
	}
	if got.MatchReasons.Location.Winner == nil || got.MatchReasons.Location.Winner.Value != 80 {
		t.Errorf("winner after profile change = %+v, want Paris 80", got.MatchReasons.Location.Winner)
	}
}

func TestLegacyProfileTermsDoNotChangeScoring(t *testing.T) {
	ts := newTestServer(t)
	company := ts.seedCompany(t, "Acme")
	offer := ts.seedOffer(t, company, "Platform Engineer", "Paris, France", model.AppNone, model.RemoteFull)

	rec := ts.do(t, "GET", "/api/offers/"+itoa(offer.ID), nil)
	wantCode(t, rec, 200)
	before := decodeBody[offerDetailResp](t, rec).Offer.LocationAffinity
	if before != 60 {
		t.Fatalf("location affinity before = %d, want 60", before)
	}

	// A client still sending a legacy location term must not change the
	// score: the term is not stored, loaded or scored.
	rec = ts.do(t, "PUT", "/api/search-profiles/1", map[string]any{
		"name": "Legacy", "bucket_scale": "five",
		"terms": []map[string]any{
			{"affinity": "title", "bucket": "strong_positive", "term": "platform engineer", "weight": 60},
			{"affinity": "location", "bucket": "strong_positive", "term": "france", "weight": 999},
		},
	})
	wantCode(t, rec, 200)
	profile := decodeBody[profileResp](t, rec).Profile
	for _, term := range profile.Terms {
		if term.Affinity != "title" {
			t.Errorf("legacy term returned in profile: %+v", term)
		}
	}

	rec = ts.do(t, "GET", "/api/offers/"+itoa(offer.ID), nil)
	wantCode(t, rec, 200)
	after := decodeBody[offerDetailResp](t, rec).Offer.LocationAffinity
	if after != before {
		t.Errorf("location affinity changed to %d after a legacy location term, want %d", after, before)
	}
}

func TestOfferReasonPayload4628(t *testing.T) {
	ts := newTestServer(t)
	company := ts.seedCompany(t, "Acme")
	location := "Amsterdam, Netherlands; Berlin, Germany; Germany; Israel; London, United Kingdom; Prague, Czech Republic; Remote - Europe; United Kingdom"
	offer := ts.seedOffer(t, company, "Senior Site Reliability Engineer (SRE)", location,
		model.AppNone, model.RemoteFull)

	rec := ts.do(t, "GET", "/api/offers/"+itoa(offer.ID), nil)
	wantCode(t, rec, 200)
	got := decodeBody[offerDetailResp](t, rec).Offer
	if got.LocationAffinity != 15 {
		t.Errorf("location_affinity = %d, want 15", got.LocationAffinity)
	}
	loc := got.MatchReasons.Location
	if loc.Score != 15 || loc.Source != "location" {
		t.Errorf("location reasons = %+v, want score 15 from location", loc)
	}
	if loc.Winner == nil ||
		loc.Winner.Alternative != "Remote - Europe" || loc.Winner.Place != "Europe" ||
		loc.Winner.Axis != "window" || loc.Winner.Value != 15 || loc.Winner.Policy != "remote" {
		t.Errorf("winner = %+v, want Remote - Europe on window 15", loc.Winner)
	}
	if len(loc.Alternatives) < 5 {
		t.Errorf("alternatives = %+v, want the resolved list", loc.Alternatives)
	}
	foundEurope := false
	for _, alt := range loc.Alternatives {
		if alt.Alternative == "Remote - Europe" && alt.Place == "Europe" &&
			alt.Axis == "window" && alt.Value == 15 {
			foundEurope = true
		}
	}
	if !foundEurope {
		t.Errorf("Remote - Europe missing from alternatives: %+v", loc.Alternatives)
	}
	unmapped := map[string]bool{}
	for _, u := range loc.Unmapped {
		unmapped[u] = true
	}
	if !unmapped["Israel"] || !unmapped["Prague, Czech Republic"] || len(loc.Unmapped) != 2 {
		t.Errorf("unmapped = %v, want Israel and Prague, Czech Republic", loc.Unmapped)
	}
}
