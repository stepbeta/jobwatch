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

// TestMigrationBackfillsSourceCompany upgrades a pre-0021 database and checks
// the conservative, idempotent company backfill: one company is declared,
// several companies, no offers and an existing declaration are left alone,
// and every other config key survives.
func TestMigrationBackfillsSourceCompany(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "source-company.db")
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
		if e.IsDir() || e.Name() >= "0021_" {
			continue
		}
		body, err := migrations.FS.ReadFile(e.Name())
		if err != nil {
			t.Fatal(err)
		}
		base[e.Name()] = &fstest.MapFile{Data: body}
	}
	if err := Migrate(ctx, sqlDB, base); err != nil {
		t.Fatalf("apply pre-0021 migrations: %v", err)
	}

	now := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	eclipse, err := CreateCompany(ctx, sqlDB, "Eclipse Foundation", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	other, err := CreateCompany(ctx, sqlDB, "Other Employer", nil, now)
	if err != nil {
		t.Fatal(err)
	}

	seedSource := func(name, url, config string) model.Source {
		t.Helper()
		src, err := InsertSource(ctx, sqlDB, model.Source{
			Name: name, URL: url, Type: model.SourceGreenhouse, ConfigJSON: config, Enabled: true,
		}, now)
		if err != nil {
			t.Fatal(err)
		}
		return src
	}
	seedOffer := func(src model.Source, companyID *int64, title, url string) {
		t.Helper()
		offer, err := InsertOffer(ctx, sqlDB, model.JobOffer{
			CompanyID: companyID, Title: title, TitleNormalized: model.NormalizeTitle(title),
			Fingerprint: model.Fingerprint("", model.NormalizeTitle(title), url),
		}, now)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := UpsertProvenance(ctx, sqlDB, offer.ID, &src.ID, nil, url, now); err != nil {
			t.Fatal(err)
		}
	}

	one := seedSource("One employer", "https://boards.greenhouse.io/one-employer",
		`{"rate_limit_ms":5000}`)
	seedOffer(one, &eclipse.ID, "SRE", "https://ex.com/one/1")
	seedOffer(one, &eclipse.ID, "Platform Engineer", "https://ex.com/one/2")
	// An incomplete offer has no company and must not count as a second one.
	seedOffer(one, nil, "", "https://ex.com/one/incomplete")

	several := seedSource("Several employers", "https://boards.greenhouse.io/several-employers", `{}`)
	seedOffer(several, &eclipse.ID, "SRE", "https://ex.com/several/1")
	seedOffer(several, &other.ID, "Platform Engineer", "https://ex.com/several/2")

	empty := seedSource("No offers", "https://boards.greenhouse.io/no-offers", `{}`)

	declared := seedSource("Declared company", "https://boards.greenhouse.io/declared-company",
		`{"company":"Existing Co"}`)
	seedOffer(declared, &eclipse.ID, "SRE", "https://ex.com/declared/1")

	if err := Migrate(ctx, sqlDB, migrations.FS); err != nil {
		t.Fatalf("upgrade with embedded migrations: %v", err)
	}

	var recorded int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM schema_migrations WHERE version = 21 AND name = 'backfill_source_company'`).
		Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if recorded != 1 {
		t.Errorf("migration 0021 recorded %d times, want 1", recorded)
	}

	configOf := func(id int64) string {
		t.Helper()
		var cfg string
		if err := sqlDB.QueryRowContext(ctx,
			`SELECT config_json FROM sources WHERE id = ?`, id).Scan(&cfg); err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	companyOf := func(id int64) sql.NullString {
		t.Helper()
		var name sql.NullString
		if err := sqlDB.QueryRowContext(ctx,
			`SELECT json_extract(config_json, '$.company') FROM sources WHERE id = ?`, id).Scan(&name); err != nil {
			t.Fatal(err)
		}
		return name
	}

	if got := companyOf(one.ID); !got.Valid || got.String != "Eclipse Foundation" {
		t.Errorf("one-company source company = %v, want Eclipse Foundation", got)
	}
	var rateLimit int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT json_extract(config_json, '$.rate_limit_ms') FROM sources WHERE id = ?`, one.ID).
		Scan(&rateLimit); err != nil {
		t.Fatal(err)
	}
	if rateLimit != 5000 {
		t.Errorf("rate_limit_ms = %d, want 5000 preserved", rateLimit)
	}
	if got := companyOf(several.ID); got.Valid {
		t.Errorf("multi-company source gained company %q", got.String)
	}
	if got := companyOf(empty.ID); got.Valid {
		t.Errorf("no-offer source gained company %q", got.String)
	}
	if got := companyOf(declared.ID); !got.Valid || got.String != "Existing Co" {
		t.Errorf("declared source company = %v, want Existing Co", got)
	}

	// Re-applying the SQL directly is a no-op, including the already filled row.
	body, err := migrations.FS.ReadFile("0021_backfill_source_company.sql")
	if err != nil {
		t.Fatal(err)
	}
	before := map[int64]string{one.ID: configOf(one.ID), several.ID: configOf(several.ID),
		empty.ID: configOf(empty.ID), declared.ID: configOf(declared.ID)}
	if _, err := sqlDB.ExecContext(ctx, string(body)); err != nil {
		t.Fatalf("second migration run: %v", err)
	}
	for id, want := range before {
		if got := configOf(id); got != want {
			t.Errorf("second run changed source %d config: %s -> %s", id, want, got)
		}
	}
}
