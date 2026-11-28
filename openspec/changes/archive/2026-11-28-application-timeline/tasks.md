# Tasks

## 1. Schema and backfill

- [x] 1.1 Back up the live database with `jobwatch backup jobwatch.db.<timestamp>.bkp` before the first open that applies migration 0020 and runs the history backfill, and verify the copy passes its integrity check
- [x] 1.2 Add `migrations/0020_application_timeline.sql` with `job_offers.state_changed_at`, the `state_changes` table and index, and the seeded `application_age_rules`; verify the migration test asserts the column, tables and default rules
- [x] 1.3 Add the one-time Go backfill that replays events with `NextApplicationState`, writes reconciliation rows for unexplained states and sets `state_changed_at`; verify tests cover an event chain, a mismatch, a saved offer, an empty database and a second run that adds nothing

## 2. Write paths and history API

- [x] 2.1 Add one `recordStateChange` helper and call it from `UpdateOfferFields`, `InsertEventWithTransition`, `GhostDisappearedOffer` and `MergeOffers`; verify tests assert manual, event, scan, merge, no-op and aborted-transaction behavior, including the ghost time and the adopted merge timestamp
- [x] 2.2 Include `state_changes` in the offer detail and add a read endpoint, ordered by effective time; verify handler tests cover order, durations, a backdated row and an unknown offer
- [x] 2.3 Document the table and timestamps in `docs/DATA-MODEL.md`, the endpoint and payload in `docs/API.md`, and the write/backfill paths in `docs/ARCHITECTURE.md`; verify the documented paths match the router and schema

## 3. State timeline UI

- [x] 3.1 Add the state-history type and render a second timeline on the offer page with from → to, source, effective date and stage duration; verify component tests cover a multi-entry history, a backdated entry and an empty history
- [x] 3.2 Confirm the events timeline, notes and snapshots are unchanged and verify the existing offer page tests still pass

## 4. Age rules, settings and badges

- [x] 4.1 Add rules queries and `GET/PUT /api/settings/application-age`; verify tests cover the seeded defaults, a valid update, a negative threshold, warn greater than stale, an unknown state and a disabled rule
- [x] 4.2 Compute `staleness` on offer JSON from the configured clock, using the later of state entry and last event for the activity clock; verify tests cover applied 14/30, offer 5/10, recent activity resetting interview, a terminal state and a disabled rule
- [x] 4.3 Add the Tracking tab to Settings with per-state clock and thresholds and client-side validation; verify component tests cover load, edit, save, invalid input and a reload that restores the tab
- [x] 4.4 Add the staleness badge to the offers table, dashboard Applications table and offer header with a clock-aware tooltip; verify component tests cover warn, stale and ok, and that ok renders nothing
- [x] 4.5 Document the rules, defaults and badge meaning in `docs/USAGE.md` and `docs/API.md`; verify the documented defaults match the seeded rows

## 5. Dashboard closed count

- [x] 5.1 Fetch the application total and negative total with count-only requests and render "N of M" on the hide-closed toggle, using "hidden" while the toggle is on; verify tests cover off, on, zero applications and a truncated visible list

## 6. Close-out

- [x] 6.1 Run `go build ./...`, `go vet ./...`, `go test ./...` and `make test`; verify all pass
- [x] 6.2 Write the `CHANGELOG.md` Unreleased entry and update the `docs/MILESTONES.md` known-gaps table; verify `openspec validate application-timeline` passes

## Workflow follow-up

- Archive the change after review and sync `application-lifecycle` into `openspec/specs/`.
- Replace any matching `docs/SPEC.md` section with a pointer if one is not already a pointer.
