# Spec Delta

## Purpose

Defines the read-only story of the application search: which offers count as
applications, how their journey is reconstructed from stored history over a
date range, and the single Sankey-like view drawn from it.

## ADDED Requirements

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

### Requirement: Inbound is an inlet, not a stage

The story view SHALL draw a contact-first application's ribbon through a
dashed inlet that joins the spine at the first application stage the
journey reaches. It MUST NOT draw an `Inbound` band, and MUST NOT draw the
inlet when the cohort holds no inbound application.

#### Scenario: Inbound joins at the first round

- **WHEN** an inbound application's first milestone is interview round 1
- **THEN** its ribbon enters at the `Interview 1` band through a dashed
  inlet
- **AND** no `Inbound` band is drawn

#### Scenario: No inlet without inbound applications

- **WHEN** the selected cohort has no inbound application
- **THEN** no dashed inlet is drawn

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

### Requirement: The spine narrows stage by stage

The view SHALL draw one band per stage on the horizontal axis: `Applied`,
one `Interview k` band for every round up to the highest reached in the
range, `Offer`, `Accepted` and `Turned down`. A band's thickness SHALL be
the number of applications that reached that stage. `Offer`, `Accepted`
and `Turned down` MUST stay present and greyed at zero.

#### Scenario: The funnel counts its survivors

- **WHEN** 19 applications reached `applied`, 9 reached round 1 and 4
  reached round 2
- **THEN** the three bands are drawn with those thicknesses
- **AND** the `Offer` band is present, greyed and labelled 0

#### Scenario: Rounds follow the range

- **WHEN** `to` precedes the only round-2 milestone
- **THEN** the view has no `Interview 2` band

### Requirement: Deaths peel into three sinks

A journey that ends `negative` SHALL leave the spine at the last stage it
reached and end in the sink chosen by its terminal milestone's `cause`
(`rejected` to Rejected, `ghosted` to Ghosted, any other cause to
Unrecorded), in that sink's colour and on a capped end. The ribbon MUST NOT
travel to the right edge; the sink bands SHALL keep the counts as the
cohort's totals. Each sink SHALL be present with its count, greyed at zero,
and MUST NOT be counted as waiting.

#### Scenario: Rejection after the second round

- **WHEN** an application is rejected after reaching round 2
- **THEN** its ribbon leaves the `Interview 2` band in the Rejected colour
  and ends on a cap just past that band
- **AND** the Rejected band still prints its count

#### Scenario: A migration row is unrecorded

- **WHEN** a negative milestone's cause is a migration or manual source
  rather than a rejection or ghosting event
- **THEN** its ribbon joins Unrecorded

#### Scenario: Ghosting is its own sink

- **WHEN** an application's terminal milestone cause is `ghosted`
- **THEN** its ribbon joins Ghosted
- **AND** it is not drawn in the waiting band

### Requirement: Unanswered applications form an open band

An application whose last milestone is not `negative`, `accepted` or
`turned_down` SHALL be drawn in an open waiting band that ends at the range
end with no cap. The band SHALL print how many applications are waiting,
and a focused application's detail SHALL report its silent days as the
range end minus its last milestone day.

#### Scenario: An applied application with no outcome waits

- **WHEN** an application was applied to and no later milestone exists
- **THEN** its ribbon ends in the open waiting band
- **AND** the band is not drawn as a closed sink

#### Scenario: Silent days use the range end

- **WHEN** `to` is 13 December and the last milestone is 1 December
- **THEN** the detail reports 12 silent days, not the days to today

### Requirement: One ribbon per application

The view SHALL draw exactly one ribbon per cohort application and MUST NOT
merge applications into a shared ribbon. Ribbons SHALL have equal
thickness within a picture, and a band's thickness SHALL be the sum of its
ribbons. When the cohort outgrows the panel, the chart MUST scroll rather
than drop, merge or shrink ribbons below their minimum thickness.

#### Scenario: Twenty-three applications are twenty-three ribbons

- **WHEN** the cohort holds 23 applications
- **THEN** the view draws 23 ribbons
- **AND** each band's thickness matches the ribbons it holds

#### Scenario: A larger cohort scrolls

- **WHEN** the cohort is larger than the panel can show at the minimum
  ribbon thickness
- **THEN** the chart scrolls vertically
- **AND** every application still has its own ribbon

### Requirement: Every band prints its count

Every stage band, sink band and the waiting band SHALL print its own count
as text in the picture. No count MUST depend on hover, focus or a tooltip.

#### Scenario: Counts are readable with nothing focused

- **WHEN** the pointer is outside the chart and no ribbon has focus
- **THEN** every band still shows its count

#### Scenario: A zero band prints zero

- **WHEN** no application reached `Accepted`
- **THEN** the `Accepted` band is drawn greyed and labelled 0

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

Bands and ribbons SHALL use the existing per-state colour variables in
both themes. A ribbon SHALL take the colour of the stage it enters,
interview rounds SHALL share the interview colour, Rejected SHALL use the
negative colour, Ghosted SHALL use the negative colour with a distinct
texture, Unrecorded SHALL use the neutral entrance colour, and the waiting
band MUST use the stage colour of where it waits. Colour MUST NOT be the
only cue.

#### Scenario: Rounds share a colour

- **WHEN** the view draws round 1 and round 2
- **THEN** both use the interview colour

#### Scenario: Ghosted and Rejected are distinguishable

- **WHEN** both sinks hold applications
- **THEN** they differ in texture as well as in label

#### Scenario: Waiting is not painted as a death

- **WHEN** an application waits at the `Applied` stage
- **THEN** its ribbon uses the applied colour, not a sink colour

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
