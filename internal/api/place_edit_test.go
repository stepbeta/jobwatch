package api

import (
	"context"
	"net/url"
	"testing"

	"github.com/stepbeta/jobwatch/internal/model"
)

func TestPlaceEditingEndpoints(t *testing.T) {
	ts := newTestServer(t)

	tree := func() []placeJSON {
		t.Helper()
		rec := ts.do(t, "GET", "/api/places", nil)
		wantCode(t, rec, 200)
		return decodeBody[placesResp](t, rec).Places
	}
	france := findPlace(t, tree(), "France")
	paris := findPlace(t, tree(), "Paris")
	europe := findPlace(t, tree(), "Europe")

	// Create a city under France.
	rec := ts.do(t, "POST", "/api/places", map[string]any{
		"parent_id": france.ID, "name": "Lyon 2", "kind": "city",
	})
	wantCode(t, rec, 201)
	created := decodeBody[struct {
		Place placeJSON `json:"place"`
	}](t, rec).Place
	if created.Name != "Lyon 2" || created.Kind != "city" {
		t.Errorf("created place = %+v", created)
	}
	if got := findPlace(t, tree(), "Lyon 2"); got.ID != created.ID {
		t.Errorf("created place not in tree: %+v", got)
	}

	for _, tc := range []struct {
		name string
		body map[string]any
	}{
		{"parent kind", map[string]any{"parent_id": paris.ID, "name": "Nope", "kind": "city"}},
		{"unknown parent", map[string]any{"parent_id": 9999, "name": "Nope", "kind": "city"}},
		{"duplicate alias", map[string]any{"parent_id": france.ID, "name": "Paris", "kind": "city"}},
		{"invalid kind", map[string]any{"parent_id": france.ID, "name": "Nope", "kind": "planet"}},
	} {
		rec := ts.do(t, "POST", "/api/places", tc.body)
		wantErrorCode(t, rec, 400, "validation_failed")
	}

	// Rename works; moving under a descendant is a cycle.
	rec = ts.do(t, "PATCH", "/api/places/"+itoa(paris.ID), map[string]any{"name": "Paris Centre"})
	wantCode(t, rec, 200)
	if got := findPlace(t, tree(), "Paris Centre"); got.ID != paris.ID {
		t.Errorf("renamed place = %+v, want id %d", got, paris.ID)
	}
	rec = ts.do(t, "PATCH", "/api/places/"+itoa(europe.ID), map[string]any{"parent_id": paris.ID})
	wantErrorCode(t, rec, 400, "validation_failed")
	rec = ts.do(t, "PATCH", "/api/places/"+itoa(europe.ID), map[string]any{"kind": "country"})
	wantErrorCode(t, rec, 400, "validation_failed")

	// Aliases add and remove; duplicates and the last alias are refused.
	rec = ts.do(t, "POST", "/api/places/"+itoa(paris.ID)+"/aliases", map[string]any{"alias": "Ville Lumière"})
	wantCode(t, rec, 200)
	if aliases := decodeBody[struct {
		Place placeJSON `json:"place"`
	}](t, rec).Place.Aliases; len(aliases) != 2 {
		t.Errorf("aliases after add = %v, want 2", aliases)
	}
	rec = ts.do(t, "POST", "/api/places/"+itoa(paris.ID)+"/aliases", map[string]any{"alias": "ville lumiere"})
	wantErrorCode(t, rec, 400, "validation_failed")
	rec = ts.do(t, "DELETE", "/api/places/"+itoa(paris.ID)+"/aliases/"+url.PathEscape("Ville Lumière"), nil)
	wantCode(t, rec, 200)
	rec = ts.do(t, "DELETE", "/api/places/"+itoa(paris.ID)+"/aliases/paris", nil)
	wantErrorCode(t, rec, 400, "validation_failed")

	// Deleting a place with children is refused and leaves the tree intact.
	rec = ts.do(t, "DELETE", "/api/places/"+itoa(france.ID), nil)
	wantErrorCode(t, rec, 400, "validation_failed")
	findPlace(t, tree(), "France")

	// A leaf deletes cleanly.
	rec = ts.do(t, "DELETE", "/api/places/"+itoa(created.ID), nil)
	wantCode(t, rec, 204)
	for _, node := range tree() {
		if node.ID == created.ID {
			t.Errorf("deleted place still in tree")
		}
	}
}

func TestDeletingPlaceDoesNotTouchOffers(t *testing.T) {
	ts := newTestServer(t)
	company := ts.seedCompany(t, "Acme")
	offer := ts.seedOffer(t, company, "SRE", "Lyon", model.AppNone, model.RemoteFull)

	rec := ts.do(t, "GET", "/api/offers/"+itoa(offer.ID), nil)
	wantCode(t, rec, 200)
	if got := decodeBody[offerDetailResp](t, rec).Offer.LocationAffinity; got != 50 {
		t.Fatalf("location affinity before delete = %d, want 50", got)
	}
	var beforeTitle, beforeLocation, beforeUpdated, beforePolicy string
	if err := ts.db.QueryRowContext(context.Background(),
		`SELECT title, location, updated_at, remote_policy FROM job_offers WHERE id = ?`, offer.ID).
		Scan(&beforeTitle, &beforeLocation, &beforeUpdated, &beforePolicy); err != nil {
		t.Fatal(err)
	}

	lyon := findPlace(t, decodeBody[placesResp](t, ts.do(t, "GET", "/api/places", nil)).Places, "Lyon")
	rec = ts.do(t, "DELETE", "/api/places/"+itoa(lyon.ID), nil)
	wantCode(t, rec, 204)

	rec = ts.do(t, "GET", "/api/offers/"+itoa(offer.ID), nil)
	wantCode(t, rec, 200)
	got := decodeBody[offerDetailResp](t, rec).Offer
	if got.LocationAffinity != 0 {
		t.Errorf("location affinity after delete = %d, want 0", got.LocationAffinity)
	}
	if got.MatchReasons.Location.Winner != nil {
		t.Errorf("winner after delete = %+v, want none", got.MatchReasons.Location.Winner)
	}
	foundUnmapped := false
	for _, u := range got.MatchReasons.Location.Unmapped {
		if u == "Lyon" {
			foundUnmapped = true
		}
	}
	if !foundUnmapped {
		t.Errorf("unmapped = %v, want Lyon", got.MatchReasons.Location.Unmapped)
	}

	var afterTitle, afterLocation, afterUpdated, afterPolicy string
	if err := ts.db.QueryRowContext(context.Background(),
		`SELECT title, location, updated_at, remote_policy FROM job_offers WHERE id = ?`, offer.ID).
		Scan(&afterTitle, &afterLocation, &afterUpdated, &afterPolicy); err != nil {
		t.Fatal(err)
	}
	if afterTitle != beforeTitle || afterLocation != beforeLocation ||
		afterUpdated != beforeUpdated || afterPolicy != beforePolicy {
		t.Errorf("offer row changed by place delete: %q/%q/%q/%q -> %q/%q/%q/%q",
			beforeTitle, beforeLocation, beforeUpdated, beforePolicy,
			afterTitle, afterLocation, afterUpdated, afterPolicy)
	}
}
