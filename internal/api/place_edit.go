package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/stepbeta/jobwatch/internal/db"
	"github.com/stepbeta/jobwatch/internal/places"
)

type placeCreateInput struct {
	ParentID int64  `json:"parent_id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
}

type placeUpdateInput struct {
	Name     *string `json:"name"`
	ParentID *int64  `json:"parent_id"`
	Kind     *string `json:"kind"`
}

type placeAliasInput struct {
	Alias string `json:"alias"`
}

func writePlaceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, db.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, db.ErrInvalidPlace),
		errors.Is(err, db.ErrPlaceHasChildren),
		errors.Is(err, db.ErrLastAlias):
		writeError(w, http.StatusBadRequest, "validation_failed", err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
	}
}

func (s *Server) placeNode(w http.ResponseWriter, r *http.Request, id int64) (placeJSON, bool) {
	vocab, ok := s.vocabulary(w, r)
	if !ok {
		return placeJSON{}, false
	}
	place, ok := vocab.PlaceByID(id)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "place not found")
		return placeJSON{}, false
	}
	return placeToJSON(vocab, place), true
}

// createPlace adds a child place under an existing parent. The new place
// starts with its name as its first alias.
func (s *Server) createPlace(w http.ResponseWriter, r *http.Request) {
	var in placeCreateInput
	if !decodeJSON(w, r, &in) {
		return
	}
	place, err := db.CreatePlace(r.Context(), s.DB, in.ParentID, in.Name, places.Kind(in.Kind))
	if err != nil {
		writePlaceError(w, err)
		return
	}
	node, ok := s.placeNode(w, r, place.ID)
	if !ok {
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"place": node})
}

// patchPlace renames a place or moves it under another parent/kind, with
// the parent-kind, cycle and child-kind checks.
func (s *Server) patchPlace(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_id", "place id must be a positive integer")
		return
	}
	var in placeUpdateInput
	if !decodeJSON(w, r, &in) {
		return
	}
	var kind *places.Kind
	if in.Kind != nil {
		k := places.Kind(strings.TrimSpace(*in.Kind))
		kind = &k
	}
	if _, err := db.UpdatePlace(r.Context(), s.DB, id, in.Name, in.ParentID, kind); err != nil {
		writePlaceError(w, err)
		return
	}
	node, ok := s.placeNode(w, r, id)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"place": node})
}

// addPlaceAlias appends one alias to the shared vocabulary.
func (s *Server) addPlaceAlias(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_id", "place id must be a positive integer")
		return
	}
	var in placeAliasInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if err := db.AddPlaceAlias(r.Context(), s.DB, id, in.Alias); err != nil {
		writePlaceError(w, err)
		return
	}
	node, ok := s.placeNode(w, r, id)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"place": node})
}

// deletePlaceAlias removes one alias; the last alias is refused.
func (s *Server) deletePlaceAlias(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_id", "place id must be a positive integer")
		return
	}
	alias := r.PathValue("alias")
	if err := db.DeletePlaceAlias(r.Context(), s.DB, id, alias); err != nil {
		writePlaceError(w, err)
		return
	}
	node, ok := s.placeNode(w, r, id)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"place": node})
}

// deletePlace removes a leaf place, its aliases and profile values. It
// refuses while children remain and never touches offers.
func (s *Server) deletePlace(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_id", "place id must be a positive integer")
		return
	}
	if err := db.DeletePlace(r.Context(), s.DB, id); err != nil {
		writePlaceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
