package db

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/stepbeta/jobwatch/internal/model"
)

func seedContactOffer(t *testing.T, sqlDB *sql.DB) model.JobOffer {
	t.Helper()
	ctx := context.Background()
	now := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	company, err := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	return seedMergeOffer(t, sqlDB, company, "SRE", "")
}

func strp(s string) *string { return &s }

func TestOfferContactsCreateListAndTrim(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	offer := seedContactOffer(t, sqlDB)

	first, err := CreateOfferContact(ctx, sqlDB, offer.ID, ContactInput{
		Name: "  Marie  ",
		Role: strp("  Recruiter "),
		Link: strp(" https://example.com/in/marie "),
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if first.Name != "Marie" || first.Role == nil || *first.Role != "Recruiter" ||
		first.Link == nil || *first.Link != "https://example.com/in/marie" {
		t.Fatalf("created contact = %+v", first)
	}

	second, err := CreateOfferContact(ctx, sqlDB, offer.ID, ContactInput{
		Name: "Jean",
		Role: strp("   "),
		Link: strp(""),
	}, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if second.Role != nil || second.Link != nil {
		t.Errorf("blank role/link stored as %v/%v, want NULL", second.Role, second.Link)
	}

	other := seedContactOffer(t, sqlDB)
	third, err := CreateOfferContact(ctx, sqlDB, other.ID, ContactInput{Name: "Zoé"}, now)
	if err != nil {
		t.Fatal(err)
	}

	got, err := ListOfferContacts(ctx, sqlDB, offer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != first.ID || got[1].ID != second.ID {
		t.Fatalf("contacts of offer %d = %+v, want [%d %d]", offer.ID, got, first.ID, second.ID)
	}
	otherGot, err := ListOfferContacts(ctx, sqlDB, other.ID)
	if err != nil || len(otherGot) != 1 || otherGot[0].ID != third.ID {
		t.Errorf("contacts of other offer = %+v, err %v", otherGot, err)
	}

	if _, err := CreateOfferContact(ctx, sqlDB, offer.ID, ContactInput{Name: "   "}, now); !errors.Is(err, ErrContactNameRequired) {
		t.Errorf("blank name err = %v, want ErrContactNameRequired", err)
	}
	if _, err := CreateOfferContact(ctx, sqlDB, 999999, ContactInput{Name: "Nobody"}, now); err == nil {
		t.Error("contact on a missing offer was accepted")
	}
}

func TestOfferContactsUpdateKeepsPosition(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	offer := seedContactOffer(t, sqlDB)

	first, err := CreateOfferContact(ctx, sqlDB, offer.ID, ContactInput{
		Name: "Marie", Role: strp("Recruiter"), Link: strp("mailto:marie@example.com"),
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	second, err := CreateOfferContact(ctx, sqlDB, offer.ID, ContactInput{Name: "Jean"}, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		in       ContactUpdate
		wantName string
		wantRole *string
		wantLink *string
	}{
		{
			name:     "name only keeps the rest",
			in:       ContactUpdate{Name: strp("Marie Dupont")},
			wantName: "Marie Dupont",
			wantRole: strp("Recruiter"),
			wantLink: strp("mailto:marie@example.com"),
		},
		{
			name:     "role change keeps the link",
			in:       ContactUpdate{Role: strp("Hiring manager")},
			wantName: "Marie Dupont",
			wantRole: strp("Hiring manager"),
			wantLink: strp("mailto:marie@example.com"),
		},
		{
			name:     "empty role clears it",
			in:       ContactUpdate{Role: strp("  ")},
			wantName: "Marie Dupont",
			wantLink: strp("mailto:marie@example.com"),
		},
		{
			name:     "empty link clears it",
			in:       ContactUpdate{Link: strp("")},
			wantName: "Marie Dupont",
		},
		{
			name:     "blank name is rejected",
			in:       ContactUpdate{Name: strp("   ")},
			wantName: "Marie Dupont",
		},
	}
	for _, tc := range tests {
		updated, err := UpdateOfferContact(ctx, sqlDB, offer.ID, first.ID, tc.in, now.Add(2*time.Minute))
		if tc.name == "blank name is rejected" {
			if !errors.Is(err, ErrContactNameRequired) {
				t.Errorf("%s: err = %v, want ErrContactNameRequired", tc.name, err)
			}
			updated, err = GetOfferContact(ctx, sqlDB, offer.ID, first.ID)
			if err != nil {
				t.Fatal(err)
			}
		} else if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if updated.Name != tc.wantName {
			t.Errorf("%s: name = %q, want %q", tc.name, updated.Name, tc.wantName)
		}
		if !equalPtr(updated.Role, tc.wantRole) || !equalPtr(updated.Link, tc.wantLink) {
			t.Errorf("%s: role/link = %v/%v, want %v/%v", tc.name, updated.Role, updated.Link, tc.wantRole, tc.wantLink)
		}
		if updated.CreatedAt != first.CreatedAt {
			t.Errorf("%s: created_at changed to %v", tc.name, updated.CreatedAt)
		}
	}

	list, err := ListOfferContacts(ctx, sqlDB, offer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != first.ID || list[1].ID != second.ID {
		t.Errorf("contact order changed: %+v", list)
	}

	if _, err := UpdateOfferContact(ctx, sqlDB, offer.ID, second.ID, ContactUpdate{Name: strp("Jean")}, now); err != nil {
		t.Errorf("update of the other contact: %v", err)
	}
	// A contact of a different offer is unknown to this one.
	other := seedContactOffer(t, sqlDB)
	foreign, err := CreateOfferContact(ctx, sqlDB, other.ID, ContactInput{Name: "Foreign"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateOfferContact(ctx, sqlDB, offer.ID, foreign.ID, ContactUpdate{Name: strp("Nope")}, now); !errors.Is(err, ErrNotFound) {
		t.Errorf("foreign update err = %v, want ErrNotFound", err)
	}
	if _, err := GetOfferContact(ctx, sqlDB, offer.ID, foreign.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("foreign get err = %v, want ErrNotFound", err)
	}
}

func TestOfferContactsDeleteAndCascade(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	offer := seedContactOffer(t, sqlDB)
	contact, err := CreateOfferContact(ctx, sqlDB, offer.ID, ContactInput{Name: "Marie"}, now)
	if err != nil {
		t.Fatal(err)
	}

	if err := DeleteOfferContact(ctx, sqlDB, offer.ID, contact.ID); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, sqlDB, `SELECT COUNT(*) FROM offer_contacts WHERE offer_id = ?`, offer.ID); n != 0 {
		t.Errorf("contacts after delete = %d, want 0", n)
	}
	if err := DeleteOfferContact(ctx, sqlDB, offer.ID, contact.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second delete err = %v, want ErrNotFound", err)
	}

	other := seedContactOffer(t, sqlDB)
	foreign, err := CreateOfferContact(ctx, sqlDB, other.ID, ContactInput{Name: "Foreign"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := DeleteOfferContact(ctx, sqlDB, offer.ID, foreign.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("foreign delete err = %v, want ErrNotFound", err)
	}
	if n := countRows(t, sqlDB, `SELECT COUNT(*) FROM offer_contacts WHERE id = ?`, foreign.ID); n != 1 {
		t.Error("foreign delete removed the row")
	}

	kept, err := CreateOfferContact(ctx, sqlDB, offer.ID, ContactInput{Name: "Kept"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx, `DELETE FROM job_offers WHERE id = ?`, offer.ID); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, sqlDB, `SELECT COUNT(*) FROM offer_contacts WHERE id = ?`, kept.ID); n != 0 {
		t.Error("deleting the offer did not cascade to its contacts")
	}
}

func equalPtr(a, b *string) bool {
	switch {
	case a == nil && b == nil:
		return true
	case a == nil || b == nil:
		return false
	}
	return *a == *b
}
