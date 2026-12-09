package places

import (
	"reflect"
	"strings"
	"testing"
)

func intPtr(v int64) *int64 { return &v }

// miniVocabulary is a small graph used by the resolution and value tests.
func miniVocabulary(t *testing.T) *Vocabulary {
	t.Helper()
	v, err := NewVocabulary([]Place{
		{ID: 1, Name: "Globe", Kind: KindGlobe},
		{ID: 2, ParentID: intPtr(1), Name: "Europe", Kind: KindRegion},
		{ID: 3, ParentID: intPtr(2), Name: "Germany", Kind: KindCountry},
		{ID: 4, ParentID: intPtr(3), Name: "Berlin", Kind: KindCity},
		{ID: 5, ParentID: intPtr(2), Name: "United Kingdom", Kind: KindCountry},
		{ID: 6, ParentID: intPtr(8), Name: "Paris", Kind: KindCity},
		{ID: 7, ParentID: intPtr(1), Name: "Asia", Kind: KindRegion},
		{ID: 8, ParentID: intPtr(2), Name: "France", Kind: KindCountry},
		{ID: 9, ParentID: intPtr(1), Name: "Central European Time", Kind: KindTimezone},
		{ID: 10, ParentID: intPtr(1), Name: "European time zones", Kind: KindTimezone},
	}, []Alias{
		{PlaceID: 1, Name: "worldwide"},
		{PlaceID: 1, Name: "global"},
		{PlaceID: 1, Name: "anywhere"},
		{PlaceID: 2, Name: "europe"},
		{PlaceID: 2, Name: "european union"},
		{PlaceID: 2, Name: "eu"},
		{PlaceID: 3, Name: "germany"},
		{PlaceID: 4, Name: "berlin"},
		{PlaceID: 5, Name: "united kingdom"},
		{PlaceID: 5, Name: "uk"},
		{PlaceID: 6, Name: "paris"},
		{PlaceID: 7, Name: "asia"},
		{PlaceID: 8, Name: "france"},
		{PlaceID: 9, Name: "central european time"},
		{PlaceID: 9, Name: "cet"},
		{PlaceID: 10, Name: "european time zones"},
		{PlaceID: 10, Name: "eu time zones"},
	})
	if err != nil {
		t.Fatalf("NewVocabulary: %v", err)
	}
	return v
}

func mustResolve(t *testing.T, v *Vocabulary, text string) Place {
	t.Helper()
	p, ok := v.Resolve(text)
	if !ok {
		t.Fatalf("Resolve(%q) found no place", text)
	}
	return p
}

func TestNewVocabularyRejectsTwoParentsAndCycles(t *testing.T) {
	base := []Place{
		{ID: 1, Name: "Globe", Kind: KindGlobe},
		{ID: 2, ParentID: intPtr(1), Name: "Europe", Kind: KindRegion},
		{ID: 3, ParentID: intPtr(2), Name: "Germany", Kind: KindCountry},
		{ID: 4, ParentID: intPtr(3), Name: "Berlin", Kind: KindCity},
	}
	aliases := []Alias{
		{PlaceID: 1, Name: "worldwide"},
		{PlaceID: 2, Name: "europe"},
		{PlaceID: 3, Name: "germany"},
		{PlaceID: 4, Name: "berlin"},
	}

	t.Run("two parents", func(t *testing.T) {
		ps := append([]Place(nil), base...)
		ps = append(ps, Place{ID: 4, ParentID: intPtr(2), Name: "Berlin again", Kind: KindCity})
		_, err := NewVocabulary(ps, aliases)
		if err == nil || !strings.Contains(err.Error(), "more than one parent") {
			t.Fatalf("NewVocabulary(two parents) = %v, want a two-parent error", err)
		}
	})

	t.Run("cycle", func(t *testing.T) {
		ps := []Place{
			{ID: 1, Name: "Globe", Kind: KindGlobe},
			{ID: 2, ParentID: intPtr(3), Name: "Europe", Kind: KindRegion},
			{ID: 3, ParentID: intPtr(2), Name: "Asia", Kind: KindRegion},
		}
		_, err := NewVocabulary(ps, []Alias{
			{PlaceID: 1, Name: "worldwide"},
			{PlaceID: 2, Name: "europe"},
			{PlaceID: 3, Name: "asia"},
		})
		if err == nil || !strings.Contains(err.Error(), "cycle") {
			t.Fatalf("NewVocabulary(cycle) = %v, want a cycle error", err)
		}
	})

	for _, tc := range []struct {
		name string
		ps   []Place
		as   []Alias
		want string
	}{
		{"no root", []Place{{ID: 2, ParentID: intPtr(3), Name: "Europe", Kind: KindRegion}, {ID: 3, ParentID: intPtr(2), Name: "Asia", Kind: KindRegion}},
			[]Alias{{PlaceID: 2, Name: "europe"}, {PlaceID: 3, Name: "asia"}}, "no root"},
		{"two roots", []Place{{ID: 1, Name: "Globe", Kind: KindGlobe}, {ID: 2, Name: "Other", Kind: KindGlobe}},
			[]Alias{{PlaceID: 1, Name: "worldwide"}, {PlaceID: 2, Name: "other"}}, "both roots"},
		{"root not globe", []Place{{ID: 1, Name: "Europe", Kind: KindRegion}},
			[]Alias{{PlaceID: 1, Name: "europe"}}, "want globe"},
		{"unknown kind", []Place{{ID: 1, Name: "Globe", Kind: "planet"}},
			[]Alias{{PlaceID: 1, Name: "worldwide"}}, "unknown kind"},
		{"missing alias", []Place{{ID: 1, Name: "Globe", Kind: KindGlobe}}, nil, "has no alias"},
		{"unknown alias owner", []Place{{ID: 1, Name: "Globe", Kind: KindGlobe}},
			[]Alias{{PlaceID: 1, Name: "worldwide"}, {PlaceID: 99, Name: "nowhere"}}, "unknown place"},
		{"duplicate alias", []Place{{ID: 1, Name: "Globe", Kind: KindGlobe}, {ID: 2, ParentID: intPtr(1), Name: "Europe", Kind: KindRegion}},
			[]Alias{{PlaceID: 1, Name: "worldwide"}, {PlaceID: 2, Name: "WorldWide"}, {PlaceID: 2, Name: "europe"}}, "already owned"},
		{"missing parent", []Place{{ID: 1, Name: "Globe", Kind: KindGlobe}, {ID: 2, ParentID: intPtr(99), Name: "Europe", Kind: KindRegion}},
			[]Alias{{PlaceID: 1, Name: "worldwide"}, {PlaceID: 2, Name: "europe"}}, "missing parent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewVocabulary(tc.ps, tc.as)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("NewVocabulary = %v, want error containing %q", err, tc.want)
			}
		})
	}
}

func TestResolve(t *testing.T) {
	v := miniVocabulary(t)
	for _, tc := range []struct {
		text string
		want string
		ok   bool
	}{
		{"Berlin, Germany", "Berlin", true},
		{"Berlin", "Berlin", true},
		{"Germany", "Germany", true},
		{"united kingdom", "United Kingdom", true},
		{"UK", "United Kingdom", true},
		{"eu", "Europe", true},
		{"European Union", "Europe", true},
		{"eu time zones", "European time zones", true},
		{"central european time", "Central European Time", true},
		{"Paris, France", "Paris", true},
		{"France", "France", true},
		{"anywhere in the world", "Globe", true},
		{"germany berlin", "Berlin", true},
		{"Atlantis", "", false},
		{"", "", false},
	} {
		got, ok := v.Resolve(tc.text)
		if ok != tc.ok || (ok && got.Name != tc.want) {
			t.Errorf("Resolve(%q) = (%q, %v), want (%q, %v)", tc.text, got.Name, ok, tc.want, tc.ok)
		}
	}
}

func TestValueLookup(t *testing.T) {
	v := miniVocabulary(t)
	france := mustResolve(t, v, "france")
	paris := mustResolve(t, v, "paris")
	berlin := mustResolve(t, v, "berlin")
	asia := mustResolve(t, v, "asia")
	cet := mustResolve(t, v, "cet")
	europe := mustResolve(t, v, "europe")

	values := Values{
		europe.ID: {AxisLive: 15, AxisWindow: 40},
		france.ID: {AxisLive: 35},
		paris.ID:  {AxisLive: 60},
	}

	if got, ok := v.Value(values, paris.ID, AxisLive); !ok || got != 60 {
		t.Errorf("explicit Paris live = %d (present %v), want 60", got, ok)
	}
	if got, ok := v.Value(values, berlin.ID, AxisLive); !ok || got != 15 {
		t.Errorf("inherited Berlin live = %d (present %v), want Europe's 15", got, ok)
	}
	if got, ok := v.Value(values, paris.ID, AxisWindow); !ok || got != 40 {
		t.Errorf("inherited Paris window = %d (present %v), want Europe's 40", got, ok)
	}
	if got, ok := v.Value(values, asia.ID, AxisLive); ok {
		t.Errorf("Asia has live value %d, want none", got)
	}
	if got, ok := v.Value(values, cet.ID, AxisWindow); ok {
		t.Errorf("CET has window value %d, want none", got)
	}

	// A cleared explicit value falls back to the parent.
	delete(values[paris.ID], AxisLive)
	if got, ok := v.Value(values, paris.ID, AxisLive); !ok || got != 35 {
		t.Errorf("Paris after clearing = %d (present %v), want France's 35", got, ok)
	}
}

func TestNewValuesValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows []PlaceValue
		want string
	}{
		{"unknown axis", []PlaceValue{{PlaceID: 1, Axis: "remote", Value: 10}}, "unknown axis"},
		{"too high", []PlaceValue{{PlaceID: 1, Axis: AxisLive, Value: 101}}, "outside"},
		{"too low", []PlaceValue{{PlaceID: 1, Axis: AxisLive, Value: -101}}, "outside"},
		{"duplicate", []PlaceValue{{PlaceID: 1, Axis: AxisLive, Value: 10}, {PlaceID: 1, Axis: AxisLive, Value: 20}}, "two live values"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewValues(tc.rows)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("NewValues = %v, want error containing %q", err, tc.want)
			}
		})
	}
}

func TestKindAxes(t *testing.T) {
	for _, tc := range []struct {
		kind Kind
		axis Axis
		want bool
	}{
		{KindCity, AxisLive, true},
		{KindCity, AxisWindow, false},
		{KindCountry, AxisLive, true},
		{KindCountry, AxisWindow, false},
		{KindTimezone, AxisWindow, true},
		{KindTimezone, AxisLive, false},
		{KindGlobe, AxisWindow, true},
		{KindGlobe, AxisLive, false},
		{KindRegion, AxisLive, true},
		{KindRegion, AxisWindow, true},
	} {
		if got := tc.kind.Allows(tc.axis); got != tc.want {
			t.Errorf("%s allows %s = %v, want %v", tc.kind, tc.axis, got, tc.want)
		}
	}
	if Kind("planet").Valid() {
		t.Error("unknown kind reported valid")
	}
	if Axis("remote").Valid() {
		t.Error("unknown axis reported valid")
	}
}

// TestResolveIsPure checks the vocabulary does no further I/O: a built
// graph resolves the same text to the same place every time, does not
// mutate its input, and does not depend on call order.
func TestResolveIsPure(t *testing.T) {
	ps := []Place{
		{ID: 1, Name: "Globe", Kind: KindGlobe},
		{ID: 2, ParentID: intPtr(1), Name: "Europe", Kind: KindRegion},
		{ID: 3, ParentID: intPtr(2), Name: "France", Kind: KindCountry},
		{ID: 4, ParentID: intPtr(3), Name: "Paris", Kind: KindCity},
	}
	as := []Alias{
		{PlaceID: 1, Name: "worldwide"},
		{PlaceID: 2, Name: "europe"},
		{PlaceID: 3, Name: "france"},
		{PlaceID: 4, Name: "paris"},
	}
	psBefore := append([]Place(nil), ps...)
	asBefore := append([]Alias(nil), as...)

	v, err := NewVocabulary(ps, as)
	if err != nil {
		t.Fatalf("NewVocabulary: %v", err)
	}
	inputs := []string{"Paris, France", "europe", "Atlantis", "worldwide", "Paris, France"}
	want := make([]string, len(inputs))
	wantOK := make([]bool, len(inputs))
	for i, text := range inputs {
		p, ok := v.Resolve(text)
		wantOK[i] = ok
		if ok {
			want[i] = p.Name
		}
	}
	for round := 0; round < 100; round++ {
		for i := len(inputs) - 1; i >= 0; i-- {
			p, ok := v.Resolve(inputs[i])
			if ok != wantOK[i] || (ok && p.Name != want[i]) {
				t.Fatalf("round %d Resolve(%q) = (%q, %v), want (%q, %v)",
					round, inputs[i], p.Name, ok, want[i], wantOK[i])
			}
		}
	}
	if !reflect.DeepEqual(ps, psBefore) || !reflect.DeepEqual(as, asBefore) {
		t.Error("NewVocabulary or Resolve mutated its input")
	}
}
