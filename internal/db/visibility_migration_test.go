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

func hiddenColumn(t *testing.T, sqlDB *sql.DB, offerID int64) sql.NullString {
	t.Helper()
	var hidden sql.NullString
	if err := sqlDB.QueryRow(
		`SELECT hidden_at FROM job_offers WHERE id = ?`, offerID).Scan(&hidden); err != nil {
		t.Fatalf("read hidden_at: %v", err)
	}
	return hidden
}

func TestMigrationAddsOfferVisibilityFresh(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	company, err := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	offer, err := InsertOffer(ctx, sqlDB, model.JobOffer{
		CompanyID: &company.ID, Title: "SRE", TitleNormalized: "sre", Fingerprint: "fresh",
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if got := hiddenColumn(t, sqlDB, offer.ID); got.Valid {
		t.Errorf("new offer hidden_at = %v, want NULL", got.String)
	}
}

// TestMigrationAddsOfferVisibility upgrades a pre-0022 database and proves
// that existing rows survive visible.
func TestMigrationAddsOfferVisibility(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "visibility.db")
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
		if e.IsDir() || e.Name() >= "0022_" {
			continue
		}
		body, err := migrations.FS.ReadFile(e.Name())
		if err != nil {
			t.Fatal(err)
		}
		base[e.Name()] = &fstest.MapFile{Data: body}
	}
	if err := Migrate(ctx, sqlDB, base); err != nil {
		t.Fatalf("apply pre-0022 migrations: %v", err)
	}
	var before int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('job_offers') WHERE name = 'hidden_at'`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if before != 0 {
		t.Fatalf("hidden_at exists before 0022")
	}

	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	company, err := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	offer, err := InsertOffer(ctx, sqlDB, model.JobOffer{
		CompanyID: &company.ID, Title: "SRE", TitleNormalized: "sre", Fingerprint: "pre-0022",
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	if err := Migrate(ctx, sqlDB, migrations.FS); err != nil {
		t.Fatalf("upgrade with embedded migrations: %v", err)
	}
	var recorded int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM schema_migrations WHERE version = 22 AND name = 'offer_visibility'`).
		Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if recorded != 1 {
		t.Errorf("migration 0022 recorded %d times, want 1", recorded)
	}
	if got := hiddenColumn(t, sqlDB, offer.ID); got.Valid {
		t.Errorf("existing offer hidden_at = %v, want NULL", got.String)
	}
	got, err := GetOffer(ctx, sqlDB, offer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.HiddenAt != nil {
		t.Errorf("existing offer HiddenAt = %v, want nil", got.HiddenAt)
	}
}
