# application-journey Specification

## Purpose
Defines the read-only story of the application search: which offers count as
applications, how their journey is reconstructed from stored history over a
date range, and the single Sankey-like view drawn from it.

## Requirements

### Requirement: Journeys are derived at read time

The system SHALL reconstruct each offer's journey from the stored events
and `state_changes` history on every read. It MUST NOT persist milestones,
aggregate them into a table, or write anything while serving or rendering
them.

#### Scenario: Editing an event moves a round

- **WHEN** the date of an `interview` event is edited
- **THEN** the next journey read places that round at the new date
- **AND** no stored row other than the event itself changed

#### Scenario: Reading is side-effect free

- **WHEN** the journey endpoint or page is used
- **THEN** no event, state history row, offer or aggregate row is written

### Requirement: Cohort membership is evidence of an application

The cohort SHALL contain every complete offer whose history ever reached
`applied` or a later application stage, or that has a `cv_sent`,
`interview`, `offer`, `rejected` or `ghosted` event. Offers that were only
scanned, only `saved`, or only `none` MUST be excluded. Incomplete offers
MUST be excluded even when they carry such evidence; hidden offers MUST be
included.

#### Scenario: Saved-only offer stays out

- **WHEN** an offer is `saved` and has no application event
- **THEN** it is absent from the cohort

#### Scenario: Inbound application without an applied stage

- **WHEN** an offer has a contact event followed by an `interview` event
  and its state history never records `applied`
- **THEN** it is in the cohort

#### Scenario: Hidden application still counts

- **WHEN** an offer with an application is hidden by the user
- **THEN** it remains in the cohort

### Requirement: Milestones follow the recorded effective order

Each journey SHALL be an ordered list of milestones sorted by effective
time, `occurred_at` first and the row id breaking ties. Stage entries SHALL
be read from `state_changes`. A transition MUST be accepted only when its
starting state equals the stage the journey currently holds; one that
cannot connect MUST be skipped as out of effective order. A milestone that
repeats the immediately preceding stage MUST be dropped.

#### Scenario: Backdated milestones sort into the past

- **WHEN** a `cv_sent` event is recorded today but dated last week
- **THEN** its milestone appears at last week's position

#### Scenario: A repeated stage is one milestone

- **WHEN** the same stage is recorded twice in a row
- **THEN** the journey holds it once

#### Scenario: A backdated application after a save

- **WHEN** an offer is saved at 14:57 and its `cv_sent` event is backdated
  to 14:35 after the save was recorded
- **THEN** the journey is `saved` then `applied`
- **AND** the application is not left on `saved`

### Requirement: Interview rounds come from interview events

Round `k` SHALL be the `k`-th `interview` event of the offer. A transition
into the interview stage SHALL NOT add a round by itself. Rounds MUST keep
counting when an application returns to the interview stage after a
rejection.

#### Scenario: Two interviews are two rounds

- **WHEN** an offer has two `interview` events
- **THEN** its journey contains round 1 and round 2 at their respective
  dates

#### Scenario: Reopening continues the round count

- **WHEN** a rejected offer is moved back to interview and later gets a
  third `interview` event
- **THEN** the new round is round 3

#### Scenario: A manual interview with no event is round 1

- **WHEN** an offer is moved to interview by hand and has no interview event
- **THEN** it is round 1

#### Scenario: A scheduled round beyond the range keeps the stage

- **WHEN** the application is moved to interview before `to` and its
  interview event is dated after `to`
- **THEN** the round stays in the range at the transition date
- **AND** the application is still waiting in the interview stage at `to`

### Requirement: A journey carries its recorded origin

Every journey SHALL begin with an entrance milestone for the origin state
of its first recorded transition, in the full application-state
vocabulary, defaulting to `none` when the offer has no state change.

#### Scenario: A journey that began from a rejection

- **WHEN** the only recorded transition of an offer starts at `negative`
- **THEN** the journey begins at `negative` and continues from there

### Requirement: A contact-first application enters at Inbound

An offer is inbound when its journey holds no `applied` milestone and a
`message_received` event precedes its first application milestone. Such a
journey SHALL be prefixed with an `inbound` entrance instead of its origin
entrance. Requiring the contact event keeps a hand-moved saved offer from
being labelled inbound.

#### Scenario: A hand-moved saved offer is not inbound

- **WHEN** an offer with no contact event is saved and moved to interview
  by hand without an applied stage
- **THEN** its entrance is `saved`, not `inbound`

#### Scenario: Inbound rejection without an interview

- **WHEN** a contact-first offer is rejected before any interview
- **THEN** its journey is `inbound` then `negative`

### Requirement: Inbound enters through the cohort, not a stage

A contact-first application SHALL enter through the cohort node in the
applied colour, like every other application, and join the spine at the
first stage it reached. The view MUST NOT draw an `Inbound` band or a
separate inbound colour.

#### Scenario: Inbound joins at the first round

- **WHEN** an inbound application's first milestone is interview round 1
- **THEN** its first link runs from the cohort node to the `Interview 1`
  node
- **AND** no `Inbound` band is drawn

#### Scenario: Inbound and applied share the entry

- **WHEN** the cohort holds applied and contact-first applications
- **THEN** the cohort node counts every application once
- **AND** the second column adds up to the cohort size

### Requirement: Date range filters the cohort

`from` SHALL select the cohort: an offer is included only when its first
application milestone is on or after `from`. Omitting `from` SHALL disable
cohort filtering. When `from` is set, the page SHALL display a short note
stating that only offers whose journey started on or after that date are
shown, and that All disables the filter.

#### Scenario: Earlier applications are excluded

- **WHEN** an offer applied before `from` is the only application
- **THEN** the story shows no ribbon for it

#### Scenario: All disables cohort filtering

- **WHEN** the user selects All
- **THEN** `from` is omitted and every application in the cohort appears
- **AND** the explanatory note is hidden

### Requirement: The end date caps the drawing

`to` SHALL be the drawing cutoff: milestones after it MUST NOT be drawn,
the picture's right edge SHALL be the end of that day, and playback MUST
stop there. Omitting `to` SHALL mean the current time.

#### Scenario: Cutoff hides scheduled rounds

- **WHEN** `to` is today and a round event is dated tomorrow
- **THEN** that round is absent from the story and from playback

### Requirement: The journey endpoint reports and validates its input

`GET /api/stats/journey` SHALL return the cohort size and, for each cohort
offer, its identity and ordered milestones with kind, effective time and
round number when applicable. It SHALL return `400 validation_failed` for
a malformed date or when `from` is after `to`, and an empty cohort SHALL
return `200` with an empty offer list.

#### Scenario: Malformed date is rejected

- **WHEN** the request carries `from=last-week`
- **THEN** it returns `400 validation_failed`

#### Scenario: Empty cohort

- **WHEN** the user has no application in the selected range
- **THEN** the endpoint returns `200` with an empty list
- **AND** the page shows an explanatory empty state without a chart

### Requirement: The journey page presents one story view

The page at `#/journey` SHALL present the story as its only visualization,
with one range control (`from`, `to`, explicit All), the cohort size, and
no view selector. `from` and `to` SHALL persist in the URL; a `view`
parameter MUST be ignored. An empty cohort MUST show an explanatory empty
state without a chart.

#### Scenario: Range deep link

- **WHEN** the user opens `#/journey?from=2026-11-01&to=2026-12-13`
- **THEN** the story is drawn for that range
- **AND** the URL keeps both dates

#### Scenario: A stale view parameter is ignored

- **WHEN** the URL carries `view=counts`
- **THEN** the story view is shown
- **AND** no view selector is rendered

### Requirement: Stage nodes narrow stage by stage

The view SHALL draw a cohort node (`Applications`, the whole cohort) in the
first column, then one stage node per stage (one `Interview k` for every
round up to the highest reached, then `Offer`) and, in the column after each
stage, the outcomes that stopped there. A stage node's height SHALL be the
number of applications that reached it; `Offer`, `Accepted` and `Turned
down` MUST stay at zero. The applied stage is the cohort's entry state, not
a node of its own.

#### Scenario: The cohort decomposes into the next column

- **WHEN** the cohort holds 23 applications and 9 reached round 1
- **THEN** the `Applications` node holds 23
- **AND** the second column holds `Interview 1` plus the outcomes that
  stopped at the entry, and their counts add up to 23

#### Scenario: The funnel counts its survivors

- **WHEN** 9 applications reached round 1 and 4 reached round 2
- **THEN** the two stage nodes are drawn with those heights
- **AND** the `Offer` node is present, greyed and labelled 0

#### Scenario: Rounds follow the range

- **WHEN** `to` precedes the only round-2 milestone
- **THEN** the view has no `Interview 2` node

### Requirement: Deaths end in their sink in the next column

A journey that ends `negative` SHALL leave the spine at the last stage it
reached and end in a sink node in the column after it: `Ghosted` when the
terminal `cause` is `ghosted`, `Rejected` for every other negative cause.
Its link SHALL take the sink's colour, the gutter SHALL print the cohort's
sink totals, greyed at zero, and a sink MUST NOT be counted as waiting.

#### Scenario: Rejection after the second round

- **WHEN** an application is rejected after reaching round 2
- **THEN** its link ends in the Rejected node of the column after
  `Interview 2`
- **AND** the gutter still prints the cohort's Rejected total

#### Scenario: A migration row is a rejection

- **WHEN** a negative milestone's cause is a migration or manual source
  rather than a rejection or ghosting event
- **THEN** its link ends in the Rejected node

#### Scenario: Ghosting is its own sink

- **WHEN** an application's terminal milestone cause is `ghosted`
- **THEN** its link ends in the Ghosted node
- **AND** it is not drawn in a waiting node

### Requirement: Unanswered applications wait open

An application whose last milestone is not `negative`, `accepted` or
`turned_down` SHALL end in a `Waiting` node in the column after the last
stage it reached, drawn open (no cap) in the colour of the stage it waits
in. The node SHALL print its count, the gutter SHALL print the cohort's
waiting total, and a focused application's detail SHALL report its silent
days as the range end minus its last milestone day.

#### Scenario: An applied application with no outcome waits

- **WHEN** an application was applied to and no later milestone exists
- **THEN** its link ends in the Waiting node of the column after `Applied`
- **AND** the node is not drawn as a closed sink

#### Scenario: Silent days use the range end

- **WHEN** `to` is 13 December and the last milestone is 1 December
- **THEN** the detail reports 12 silent days, not the days to today

### Requirement: One ribbon per application

The view SHALL draw exactly one ribbon per cohort application and MUST NOT
merge applications into a shared ribbon. Ribbons SHALL have equal thickness
within a picture, a link's height SHALL be the sum of its ribbons, and a
link MUST stay one contiguous bundle at both nodes. When the cohort
outgrows the panel, the chart MUST scroll rather than drop, merge or shrink
ribbons below their minimum thickness.

#### Scenario: Twenty-three applications are twenty-three ribbons

- **WHEN** the cohort holds 23 applications
- **THEN** the view draws 23 ribbons
- **AND** each node's height matches the links it holds

#### Scenario: A larger cohort scrolls

- **WHEN** the cohort is larger than the panel can show at the minimum
  ribbon thickness
- **THEN** the chart scrolls vertically
- **AND** every application still has its own ribbon

### Requirement: Every node and total prints its count

Every node and every gutter total SHALL print its own count as text in the
picture. No count MUST depend on hover, focus or a tooltip.

#### Scenario: Counts are readable with nothing focused

- **WHEN** the pointer is outside the chart and no ribbon has focus
- **THEN** every node and total still shows its count

#### Scenario: A zero total prints zero

- **WHEN** no application reached `Accepted`
- **THEN** the `Accepted` total is drawn greyed and labelled 0

### Requirement: Focus reveals one application

Hovering or keyboard-focusing a ribbon SHALL highlight that ribbon, dim
the others and show its company, title, applied date, each round date and
its outcome date or silent days. An inbound application SHALL show its
entrance instead of an applied date. Activating the ribbon SHALL open the
offer. Without focus the picture MUST be whole and undimmed.

#### Scenario: Hover highlights one ribbon

- **WHEN** the pointer enters a ribbon
- **THEN** that ribbon stays at full strength
- **AND** the other ribbons are dimmed
- **AND** its company, title and dates are shown

#### Scenario: Keyboard focus shows the same detail

- **WHEN** a ribbon receives keyboard focus
- **THEN** it is highlighted like a hover
- **AND** the detail is available without a pointer

#### Scenario: Activating a ribbon opens the offer

- **WHEN** the user activates a focused or clicked ribbon
- **THEN** the offer detail page opens

### Requirement: Each stage and outcome keeps its colour

Nodes and ribbons SHALL use the existing per-state colour variables in both
themes. A link SHALL take the colour of the stage it leaves, except a link
into a sink, which takes the sink's colour; a waiting link keeps the colour
of the stage it waits in. Interview rounds SHALL share the interview
colour, Rejected SHALL use the negative colour, and Ghosted SHALL use the
negative colour with a distinct texture. Colour MUST NOT be the only cue.

#### Scenario: Rounds share a colour

- **WHEN** the view draws the link out of round 1 and the link out of round 2
- **THEN** both use the interview colour

#### Scenario: Ghosted and Rejected are distinguishable

- **WHEN** both sinks hold applications
- **THEN** they differ in texture as well as in label

#### Scenario: Waiting is not painted as a death

- **WHEN** an application waits at the `Applied` stage
- **THEN** its waiting node and link use the applied colour, not a sink
  colour

### Requirement: Playback discloses the fixed picture

The page SHALL open on the finished picture and MUST NOT autoplay.
Playback SHALL step one day at a time with play, pause, replay, a scrubber
and a speed choice, disclosing each ribbon only up to the milestones dated
on or before the cursor, without changing the layout. A day with no
milestone MUST NOT be skipped or change the drawing. Changing the range
SHALL reset the picture. Before the range end, the page SHALL report how
many applications are drawn.

#### Scenario: Play starts from the finished picture

- **WHEN** the user presses Play on the finished picture
- **THEN** the picture empties to the first day of the range
- **AND** it advances one day per step until it shows the finished picture
  again

#### Scenario: A day with no milestones changes nothing

- **WHEN** playback advances to a day without milestones
- **THEN** the drawing is unchanged
- **AND** the day is not skipped

#### Scenario: A partial picture reports progress

- **WHEN** the cursor is before the range end
- **THEN** the page reports how many applications are drawn
- **AND** the line is absent on the finished picture

#### Scenario: Range change resets the picture

- **WHEN** playback is running and the user changes the end date
- **THEN** playback stops and the new finished picture is shown

### Requirement: The story view is accessible

Each ribbon SHALL be a keyboard-focusable link whose accessible name
carries the application's company, title and outcome. The focused
application's detail SHALL be announced politely, and the figure SHALL
carry a textual summary of the cohort and the band counts. The picture
MUST remain usable without a pointer.

#### Scenario: Tab reaches every ribbon

- **WHEN** the user tabs through the story
- **THEN** each application's ribbon receives focus once
- **AND** its detail is announced

#### Scenario: The figure has a textual summary

- **WHEN** the story is rendered
- **THEN** a summary names the cohort size and the count of each band
