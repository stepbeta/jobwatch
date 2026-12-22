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

- Replace both views with one **story view**: a node-and-link Sankey that
  starts from the cohort (`Applications`) and narrows stage by stage
  (`Interview 1..N`, then `Offer`), with the outcomes that stopped at a
  stage in the column after it (`Rejected`, `Ghosted`, `Waiting`, and the
  closed `Accepted` / `Turned down`). The applied stage is the cohort's
  entry state.
- Draw one ribbon per application, with equal thickness and a node height
  proportional to the number of applications it holds. A link takes the
  colour of the node it leaves and a sink link the sink's colour, reusing the
  existing per-state palette.
- Peel deaths into **Rejected** (every negative except a ghosting) and
  **Ghosted** (a `ghosted` event), classified from the terminal milestone's
  existing `cause`.
- Draw applications with no outcome as an **open waiting node** ("silent N
  days"), not as a closed sink. Zero-count nodes (`Offer`, `Accepted`,
  `Turned down`) stay present and greyed.
- Print a count on every node and in the totals gutter, so the picture is
  readable without hover.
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
- Keep the read-time projection and `GET /api/stats/journey`: the one backend
  change is that a round scheduled after `to` no longer pulls the interview
  stage entry out of the range. No schema change, no stored aggregate, no new
  dependency.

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
