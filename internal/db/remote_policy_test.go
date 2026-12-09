package db

import (
	"context"
	"testing"

	"github.com/stepbeta/jobwatch/internal/model"
)

// TestRederiveRemotePolicies checks the dry run, the apply pass and
// idempotency on a fixture database.
func TestRederiveRemotePolicies(t *testing.T) {
	ctx := context.Background()
	sqlDB := openTest(t)
	c := mustCompany(t, sqlDB, "Acme")

	set := func(title, location, description, stored string) int64 {
		t.Helper()
		o := mustOffer(t, sqlDB, c, title, location)
		if _, err := sqlDB.ExecContext(ctx,
			`UPDATE job_offers SET remote_policy = ?, raw_text = ? WHERE id = ?`,
			stored, nullStr(&description), o.ID); err != nil {
			t.Fatal(err)
		}
		return o.ID
	}
	remoteEurope := set("SRE", "Remote - Europe", "", "hybrid")
	onsiteBerlin := set("Platform Engineer", "Onsite - Berlin", "", "unknown")
	hybridParis := set("SRE", "Hybrid - Paris", "", "remote")
	unchanged := set("SRE", "Paris", "", "unknown")
	descriptionRemote := set("SRE", "Paris", "Fully remote within France.", "hybrid")

	policyOf := func(id int64) model.RemotePolicy {
		t.Helper()
		var p string
		if err := sqlDB.QueryRowContext(ctx,
			`SELECT remote_policy FROM job_offers WHERE id = ?`, id).Scan(&p); err != nil {
			t.Fatal(err)
		}
		return model.RemotePolicy(p)
	}

	// Dry run: reports the transitions and writes nothing.
	res, err := RederiveRemotePolicies(ctx, sqlDB, false)
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if res.Offers != 5 || res.Changed != 4 {
		t.Errorf("dry run offers/changed = %d/%d, want 5/4", res.Offers, res.Changed)
	}
	want := map[PolicyTransition]int{
		{From: model.RemoteHybrid, To: model.RemoteFull}:    2,
		{From: model.RemoteUnknown, To: model.RemoteOnsite}: 1,
		{From: model.RemoteFull, To: model.RemoteHybrid}:    1,
	}
	if len(res.Transitions) != len(want) {
		t.Fatalf("transitions = %+v, want %+v", res.Transitions, want)
	}
	for _, tr := range res.Transitions {
		if want[PolicyTransition{From: tr.From, To: tr.To}] != tr.Count {
			t.Errorf("transition %s -> %s count = %d, want %d",
				tr.From, tr.To, tr.Count, want[PolicyTransition{From: tr.From, To: tr.To}])
		}
	}
	for id, before := range map[int64]model.RemotePolicy{
		remoteEurope: model.RemoteHybrid, onsiteBerlin: model.RemoteUnknown,
		hybridParis: model.RemoteFull, unchanged: model.RemoteUnknown,
		descriptionRemote: model.RemoteHybrid,
	} {
		if got := policyOf(id); got != before {
			t.Errorf("dry run wrote offer %d policy %q, want %q untouched", id, got, before)
		}
	}

	// Apply stores only the differing rows.
	res, err = RederiveRemotePolicies(ctx, sqlDB, true)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if res.Changed != 4 {
		t.Errorf("apply changed = %d, want 4", res.Changed)
	}
	for id, after := range map[int64]model.RemotePolicy{
		remoteEurope: model.RemoteFull, onsiteBerlin: model.RemoteOnsite,
		hybridParis: model.RemoteHybrid, unchanged: model.RemoteUnknown,
		descriptionRemote: model.RemoteFull,
	} {
		if got := policyOf(id); got != after {
			t.Errorf("offer %d policy = %q, want %q", id, got, after)
		}
	}

	// A second apply is a no-op.
	res, err = RederiveRemotePolicies(ctx, sqlDB, true)
	if err != nil {
		t.Fatalf("second apply: %v", err)
	}
	if res.Offers != 5 || res.Changed != 0 || len(res.Transitions) != 0 {
		t.Errorf("second apply = %+v, want 5 offers and no transitions", res)
	}
}
