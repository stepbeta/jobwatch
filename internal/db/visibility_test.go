package db

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stepbeta/jobwatch/internal/model"
)

func TestUpdateOfferFieldsHidden(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)
	acme := mustCompany(t, sqlDB, "Acme")
	o := mustOffer(t, sqlDB, acme, "SRE", "Paris")
	hiddenAt := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)

	hide := true
	if err := UpdateOfferFields(ctx, sqlDB, o.ID, OfferUpdate{Hidden: &hide}, hiddenAt); err != nil {
		t.Fatalf("hide: %v", err)
	}
	got, err := GetOffer(ctx, sqlDB, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.HiddenAt == nil || !got.HiddenAt.Equal(hiddenAt) {
		t.Errorf("hidden_at = %v, want %v", got.HiddenAt, hiddenAt)
	}
	// Hiding is not a state change and writes no event.
	if got.ApplicationState != model.AppNone || got.OfferState != model.OfferActive {
		t.Errorf("hiding changed states: %+v", got)
	}
	if n := countRows(t, sqlDB, `SELECT COUNT(*) FROM events WHERE offer_id = ?`, o.ID); n != 0 {
		t.Errorf("hiding wrote %d events, want 0", n)
	}

	show := false
	if err := UpdateOfferFields(ctx, sqlDB, o.ID, OfferUpdate{Hidden: &show}, hiddenAt.Add(time.Minute)); err != nil {
		t.Fatalf("unhide: %v", err)
	}
	got, err = GetOffer(ctx, sqlDB, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.HiddenAt != nil {
		t.Errorf("hidden_at after undo = %v, want nil", got.HiddenAt)
	}

	// A zero-value update is a no-op, not an error.
	before := got.UpdatedAt
	if err := UpdateOfferFields(ctx, sqlDB, o.ID, OfferUpdate{}, hiddenAt.Add(2*time.Minute)); err != nil {
		t.Fatalf("no-op update: %v", err)
	}
	got, err = GetOffer(ctx, sqlDB, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.UpdatedAt.Equal(before) {
		t.Errorf("no-op update changed updated_at from %v to %v", before, got.UpdatedAt)
	}
	if err := UpdateOfferFields(ctx, sqlDB, o.ID, OfferUpdate{Hidden: &hide}, hiddenAt); err != nil {
		t.Fatal(err)
	}
	if err := UpdateOfferFields(ctx, sqlDB, 999, OfferUpdate{Hidden: &show}, hiddenAt); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing offer error = %v, want ErrNotFound", err)
	}
}

func TestQueryOffersHiddenFilter(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)
	acme := mustCompany(t, sqlDB, "Acme")
	mustOffer(t, sqlDB, acme, "Visible SRE", "Paris")
	hidden := mustOffer(t, sqlDB, acme, "Hidden SRE", "Lyon")
	hide := true
	if err := UpdateOfferFields(ctx, sqlDB, hidden.ID, OfferUpdate{Hidden: &hide}, testNow); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		mode  HideMode
		total int
		want  []string
	}{
		{name: "default excludes hidden", mode: HideDefault, total: 1, want: []string{"Visible SRE"}},
		{name: "include returns both", mode: HideInclude, total: 2, want: []string{"Hidden SRE", "Visible SRE"}},
		{name: "only returns hidden", mode: HideOnly, total: 1, want: []string{"Hidden SRE"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := QueryOffers(ctx, sqlDB, OfferQuery{Hidden: tt.mode, Sort: SortTitle})
			if err != nil {
				t.Fatalf("QueryOffers: %v", err)
			}
			if got.Total != tt.total {
				t.Errorf("total = %d, want %d", got.Total, tt.total)
			}
			if len(got.Offers) != len(tt.want) {
				t.Fatalf("offers = %+v, want %d", got.Offers, len(tt.want))
			}
			for i, title := range tt.want {
				if got.Offers[i].Title != title {
					t.Errorf("offer[%d] = %q, want %q", i, got.Offers[i].Title, title)
				}
			}
		})
	}
}

func TestQueryOffersSearchScope(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)
	acme := mustCompany(t, sqlDB, "Acme")
	titleHit := mustOffer(t, sqlDB, acme, "DevOps Engineer", "Paris")
	descriptionHit := mustOffer(t, sqlDB, acme, "Enterprise Account Executive", "Lyon")
	if _, err := sqlDB.ExecContext(ctx,
		`UPDATE job_offers SET raw_text = 'Nice to have: DevOps collaboration' WHERE id = ?`,
		descriptionHit.ID); err != nil {
		t.Fatal(err)
	}

	titleOnly, err := QueryOffers(ctx, sqlDB, OfferQuery{Search: "devops", Sort: SortTitle})
	if err != nil {
		t.Fatalf("title search: %v", err)
	}
	if titleOnly.Total != 1 || titleOnly.Offers[0].ID != titleHit.ID {
		t.Errorf("default title search = %+v, want only title hit", titleOnly.Offers)
	}

	all, err := QueryOffers(ctx, sqlDB, OfferQuery{Search: "devops", SearchIn: SearchInAll, Sort: SortTitle})
	if err != nil {
		t.Fatalf("description search: %v", err)
	}
	if all.Total != 2 {
		t.Errorf("search_in=all total = %d, want 2", all.Total)
	}

	if _, err := QueryOffers(ctx, sqlDB, OfferQuery{Search: `"unterminated`, Sort: SortTitle}); !errors.Is(err, ErrInvalidQuery) {
		t.Errorf("malformed title query error = %v, want ErrInvalidQuery", err)
	}
	if _, err := QueryOffers(ctx, sqlDB, OfferQuery{Search: `"unterminated`, SearchIn: SearchInAll, Sort: SortTitle}); !errors.Is(err, ErrInvalidQuery) {
		t.Errorf("malformed all query error = %v, want ErrInvalidQuery", err)
	}
}
