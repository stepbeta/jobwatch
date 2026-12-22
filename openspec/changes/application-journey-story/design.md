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

### 1. Stage columns on the horizontal axis, outcomes at the right edge

The view is a left-to-right alluvial:

```
 x:      40        180       320       460      620                 740
        Applied   Round 1   Round 2   Offer   outcome bands        today
        | 19 |     | 9 |     | 4 |     | 0 |   Accepted 0 ----------|
          \          \         \         \    Turned down 0 -------|
           \          \         \         \   Waiting 6 ===========|  open
            \          \         \         \  Rejected 12 =========|
             \          \         \         \ Ghosted 2 -----------|
              +----------+---------+---------+ Unrecorded 3 --------|
```

- Spine columns are `Applied`, one `Interview k` per round up to the
  range's highest, then `Offer`. The rightmost column holds the outcomes
  (`Accepted`, `Turned down`, `Waiting`, `Rejected`, `Ghosted`,
  `Unrecorded`) and its right edge is the range end.
- A column's thickness is the number of ribbons present at it; the spine
  therefore narrows by construction (19 -> 9 -> 4 -> 0 on the local data).
- `Offer`, `Accepted` and `Turned down` are drawn at zero as 1px dashed
  grey lanes with their labels; they never disappear. The `Offer` gate
  connects to the zero outcome lanes with a grey guide so the tail is
  legible even when nobody reached it.

Alternatives rejected:

- **Date on the horizontal axis.** It would show throughput, not
  conversion, and would not produce the stage-by-stage narrowing the
  story is about. It would also make the "23 of 23 started" question
  meaningless instead of answerable.
- **Local sinks under each column.** It avoids long diagonals but
  fragments every sink into one band per stage, so no sink has a single
  readable total and the right edge stops being one boundary.
- **Keeping the map or the bars as a second view.** The proposal removes
  them; a segmented control would preserve two projections and two clocks.

### 2. One global order: by outcome, then by date, then by id

Each ribbon is assigned a slot from a single ordering:

1. outcome group: `accepted`, `turned_down`, `waiting`, `rejected`,
   `ghosted`, `unrecorded`;
2. the deepest stage the journey reached, deepest first;
3. first stop time, then offer id.

Every column stacks the ribbons present at it in that order, with no gap
inside a column. Because a group's survivors sit above its deaths, a death
drops out of the bottom of its group instead of crossing a survivor: as
ribbons drop out, the survivors move upward and the river narrows. A ribbon
that skips a column (for example a cut round) simply has no stop there and is
drawn across it; the column's count is unaffected.

### 3. Sinks are chosen from the terminal milestone's cause

For each journey, take the last milestone:

- `negative` with cause `rejected` -> Rejected;
- `negative` with cause `ghosted` -> Ghosted;
- any other `negative` -> Unrecorded (migration, manual, scan, merge);
- `accepted` -> Accepted; `turned_down` -> Turned down;
- anything else -> Waiting.

The peel starts at the last stage milestone before the terminal one
(`applied`, a round, or `offer`). The ribbon ends there: a short nub in the
sink's colour with a 3px cap. No ribbon travels across the chart to the right
edge, so a death can never cross a survivor; the sink bands at the right edge
keep their counts as the cohort's totals, and only a waiting tail (or a
journey with no stage at all) arrives at a band. A journey with no stage at
all (a negative-only history, or an inbound rejection before any interview)
has no peel column: its ribbon starts one gap left of its sink and enters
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

### 4. Waiting is an open band, not a sink

An application with no terminal milestone ends in the Waiting band. The
band has the same unit thickness, no end cap, and is cut by the dashed
"today" line; its ribbons keep the colour of the stage they wait in
(blue at `Applied`, amber at a round). A sink, by contrast, ends at a solid
3px cap. The focused detail reports silent days as the range end day minus
the last milestone's local day, so a past `to` reads consistently with the
picture.

### 5. Geometry: stroked paths, one unit, one gap

- `u = 8px` per ribbon; equal for every ribbon in a picture.
- Spine columns at `x = 40 + 140 * i`; the outcome labels sit in a right
  gutter after the today line. The SVG width grows with the round count
  and scrolls horizontally below its minimum.
- Each ribbon segment is a stroked cubic path (`fill="none"`,
  `stroke-width=u`, `stroke-linecap="butt"`), from the ribbon's y at the
  previous stop to its y at the next stop. At a column the stacked strokes
  form the visible band.
- A death ends on a 10px horizontal nub at its last column, in the sink's
  colour, closed by a 3px cap. The sink bands are totals and receive only a
  waiting tail.
- Heights: outcome total = cohort * u + group gaps; spine height = max
  column count * u. The viewBox height is the larger of the two plus a
  40px label margin and a 20px bottom margin.
- Zero bands are 1px dashed lanes with labels; they add a fixed 12px each.
- The waiting and sink bands are the ribbons at the right edge; the today
  line is a dashed vertical rule at that edge, labelled with the range end
  date.
- A 12px transparent hit stroke over each ribbon keeps thin ribbons
  clickable and focusable.

### 6. Density: one ribbon per application, scroll when tall

`u` is fixed, so the chart grows with the cohort and the panel scrolls
vertically; it never aggregates, drops or shrinks ribbons. At 23
applications the outcome column is about 234px tall; at 100 it is about
800px and scrolls. A condensed mode is deliberately out of scope and
recorded as a known gap.

### 7. The reveal is a prefix of the fixed stop list

Each ribbon has a stop list: its stage milestones, then its outcome stop
(dated for a terminal outcome, undated for Waiting). `buildStory` returns
the full layout; the view computes, for each ribbon, the last stop whose
time is on or before the cursor and draws the path up to that stop. The
Waiting tail is attached to the last dated stop, so it is disclosed with
it. No coordinate is recomputed per day.

Consequences:

- The static picture is `buildStory` rendered with the cursor at the range
  end; the final playback step is byte-identical to it.
- A day without milestones changes no ribbon and is not skipped; the date
  label advances.
- Band counts stay the range's final counts, so the drawing never
  re-lays out. A polite progress line ("18 of 23 applications drawn by
  14 Dec") appears only while the cursor is before the range end, which is
  where the old "23 of 23 started" caption goes.
- A ribbon that has no revealed stop is not drawn, but its column's
  skeleton, label and count remain.

Alternative rejected: recomputing counts per day and resizing bands. It
would make the picture jump, contradict the fixed-layout contract, and
turn a disclosure into a second, inconsistent state view.

### 8. Palette and textures

Reuse the existing `--journey-*` variables, defined for both themes:

| element | colour |
|---|---|
| ribbon entering `applied` | `--journey-applied` |
| ribbon entering a round | `--journey-interview` (all rounds) |
| ribbon entering `offer` | `--journey-offer` |
| Accepted / Turned down | `--journey-accepted` / `--journey-turned_down` |
| Rejected | `--journey-negative`, solid |
| Ghosted | `--journey-negative`, dashed stroke |
| Unrecorded | `--journey-none`, dotted stroke |
| Waiting | the colour of the stage it waits in |
| Inbound inlet | `--muted`, dashed |
| band labels | `--muted`; counts use the band colour |

The sink textures differ as well as the labels, so colour is never the
only cue. `--journey-saved` stays defined but is not drawn: the spine has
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
