package places_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stepbeta/jobwatch/internal/db"
	"github.com/stepbeta/jobwatch/internal/places"
)

func resolve(t *testing.T, v *places.Vocabulary, text string) places.Place {
	t.Helper()
	p, ok := v.Resolve(text)
	if !ok {
		t.Fatalf("Resolve(%q) found no place", text)
	}
	return p
}

// TestLoadSeededVocabulary loads the real seeded graph from a migrated
// database and checks the parts the classifier relies on.
func TestLoadSeededVocabulary(t *testing.T) {
	ctx := context.Background()
	sqlDB, err := db.Open(ctx, filepath.Join(t.TempDir(), "places.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer sqlDB.Close()

	v, err := places.Load(ctx, sqlDB)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if v.Len() != 71 {
		t.Errorf("loaded %d places, want 71", v.Len())
	}
	root := v.Root()
	if root.Name != "Globe" || root.Kind != places.KindGlobe || root.ParentID != nil {
		t.Errorf("root = %+v, want Globe globe with no parent", root)
	}
	if _, ok := v.PlaceByID(root.ID); !ok {
		t.Error("root is missing from PlaceByID")
	}

	france := resolve(t, v, "france")
	if france.Name != "France" || france.Kind != places.KindCountry || v.Depth(france.ID) != 2 {
		t.Errorf("france = %+v at depth %d, want country at depth 2", france, v.Depth(france.ID))
	}
	if got := len(v.Children(france.ID)); got != 13 {
		t.Errorf("children of France = %d, want 13 cities", got)
	}
	if paris := resolve(t, v, "Paris, France"); paris.Name != "Paris" {
		t.Errorf("Paris, France resolved to %q, want Paris", paris.Name)
	}
	if berlin := resolve(t, v, "Berlin, Germany"); berlin.Name != "Berlin" {
		t.Errorf("Berlin, Germany resolved to %q, want Berlin", berlin.Name)
	}
	if uk := resolve(t, v, "united kingdom"); uk.Name != "United Kingdom" {
		t.Errorf("united kingdom resolved to %q", uk.Name)
	}
	if london := resolve(t, v, "London, United Kingdom"); london.Name != "London" {
		t.Errorf("London, United Kingdom resolved to %q, want London", london.Name)
	}
	if eu := resolve(t, v, "eu"); eu.Name != "Europe" {
		t.Errorf("eu resolved to %q, want Europe", eu.Name)
	}
	if globe := resolve(t, v, "anywhere in the world"); globe.Name != "Globe" {
		t.Errorf("anywhere in the world resolved to %q, want Globe", globe.Name)
	}

	profile, err := db.DefaultSearchProfile(ctx, sqlDB)
	if err != nil {
		t.Fatalf("DefaultSearchProfile: %v", err)
	}
	values, err := places.LoadValues(ctx, sqlDB, profile.ID)
	if err != nil {
		t.Fatalf("LoadValues: %v", err)
	}
	paris := resolve(t, v, "paris")
	if got, ok := v.Value(values, paris.ID, places.AxisLive); !ok || got != 60 {
		t.Errorf("Paris live value = %d (present %v), want 60", got, ok)
	}
	if got, ok := v.Value(values, france.ID, places.AxisLive); !ok || got != 35 {
		t.Errorf("France live value = %d (present %v), want 35", got, ok)
	}
	cet := resolve(t, v, "cet")
	if got, ok := v.Value(values, cet.ID, places.AxisWindow); !ok || got != 10 {
		t.Errorf("CET window value = %d (present %v), want 10", got, ok)
	}
}
