package places

import (
	"fmt"

	"github.com/stepbeta/jobwatch/internal/model"
)

// PlaceValue is one absolute value for a profile, place and axis.
type PlaceValue = model.PlaceValue

// Values holds the place values of one profile. A missing key means the
// place has no explicit value on that axis and falls back to its nearest
// ancestor.
type Values map[int64]map[Axis]int

// NewValues builds a value set, rejecting unknown axes, values outside
// −100..100 and two values for the same place and axis.
func NewValues(rows []PlaceValue) (Values, error) {
	out := make(Values, len(rows))
	for _, r := range rows {
		if !r.Axis.Valid() {
			return nil, fmt.Errorf("place %d has unknown axis %q", r.PlaceID, r.Axis)
		}
		if r.Value < -100 || r.Value > 100 {
			return nil, fmt.Errorf("place %d %s value %d is outside −100..100", r.PlaceID, r.Axis, r.Value)
		}
		if _, ok := out[r.PlaceID]; !ok {
			out[r.PlaceID] = make(map[Axis]int, 2)
		}
		if _, dup := out[r.PlaceID][r.Axis]; dup {
			return nil, fmt.Errorf("place %d has two %s values", r.PlaceID, r.Axis)
		}
		out[r.PlaceID][r.Axis] = r.Value
	}
	return out, nil
}

// Value returns the contribution of placeID on axis: the value of the
// nearest place in its ancestor-or-self chain that has an explicit value
// on that axis. Values are never added. It returns false when neither the
// place nor any ancestor has a value on that axis.
func (v *Vocabulary) Value(values Values, placeID int64, axis Axis) (int, bool) {
	if !axis.Valid() {
		return 0, false
	}
	cur := placeID
	for {
		p, ok := v.byID[cur]
		if !ok {
			return 0, false
		}
		if byAxis, ok := values[cur]; ok {
			if value, ok := byAxis[axis]; ok {
				return value, true
			}
		}
		if p.ParentID == nil {
			return 0, false
		}
		cur = *p.ParentID
	}
}
