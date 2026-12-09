package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/stepbeta/jobwatch/internal/db"
)

func newRederivePolicyCmd(opts *rootOptions) *cobra.Command {
	var apply bool
	cmd := &cobra.Command{
		Use:   "rederive-policy",
		Short: "Re-derive stored remote policies (dry run unless --apply)",
		Long: "Re-run the fixed remote-policy detector over every offer's location and\n" +
			"description and report the transition counts. The first run is a dry run\n" +
			"and writes nothing; run again with --apply to store the changes. Take a\n" +
			"backup (`jobwatch backup <dest>`) first. The command is idempotent: a\n" +
			"second --apply reports no transitions.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			sqlDB, err := opts.open(ctx)
			if err != nil {
				return err
			}
			defer sqlDB.Close()

			res, err := db.RederiveRemotePolicies(ctx, sqlDB, apply)
			if err != nil {
				return fmt.Errorf("rederive-policy: %w", err)
			}
			if apply {
				fmt.Fprintf(cmd.OutOrStdout(), "applied: %d of %d offers changed\n", res.Changed, res.Offers)
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "dry run: %d offers, %d would change\n", res.Offers, res.Changed)
			}
			for _, t := range res.Transitions {
				fmt.Fprintf(cmd.OutOrStdout(), "  %s -> %s: %d\n", t.From, t.To, t.Count)
			}
			if res.Changed == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "no policy changes")
			} else if !apply {
				fmt.Fprintln(cmd.OutOrStdout(), "run again with --apply to write the changes")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&apply, "apply", false, "write the re-derived policies instead of only reporting them")
	return cmd
}
