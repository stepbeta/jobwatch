# Design

## Context

See `proposal.md` - Why. Application state is written today in four places
with no audit trail:

- `db.UpdateOfferFields` (manual `PATCH`) sets the column and `saved_at`.
- `db.InsertEventWithTransition` applies the `cv_sent`/`rejected`/`ghosted`
  transition inside the event transaction.
- `db.GhostDisappearedOffer` sets a ghosted offer negative during a scan.
- `db.MergeOffers` carries the absorbed offer's state onto the kept offer.

`ListOffers` already computes `last_event_at` per row, and `GET
/api/offers/{id}` already assembles events, notes, snapshots and attachments.
Migrations are plain SQL files; there is precedent for a Go one-time operation
(`reattribute`) but none for a startup backfill. Settings currently consist of
the search profile only.

## Goals / Non-Goals

**Goals:**

- One authoritative, append-only history of application-stage transitions.
- A truthful "current stage started at" value for staleness.
- Configurable, testable age rules that do not depend on the browser clock.
- No change to the event vocabulary or to which events transition state.
- Dashboard counts that stay correct when the visible list is truncated.

**Non-Goals:**

- Recomputing history when an event is edited or deleted (the past is history).
- Enforcing a transition graph for manual changes.
- Notifications, scheduled scans or email.
- Company-level or cross-offer application views.
- Changing how `saved_at` or the saved state work.

## Decisions

### History is a table, not a recomputation from events

A `state_changes` row is written wherever the state actually changes. Deriving
history from events alone cannot represent manual corrections, ghosting (which
has an event but a different effective time) or merge adoption, and the spec
explicitly says event edits do not recompute state. The history is therefore
append-only and independent of the events timeline.

Alternatives considered: replaying events on every read (loses manual changes,
diverges from the stored state); storing a JSON array on the offer (rewrites the
whole document, hard to query).

### Two times: effective and recorded

Each row stores `occurred_at` (when the transition took effect) and
`recorded_at` (when the application wrote it). Event-driven rows use the event's
occurrence time as effective time and the write time as recorded time; ghosting
uses the offer's last-seen time; manual changes use now for both; backfilled
rows use the event time or, for reconciliation, the offer's last update time.

This answers both "how long in this stage" and "when did I record it". A
backdated event can therefore appear earlier than the previous history entry;
the timeline sorts by `occurred_at, id` and shows the recorded time when the two
differ.

### `state_changed_at` is denormalized on the offer

`job_offers.state_changed_at` is written in the same transaction as the history
row. It lets staleness and list badges read one row per offer instead of
joining the history for every list item. A single helper writes both the column
and the history row, so the paths cannot drift.

Alternatives considered: a correlated subquery on `state_changes` (correct but
repeated for 4k rows); computing only at read time (same join).

### Every transition path uses the same helper

Manual edits, event transitions and scan ghosting call one
`recordStateChange` helper inside their existing transaction. A write whose
`from` equals `to` records nothing. A merge that adopts the absorbed state
moves that offer's history and copies its entry time in the same transaction,
so it needs no synthetic row. This keeps the history exactly in step with the
column.

### Backfill once, then append

After migration 0020 the first `db.Open` runs a one-time backfill when
`state_changes` is empty: for each offer, replay `cv_sent`, `rejected` and
`ghosted` in occurrence order using the existing `NextApplicationState` rule,
starting from `saved` when the offer is currently saved with `saved_at`, else
`none`. If the derived state differs from the stored state, append one row at
`updated_at` with source `migration`. Set `state_changed_at` from the last row,
from `saved_at` for an untouched saved offer, or leave it NULL for `none`.

The whole backfill is one transaction and is idempotent: a second open sees a
non-empty table and does nothing. The reconciliation row is deliberately labelled
rather than pretending to know the real transition time.

### Rules are a small typed table, not a settings blob

`application_age_rules` has one row per state: `clock` (`state` or `activity`),
`warn_after_days` and `stale_after_days`, with zero meaning off. Typed columns
give validation and a readable API, unlike a JSON settings row. The migration
seeds applied 14/30 (state), interview 7/14 (activity), offer 5/10 (state), and
disabled rows for saved and terminal states. The API exposes
`GET/PUT /api/settings/application-age` and validates thresholds are
non-negative and warn ≤ stale.

### Staleness is computed in Go, once per request

The offer JSON gains `staleness` (`level`, `days`, `clock`). The list loads the
rules once and computes per row:

- `state` clock: anchor is `state_changed_at`.
- `activity` clock: anchor is the later of `state_changed_at` and
  `last_event_at`, so entering a state starts the clock even when the last event
  is older.
- A missing rule, a zero threshold or a terminal state yields `ok`.

Age is a 24-hour duration in days; no calendar or timezone arithmetic is
involved. The detail payload uses the same helper.

### Badges reuse the state-pill styling

One `StalenessBadge` component renders amber for warn and red for stale, with a
tooltip naming the clock and the age ("Applied for 23 days", "No activity for
9 days"). It is added to the offers table, the dashboard Applications table and
the offer header; `ok` renders nothing.

### Settings gets a Tracking tab

`TabID` gains `tracking`, persisted in the Settings URL like the existing tabs.
The tab loads the rules, edits all eight states in a compact table (saved,
none and the terminal states are seeded off but remain editable) and saves
with one PUT. The profile editor's "one Save applies the whole profile"
behavior is unchanged; the Tracking tab saves its own rules.

### Dashboard counts use two count-only requests

The dashboard already requests applications with `has_application=true`. To
show "8 of 20" without loading every row, it also requests:

- `has_application=true&limit=1` for the total.
- `has_application=true&application_state=negative&limit=1` for the closed
  count.

Both hit the fast SQL path and return `total`. The toggle label uses them
whether hiding is on or off.

### Merge moves history and adopts its timestamp

`MergeOffers` updates `state_changes.offer_id` to the kept offer in the existing
transaction. `updateMergedOffer` already decides which state wins; when the kept
offer adopts the absorbed state, it adopts that offer's `state_changed_at` too.
No synthetic merge row is added: the moved history explains how the adopted
state was reached. A split creates a `none` offer with no history.

## Risks / Trade-offs

- **Backfill is approximate.** Manual changes made before the migration have no
  real timestamp. Mitigation: one clearly labelled reconciliation row at
  `updated_at`, never a fabricated event date.
- **A missed write path makes the column drift.** Mitigation: one helper, and
  tests for manual, event, ghost, merge and no-op writes.
- **Backdated events can order oddly.** Mitigation: sort by effective time and
  show the recorded time; this reflects what the user entered.
- **Rules can hide a real problem.** An aggressive threshold shows noise; a
  disabled one shows nothing. Mitigation: sensible defaults, editable per state,
  and zero means off.
- **Two extra dashboard requests.** They are count-only with `limit=1` and no
  scoring work; the cost is negligible next to the offer list request.
- **`state_changed_at` for old offers is only as good as the backfill.**
  Mitigation: it is documented as the stage entry time derived from the last
  known transition.

## Migration Plan

`0020_application_timeline.sql` adds `job_offers.state_changed_at`, creates
`state_changes` and `application_age_rules`, seeds the rules, and adds the
history index. Take a `jobwatch backup jobwatch.db.<timestamp>.bkp` of the live
database before the first open that applies it; `BackupBeforeMigrate` then
writes a validated pre-migration copy. The Go backfill runs in that same first
`Open` and commits in one transaction, so the backup is the restore point for
both the schema and the historical rows. Rollback is a code revert; the new
tables and column are additive and inert, and `state_changed_at` can be ignored
by the previous binary.
