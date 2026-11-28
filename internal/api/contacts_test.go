package api

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stepbeta/jobwatch/internal/model"
)

type contactPayload struct {
	ID        int64   `json:"id"`
	OfferID   int64   `json:"offer_id"`
	Name      string  `json:"name"`
	Role      *string `json:"role"`
	Link      *string `json:"link"`
	CreatedAt *string `json:"created_at"`
	UpdatedAt *string `json:"updated_at"`
}

type contactEnvelope struct {
	Contact contactPayload `json:"contact"`
}

type contactListEnvelope struct {
	Contacts []contactPayload `json:"contacts"`
}

type offerContactsDetail struct {
	Contacts []contactPayload `json:"contacts"`
}

type contactMergeEnvelope struct {
	MovedContacts int `json:"moved_contacts"`
}

func (ts *testServer) createContact(t *testing.T, offerID int64, body any) *contactPayload {
	t.Helper()
	rec := ts.do(t, http.MethodPost, fmt.Sprintf("/api/offers/%d/contacts", offerID), body)
	wantCode(t, rec, http.StatusCreated)
	out := decodeBody[contactEnvelope](t, rec).Contact
	return &out
}

func TestOfferContactsCRUD(t *testing.T) {
	ts := newTestServer(t)
	company := ts.seedCompany(t, "Acme")
	offer := ts.seedOffer(t, company, "SRE", "", model.AppNone, model.RemoteUnknown)
	other := ts.seedOffer(t, company, "Platform Engineer", "", model.AppNone, model.RemoteUnknown)

	first := ts.createContact(t, offer.ID, map[string]any{
		"name": "Marie",
		"role": "Recruiter",
		"link": "https://example.com/in/marie",
	})
	if first.ID == 0 || first.OfferID != offer.ID || first.Name != "Marie" {
		t.Fatalf("created contact = %+v", first)
	}
	if first.Role == nil || *first.Role != "Recruiter" {
		t.Errorf("role = %v", first.Role)
	}
	if first.Link == nil || *first.Link != "https://example.com/in/marie" {
		t.Errorf("link = %v", first.Link)
	}
	if first.CreatedAt == nil || first.UpdatedAt == nil {
		t.Errorf("timestamps missing: %+v", first)
	}
	second := ts.createContact(t, offer.ID, map[string]any{"name": "Jean"})
	if second.Role != nil || second.Link != nil {
		t.Errorf("optional fields = %v/%v, want null", second.Role, second.Link)
	}

	rec := ts.do(t, http.MethodGet, fmt.Sprintf("/api/offers/%d/contacts", offer.ID), nil)
	wantCode(t, rec, http.StatusOK)
	list := decodeBody[contactListEnvelope](t, rec).Contacts
	if len(list) != 2 || list[0].ID != first.ID || list[1].ID != second.ID {
		t.Fatalf("contacts = %+v, want [%d %d]", list, first.ID, second.ID)
	}

	// The offer detail carries the same ordered array; another offer sees
	// none.
	rec = ts.do(t, http.MethodGet, fmt.Sprintf("/api/offers/%d", offer.ID), nil)
	wantCode(t, rec, http.StatusOK)
	detail := decodeBody[offerContactsDetail](t, rec).Contacts
	if len(detail) != 2 || detail[0].ID != first.ID || detail[1].ID != second.ID {
		t.Errorf("detail contacts = %+v", detail)
	}
	rec = ts.do(t, http.MethodGet, fmt.Sprintf("/api/offers/%d", other.ID), nil)
	wantCode(t, rec, http.StatusOK)
	if got := decodeBody[offerContactsDetail](t, rec).Contacts; len(got) != 0 {
		t.Errorf("other offer contacts = %+v, want none", got)
	}

	// Editing the role re-reads the stored row and keeps the position.
	rec = ts.do(t, http.MethodPatch,
		fmt.Sprintf("/api/offers/%d/contacts/%d", offer.ID, first.ID),
		map[string]any{"role": "Hiring manager"})
	wantCode(t, rec, http.StatusOK)
	edited := decodeBody[contactEnvelope](t, rec).Contact
	if edited.Role == nil || *edited.Role != "Hiring manager" || edited.Name != "Marie" {
		t.Errorf("edited contact = %+v", edited)
	}
	rec = ts.do(t, http.MethodGet, fmt.Sprintf("/api/offers/%d/contacts", offer.ID), nil)
	list = decodeBody[contactListEnvelope](t, rec).Contacts
	if len(list) != 2 || list[0].ID != first.ID || list[1].ID != second.ID {
		t.Errorf("contact order after edit = %+v", list)
	}

	// Null clears the link and the role without touching the name.
	rec = ts.do(t, http.MethodPatch,
		fmt.Sprintf("/api/offers/%d/contacts/%d", offer.ID, first.ID),
		map[string]any{"link": nil, "role": "  "})
	wantCode(t, rec, http.StatusOK)
	cleared := decodeBody[contactEnvelope](t, rec).Contact
	if cleared.Link != nil || cleared.Role != nil || cleared.Name != "Marie" {
		t.Errorf("cleared contact = %+v", cleared)
	}

	rec = ts.do(t, http.MethodDelete,
		fmt.Sprintf("/api/offers/%d/contacts/%d", offer.ID, second.ID), nil)
	wantCode(t, rec, http.StatusNoContent)
	rec = ts.do(t, http.MethodGet, fmt.Sprintf("/api/offers/%d/contacts", offer.ID), nil)
	list = decodeBody[contactListEnvelope](t, rec).Contacts
	if len(list) != 1 || list[0].ID != first.ID {
		t.Errorf("contacts after delete = %+v", list)
	}

	// A second delete is a not-found, and a contact cannot be reached
	// through a different offer.
	wantErrorCode(t, ts.do(t, http.MethodDelete,
		fmt.Sprintf("/api/offers/%d/contacts/%d", offer.ID, second.ID), nil),
		http.StatusNotFound, "not_found")
	foreign := ts.createContact(t, other.ID, map[string]any{"name": "Foreign"})
	wantErrorCode(t, ts.do(t, http.MethodPatch,
		fmt.Sprintf("/api/offers/%d/contacts/%d", offer.ID, foreign.ID),
		map[string]any{"name": "Nope"}), http.StatusNotFound, "not_found")
	wantErrorCode(t, ts.do(t, http.MethodDelete,
		fmt.Sprintf("/api/offers/%d/contacts/%d", offer.ID, foreign.ID), nil),
		http.StatusNotFound, "not_found")

	// An unknown offer is a not-found for every route.
	wantErrorCode(t, ts.do(t, http.MethodGet, "/api/offers/99999/contacts", nil),
		http.StatusNotFound, "not_found")
}

func TestOfferContactsValidation(t *testing.T) {
	ts := newTestServer(t)
	company := ts.seedCompany(t, "Acme")
	offer := ts.seedOffer(t, company, "SRE", "", model.AppNone, model.RemoteUnknown)
	contact := ts.createContact(t, offer.ID, map[string]any{"name": "Marie"})

	wantErrorCode(t, ts.do(t, http.MethodPost,
		fmt.Sprintf("/api/offers/%d/contacts", offer.ID), map[string]any{"name": "   "}),
		http.StatusBadRequest, "validation_failed")
	wantErrorCode(t, ts.do(t, http.MethodPost,
		fmt.Sprintf("/api/offers/%d/contacts", offer.ID), map[string]any{}),
		http.StatusBadRequest, "validation_failed")
	wantErrorCode(t, ts.do(t, http.MethodPatch,
		fmt.Sprintf("/api/offers/%d/contacts/%d", offer.ID, contact.ID),
		map[string]any{"name": ""}), http.StatusBadRequest, "validation_failed")
	wantErrorCode(t, ts.do(t, http.MethodPatch,
		fmt.Sprintf("/api/offers/%d/contacts/%d", offer.ID, contact.ID),
		map[string]any{"role": 42}), http.StatusBadRequest, "validation_failed")
	wantErrorCode(t, ts.do(t, http.MethodPatch,
		fmt.Sprintf("/api/offers/%d/contacts/99999", offer.ID),
		map[string]any{"name": "Nope"}), http.StatusNotFound, "not_found")
	wantErrorCode(t, ts.do(t, http.MethodPatch,
		fmt.Sprintf("/api/offers/%d/contacts/%d", offer.ID, contact.ID),
		map[string]any{"unknown": true}), http.StatusBadRequest, "invalid_json")

	if n := countTable(t, ts, `SELECT COUNT(*) FROM offer_contacts WHERE offer_id = ?`, offer.ID); n != 1 {
		t.Errorf("contacts after rejections = %d, want 1", n)
	}
}

func TestOfferContactLinkValidation(t *testing.T) {
	tests := []struct {
		link  string
		valid bool
	}{
		{"https://example.com/in/marie", true},
		{"http://example.com/contact", true},
		{"mailto:marie@example.com", true},
		{"tel:+33612345678", true},
		{"", true},
		{"javascript:alert(1)", false},
		{"data:text/html,<script>alert(1)</script>", false},
		{"ftp://example.com/cv.pdf", false},
		{"example.com/in/marie", false},
		{"/in/marie", false},
		{"not a url", false},
		{"https://[::1", false},
	}
	ts := newTestServer(t)
	company := ts.seedCompany(t, "Acme")
	offer := ts.seedOffer(t, company, "SRE", "", model.AppNone, model.RemoteUnknown)

	wantStored := 0
	for _, tc := range tests {
		rec := ts.do(t, http.MethodPost,
			fmt.Sprintf("/api/offers/%d/contacts", offer.ID),
			map[string]any{"name": "Marie", "link": tc.link})
		if !tc.valid {
			wantErrorCode(t, rec, http.StatusBadRequest, "validation_failed")
			if n := countTable(t, ts, `SELECT COUNT(*) FROM offer_contacts`); n != wantStored {
				t.Errorf("link %q: %d contacts stored, want %d", tc.link, n, wantStored)
			}
			continue
		}
		wantCode(t, rec, http.StatusCreated)
		created := decodeBody[contactEnvelope](t, rec).Contact
		wantStored++
		switch tc.link {
		case "":
			if created.Link != nil {
				t.Errorf("empty link stored as %v, want null", created.Link)
			}
		default:
			if created.Link == nil || *created.Link != tc.link {
				t.Errorf("link %q stored as %v", tc.link, created.Link)
			}
		}
	}

	contact := ts.createContact(t, offer.ID, map[string]any{"name": "Jean"})
	rec := ts.do(t, http.MethodPatch,
		fmt.Sprintf("/api/offers/%d/contacts/%d", offer.ID, contact.ID),
		map[string]any{"link": "javascript:alert(1)"})
	wantErrorCode(t, rec, http.StatusBadRequest, "validation_failed")
	rec = ts.do(t, http.MethodPatch,
		fmt.Sprintf("/api/offers/%d/contacts/%d", offer.ID, contact.ID),
		map[string]any{"link": "mailto:jean@example.com"})
	wantCode(t, rec, http.StatusOK)
	if got := decodeBody[contactEnvelope](t, rec).Contact; got.Link == nil || *got.Link != "mailto:jean@example.com" {
		t.Errorf("patched link = %v", got.Link)
	}
}

func TestMergeOffersContactsEndToEnd(t *testing.T) {
	ts := newTestServer(t)
	company := ts.seedCompany(t, "Acme")
	target := ts.seedOffer(t, company, "SRE", "", model.AppNone, model.RemoteUnknown)
	source := ts.seedOffer(t, company, "SRE - Platform", "", model.AppNone, model.RemoteUnknown)
	ts.createContact(t, target.ID, map[string]any{"name": "Marie"})
	ts.createContact(t, source.ID, map[string]any{"name": "Jean"})
	ts.createContact(t, source.ID, map[string]any{"name": "Zoé"})

	rec := ts.do(t, http.MethodPost, fmt.Sprintf("/api/offers/%d/merge", source.ID),
		map[string]any{"into_id": target.ID})
	wantCode(t, rec, http.StatusOK)
	if merged := decodeBody[contactMergeEnvelope](t, rec); merged.MovedContacts != 2 {
		t.Errorf("moved_contacts = %d, want 2", merged.MovedContacts)
	}

	rec = ts.do(t, http.MethodGet, fmt.Sprintf("/api/offers/%d/contacts", target.ID), nil)
	wantCode(t, rec, http.StatusOK)
	if got := decodeBody[contactListEnvelope](t, rec).Contacts; len(got) != 3 {
		t.Errorf("contacts after merge = %+v, want 3", got)
	}
	if n := countTable(t, ts, `SELECT COUNT(*) FROM offer_contacts WHERE offer_id = ?`, source.ID); n != 0 {
		t.Errorf("contacts left on the absorbed offer = %d", n)
	}

	// The source offer is gone; its nested route is a not-found too.
	wantErrorCode(t, ts.do(t, http.MethodGet,
		fmt.Sprintf("/api/offers/%d/contacts", source.ID), nil),
		http.StatusNotFound, "not_found")
}
