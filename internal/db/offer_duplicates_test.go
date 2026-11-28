package db

import (
	"context"
	"testing"
	"time"

	"github.com/stepbeta/jobwatch/internal/model"
)

func TestListPossibleDuplicates(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	acme, err := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	other, err := CreateCompany(ctx, sqlDB, "Other", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	base := seedMergeOffer(t, sqlDB, acme, "Site Reliability Engineer (H/F)", "Paris")
	peer := seedMergeOffer(t, sqlDB, acme, "Site Reliability Engineer", "Lyon")
	differentTitle := seedMergeOffer(t, sqlDB, acme, "Platform Engineer", "Paris")
	otherCompany := seedMergeOffer(t, sqlDB, other, "Site Reliability Engineer", "Paris")
	// An incomplete offer with the same title must not be suggested.
	if _, err := InsertIncompleteOffer(ctx, sqlDB, model.JobOffer{
		CompanyID: &acme.ID, Title: "Site Reliability Engineer",
		TitleNormalized: model.NormalizeTitle("Site Reliability Engineer"),
	}, model.IncompleteMissingCompanyTitle, "{}", now); err != nil {
		t.Fatal(err)
	}

	src, err := InsertSource(ctx, sqlDB, model.Source{
		Name: "Acme board", URL: "https://ex.com/board", Type: model.SourceGreenhouse, Enabled: true,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	uid := "peer-1"
	if _, err := UpsertProvenance(ctx, sqlDB, peer.ID, &src.ID, &uid, "https://ex.com/peer", now); err != nil {
		t.Fatal(err)
	}
	if _, err := UpsertProvenance(ctx, sqlDB, peer.ID, nil, nil, "https://ex.com/peer-manual", now); err != nil {
		t.Fatal(err)
	}
	if _, err := UpsertProvenance(ctx, sqlDB, base.ID, nil, nil, "https://ex.com/base", now); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		offerID    int64
		wantIDs    []int64
		wantSource []string
	}{
		{"base sees the peer", base.ID, []int64{peer.ID}, []string{"Acme board", "Manual import"}},
		{"peer sees the base", peer.ID, []int64{base.ID}, []string{"Manual import"}},
		{"different title has no candidate", differentTitle.ID, nil, nil},
		{"same title in another company is not a candidate", otherCompany.ID, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ListPossibleDuplicates(ctx, sqlDB, tt.offerID)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tt.wantIDs) {
				t.Fatalf("duplicates = %+v, want ids %v", got, tt.wantIDs)
			}
			for i, wantID := range tt.wantIDs {
				if got[i].ID != wantID {
					t.Errorf("duplicate[%d] = %d, want %d", i, got[i].ID, wantID)
				}
			}
			if tt.wantSource != nil {
				if len(got[0].Sources) != len(tt.wantSource) {
					t.Fatalf("sources = %v, want %v", got[0].Sources, tt.wantSource)
				}
				for i, want := range tt.wantSource {
					if got[0].Sources[i] != want {
						t.Errorf("source[%d] = %q, want %q", i, got[0].Sources[i], want)
					}
				}
			}
		})
	}
}
