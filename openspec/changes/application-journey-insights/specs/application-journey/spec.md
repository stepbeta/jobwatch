# Spec Delta

## Purpose

Defines the read-only, derived view of the application search: which
offers count as applications, how their journey is reconstructed from
stored events and state history over a selected date range, and the two
visualizations built from it (a flow map and current-stage counts) with
their playback.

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
be read from `state_changes`. A milestone that repeats the immediately
preceding stage MUST be dropped.

#### Scenario: Backdated milestones sort into the past

- **WHEN** a `cv_sent` event is recorded today but dated last week
- **THEN** its milestone appears at last week's position

#### Scenario: A repeated stage is one milestone

- **WHEN** the same stage is recorded twice in a row
- **THEN** the journey holds it once

### Requirement: A journey enters at its recorded origin

Every journey SHALL begin with an entrance milestone for the origin state
of its first recorded transition, in the full application-state
vocabulary, defaulting to `None` when the offer has no state change. A
contact-first journey enters at `Inbound` instead.

#### Scenario: A journey that began from a rejection

- **WHEN** the only recorded transition of an offer starts at `negative`
- **THEN** the journey begins at `Negative` and continues from there

### Requirement: Transitions that cannot connect are skipped

A stage transition SHALL be accepted only when its starting state equals
the stage the journey currently holds. A transition whose starting state
does not match MUST be skipped as out of effective order, and its
effective time MUST NOT be reused.

#### Scenario: A backdated application after a save

- **WHEN** an offer is saved at 14:57 and its `cv_sent` event is backdated
  to 14:35 after the save was recorded
- **THEN** the journey is `Saved` then `Applied`
- **AND** the offer counts in `Applied`, not in `Saved`

### Requirement: Interview rounds come from interview events

Round `k` SHALL be the `k`-th `interview` event of the offer. A transition
into the interview stage SHALL NOT add a round by itself. Rounds MUST keep
counting when an application returns to the interview stage after a
rejection.

#### Scenario: Two interviews are two rounds

- **WHEN** an offer has two `interview` events
- **THEN** its journey contains `interview` round 1 and round 2 at their
  respective dates

#### Scenario: Reopening continues the round count

- **WHEN** a rejected offer is moved back to interview and later gets a
  third `interview` event
- **THEN** the new round is round 3

#### Scenario: A manual interview with no event is round 1

- **WHEN** an offer is moved to interview by hand and has no interview event
- **THEN** it is shown in round 1

### Requirement: Date range filters the cohort

`from` SHALL select the cohort: an offer is included only when its first
application milestone is on or after `from`. Omitting `from` SHALL disable
cohort filtering. When `from` is set, the page SHALL display a short note
stating that only offers whose journey started on or after that date are
shown, and that All disables the filter.

#### Scenario: Earlier applications are excluded

- **WHEN** an offer applied before `from` is the only application
- **THEN** the graph shows no journey for it

#### Scenario: All disables cohort filtering

- **WHEN** the user selects All
- **THEN** `from` is omitted and every application in the cohort appears
- **AND** the explanatory note is hidden

### Requirement: The end date caps the drawing

`to` SHALL be the drawing cutoff: milestones after it MUST NOT be drawn and
playback MUST stop there. Omitting `to` SHALL mean the current time.

#### Scenario: Cutoff hides scheduled rounds

- **WHEN** `to` is today and a round event is dated tomorrow
- **THEN** that round is absent from the graph and from playback

### Requirement: The flow map draws hops with width as volume

The flow map SHALL draw one directed edge for each move between two
different nodes in a journey. Edge width SHALL grow with the number of
hops between those nodes in the selected range, and an edge
MUST exist for every transition, including bypasses such as `None` to
`Applied` when a stage was skipped. An edge observed zero times MUST NOT
be drawn.

#### Scenario: Direct application bypasses Saved

- **WHEN** an offer is applied without ever being saved
- **THEN** the map draws `None` to `Applied`
- **AND** it does not draw `Saved` to `Applied` for that offer

#### Scenario: Rejection after the second round

- **WHEN** an offer is rejected after reaching round 2
- **THEN** the map draws `Interview 2` to `Negative` with that offer's width

### Requirement: Every state node is always present

Every state node — `None`, `Saved`, `Applied`, `Negative`, `Offer`,
`Accepted` and `Turned down` — SHALL always be present, plus one
`Interview 1..N` node for every round that the selected range reaches.

#### Scenario: Ladder collapses with the range

- **WHEN** `to` precedes the only round-2 event
- **THEN** the map has no `Interview 2` node

### Requirement: Reachability decides whether a node is greyed

A node SHALL be drawn as reached when the range contains at least one
incoming hop into it, or when it is an entry node. Otherwise it MUST be
drawn greyed out as unreached.

#### Scenario: Today's reachable set

- **WHEN** the cohort has reached round 2 and no offer or acceptance exists
- **THEN** `Offer`, `Accepted` and `Turned down` are greyed out
- **AND** no `Interview 3` node exists

#### Scenario: Entry nodes are never greyed

- **WHEN** a journey starts at `None`
- **THEN** `None` is drawn as reached even though nothing points to it

### Requirement: Each state has its own colour

The map and the counts view SHALL give every state a distinct colour, in
both themes. Interview rounds SHALL share the interview colour, and
`Inbound` MUST NOT use a state colour.

#### Scenario: Saved and interview are distinguishable

- **WHEN** the map draws `Saved` and `Interview 1`
- **THEN** their colours differ

#### Scenario: Rounds share a colour

- **WHEN** the map draws `Interview 1` and `Interview 2`
- **THEN** both use the interview colour

### Requirement: Inbound is a smaller entry node

The `Inbound` node SHALL represent contact-first applications: an offer is
inbound when its journey holds no `applied` milestone and a
`message_received` event precedes its first application milestone. The node
SHALL be visually smaller than the state nodes, SHALL NOT be styled as a
state, and SHALL be drawn only when the cohort contains an inbound
application. Its outgoing hops SHALL count like any other edge.

#### Scenario: Inbound appears only when used

- **WHEN** the selected cohort has no inbound application
- **THEN** no `Inbound` node is drawn

#### Scenario: A hand-moved saved offer is not inbound

- **WHEN** an offer with no contact event is saved and moved to interview
  by hand without an applied stage
- **THEN** its entrance is `Saved`, not `Inbound`

#### Scenario: Inbound rejection without an interview

- **WHEN** a contact-first offer is rejected before any interview
- **THEN** its journey renders `Inbound` to `Negative`

### Requirement: Counts view shows the current stage of each application

The counts view SHALL show one bar per state node and interview round node
in the current node set, whose length is the number of cohort offers in
that stage at the cursor time. It MUST NOT include a bar for `None`. Bars
SHALL always be present and greyed out until the stage first holds an
offer within the range, and the view SHALL state how many cohort offers
have started at the cursor time.

#### Scenario: Terminal stage grows

- **WHEN** an application is rejected during playback
- **THEN** the `Negative` bar grows and the state it left shrinks

#### Scenario: No bar for none

- **WHEN** the counts view is rendered
- **THEN** it lists `Saved`, the rounds, `Offer`, `Accepted`, `Turned down`
  and `Negative`
- **AND** it lists no `None` bar

#### Scenario: Empty before the first application

- **WHEN** the cursor is before the first milestone in the range
- **THEN** every bar is empty and the caption reports no started
  applications

### Requirement: Bars are scaled against the cohort

Every bar SHALL be scaled against the cohort size of the selected range so
its length is the share of the user's applications it holds. Scaling
against the largest bar at the cursor MUST NOT be used.

#### Scenario: Every bar uses the cohort as its scale

- **WHEN** the cohort holds 23 applications and 12 are negative
- **THEN** the `Negative` bar spans slightly more than half of its track
- **AND** no bar is scaled to fill the track because it is the largest

#### Scenario: Scales do not jump with the cursor

- **WHEN** the largest bar at the cursor changes during playback
- **THEN** the other bars keep their length

### Requirement: Playback steps one day at a time

Both views SHALL support playback that advances one day per step, one
step per second by default, with pause, replay, a scrub control and a
speed choice. The page SHALL open on the finished picture at `to` and
MUST NOT autoplay. Changing the range or the view SHALL stop playback;
changing the view SHALL keep the cursor. A user preferring reduced motion
MUST still be able to play and scrub, but MUST NOT be animated
automatically.

#### Scenario: Play starts from the beginning

- **WHEN** the user presses Play on the finished map
- **THEN** the map empties to the first day of the range
- **AND** it advances one day per step until it shows the finished picture

#### Scenario: Range change stops playback

- **WHEN** playback is running and the user changes the end date
- **THEN** playback stops and the map shows the finished picture for the
  new range

### Requirement: One page switches between the two views

The two visualizations SHALL live on one page reachable at `#/journey`,
switched by a segmented control. The selected view SHALL persist in the
URL as `view=flow` or `view=counts`, the range SHALL persist in the URL,
and one range control SHALL apply to both views.

#### Scenario: Deep link to counts

- **WHEN** the user opens `#/journey?view=counts`
- **THEN** the counts view is selected

#### Scenario: Range survives a view switch

- **WHEN** the user sets a range and switches views
- **THEN** the same range applies to the other view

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
- **AND** the page shows an explanatory empty state without a graph
