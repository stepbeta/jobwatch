package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stepbeta/jobwatch/internal/db"
)

func TestCLIVacuumReclaimsSpace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vacuum.db")
	ctx := context.Background()
	sqlDB, err := db.Open(ctx, path)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	// Fill the file, then free the pages so VACUUM has something to reclaim.
	if _, err := sqlDB.ExecContext(ctx,
		`CREATE TABLE filler (id INTEGER PRIMARY KEY, body TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx,
		`INSERT INTO filler(body)
		 SELECT hex(randomblob(1000)) FROM (
		   WITH RECURSIVE n(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM n WHERE x < 2000)
		   SELECT x FROM n
		 )`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx, `DELETE FROM filler`); err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}

	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, path, "vacuum")
	if err != nil {
		t.Fatalf("vacuum: %v (%s)", err, out)
	}
	if !strings.Contains(out, "vacuum:") || !strings.Contains(out, "->") {
		t.Errorf("vacuum output = %q, want a before -> after report", out)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if after.Size() >= before.Size() {
		t.Errorf("file size %d -> %d, want a shrink", before.Size(), after.Size())
	}
	if err := db.ValidateBackup(ctx, path); err != nil {
		t.Errorf("database invalid after vacuum: %v", err)
	}
}
