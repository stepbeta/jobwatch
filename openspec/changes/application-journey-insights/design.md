# Design

## Context

See `proposal.md` for motivation and the delta specs for the behavior
contract. The constraints that shape the implementation:

- The two inputs already exist and are append-only-ish reference data:
  `state_changes` (effective time, source, event link) and `events`
  (`cv_sent`, `interview`, `rejected`, `ghosted`, `message_received`, …).
  Neither records interview rounds: the application state has a single
  `interview` value and `from_state = to_state` writes no history row.
- The only existing read of rounds is `GROUP_CONCAT` of `interview`
  event dates in `internal/db/offers_query.go`, surfaced as
  `interview_count` / `interview_dates` and drawn by
  `InterviewCountBadge` as one tally bar per event.
- The database holds a large offer inventory and a small lifecycle
  (observation at the time of writing: 5,201 offers, 23 applications,
  49 state-change rows, 68 events). Any design that pulls the inventory
  into the page is wrong for this feature.
- The frontend has no chart or layout library and must keep none: the
  codebase draws inline SVG from `icons.tsx` with `currentColor`, and the
  theme comes from CSS custom properties.
- Page state lives in the URL through `replaceRouteQuery`
  (`web/src/router.ts`), the pattern the Dashboard already uses.
- Event edits and deletions are allowed and never rewrite history, so
  nothing derived from them may be stored.

## Goals / Non-Goals

**Goals:**

- One projection that both visualizations read, computed per request.
- Deterministic, testable Go logic for cohort, ordering, rounds and
  inbound detection.
- A page that is readable as a static picture and replayable day by day.
- No new dependency, no schema change, no write path.

**Non-Goals:**

- Duration statistics (median days per stage) — considered and dropped.
- Server-side aggregation or caching (cohort is tiny; a cache would go
  stale on event edits).
- Any change to lifecycle rules, `state_changes` writes or offer pages.

## Decisions

### 1. The milestone projection is a pure read-time function

`journey(offer)` walks the offer's events and `state_changes` rows merged
by `(occurred_at, id)` and emits an ordered list of milestones. It is
implemented as a Go function over rows loaded by one query per request
(two queries for the whole cohort, grouped in memory), not as a table, a
materialized view or a cached JSON column.

Alternatives rejected:

- **Stored `journey_milestones` table** — needs a migration, a backfill
  and invalidation hooks on every event edit, and it would duplicate
  truth the spec says must be derived.
- **Compute in SQL with window functions** — the round numbering and the
  episode dedupe would become unreadable SQL and untestable without a
  database, against the project rule that business logic ships with
  table-driven unit tests.

### 2. Stages from history, rounds from events

- A `state_changes` row emits a stage milestone at `occurred_at`.
- A transition whose target is `interview` emits nothing by itself; an
  `interview` event emits round `k` for the offer's `k`-th such event.
- `cv_sent` emits `applied`, `offer` emits `offer`, `rejected` and
  `ghosted` emit `negative`, `message_received` and `message_sent` emit
  nothing.
- Two adjacent milestones with the same stage collapse into the first.
- Cause (`rejected` / `ghosted` / manual) is carried for tooltips only
  and never changes the drawing.

This is why the mockup's "Interview 1..4" ladder is achievable at all,
and why an offer moved to interview by hand appears in round 1 instead
of disappearing.

### 3. Inbound is an entrance, not a state

An offer is treated as inbound when its journey has no `applied`
milestone and its first application milestone is an `interview` (the
contact came to the user). Its journey is prefixed with an `Inbound`
entrance milestone that has no timestamp of its own and renders as a
smaller node. Offers whose journey does start at `applied` keep `None`
as their entrance.

Observed cases at the time of writing: two offers that were contacted,
interviewed and rejected without a recorded `applied` stage. Without
this rule they would either vanish from the map or appear to spawn at
`Interview 1`.

### 4. The endpoint returns per-offer journeys, not aggregates

`GET /api/stats/journey?from=&to=` returns the cohort size and, per
offer, `id`, `title`, `company` and `milestones[]`. The frontend folds
them into per-day deltas and running counts.

Why not aggregate server-side: the playback needs the temporal
distribution at day granularity, the views need hover-to-highlight a
single journey, and the payload for a realistic cohort (tens of offers,
tens of milestones each) is a few kilobytes. Server-side aggregation
would either send a pre-bucketed series with no drill-down or require a
second endpoint.

Validation: dates are `YYYY-MM-DD`; a malformed value or `from > to`
returns `400 validation_failed`. `to` defaults to now, `from` defaults to
unset.

### 5. Day buckets are local days

Timestamps are stored in UTC but every date in the UI is rendered in
local time. The client therefore assigns each milestone to its local
calendar day. This keeps the animation's date label consistent with the
timestamps printed elsewhere, at the cost of a day boundary that is not
midnight UTC — which is the behaviour the user actually perceives.

### 6. One clock, two renderings

The page owns a single playback state: `{ day, playing, speed }`.
Switching views keeps it; changing the range or pressing Play resets it.
Playback advances one day per tick (default 1000 ms, speed 1×/2×/4×),
never skips a day with no transitions (the map simply does not change),
and stops at `to`. The static rendering is the same code path evaluated
at the final day, so "finished picture" and "end of playback" cannot
diverge.

### 7. Fixed SVG layout, hand-computed coordinates

Both views draw plain SVG. The map places nodes on a fixed ladder: the
bottom rung is `None → Saved → Applied`, the rounds stack upward,
`Negative` sits to the left as the sink and `Offer → Accepted /
Turned down` to the right. Node count, and therefore layout height, is
derived from the range's maximum round, so no layout engine is needed.

- Node `r = 22`, `Inbound` `r = 14` in a rounded box-less circle at the
  ladder's entry column, drawn with a dashed outline to read as "not a
  state".
- Edge width `2 + 6 * sqrt(count / maxCount)` so a single hop is visible
  and a heavy edge does not swamp the panel.
- Greyed = CSS class with the muted colour and reduced opacity; reached =
  normal themed colors from the existing state pill variables.
- Bars in the counts view are HTML, not SVG, so labels wrap and the
  layout reflows on narrow screens.

### 8. Navigation and URL

Route `#/journey`, sidebar label `Your journey` placed between
`Interview prep` and `Settings`, title `Your journey — JobWatch`. Page
state is `?view=flow|counts&from=YYYY-MM-DD&to=YYYY-MM-DD`. Icons for
every sidebar entry are added to `icons.tsx` as decorative SVGs
(`aria-hidden`), so the accessible name stays the label text.

### 9. Accessible reading of both views

The segmented control is a `tablist` with `aria-selected`. During
playback the current date is announced through a polite live region. A
short textual summary (cohort size, offers per stage at the cursor,
caption in the counts view) is present in the DOM so the page is usable
without reading the SVG.

## Risks / Trade-offs

- [Cohort too small to read] → the counts view states its denominator and
  the map greys unreached nodes; no percentage or trend claims are made.
- [Journeys are incomplete for offers recorded only by hand] → stages
  come from history, rounds from events, and a manual interview without
  events still shows as round 1; the map never invents a stage.
- [A long ladder (many rounds) makes the map tall] → height grows with
  the range's round count and the container scrolls vertically.
- [Day-by-day playback is slow for long ranges] → speed control and
  scrubber; autoplay is off, so nobody waits by default.
- [Payload grows with applications] → acceptable at single-user scale;
  if a cohort ever exceeds a few hundred offers, aggregation moves
  server-side behind the same endpoint shape.
- [Future-dated interview events] → excluded by the `to` cutoff, so a
  scheduled round does not appear before its date.

## Migration Plan

No schema change and no data rewrite: deploy the binary and the embedded
frontend together. Rollback is reverting the commit; no stored state is
affected because the feature never writes.
