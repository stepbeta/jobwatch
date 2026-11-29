package db

import (
	"context"
	"testing"
	"time"
)

func TestMergeOffersVisibility(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)
	now := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	company, err := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name         string
		hideSource   bool
		hideTarget   bool
		wantHidden   bool
		wantHiddenAt time.Time
	}{
		{name: "hidden into visible stays visible", hideSource: true},
		{name: "visible into hidden stays visible", hideTarget: true},
		{name: "both hidden stay hidden at the earlier time", hideSource: true, hideTarget: true, wantHidden: true, wantHiddenAt: now.Add(-time.Hour)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := seedMergeOffer(t, sqlDB, company, "SRE target "+tt.name, "Paris")
			source := seedMergeOffer(t, sqlDB, company, "SRE source "+tt.name, "Lyon")
			if tt.hideTarget {
				hide := true
				if err := UpdateOfferFields(ctx, sqlDB, target.ID, OfferUpdate{Hidden: &hide}, now); err != nil {
					t.Fatal(err)
				}
			}
			if tt.hideSource {
				hiddenAt := now.Add(-time.Hour)
				hide := true
				if err := UpdateOfferFields(ctx, sqlDB, source.ID, OfferUpdate{Hidden: &hide}, hiddenAt); err != nil {
					t.Fatal(err)
				}
			}
			res, err := MergeOffers(ctx, sqlDB, source.ID, target.ID, now)
			if err != nil {
				t.Fatalf("merge: %v", err)
			}
			if tt.wantHidden {
				if res.Offer.HiddenAt == nil || !res.Offer.HiddenAt.Equal(tt.wantHiddenAt) {
					t.Errorf("merged hidden_at = %v, want %v", res.Offer.HiddenAt, tt.wantHiddenAt)
				}
			} else if res.Offer.HiddenAt != nil {
				t.Errorf("merged hidden_at = %v, want nil", res.Offer.HiddenAt)
			}
		})
	}
}

func TestSplitOfferCopiesHiddenTime(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)
	now := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	company, err := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	original := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")
	for _, url := range []string{"https://ex.com/a", "https://ex.com/b"} {
		if _, err := UpsertProvenance(ctx, sqlDB, original.ID, nil, nil, url, now); err != nil {
			t.Fatal(err)
		}
	}
	prov, err := ListProvenance(ctx, sqlDB, original.ID)
	if err != nil || len(prov) != 2 {
		t.Fatalf("provenance = %+v, err %v", prov, err)
	}
	hiddenAt := now.Add(-2 * time.Hour)
	hide := true
	if err := UpdateOfferFields(ctx, sqlDB, original.ID, OfferUpdate{Hidden: &hide}, hiddenAt); err != nil {
		t.Fatal(err)
	}

	res, err := SplitOffer(ctx, sqlDB, original.ID, OfferSplitInput{
		ProvenanceIDs: []int64{prov[1].ID},
	}, now)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if res.Offer.HiddenAt == nil || !res.Offer.HiddenAt.Equal(hiddenAt) {
		t.Errorf("split hidden_at = %v, want %v", res.Offer.HiddenAt, hiddenAt)
	}
}
