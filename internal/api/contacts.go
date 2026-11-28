package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/stepbeta/jobwatch/internal/db"
)

type contactJSON struct {
	ID        int64   `json:"id"`
	OfferID   int64   `json:"offer_id"`
	Name      string  `json:"name"`
	Role      *string `json:"role"`
	Link      *string `json:"link"`
	CreatedAt *string `json:"created_at"`
	UpdatedAt *string `json:"updated_at"`
}

func contactToJSON(c db.Contact) contactJSON {
	return contactJSON{
		ID:        c.ID,
		OfferID:   c.OfferID,
		Name:      c.Name,
		Role:      c.Role,
		Link:      c.Link,
		CreatedAt: timeString(c.CreatedAt),
		UpdatedAt: timeString(c.UpdatedAt),
	}
}

// contactLinkSchemes are the only schemes a stored link may use. Anything
// else could turn a pasted value into a clickable script or data URL.
var contactLinkSchemes = map[string]bool{
	"http":   true,
	"https":  true,
	"mailto": true,
	"tel":    true,
}

// normalizeContactLink trims a link and rejects anything that is not an
// absolute http, https, mailto or tel URI. An empty link means "no link".
// The value is never fetched or resolved.
func normalizeContactLink(raw string) (*string, error) {
	link := strings.TrimSpace(raw)
	if link == "" {
		return nil, nil
	}
	u, err := url.Parse(link)
	if err != nil {
		return nil, fmt.Errorf("link is not a valid URL")
	}
	if !u.IsAbs() || !contactLinkSchemes[strings.ToLower(u.Scheme)] {
		return nil, fmt.Errorf("link must be an absolute http, https, mailto or tel URL")
	}
	return &link, nil
}

type contactInput struct {
	Name string  `json:"name"`
	Role *string `json:"role"`
	Link *string `json:"link"`
}

func (s *Server) listOfferContacts(w http.ResponseWriter, r *http.Request) {
	o, ok := s.offerForRequest(w, r)
	if !ok {
		return
	}
	contacts, err := db.ListOfferContacts(r.Context(), s.DB, o.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	out := make([]contactJSON, 0, len(contacts))
	for _, c := range contacts {
		out = append(out, contactToJSON(c))
	}
	writeJSON(w, http.StatusOK, map[string]any{"contacts": out})
}

func (s *Server) createOfferContact(w http.ResponseWriter, r *http.Request) {
	o, ok := s.offerForRequest(w, r)
	if !ok {
		return
	}
	var in contactInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if strings.TrimSpace(in.Name) == "" {
		writeError(w, http.StatusBadRequest, "validation_failed", "contact name is required")
		return
	}
	link, err := normalizeContactLink(derefString(in.Link))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", err.Error())
		return
	}
	contact, err := db.CreateOfferContact(r.Context(), s.DB, o.ID, db.ContactInput{
		Name: in.Name,
		Role: in.Role,
		Link: link,
	}, s.now())
	if errors.Is(err, db.ErrContactNameRequired) {
		writeError(w, http.StatusBadRequest, "validation_failed", "contact name is required")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"contact": contactToJSON(contact)})
}

// contactForRequest resolves :contactID inside the offer named by :id and
// writes a 404 when it is missing or belongs to another offer.
func (s *Server) contactForRequest(w http.ResponseWriter, r *http.Request, offerID int64) (db.Contact, bool) {
	contactID, ok := pathID(r, "contactID")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_id", "contact id must be a positive integer")
		return db.Contact{}, false
	}
	c, err := db.GetOfferContact(r.Context(), s.DB, offerID, contactID)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found",
			fmt.Sprintf("contact %d not found on offer %d", contactID, offerID))
		return db.Contact{}, false
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
		return db.Contact{}, false
	}
	return c, true
}

type contactPatch struct {
	Name *string         `json:"name"`
	Role json.RawMessage `json:"role"`
	Link json.RawMessage `json:"link"`
}

// patchOfferContact applies a partial update: omitted fields stay as they
// are, a null role/link clears the value, and a supplied link is validated.
func (s *Server) patchOfferContact(w http.ResponseWriter, r *http.Request) {
	o, ok := s.offerForRequest(w, r)
	if !ok {
		return
	}
	c, ok := s.contactForRequest(w, r, o.ID)
	if !ok {
		return
	}
	var in contactPatch
	if !decodeJSON(w, r, &in) {
		return
	}
	var update db.ContactUpdate
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" {
			writeError(w, http.StatusBadRequest, "validation_failed", "contact name is required")
			return
		}
		update.Name = &name
	}
	for _, field := range []struct {
		name string
		raw  json.RawMessage
		dst  **string
	}{
		{"role", in.Role, &update.Role},
		{"link", in.Link, &update.Link},
	} {
		if len(field.raw) == 0 {
			continue
		}
		var value string
		if err := json.Unmarshal(field.raw, &value); err != nil {
			if string(field.raw) != "null" {
				writeError(w, http.StatusBadRequest, "validation_failed",
					field.name+" must be a string or null")
				return
			}
			value = ""
		}
		if field.name == "link" {
			link, err := normalizeContactLink(value)
			if err != nil {
				writeError(w, http.StatusBadRequest, "validation_failed", err.Error())
				return
			}
			if link == nil {
				value = ""
			} else {
				value = *link
			}
		}
		value = strings.TrimSpace(value)
		*field.dst = &value
	}
	updated, err := db.UpdateOfferContact(r.Context(), s.DB, o.ID, c.ID, update, s.now())
	switch {
	case errors.Is(err, db.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found",
			fmt.Sprintf("contact %d not found on offer %d", c.ID, o.ID))
		return
	case errors.Is(err, db.ErrContactNameRequired):
		writeError(w, http.StatusBadRequest, "validation_failed", "contact name is required")
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"contact": contactToJSON(updated)})
}

func (s *Server) deleteOfferContact(w http.ResponseWriter, r *http.Request) {
	o, ok := s.offerForRequest(w, r)
	if !ok {
		return
	}
	c, ok := s.contactForRequest(w, r, o.ID)
	if !ok {
		return
	}
	if err := db.DeleteOfferContact(r.Context(), s.DB, o.ID, c.ID); errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found",
			fmt.Sprintf("contact %d not found on offer %d", c.ID, o.ID))
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
