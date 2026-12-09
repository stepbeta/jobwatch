package model

// PlaceValue is one absolute employment-fit value of a search profile.
// A higher value means a more plausible employer base for the user.
type PlaceValue struct {
	PlaceID int64
	Value   int
}
