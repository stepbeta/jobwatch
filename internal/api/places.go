package api

import (
	"fmt"
	"net/http"

	"github.com/stepbeta/jobwatch/internal/model"
	"github.com/stepbeta/jobwatch/internal/places"
)

type placeJSON struct {
	ID        int64       `json:"id"`
	Name      string      `json:"name"`
	Kind      string      `json:"kind"`
	SortOrder int         `json:"sort_order"`
	Aliases   []string    `json:"aliases"`
	Children  []placeJSON `json:"children"`
}

func placeToJSON(v *places.Vocabulary, p places.Place) placeJSON {
	children := v.Children(p.ID)
	out := placeJSON{
		ID:        p.ID,
		Name:      p.Name,
		Kind:      string(p.Kind),
		SortOrder: p.SortOrder,
		Aliases:   v.Aliases(p.ID),
		Children:  make([]placeJSON, 0, len(children)),
	}
	if out.Aliases == nil {
		out.Aliases = []string{}
	}
	for _, child := range children {
		out.Children = append(out.Children, placeToJSON(v, child))
	}
	return out
}

// validatePlaceValues rejects an unknown place, an axis the place kind
// does not allow, or a value outside −100..100. Duplicate place/axis rows
// are rejected by model.SearchProfile.Validate.
func validatePlaceValues(v *places.Vocabulary, values []model.PlaceValue) error {
	for _, value := range values {
		place, ok := v.PlaceByID(value.PlaceID)
		if !ok {
			return fmt.Errorf("place %d does not exist", value.PlaceID)
		}
		if !value.Axis.Valid() {
			return fmt.Errorf("invalid axis %q for place %s", value.Axis, place.Name)
		}
		if !place.Kind.Allows(value.Axis) {
			return fmt.Errorf("%s place %q does not carry %s values", place.Kind, place.Name, value.Axis)
		}
		if value.Value < -100 || value.Value > 100 {
			return fmt.Errorf("place %q %s value %d is outside −100..100", place.Name, value.Axis, value.Value)
		}
	}
	return nil
}

// listPlaces returns the shared place hierarchy as a nested tree.
func (s *Server) listPlaces(w http.ResponseWriter, r *http.Request) {
	vocab, ok := s.vocabulary(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"places": []placeJSON{placeToJSON(vocab, vocab.Root())},
	})
}
