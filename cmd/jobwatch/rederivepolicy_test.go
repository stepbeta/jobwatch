package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stepbeta/jobwatch/internal/db"
	"github.com/stepbeta/jobwatch/internal/model"
)

// TestCLIRederivePolicy checks the dry run, the --apply pass and
// idempotency through the Cobra command.
func TestCLIRederivePolicy(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "rederive.db")
	sqlDB, err := db.Open(ctx, path)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	company, err := db.CreateCompany(ctx, sqlDB, "Acme", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	title := "Site Reliability Engineer"
	location := "Remote - Europe"
	offer, err := db.InsertOffer(ctx, sqlDB, model.JobOffer{
		CompanyID:       &company.ID,
		Title:           title,
		TitleNormalized: model.NormalizeTitle(title),
		Location:        &location,
		Fingerprint:     model.Fingerprint(company.NameNormalized, model.NormalizeTitle(title), ""),
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx,
		`UPDATE job_offers SET remote_policy = 'hybrid' WHERE id = ?`, offer.ID); err != nil {
		t.Fatal(err)
	}

	policy := func() string {
		t.Helper()
		var p string
		if err := sqlDB.QueryRowContext(ctx,
			`SELECT remote_policy FROM job_offers WHERE id = ?`, offer.ID).Scan(&p); err != nil {
			t.Fatal(err)
		}
		return p
	}

	out, err := runCLI(t, path, "rederive-policy")
	if err != nil {
		t.Fatalf("dry run: %v (%s)", err, out)
	}
	for _, want := range []string{"dry run", "1 offers, 1 would change", "hybrid -> remote: 1", "--apply"} {
		if !strings.Contains(out, want) {
			t.Errorf("dry run output %q missing %q", out, want)
		}
	}
	if got := policy(); got != "hybrid" {
		t.Errorf("dry run wrote policy %q, want hybrid untouched", got)
	}

	out, err = runCLI(t, path, "rederive-policy", "--apply")
	if err != nil {
		t.Fatalf("apply: %v (%s)", err, out)
	}
	if !strings.Contains(out, "applied: 1 of 1 offers changed") {
		t.Errorf("apply output = %q", out)
	}
	if got := policy(); got != "remote" {
		t.Errorf("policy after apply = %q, want remote", got)
	}

	out, err = runCLI(t, path, "rederive-policy", "--apply")
	if err != nil {
		t.Fatalf("second apply: %v (%s)", err, out)
	}
	if !strings.Contains(out, "applied: 0 of 1 offers changed") || !strings.Contains(out, "no policy changes") {
		t.Errorf("second apply output = %q, want a no-op report", out)
	}
	sqlDB.Close()
}
