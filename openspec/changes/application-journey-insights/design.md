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

**The chain decides the order, the clock only decorates it.** A backdated
`cv_sent` recorded after a save produces rows whose effective times are
inverted relative to the state chain (both live cases: `none → saved` at
14:57 then `saved → applied` backdated to 14:35). Sorting blindly by
`occurred_at` then ends such a journey on the stage it left, and the
counts view files an applied offer under `Saved`. Rules:

- the entrance is the origin state of the journey's first transition
  (any of the eight states, `None` when nothing was recorded), so the
  first step always connects;
- a stage transition is accepted only when its starting state equals the
  stage the journey currently holds; otherwise it is skipped as out of
  effective order.

The effective time of every accepted milestone is still the stored
`occurred_at`, so backdating keeps working; only the sequence is taken
from the chain.

Two consequences of the `to` cutoff belong here so they are not later
"fixed":

- An offer whose first round is scheduled in the future has its
  transition recorded at the record time. Cut at `to = now`, its journey
  ends at the previous stage, so the counts view shows it under `Applied`
  while the offer page still shows the `interview` pill. The map describes
  realised milestones, not the stored stage, and that difference is
  intentional.
- Round numbers are assigned before the cut, so a cut can leave a hole
  (rounds 1 and 3 in range, round 2 in the future). The node set is
  `Interview 1..N` with `N` taken from the highest round, and the missing
  rung renders greyed like any other unreached node.

### 3. Inbound is an entrance, not a state

An offer is treated as inbound when its journey holds no `applied`
milestone **and** a contact event (`message_received`) precedes its first
application milestone. Its journey is prefixed with an `Inbound` entrance
milestone that carries the first milestone's effective time and renders
as a smaller node. Offers whose journey does start at `applied` keep
`None` as their entrance.

Requiring the contact event rather than inferring it from "no applied
stage" keeps the label honest: a saved offer that the user moved straight
to interview by hand has no contact and keeps its `Saved` entrance, while
a contact-first offer that dies before any interview renders as
`Inbound → Negative` instead of pretending the user applied.

Observed cases at the time of writing: four contact-first offers. Two were
interviewed and rejected without a recorded `applied` stage and render
`Inbound → Interview 1 → Negative`; two were saved after the contact and
render `Inbound → Saved → Interview 1 → Interview 2`. No inbound
rejection without an interview exists yet.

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

### 5. Days are local days, on both sides of the wire

Timestamps are stored in UTC but every date in the UI is rendered in
local time. The client therefore assigns each milestone to its local
calendar day. This keeps the animation's date label consistent with the
timestamps printed elsewhere, at the cost of a day boundary that is not
midnight UTC — which is the behaviour the user actually perceives.

The endpoint applies the same rule to the range it receives: `from`
means the start of that day and `to` the end of that day **in the
server's local zone**, not UTC midnight. The server runs on the user's
machine, so its zone is the browser's zone; cutting at UTC midnight would
push milestones between 00:00 and 02:00 local onto the wrong side of the
boundary and make the map disagree with its own date label.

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
  normal themed colors from the per-state variables below.
- Bars in the counts view are HTML, not SVG, so labels wrap and the
  layout reflows on narrow screens.

Every state gets its own colour, defined once as a CSS custom property
per theme and consumed by nodes, edge strokes, bar fills and labels. The
rounds share the interview colour; `Inbound` keeps the muted dashed
style. Distinct hues, not a lightness ramp, so the two pairs the old
rules conflated (`saved`/`interview`, `offer`/`accepted`) separate.

| state | light | dark | note |
|---|---|---|---|
| none | `#5b6472` | `#8b93a1` | cool slate, the quiet entrance |
| saved | `#7c3aed` | `#b79bff` | violet |
| applied | `#2563eb` | `#6b9bff` | the existing accent |
| interview | `#b26a00` | `#ffcf70` | amber, shared by every round |
| offer | `#0e8f8f` | `#55d6d6` | teal, clearly away from green |
| accepted | `#2e7d32` | `#86e08b` | leaf green |
| turned_down | `#8a7358` | `#c9ab8e` | warm stone |
| negative | `#b42318` | `#ff9a90` | red |

The state pills keep their current classes in this change; unifying them
on the same variables is a separate follow-up.

### 8. Bars are measured against the cohort, not the current maximum

The counts view scales every bar by the cohort size of the selected
range, not by the largest bar at the cursor. Normalizing to the current
maximum made `Negative` stretch to full width and flattened everything
else, so the chart could not show growth. With a fixed denominator a
bar's length is the share of the user's applications it holds, every bar
fills progressively during playback, and the denominator is the same
number the caption prints (`started of cohort`). Bars still share one
scale and every track keeps its full width.

### 9. Navigation and URL
Route `#/journey`, sidebar label `Your journey` placed between
`Interview prep` and `Settings`, title `Your journey — JobWatch`. Page
state is `?view=flow|counts&from=YYYY-MM-DD&to=YYYY-MM-DD`. Icons for
every sidebar entry are added to `icons.tsx` as decorative SVGs
(`aria-hidden`), so the accessible name stays the label text.

### 10. Accessible reading of both views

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
