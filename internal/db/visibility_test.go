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

func TestQueryOffersSubstringSearch(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)
	acme := mustCompany(t, sqlDB, "Acme")
	sales := mustOffer(t, sqlDB, acme, "Sales Engineer", "Paris")
	ingenieur := mustOffer(t, sqlDB, acme, "Ingénieur Plateforme", "Lyon")
	cpp := mustOffer(t, sqlDB, acme, "C++ Developer", "Nantes")
	senior := mustOffer(t, sqlDB, acme, "Senior Platform Engineer", "Remote - France")
	devops := mustOffer(t, sqlDB, acme, "DevOps Engineer", "Lille")
	descriptionHit := mustOffer(t, sqlDB, acme, "Enterprise Account Executive", "Lyon")
	if _, err := sqlDB.ExecContext(ctx,
		`UPDATE job_offers SET raw_text = 'Kubernetes and DevOps collaboration' WHERE id = ?`,
		descriptionHit.ID); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		search   string
		searchIn string
		want     []int64
	}{
		{name: "substring of engineer", search: "eng", want: []int64{sales.ID, senior.ID, devops.ID}},
		{name: "substring of sales", search: "ale", want: []int64{sales.ID}},
		{name: "substring inside engineer", search: "gineer", want: []int64{sales.ID, senior.ID, devops.ID}},
		{name: "punctuation is literal", search: "c++", want: []int64{cpp.ID}},
		{name: "diacritics folded in titles", search: "ingenieur", want: []int64{ingenieur.ID}},
		{name: "every term must match", search: "platform sales"},
		{name: "term order does not matter", search: "engineer senior", want: []int64{senior.ID}},
		{name: "title only by default", search: "devops", want: []int64{devops.ID}},
		{name: "descriptions opt-in", search: "devops", searchIn: SearchInAll, want: []int64{devops.ID, descriptionHit.ID}},
		{name: "description substring", search: "uber", searchIn: SearchInAll, want: []int64{descriptionHit.ID}},
		{name: "empty query matches all", search: "  ", want: []int64{sales.ID, ingenieur.ID, cpp.ID, senior.ID, devops.ID, descriptionHit.ID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := QueryOffers(ctx, sqlDB, OfferQuery{Search: tt.search, SearchIn: tt.searchIn, Sort: SortTitle})
			if err != nil {
				t.Fatalf("QueryOffers: %v", err)
			}
			if got.Total != len(tt.want) {
				t.Errorf("total = %d, want %d (%+v)", got.Total, len(tt.want), got.Offers)
			}
			seen := map[int64]bool{}
			for _, o := range got.Offers {
				seen[o.ID] = true
			}
			for _, id := range tt.want {
				if !seen[id] {
					t.Errorf("missing offer %d in %+v", id, got.Offers)
				}
			}
		})
	}
}
