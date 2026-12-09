package model

// PlaceAxis is the axis a profile place value is read from.
type PlaceAxis string

const (
	// PlaceAxisLive answers "would I be based there"; onsite and hybrid
	// alternatives use it.
	PlaceAxisLive PlaceAxis = "live"
	// PlaceAxisWindow answers "can I work from there"; remote alternatives
	// use it.
	PlaceAxisWindow PlaceAxis = "window"
)

// Valid reports whether a is a known place axis.
func (a PlaceAxis) Valid() bool {
	return a == PlaceAxisLive || a == PlaceAxisWindow
}

// PlaceValue is one absolute place value of a search profile.
type PlaceValue struct {
	PlaceID int64
	Axis    PlaceAxis
	Value   int
}
