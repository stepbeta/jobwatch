package api

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/stepbeta/jobwatch/internal/db"
)

// listOfferStateChanges returns one offer's append-only application-state
// history, ordered by effective time.
func (s *Server) listOfferStateChanges(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_id", "offer id must be a positive integer")
		return
	}
	ctx := r.Context()
	if _, err := db.GetOffer(ctx, s.DB, id); errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", fmt.Sprintf("offer %d not found", id))
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	changes, err := db.ListStateChanges(ctx, s.DB, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"state_changes": stateChangesToJSON(changes)})
}
