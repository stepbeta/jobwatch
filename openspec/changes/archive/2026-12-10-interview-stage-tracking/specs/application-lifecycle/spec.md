# Spec Delta

## ADDED Requirements

### Requirement: Interview events advance the interview stage

Creating an `interview` event SHALL set the application state to `interview`
when the offer is currently in `none`, `saved`, `applied` or `negative`. It MUST
NOT change an offer already in `interview`, `offer`, `accepted` or
`turned_down`. Leaving `saved` SHALL clear `saved_at`. The event is always
recorded, and the transition depends on the state at creation time, not on the
event's `occurred_at`.

#### Scenario: First interview from applied

- **WHEN** an `interview` event is created on an offer in `applied`
- **THEN** the application state becomes `interview`

#### Scenario: Interview from none

- **WHEN** an `interview` event is created on an offer in `none`
- **THEN** the application state becomes `interview`

#### Scenario: Interview from saved clears the shortlist timestamp

- **WHEN** an `interview` event is created on a `saved` offer
- **THEN** the application state becomes `interview`
- **AND** `saved_at` is cleared

#### Scenario: Rejection is reopened by an interview

- **WHEN** an `interview` event is created on an offer in `negative`
- **THEN** the application state becomes `interview`

#### Scenario: Scheduled interview advances immediately

- **WHEN** an `interview` event dated in the future is created on an `applied` offer
- **THEN** the application state becomes `interview` at creation time

#### Scenario: Offer stage is not downgraded

- **WHEN** an `interview` event is created on an offer in `offer`
- **THEN** the application state stays `offer`

#### Scenario: Accepted application is not downgraded

- **WHEN** an `interview` event is created on an offer in `accepted`
- **THEN** the application state stays `accepted`

#### Scenario: Second interview is idempotent

- **WHEN** a second `interview` event is created on an offer already in `interview`
- **THEN** the application state stays `interview`
- **AND** the event is recorded

#### Scenario: Editing an event into an interview changes nothing

- **WHEN** an existing event's type is changed to `interview`
- **THEN** the application state is unchanged

#### Scenario: Existing data is not backfilled

- **WHEN** the change is deployed on a database with existing `interview` events and a different stored state
- **THEN** every stored application state is unchanged

### Requirement: Event transitions never take effect in the future

An event-driven state transition SHALL take effect at the event's occurrence time
when that time is not in the future, and at the recording time otherwise. A
future-dated event MUST NOT create a future-dated state-history entry or a
future `state_changed_at`. The event itself SHALL keep its original occurrence
time.

#### Scenario: Backdated interview keeps its date

- **WHEN** an `interview` event dated yesterday is created today
- **THEN** the state entry time is yesterday
- **AND** the history shows yesterday as the effective time and today as the recorded time

#### Scenario: Scheduled interview takes effect when recorded

- **WHEN** an `interview` event dated next week is created today
- **THEN** the state entry time is today
- **AND** the event keeps next week as its occurrence time

#### Scenario: No future-dated transition is written

- **WHEN** any event transition is created with a future `occurred_at`
- **THEN** its state-history entry is not later than the recording time

#### Scenario: Backdated transitions keep their existing behavior

- **WHEN** a `cv_sent` or `rejected` event dated in the past is created
- **THEN** its state entry time is that past occurrence time

### Requirement: Interview progress is shown as tally bars

The offers table, the company offers table and the dashboard Applications table
SHALL show the number of `interview` events as one tally bar per event (`I`,
`II`, `III`, …) next to the application-state pill only while the state is
`interview`, and MUST NOT show it in any other state. Future-dated events SHALL
be counted.

#### Scenario: Interviewing offer shows tally bars

- **WHEN** an offer in `interview` has two `interview` events
- **THEN** its row shows `II` next to the Interview pill

#### Scenario: A single interview is one bar

- **WHEN** an offer in `interview` has one `interview` event
- **THEN** its row shows `I`

#### Scenario: Scheduled interview is counted

- **WHEN** an offer in `interview` has one completed and one future-dated `interview` event
- **THEN** its row shows `II`

#### Scenario: Count is hidden outside the interview state

- **WHEN** an offer in `applied` has an `interview` event
- **THEN** its row shows no interview bars

#### Scenario: Interview state without events shows no badge

- **WHEN** an offer in `interview` has no `interview` events
- **THEN** its row shows no interview badge

#### Scenario: Reopened offer shows the bars

- **WHEN** an `interview` event reopens a `negative` offer
- **THEN** the offer is in `interview` and its row shows the bars

#### Scenario: Every listing surface shows the same bars

- **WHEN** an interviewing offer appears in the offers table, its company page or the dashboard Applications table
- **THEN** each of those tables shows the same number of bars

### Requirement: Interview dates are exposed and listed

Every offer-list response for an offer with interview events SHALL include their
occurrence dates. The badge tooltip SHALL list those dates in chronological
order, including future-dated events.

#### Scenario: Tooltip lists the event dates

- **WHEN** the user hovers a badge for an offer with events dated 9 December and 12 December
- **THEN** the tooltip lists 9 December before 12 December

#### Scenario: Future interview appears in the tooltip

- **WHEN** an offer has a completed interview and a future-dated interview
- **THEN** the tooltip lists both dates

#### Scenario: Every listing surface shows the same dates

- **WHEN** an interviewing offer appears in the offers table, its company page or the dashboard Applications table
- **THEN** each badge lists the same dates
