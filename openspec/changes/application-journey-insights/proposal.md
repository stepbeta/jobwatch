# Proposal

## Why

The application lifecycle is recorded offer by offer (events plus the
`state_changes` history), so the user can read one application's path but
cannot see the shape of the whole search: how many applications reached
each stage, where they died, and how the pipeline moved over time. The
data needed is already stored; nothing aggregates it.

## What Changes

- Add a new read-only page, **Your journey**, reachable at `#/journey`.
- Add one read endpoint, `GET /api/stats/journey`, that returns the
  per-offer milestone sequence of the application cohort (offers that
  were applied to, plus inbound recruiter-driven applications) and never
  writes anything.
- Derive milestones at read time from existing rows: stage entries from
  `state_changes`, interview rounds from `interview` events, and the
  inbound entry from a contact-first `message_received` event. No
  migration, no new table, no backfill.
- Present two views of that one projection, switched by a segmented
  control and persisted in the URL:
  - **Flow**: a fixed-layout graph of stages and interview rounds, with
    edge width growing with the actual hops between nodes.
  - **Counts**: one bar per stage showing how many offers are in it now.
- Both views keep every node and bar present, greyed until the range
  contains a journey that reaches it, and both support a day-stepped
  playback (play, pause, replay, scrub, speed) that defaults to the
  finished picture.
- Filter the visualization by date: `from` selects the cohort (an offer
  is included only when its journey started on or after `from`), `to`
  caps the events drawn, and an explicit **All** option disables cohort
  filtering entirely. A short note states what the date filter excludes.
- Add **Your journey** to the sidebar between Interview prep and
  Settings, and add icons beside every sidebar entry.

Not in this change: duration statistics (median days per stage), any
new stored aggregate, writes of any kind, and any change to lifecycle
rules.

## Capabilities

### New Capabilities

- `application-journey`: the read-time milestone projection, its cohort
  and date-range semantics, and the two visualizations derived from it
  (flow map and current-stage counts) including node presence, greying
  and playback.

### Modified Capabilities

- `web-ui-shell`: the persistent navigation shell gains a **Your journey**
  entry between Interview prep and Settings and an icon beside every
  sidebar label, and the document title covers the new route.

## Impact

- New: `internal/db/journey.go` (projection queries), `internal/api/stats.go`
  (`GET /api/stats/journey`), `web/src/pages/JourneyPage.tsx` and its
  view components.
- Modified: `internal/api/api.go` (route), `web/src/App.tsx`,
  `web/src/router.ts`, `web/src/title.ts`, `web/src/components/Shell.tsx`,
  `web/src/components/icons.tsx`, `web/src/styles.css`,
  `web/src/types.ts`, `web/src/api.ts`.
- Docs: `docs/API.md`, `docs/ARCHITECTURE.md`, `docs/DATA-MODEL.md` (a
  note that milestones are derived, no schema change), `docs/SPEC.md`
  pointer, `README.md`, `CHANGELOG.md`, `docs/MILESTONES.md`.
- No new dependencies: charts are hand-written SVG over the existing CSS
  variables.
