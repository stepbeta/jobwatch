# Design

## Context

See `proposal.md` for motivation and the delta specs for the behavior
contract. The constraints that shape the implementation:

- The projection, `GET /api/stats/journey`, the `#/journey` route, the
  sidebar entry, the palette and the day clock already exist on this
  branch and stay. `internal/db/journey.go` and `internal/api/stats.go`
  are not touched.
- Milestones arrive per offer as `{at, kind, round?, cause?}`. `cause`
  already separates the three sinks: `rejected` and `ghosted` are event
  causes, every other value is a state-change source (`manual`, `scan`,
  `merge`, `migration`). No endpoint change is needed.
- The local database at the time of writing holds 23 applications:
  19 reached `applied`, 4 entered inbound at round 1, 9 reached round 1,
  4 reached round 2, none reached `offer`; 17 ended negative (12 rejected,
  2 ghosted, 3 unrecorded) and 6 are waiting. That is the reference
  picture the layout is designed against.
- The frontend keeps no chart library. The existing views draw inline SVG
  with `currentColor` and CSS custom properties; this view does the same.
- The page state lives in the URL via `replaceRouteQuery`. The clock is
  owned by `JourneyPage` and must keep working; the story view is its only
  consumer now.
- A fixed layout with a day cursor means band widths and coordinates
  cannot depend on the cursor. Counts printed on bands are the range's
  counts; playback only discloses ribbons.

## Goals / Non-Goals

**Goals:**

- One pure, testable projection from the endpoint payload to columns,
  bands, ribbons and their coordinates.
- A picture that reads without interaction: every band carries its count.
- A clip-based reveal over the fixed layout, so the static picture and the
  end of playback are the same code path.
- Deletion of the map, the bars and their modules/tests without losing the
  palette, the clock, the route or the projection.

**Non-Goals:**

- Duration statistics, server-side aggregation, a schema change or a new
  dependency.
- Drawing `None` or `Saved` as stages; only `Inbound` is drawn, as an inlet.
- A condensed mode for very large cohorts (scroll is the answer here).
- Archiving workflow; that happens after implementation.

## Decisions

### 1. Stage nodes, with the outcomes in the column after them

The view is a left-to-right node-and-link Sankey:

```
col 1         col 2                 col 3             col 4
Applied 19    Interview 1 9         Interview 2 4     Offer 0
              Waiting 3             Waiting 2         Waiting 1
              Rejected 9            Rejected 1        Rejected 2
              Unrecorded 2          Ghosted 1         Ghosted 1
                                    Unrecorded 1
```

- Each column holds the next stage node on top and, below it, one node per
  outcome that stopped at the previous stage.
- A node's height is the number of applications it holds; a node nobody
  holds stays as a short dashed lane and prints 0.
- A link joins two nodes in adjacent columns. It is one contiguous bundle at
  both ends, so the applications that make the same move stay together.
- The gutter prints the cohort's outcome totals, zero included: the columns
  fragment a sink by the stage it died at, the gutter always reads the whole
  story.

Alternatives rejected:

- **Date on the horizontal axis.** It would show throughput, not
  conversion, and would not produce the stage-by-stage narrowing the
  story is about.
- **One shared sink column at the right edge.** It forced every early death
  to cross the survivors and produced a web of intersections; the outcomes
  belong in the column after the stage they stopped at.
- **Keeping the map or the bars as a second view.** The proposal removes
  them.

### 2. One global order: by outcome, then depth, then date, then id

Each application is assigned a slot from a single ordering: outcome group
(`accepted`, `turned_down`, `waiting`, `rejected`, `ghosted`, `unrecorded`),
the deepest stage it reached (deepest first), the first stop's time, then
the offer id.

The order inside a link is this order. Links leaving a node are stacked by
the target node's position and links entering a node by the source node's
position, so every node's links are contiguous and no link crosses another.
A ribbon that skips a column simply has no node there; the column's count is
unaffected.

### 3. Sinks are chosen from the terminal milestone's cause

For each journey, take the last milestone:

- `negative` with cause `rejected` -> Rejected;
- `negative` with cause `ghosted` -> Ghosted;
- any other `negative` -> Unrecorded (migration, manual, scan, merge);
- `accepted` -> Accepted; `turned_down` -> Turned down;
- anything else -> Waiting.

The outcome node sits in the column after the last stage the journey
reached. A journey with no stage at all (a negative-only history, or an
inbound rejection before any interview) enters its outcome node directly
through the dashed inlet.

Two data consequences are intentional and documented, not fixed here:

- Offer 1621 closed through a `migration` row on 24 Nov; a later
  `rejected` event is collapsed by the adjacent-repeat rule, so its cause
  stays `migration` and it is Unrecorded. The sink describes the recorded
  closure, not a later confirmation.
- Offer 3005 is stored as `interview` but its round event is dated 2027;
  at `to = today` the cut leaves its `migration` negative as the last
  milestone, so it is Unrecorded. The view describes realised milestones,
  not the stored stage.

Alternative rejected: classifying an offer as Rejected when any
`rejected` event exists anywhere. It would contradict the projection's
own cause and would call a ghosted-then-reopened offer rejected.

### 4. Waiting is an open node, not a sink

An application with no terminal milestone ends in a Waiting node in the
column after the stage it reached. The node is drawn open (no cap) and in
the colour of the stage it waits in (blue at Applied, amber at a round); a
sink node ends on a solid 3px cap. The gutter prints the cohort's waiting
total. The focused detail reports silent days as the range end day minus
the last milestone's local day, so a past `to` reads consistently with the
picture.

### 5. Geometry: node bars, one-unit links, one column step

- `u = 8px` per ribbon; equal for every ribbon in a picture.
- Columns at `x = 60 + 160 * i`; a node is a 6px bar at its column.
- A link is a cubic from the source bar's right edge to the target bar's
  left edge; each application is one unit inside the bundle, stacked in the
  link's order at both ends.
- A 14px gap separates the nodes of a column; a zero node is a 1px dashed
  lane of 12px.
- The today rule sits one column past the last node, and the totals gutter
  follows it at the right edge.
- A 12px transparent hit stroke over each ribbon keeps thin ribbons
  clickable and focusable.

### 6. Density: one ribbon per application, scroll when tall

`u` is fixed, so the chart grows with the cohort and the panel scrolls
vertically; it never aggregates, drops or shrinks ribbons. At 23
applications the outcome column is about 234px tall; at 100 it is about
800px and scrolls. A condensed mode is deliberately out of scope and
recorded as a known gap.

### 7. The reveal is a prefix of the fixed stop list

Each ribbon has a link list: one link per consecutive node (its stage
nodes, then its outcome node). `buildStory` returns the full layout; the
view draws the links whose time is on or before the cursor. A Waiting link
carries the instant of the stage it waits in, so it is disclosed with it.
No coordinate is recomputed per day.

Consequences:

- The static picture is `buildStory` rendered with the cursor at the range
  end; the final playback step is byte-identical to it.
- A day without milestones changes no ribbon and is not skipped; the date
  label advances.
- Band counts stay the range's final counts, so the drawing never
  re-lays out. A polite progress line ("18 of 23 applications drawn by
  14 Dec") appears only while the cursor is before the range end, which is
  where the old "23 of 23 started" caption goes.
- A ribbon that has no revealed link is not drawn, but its nodes, labels
  and counts remain.

Alternative rejected: recomputing counts per day and resizing bands. It
would make the picture jump, contradict the fixed-layout contract, and
turn a disclosure into a second, inconsistent state view.

### 8. Palette and textures

Reuse the existing `--journey-*` variables, defined for both themes:

| element | colour |
|---|---|
| link leaving `applied` | `--journey-applied` |
| link leaving a round | `--journey-interview` (all rounds) |
| link leaving `offer` | `--journey-offer` |
| link into Accepted / Turned down | `--journey-accepted` / `--journey-turned_down` |
| link into Rejected | `--journey-negative`, solid |
| link into Ghosted | `--journey-negative`, dashed stroke |
| link into Unrecorded | `--journey-none`, dotted stroke |
| Waiting node and link | the colour of the stage it waits in |
| node bar and gutter swatch | the colour of the node's state |
| Inbound inlet | `--muted`, dashed |
| labels | `--muted`; counts use the node colour |

The sink textures differ as well as the labels, so colour is never the
only cue. Only the applied colour ever starts at the Applied column. `--journey-saved` stays defined but is not drawn: the spine has
no `Saved` stage. No new palette variable is added.

### 9. Interaction and accessibility

- Each ribbon is an SVG `<a href="#/offers/:id">` with a `<g>` of segment
  paths and a transparent hit path. It is keyboard-focusable and its
  accessible name carries company, title, applied (or inbound) date, each
  round date and the outcome or silent days.
- Hover and focus set the same state: the active ribbon stays opaque, the
  others drop to 0.15 opacity, and a detail panel below the figure shows
  the same facts. Mouse leave and blur restore the picture.
- The detail panel is `aria-live="polite"`; the figure carries a
  visually hidden summary naming the cohort and each band's count, so the
  counts are available to assistive technology as text even though they
  are also SVG text.
- No count depends on hover or focus; the static labels are the source of
  truth.

### 10. Page integration

`JourneyPage` keeps the header, the range control with `All`, the
explanatory note, the empty state and the clock. It drops the tablist, the
`view` state and the `enumParam` import; the URL effect writes only
`from`/`to`, and a stale `view` parameter is ignored. The story is the
only child of the panel section. The clock's first day is still the
cohort's earliest application day (or `from`), and the last day is `to`.

### 11. Deletion set

Remove `JourneyFlow.tsx`, `JourneyFlow.test.tsx`, `JourneyCounts.tsx`,
`JourneyCounts.test.tsx`, `graph.ts`, `counts.ts`, and the map/bar CSS
(`.journey-map*`, `.journey-edge`, `.journey-arrow`, `.journey-node*`,
`.journey-counts*`, `.journey-bar*`, `.journey-view-tabs`). Keep
`.journey-controls`, `.journey-range*`, `.journey-playback`,
`.journey-day`, `.journey-speeds` and the palette variables.

Rewrite `journeyColors.test.ts` so it still asserts one distinct colour
per state in both themes and that the story classes consume the variables
(`applied`, `interview`, `offer`, `accepted`, `turned_down`, `negative`,
`none`), and still asserts Inbound stays outside the palette. Rewrite
`JourneyPage.test.tsx` and `JourneyPage.playback.test.tsx` for one view:
no tablist, no `view` in the URL, and the reveal assertions on the story
SVG. Add `story.test.ts` and `JourneyStory.test.tsx`.

## Risks / Trade-offs

- [Long diagonals from early deaths to the right-edge sinks] -> the
  outcome ordering and the global ribbon order keep them parallel and
  non-crossing; the picture is tall enough to read them as a fan.
- [Partial picture with final counts] -> the progress line states how many
  ribbons are drawn; band counts are explicitly the range's totals.
- [Terminal-cause classification hides a later rejected event] -> by
  design; the two live cases are documented above and in the known gaps.
- [A very large cohort makes the chart tall] -> vertical scroll, one
  ribbon per application, no aggregation; a condensed mode is a later
  change.
- [Thin ribbons are hard to hit] -> 12px transparent hit strokes; click
  and keyboard both work.
- [Long company/title text in the detail panel] -> plain wrapping text
  below the figure, not SVG labels.
- [Many tab stops] -> one per application is the point; the detail is
  announced and the summary gives the aggregate without tabbing.
- [A scheduled round beyond `to` leaves a hole in the round columns] ->
  columns go up to the range's highest round; a missing round is a zero
  band like any other.

## Migration Plan

No schema change, no backfill and no data rewrite: ship the binary and the
embedded frontend together. Rollback is reverting the commit; the feature
never writes. A `view=flow|counts` URL from the branch's interim state is
ignored rather than redirected, so no bookmarked link breaks.

## Open Questions

- Exact spacing, label placement and whether the zero tail guide is a
  dashed line or a pair of labels will be tuned on the first rendered
  picture; none of it changes the specs.
- A condensed mode above a few hundred applications is deferred; if it is
  ever needed it becomes its own change behind the same projection.
