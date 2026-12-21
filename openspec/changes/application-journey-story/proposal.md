# Proposal

## Why

The application lifecycle is already reconstructed from stored history, but
the two views built on it in this branch answer the wrong question. The flow
map aggregates hops between stages, so it shows which transitions happened,
not how many applications survived them; the counts histogram shows one
instant, not the search. Neither reads as the story the user wants: how many
applications entered, how many reached each round, where they died and what
is still waiting.

## What Changes

- Replace both views with one **story view**: a Sankey-like river with one
  band per application stage on the horizontal axis. The spine narrows stage
  by stage (`Applied`, `Interview 1..N`, `Offer`, then `Accepted` /
  `Turned down`), deaths peel off into three sinks, and the right edge is the
  range end.
- Draw one ribbon per application, with equal thickness and band thickness
  proportional to the number of applications it holds. Ribbons take the
  colour of the stage they enter, reusing the existing per-state palette.
- Peel deaths into **Rejected** (a `rejected` event), **Ghosted** (a
  `ghosted` event) and **Unrecorded** (a negative row with no rejection or
  ghosting event, written by a migration or a manual edit), classified from
  the terminal milestone's existing `cause`.
- Draw applications with no outcome as an **open waiting band** ending at
  the range end ("silent N days"), not as a closed sink. Zero-count tail
  bands (`Offer`, `Accepted`, `Turned down`) stay present and greyed.
- Print a count on every band, so the picture is readable without hover.
  Hover or keyboard focus highlights one ribbon, dims the rest and shows the
  company, title, applied date, each round date and the outcome date or
  silent days; clicking opens the offer.
- Ship the finished picture as the default and keep the existing day clock:
  it drives a reveal that discloses each ribbon up to its dated milestones
  over the fixed layout. Playback never re-lays out the chart and never
  skips a day with no events.
- **Remove** the flow map, the current-stage bars and their tests, the
  Flow/Counts tablist and the `view` URL parameter. This removes views that
  exist only on this branch and were never released.
- Keep unchanged: the read-time projection, `GET /api/stats/journey`, the
  `#/journey` route, the sidebar entry, the range semantics and the local-day
  bounds. No schema change, no stored aggregate, no new dependency.

Not in this change: duration statistics, any backend or endpoint change, a
condensed mode for very large cohorts, and the flow/counts views.

## Capabilities

### New Capabilities

- `application-journey`: the read-time milestone projection (cohort,
  ordering, rounds, inbound entrance), the single story view built from it
  (spine, sinks, waiting band, ribbons, band counts, focus detail, palette)
  and its clip-based playback.

### Modified Capabilities

- `web-ui-shell`: the persistent navigation shell gains a **Your journey**
  entry between Interview prep and Settings and a decorative icon beside
  every sidebar label.

## Impact

- New: `web/src/pages/journey/story.ts` (pure band/ribbon projection) and
  `web/src/pages/journey/JourneyStory.tsx` (SVG rendering).
- Modified: `web/src/pages/JourneyPage.tsx` (one view, no tablist, range and
  clock kept), `web/src/styles.css` (river styles; map/bar rules removed),
  `web/src/pages/journey/journeyColors.test.ts` (assert the river classes
  reuse the palette).
- Removed: `web/src/pages/journey/JourneyFlow.tsx`,
  `JourneyFlow.test.tsx`, `JourneyCounts.tsx`, `JourneyCounts.test.tsx`,
  `graph.ts`, `counts.ts`.
- Unchanged: `internal/db/journey.go`, `internal/api/stats.go`,
  `web/src/pages/journey/clock.ts`, `web/src/router.ts`, the route and the
  sidebar.
- Docs: `docs/ARCHITECTURE.md`, `docs/MILESTONES.md`, `CHANGELOG.md`,
  `README.md`. `docs/API.md` and `docs/DATA-MODEL.md` need no change because
  the endpoint and the projection stay as they are.
