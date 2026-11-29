package scan

import (
	"context"
	"testing"
	"time"

	"github.com/stepbeta/jobwatch/internal/db"
	"github.com/stepbeta/jobwatch/internal/model"
	"github.com/stepbeta/jobwatch/internal/sources"
)

// TestScanKeepsHiddenOffer proves that a sighting update rewrites the
// scan-owned fields without touching the user's hidden time.
func TestScanKeepsHiddenOffer(t *testing.T) {
	sqlDB, sc, ff, clk := setup(t)
	src := addSource(t, sqlDB, "Acme", `{"company":"Acme SAS"}`)
	ctx := context.Background()
	ff.offers[src.ID] = []sources.RawOffer{rawSRE}

	fresh, err := db.GetSource(ctx, sqlDB, src.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := sc.ScanSource(ctx, fresh); got.Status != model.ScanOK || got.New != 1 {
		t.Fatalf("first scan = %+v", got)
	}

	offer := offerByTitle(t, sqlDB, rawSRE.Title)
	hiddenAt := clk.now().Add(-time.Minute)
	hide := true
	if err := db.UpdateOfferFields(ctx, sqlDB, offer.ID, db.OfferUpdate{Hidden: &hide}, hiddenAt); err != nil {
		t.Fatalf("hide: %v", err)
	}

	clk.advance()
	ff.offers[src.ID] = []sources.RawOffer{rawSREChanged}
	fresh, err = db.GetSource(ctx, sqlDB, src.ID)
	if err != nil {
		t.Fatal(err)
	}
	got := sc.ScanSource(ctx, fresh)
	if got.Status != model.ScanOK || got.Seen != 1 {
		t.Fatalf("rescan = %+v", got)
	}

	after, err := db.GetOffer(ctx, sqlDB, offer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.HiddenAt == nil || !after.HiddenAt.Equal(hiddenAt) {
		t.Errorf("hidden_at after scan = %v, want %v", after.HiddenAt, hiddenAt)
	}
	if after.RawText == nil || *after.RawText != rawSREChanged.Description {
		t.Errorf("raw_text after scan = %v, want the sighting description", after.RawText)
	}
}
