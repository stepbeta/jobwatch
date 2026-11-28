# Proposal

## Why

`job_offers.application_state` is a single column with no history. A manual
`PATCH` changes it silently, the timeline shows events but not stage
transitions, and nothing can answer "how long has this been in applied". That
also blocks staleness warnings, which need the instant a stage was entered. The
dashboard's "Hide closed applications" toggle also gives no sense of how much it
is hiding.

## What Changes

- Add an append-only `state_changes` table (from, to, occurred, recorded,
  source, optional event link) and a denormalized `job_offers.state_changed_at`.
- Record every real transition: manual state edits, event-driven transitions,
  scan ghosting and merge state adoption. A no-op write records nothing.
- Backfill history from existing events, plus one clearly labelled
  reconciliation row when the event-derived chain disagrees with the current
  state.
- Include `state_changes` in the offer detail and show a second, compact
  timeline with the duration spent in each stage; the events timeline is
  unchanged.
- Add per-state age rules (`application_age_rules`) with a clock of either time
  in state or time since last activity, and warn/stale day thresholds editable
  in a new Settings → Tracking tab:
  - applied: 14 / 30 days in state
  - interview: 7 / 14 days since last activity
  - offer: 5 / 10 days in state
  - saved and terminal states: off
- Compute a `staleness` level in the offer payload and show warning/stale
  badges in the offers list, the dashboard Applications table and the offer
  header.
- Show the closed count on the dashboard toggle: "Hide closed applications
  (8 of 20)".
- No change to which event types transition state, no automatic state
  correction, no notifications.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `application-lifecycle`: state transitions gain a separate history, staleness
  rules and badges, and the dashboard toggle reports the closed count.

## Impact

- `migrations/0020_application_timeline.sql`: `state_changes`,
  `application_age_rules`, `job_offers.state_changed_at`, seeded rules.
- `internal/db`: history writes in `UpdateOfferFields`,
  `InsertEventWithTransition`, `GhostDisappearedOffer` and `MergeOffers`; a
  one-time Go backfill; rules queries.
- `internal/api`: `state_changes` in the offer detail, `staleness` in offer
  JSON, `GET/PUT /api/settings/application-age`.
- `web/`: state-history panel, badges, Settings Tracking tab, dashboard count.
- Docs: `docs/DATA-MODEL.md`, `docs/API.md`, `docs/ARCHITECTURE.md`,
  `docs/USAGE.md`, `CHANGELOG.md`, `docs/MILESTONES.md`.
- No new dependency.
