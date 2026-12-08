package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func newVacuumCmd(opts *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "vacuum",
		Short: "Rewrite the database file to reclaim free pages (stop serve first)",
		Long: "Run SQLite VACUUM to rebuild the database file and reclaim the pages freed by\n" +
			"dropped tables. VACUUM needs exclusive access: stop `jobwatch serve` and keep a\n" +
			"backup (`jobwatch backup <dest>`) before running it.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			before, err := databaseFileSize(opts.dbPath)
			if err != nil {
				return fmt.Errorf("vacuum: %w", err)
			}
			sqlDB, err := opts.open(ctx)
			if err != nil {
				return err
			}
			defer sqlDB.Close()
			if _, err := sqlDB.ExecContext(ctx, "VACUUM"); err != nil {
				if isBusyError(err) {
					return fmt.Errorf("vacuum: database is busy; stop `jobwatch serve` and retry: %w", err)
				}
				return fmt.Errorf("vacuum: %w", err)
			}
			after, err := databaseFileSize(opts.dbPath)
			if err != nil {
				return fmt.Errorf("vacuum: %w", err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "vacuum: %s -> %s\n", humanBytes(before), humanBytes(after))
			if after < before {
				fmt.Fprintf(cmd.OutOrStdout(), "reclaimed %s\n", humanBytes(before-after))
			}
			return nil
		},
	}
}

// databaseFileSize returns the on-disk size of the database file.
func databaseFileSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, fmt.Errorf("database %s: %w", path, err)
	}
	return info.Size(), nil
}

// isBusyError reports whether err is SQLite's lock/busy failure, which
// means another process (typically `jobwatch serve`) holds the database.
func isBusyError(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "database is locked") ||
		strings.Contains(msg, "database table is locked") ||
		strings.Contains(msg, "database is busy")
}

// humanBytes formats a byte count with one decimal and a binary unit.
func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}
