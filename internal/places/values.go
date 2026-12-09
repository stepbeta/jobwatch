package places

import (
	"fmt"

	"github.com/stepbeta/jobwatch/internal/model"
)

// PlaceValue is one absolute employment-fit value for a profile and place.
type PlaceValue = model.PlaceValue

// Values holds the place values of one profile. A missing key means the
// place has no explicit value and falls back to its nearest ancestor.
type Values map[int64]int

// NewValues builds a value set, rejecting values outside −100..100 and two
// values for the same place.
func NewValues(rows []PlaceValue) (Values, error) {
	out := make(Values, len(rows))
	for _, r := range rows {
		if r.Value < -100 || r.Value > 100 {
			return nil, fmt.Errorf("place %d value %d is outside −100..100", r.PlaceID, r.Value)
		}
		if _, dup := out[r.PlaceID]; dup {
			return nil, fmt.Errorf("place %d has two values", r.PlaceID)
		}
		out[r.PlaceID] = r.Value
	}
	return out, nil
}

// Value returns the contribution of placeID: the value of the nearest
// place in its ancestor-or-self chain that has an explicit value. Values
// are never added. It returns false when neither the place nor any
// ancestor has a value.
func (v *Vocabulary) Value(values Values, placeID int64) (int, bool) {
	cur := placeID
	for {
		p, ok := v.byID[cur]
		if !ok {
			return 0, false
		}
		if value, ok := values[cur]; ok {
			return value, true
		}
		if p.ParentID == nil {
			return 0, false
		}
		cur = *p.ParentID
	}
}
