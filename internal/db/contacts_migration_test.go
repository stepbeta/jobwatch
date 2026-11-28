package db

import (
	"context"
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stepbeta/jobwatch/internal/model"
	"github.com/stepbeta/jobwatch/migrations"
)

const contactsTableSQL = `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'offer_contacts'`
const contactsIndexSQL = `SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'idx_offer_contacts_offer'`

func assertContactsSchema(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	if n := countRows(t, sqlDB, contactsTableSQL); n != 1 {
		t.Fatalf("offer_contacts table missing")
	}
	if n := countRows(t, sqlDB, contactsIndexSQL); n != 1 {
		t.Fatalf("idx_offer_contacts_offer index missing")
	}

	ctx := context.Background()
	now := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	company, err := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	offer := seedMergeOffer(t, sqlDB, company, "SRE", "")
	contact, err := CreateOfferContact(ctx, sqlDB, offer.ID, ContactInput{Name: "Marie"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx, `DELETE FROM job_offers WHERE id = ?`, offer.ID); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, sqlDB, `SELECT COUNT(*) FROM offer_contacts WHERE id = ?`, contact.ID); n != 0 {
		t.Errorf("offer delete did not cascade to contact %d", contact.ID)
	}
}

func TestMigrationAddsOfferContactsFresh(t *testing.T) {
	assertContactsSchema(t, openTest(t))
}

// TestMigrationAddsOfferContacts upgrades a database shaped like the live one
// before 0019: every existing row survives, the new table starts empty, and
// the upgraded database accepts the contact lifecycle.
func TestMigrationAddsOfferContacts(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "contacts.db")
	sqlDB, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	base := fstest.MapFS{}
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || e.Name() >= "0019_" {
			continue
		}
		body, err := migrations.FS.ReadFile(e.Name())
		if err != nil {
			t.Fatal(err)
		}
		base[e.Name()] = &fstest.MapFile{Data: body}
	}
	if err := Migrate(ctx, sqlDB, base); err != nil {
		t.Fatalf("apply pre-0019 migrations: %v", err)
	}
	if n := countRows(t, sqlDB, contactsTableSQL); n != 0 {
		t.Fatalf("offer_contacts exists before 0019")
	}

	now := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	company, err := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	offer, err := InsertOffer(ctx, sqlDB, model.JobOffer{
		CompanyID: &company.ID, Title: "SRE", TitleNormalized: "sre", Fingerprint: "pre-0019",
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := UpsertProvenance(ctx, sqlDB, offer.ID, nil, nil, "https://ex.com/1", now); err != nil {
		t.Fatal(err)
	}
	if _, err := InsertEvent(ctx, sqlDB, model.Event{
		OfferID: offer.ID, Type: model.EventCVSent, OccurredAt: now,
	}, now); err != nil {
		t.Fatal(err)
	}

	counts := func() map[string]int {
		out := map[string]int{}
		for _, q := range []struct{ name, query string }{
			{"offers", `SELECT COUNT(*) FROM job_offers`},
			{"events", `SELECT COUNT(*) FROM events`},
			{"provenance", `SELECT COUNT(*) FROM job_offer_provenance`},
			{"companies", `SELECT COUNT(*) FROM companies`},
		} {
			out[q.name] = countRows(t, sqlDB, q.query)
		}
		return out
	}
	before := counts()

	if err := Migrate(ctx, sqlDB, migrations.FS); err != nil {
		t.Fatalf("upgrade with embedded migrations: %v", err)
	}

	var recorded int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM schema_migrations WHERE version = 19 AND name = 'offer_contacts'`).
		Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if recorded != 1 {
		t.Errorf("migration 0019 recorded %d times, want 1", recorded)
	}

	after := counts()
	for name, want := range before {
		if after[name] != want {
			t.Errorf("%s rows = %d, want %d", name, after[name], want)
		}
	}
	if n := countRows(t, sqlDB, `SELECT COUNT(*) FROM offer_contacts`); n != 0 {
		t.Errorf("offer_contacts starts with %d rows, want 0", n)
	}
	if n := countRows(t, sqlDB, contactsIndexSQL); n != 1 {
		t.Errorf("idx_offer_contacts_offer index missing after 0019")
	}

	// The upgraded database accepts the full contact lifecycle.
	contact, err := CreateOfferContact(ctx, sqlDB, offer.ID, ContactInput{
		Name: "  Marie ", Role: strp("Recruiter"), Link: strp("mailto:marie@example.com"),
	}, now)
	if err != nil {
		t.Fatalf("create on upgraded database: %v", err)
	}
	if contact.Name != "Marie" || contact.Role == nil || *contact.Role != "Recruiter" {
		t.Errorf("created contact = %+v", contact)
	}
	if _, err := UpdateOfferContact(ctx, sqlDB, offer.ID, contact.ID, ContactUpdate{
		Role: strp("Hiring manager"),
	}, now.Add(time.Minute)); err != nil {
		t.Fatalf("update on upgraded database: %v", err)
	}
	if err := DeleteOfferContact(ctx, sqlDB, offer.ID, contact.ID); err != nil {
		t.Fatalf("delete on upgraded database: %v", err)
	}
	if n := countRows(t, sqlDB, `SELECT COUNT(*) FROM offer_contacts`); n != 0 {
		t.Errorf("contacts after delete = %d, want 0", n)
	}

	rows, err := sqlDB.QueryContext(ctx, `PRAGMA foreign_key_check`)
	if err != nil {
		t.Fatal(err)
	}
	if rows.Next() {
		rows.Close()
		t.Error("foreign_key_check reported a violation after migration")
	}
	rows.Close()
}
