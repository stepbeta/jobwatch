package model

import (
	"reflect"
	"testing"
)

func TestSplitLocation(t *testing.T) {
	tests := []struct {
		name, in string
		want     []string
	}{
		{"no separator", "Paris", []string{"Paris"}},
		{"comma", "Paris, France", []string{"Paris", "France"}},
		{"semicolon", "Paris; France", []string{"Paris", "France"}},
		{"middle dot", "Berlin · Germany", []string{"Berlin", "Germany"}},
		{"pipe", "Paris | France", []string{"Paris", "France"}},
		{"slash", "Paris / France", []string{"Paris", "France"}},
		{"parentheses", "France (Remote)", []string{"France", "Remote"}},
		{"hyphen", "Remote - Europe", []string{"Remote", "Europe"}},
		{"hyphen without spaces", "Aix-en-Provence", []string{"Aix-en-Provence"}},
		{"case and accents preserved", "Paris, Île-de-France, France",
			[]string{"Paris", "Île-de-France", "France"}},
		{"empty segments dropped", " Paris ,, France; ", []string{"Paris", "France"}},
		{"empty", "   ", nil},
		{"mixed separators", "Europe · France, Remote - EU",
			[]string{"Europe", "France", "Remote", "EU"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SplitLocation(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SplitLocation(%q) = %#v, want %#v", tt.in, got, tt.want)
			}
		})
	}
}

// TestLocationBucketRepresentative pins the first-segment behaviour that
// offer fingerprints depend on, including the middle dot, which stays
// part of the bucket segment for compatibility.
func TestLocationBucketRepresentative(t *testing.T) {
	for _, tt := range []struct {
		in, want string
	}{
		{"Paris, France", "paris"},
		{"Berlin, Germany", "berlin"},
		{"Remote - Europe", "remote europe"},
		{"Remote, United States", "remote united states"},
		{"London, UK", "london"},
		{"Amsterdam, Netherlands; Berlin, Germany", "amsterdam"},
		{"France (Remote)", "france"},
		{"New York, NY", "new york"},
		{"Aix-en-Provence", "aix en provence"},
		{"Europe · France", "europe france"},
		{"Sophia Antipolis, France", "sophia antipolis"},
	} {
		t.Run(tt.in, func(t *testing.T) {
			if got := LocationBucket(tt.in); got != tt.want {
				t.Errorf("LocationBucket(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
