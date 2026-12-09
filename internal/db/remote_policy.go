package db

import (
	"context"
	"database/sql"
	"fmt"
	"sort"

	"github.com/stepbeta/jobwatch/internal/classify"
	"github.com/stepbeta/jobwatch/internal/model"
)

// PolicyTransition is one old -> new remote-policy change and how many
// offers it covers.
type PolicyTransition struct {
	From  model.RemotePolicy
	To    model.RemotePolicy
	Count int
}

// PolicyRederiveResult reports a remote-policy re-derivation. Transitions
// is empty when every stored policy already matches the detector.
type PolicyRederiveResult struct {
	Offers      int
	Changed     int
	Transitions []PolicyTransition
}

// RederiveRemotePolicies re-runs the fixed remote-policy detector over
// every offer's location and description. A dry run (apply false) reads
// only and writes nothing. apply true writes only the differing rows, in
// one transaction, through SetOfferRemotePolicy so updated_at is not
// bumped. The operation is idempotent: a second apply finds no changes.
func RederiveRemotePolicies(ctx context.Context, sqlDB *sql.DB, apply bool) (PolicyRederiveResult, error) {
	if !apply {
		return rederiveRemotePolicies(ctx, sqlDB, false)
	}
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return PolicyRederiveResult{}, fmt.Errorf("begin remote-policy re-derive: %w", err)
	}
	defer tx.Rollback()
	res, err := rederiveRemotePolicies(ctx, tx, true)
	if err != nil {
		return PolicyRederiveResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return PolicyRederiveResult{}, fmt.Errorf("commit remote-policy re-derive: %w", err)
	}
	return res, nil
}

type policyChange struct {
	id     int64
	policy model.RemotePolicy
}

func rederiveRemotePolicies(ctx context.Context, q Querier, apply bool) (PolicyRederiveResult, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT id, location, raw_text, remote_policy FROM job_offers ORDER BY id`)
	if err != nil {
		return PolicyRederiveResult{}, fmt.Errorf("read offers for policy re-derive: %w", err)
	}
	var res PolicyRederiveResult
	counts := map[PolicyTransition]int{}
	var changes []policyChange
	for rows.Next() {
		var id int64
		var location, rawText, stored sql.NullString
		if err := rows.Scan(&id, &location, &rawText, &stored); err != nil {
			rows.Close()
			return PolicyRederiveResult{}, fmt.Errorf("scan offer for policy re-derive: %w", err)
		}
		res.Offers++
		from := model.RemotePolicy(stored.String)
		if from == "" {
			from = model.RemoteUnknown
		}
		to := classify.DeriveRemotePolicy(location.String, rawText.String)
		if from == to {
			continue
		}
		res.Changed++
		counts[PolicyTransition{From: from, To: to}]++
		changes = append(changes, policyChange{id: id, policy: to})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return PolicyRederiveResult{}, fmt.Errorf("read offers for policy re-derive: %w", err)
	}

	res.Transitions = make([]PolicyTransition, 0, len(counts))
	for t, n := range counts {
		t.Count = n
		res.Transitions = append(res.Transitions, t)
	}
	sort.Slice(res.Transitions, func(i, j int) bool {
		a, b := res.Transitions[i], res.Transitions[j]
		if a.From != b.From {
			return a.From < b.From
		}
		return a.To < b.To
	})

	if apply {
		for _, change := range changes {
			if err := SetOfferRemotePolicy(ctx, q, change.id, change.policy); err != nil {
				return PolicyRederiveResult{}, err
			}
		}
	}
	return res, nil
}
