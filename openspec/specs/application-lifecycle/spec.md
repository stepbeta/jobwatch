# application-lifecycle Specification

## Purpose

Defines the application tracking lifecycle for an offer: its state vocabulary,
the saved shortlist, manual and event-driven transitions, automatic ghosting
when a listing disappears, and the dashboard views that present it.

## Requirements

### Requirement: Application state vocabulary

Every offer SHALL hold exactly one application state from `none`, `saved`,
`applied`, `interview`, `offer`, `accepted`, `turned_down` or `negative`.
`none` SHALL be the default for a newly created offer. `todo`, `responded`,
`maybe` and `positive` MUST be rejected as invalid values.

#### Scenario: New offer starts at none

- **WHEN** a scan or a manual import creates an offer
- **THEN** its application state is `none`

#### Scenario: Removed value is rejected

- **WHEN** a client updates an offer with `application_state = "todo"`
- **THEN** the request returns `400 validation_failed` and the state is unchanged

#### Scenario: State list is validated

- **WHEN** an offer list request filters on `application_state=accepted,turned_down`
- **THEN** only offers in those two states are returned

### Requirement: Saved is an application state

Saving an offer SHALL be the `saved` application state, not an independent
bookmark. Setting an offer to `saved` SHALL record the current server time in
`saved_at`. Moving an offer to any other state SHALL clear `saved_at`. A saved
offer MUST NOT be treated as an application.

#### Scenario: Offering saved records the timestamp

- **WHEN** the user sets an offer from `none` to `saved`
- **THEN** its state is `saved` and `saved_at` is set to the current server time

#### Scenario: Applying a saved offer clears the timestamp

- **WHEN** a `cv_sent` event is recorded on a `saved` offer
- **THEN** its state becomes `applied` and `saved_at` is cleared

#### Scenario: Unsaving returns to none

- **WHEN** the user sets a `saved` offer back to `none`
- **THEN** its state is `none` and `saved_at` is cleared

#### Scenario: Saved is not an application

- **WHEN** an offer is in `saved`
- **THEN** it does not appear in the applications view or its refresh scope

### Requirement: Manual state changes are free-form

The user SHALL be able to set any valid application state manually. A manual
state change MUST NOT create a timeline event and MUST NOT trigger a transition
derived from existing events.

#### Scenario: Manual advance to offer

- **WHEN** the user changes an offer from `interview` to `offer`
- **THEN** the state is `offer` and no timeline event is created

#### Scenario: Manual correction after a rejection

- **WHEN** the user changes a `negative` offer to `applied`
- **THEN** the state is `applied` and no event is created

### Requirement: CV sent opens the application

Creating a `cv_sent` event SHALL set the state to `applied` when the current
state is `none`, `saved` or `negative`. It MUST NOT change an offer already in
`applied`, `interview`, `offer`, `accepted` or `turned_down`. The event is
always recorded. The transition depends on the state at creation time, not on
the event's `occurred_at`.

#### Scenario: First CV opens the application

- **WHEN** a `cv_sent` event is created on an offer in `none`
- **THEN** the state becomes `applied`

#### Scenario: Re-application reopens a negative offer

- **WHEN** a `cv_sent` event is created on a `negative` offer
- **THEN** the state becomes `applied`, even when the event is backdated

#### Scenario: CV sent never downgrades

- **WHEN** a `cv_sent` event is created on an `interview` offer
- **THEN** the state stays `interview`

### Requirement: Rejection closes the application

Creating a `rejected` event SHALL set the state to `negative` from any current
state, including `none`, `saved`, `offer`, `accepted` and `turned_down`. An
offer already in `negative` SHALL stay in `negative`. The event is always
recorded.

#### Scenario: Rejection after applying

- **WHEN** a `rejected` event is created on an `applied` offer
- **THEN** the state becomes `negative`

#### Scenario: Rejection after accepting

- **WHEN** a `rejected` event is created on an `accepted` offer
- **THEN** the state becomes `negative`

#### Scenario: Repeated rejection is idempotent

- **WHEN** a `rejected` event is created on a `negative` offer
- **THEN** the state stays `negative` and the event is recorded

### Requirement: Inbound rejection shortcut

When recording an inbound message, the user interface SHALL offer a "this is a
rejection" shortcut. Using it SHALL record a `rejected` event with the same
description and occurrence time and SHALL apply the rejection transition. It
MUST NOT create a separate `message_received` event.

#### Scenario: Rejection email is recorded as a rejection

- **WHEN** the user records a message and enables the rejection shortcut
- **THEN** one `rejected` event is stored and the state becomes `negative`

### Requirement: Automatic ghosting on disappearance

When a successful scan transitions an offer from `active` to `disappeared` and
its application state is `applied` or `interview`, the system SHALL create a
`ghosted` event and set the state to `negative` in the same transaction. The
event SHALL use the time the offer was last seen. Other states and
already-disappeared offers MUST NOT be ghosted, and the migration MUST NOT
backfill history. A disappearance that the scan guard rejects is not a
successful transition and MUST NOT ghost.

#### Scenario: Applied offer is ghosted

- **WHEN** a scan no longer lists an `applied` offer and no other successfully scanned source lists it
- **THEN** the offer becomes `disappeared`, one `ghosted` event is created, and its state becomes `negative`

#### Scenario: Interviewing offer is ghosted

- **WHEN** a scan no longer lists an `interview` offer and no other successfully scanned source lists it
- **THEN** one `ghosted` event is created and its state becomes `negative`

#### Scenario: Ghost event uses the last-seen time

- **WHEN** an applied offer was last seen two days before the scan that no longer lists it
- **THEN** the `ghosted` event's occurrence time is that last-seen time, not the scan time

#### Scenario: Offer stage is not ghosted

- **WHEN** a scan no longer lists an offer whose state is `offer`
- **THEN** the offer becomes `disappeared` but keeps `offer` and no `ghosted` event is created

#### Scenario: Saved and none offers are not ghosted

- **WHEN** a scan no longer lists an offer in `saved` or `none`
- **THEN** the offer becomes `disappeared`, keeps its state and no `ghosted` event is created

#### Scenario: Repeated scan does not duplicate the event

- **WHEN** a later scan runs after an offer was already ghosted
- **THEN** no additional `ghosted` event is created

#### Scenario: Reappearance and second disappearance

- **WHEN** a ghosted offer reappears and later disappears again
- **THEN** a second `ghosted` event is created and the state becomes `negative`

#### Scenario: Rejected disappearance does not ghost

- **WHEN** a scan is rejected by the empty or suspicious-drop guard
- **THEN** the offer keeps its listing and application state and no `ghosted` event is created

### Requirement: Event edits and deletions do not recompute state

Application transitions SHALL be applied only when an event is created. Updating
an event's type, description or occurrence time, and deleting an event, MUST NOT
change the application state.

#### Scenario: Editing a message into a rejection

- **WHEN** an existing `message_received` event is changed to `rejected`
- **THEN** the application state is unchanged

#### Scenario: Deleting the rejection

- **WHEN** a `rejected` event is deleted
- **THEN** the offer stays `negative` until the user changes it

### Requirement: Dashboard sections and application toggle

The dashboard SHALL show `saved` offers in a Saved section and all other
non-`none` offers in an Applications section. Both sections SHALL show offers
regardless of listing state. Applications SHALL provide one
`Hide closed applications` toggle, off by default, that hides `negative` offers
while keeping `accepted` and `turned_down` visible. Refresh SHALL scan only the
enabled sources behind all applications matching the filter. The toggle SHALL
persist in the dashboard URL as `closed=1`.

#### Scenario: Default shows every application

- **WHEN** the dashboard opens without a filter query
- **THEN** `negative` applications are visible alongside the other states

#### Scenario: Hide closed keeps accepted applications

- **WHEN** the `Hide closed applications` toggle is on
- **THEN** `negative` offers are hidden while `accepted` and `turned_down` remain visible

#### Scenario: Disappeared listings remain visible

- **WHEN** an offer's listing state is `disappeared`
- **THEN** it remains in its dashboard section
- **AND** its listing state is readable from the section table

#### Scenario: Refresh follows the visible applications

- **WHEN** the user refreshes with the hide-closed toggle on while page 2 is visible
- **THEN** only sources behind the applications matching the filter are scanned
- **AND** rows on page 1 and page 2 are both included
- **AND** sources behind hidden applications are not scanned

#### Scenario: Toggle survives a reload

- **WHEN** the dashboard URL contains `closed=1`
- **THEN** the hide-closed toggle is restored on load

### Requirement: Dashboard applications are paginated

The dashboard Applications section SHALL show 20 rows per page and provide
Previous and Next controls with a visible `start–end of total` range. A page
above 1 SHALL persist in the dashboard URL as `page=N`; page 1 SHALL be the
bare dashboard URL. Changing the hide-closed toggle SHALL reset the page to 1.
A page beyond the available range SHALL be clamped to the last page.

#### Scenario: Next page shows older applications

- **WHEN** the Applications section has more than 20 matching offers and the user activates Next
- **THEN** the next 20 offers are shown and the URL contains the new page

#### Scenario: Previous page returns to newer applications

- **WHEN** the user is on page 2 or later and activates Previous
- **THEN** the previous page of offers is shown

#### Scenario: Range names the visible rows and the total

- **WHEN** 57 applications match the filter on page 2
- **THEN** the pager reads `21–40 of 57`

#### Scenario: Page survives a reload

- **WHEN** the dashboard URL contains `page=2`
- **THEN** page 2 of the Applications section is restored on load

#### Scenario: Changing the toggle returns to the first page

- **WHEN** the user changes the hide-closed toggle while on page 2
- **THEN** the Applications section returns to page 1

#### Scenario: Out-of-range page is clamped

- **WHEN** the stored page is greater than the last page after the filter or data changes
- **THEN** the last available page is shown

#### Scenario: Single page hides the pager

- **WHEN** 20 or fewer applications match the filter
- **THEN** no Previous or Next control is shown

### Requirement: Existing data is migrated

Upgrading an existing database SHALL map `todo` and `maybe` to `none`,
`responded` to `applied`, and `positive` to `accepted`. An offer with
`saved_at` set and a `todo` or `maybe` state SHALL become `saved`; an offer with
`saved_at` set and any other state SHALL keep that state and clear `saved_at`.
The default application state SHALL become `none`. No offer, event, note,
snapshot or provenance row is deleted.

#### Scenario: Default state is migrated

- **WHEN** an existing `todo` offer without a bookmark is migrated
- **THEN** its state is `none`

#### Scenario: Bookmarked pre-application offer becomes saved

- **WHEN** an existing `todo` offer has `saved_at` set
- **THEN** its state is `saved` and it keeps its `saved_at`

#### Scenario: Closed application keeps its stage

- **WHEN** an existing `applied` offer has `saved_at` set
- **THEN** its state remains `applied` and `saved_at` is cleared

#### Scenario: History is preserved

- **WHEN** the migration completes
- **THEN** every offer ID and every event, note, snapshot and provenance row still exists

### Requirement: Scan summary reports ghosted offers

The scan summary SHALL report how many offers were automatically ghosted during
the scan, separately from the total number of disappeared offers.

#### Scenario: Ghosted count is reported

- **WHEN** a scan ghosts two applied offers
- **THEN** its summary reports two disappeared offers and two ghosted offers

### Requirement: Date-only event times keep the entered date

When the user records or edits a timeline event with a date and no time, the
web UI SHALL send an RFC3339 instant at local midnight in the user's UTC
offset. The API SHALL continue to interpret a bare `YYYY-MM-DD` value as UTC
midnight for callers that send one. The date shown to the user MUST be the
date that was entered.

#### Scenario: Date-only event in a negative-offset zone

- **WHEN** a user in `America/New_York` records an event dated 2026-11-12 with no time
- **THEN** the stored instant is 2026-11-12T05:00:00Z and the event renders as 12 Nov 2026

#### Scenario: Date-time event keeps its instant

- **WHEN** an event is recorded with a date and a time
- **THEN** the stored instant matches the local date and time the user entered

### Requirement: State transitions are recorded in a separate history

Every application-state transition SHALL be recorded in an append-only state
history with the previous state, the new state, when it took effect, when it was
recorded, its source and, for event-driven changes, the event that caused it.
Manual changes SHALL record history without creating a timeline event. A write
that leaves the state unchanged MUST record nothing. Editing or deleting an
event MUST NOT change the recorded transition.

#### Scenario: Manual change records history but no event

- **WHEN** the user changes an offer from applied to interview through the API
- **THEN** one state-history row records applied → interview
- **AND** the events timeline still has no new event

#### Scenario: Event transition is linked to its event

- **WHEN** a `cv_sent` event moves an offer from none to applied
- **THEN** the history row names applied as the new state and points at that event

#### Scenario: Ghosting is recorded as a scan change

- **WHEN** a scan ghosts an applied offer
- **THEN** the history row names the scan as its source
- **AND** its effective time is the offer's last-seen time

#### Scenario: Unchanged state writes nothing

- **WHEN** a request sets the application state to its current value
- **THEN** no state-history row is added

#### Scenario: Deleting the event keeps history

- **WHEN** an event that caused a transition is deleted
- **THEN** the state-history row remains with the same transition
- **AND** only its optional event link is cleared

### Requirement: State history is readable with stage durations

The offer detail SHALL include the state history ordered by effective time, and
each entry SHALL expose the previous state, the new state, its effective time,
its source and the duration since the previous entry. The API SHALL expose the
same history for one offer.

#### Scenario: Detail includes the history

- **WHEN** an offer detail is requested
- **THEN** the response contains the state history in chronological order

#### Scenario: Durations are reported

- **WHEN** an offer moved to applied on day 1 and to interview on day 15
- **THEN** the interview entry reports 14 days in the previous stage

#### Scenario: Backdated change keeps its recorded time

- **WHEN** an event dated before the previous transition is recorded
- **THEN** the entry shows its effective date and the time the application recorded it

### Requirement: Existing state changes are backfilled once

Upgrading an existing database SHALL derive state history from recorded events
using their occurrence times. When the derived final state disagrees with the
stored state, one reconciliation entry SHALL be appended at the offer's last
update time and labelled as recorded during migration. The backfill MUST be
idempotent and MUST NOT invent a transition time it does not know.

#### Scenario: Event chain becomes history

- **WHEN** an existing offer has `cv_sent` then `rejected` events
- **THEN** its history contains none → applied and applied → negative with the event dates

#### Scenario: Manual state is reconciled honestly

- **WHEN** an existing offer's stored state cannot be explained by its events
- **THEN** one reconciliation entry records the stored state at the last update time and is labelled as a migration record

#### Scenario: Backfill does not duplicate

- **WHEN** the backfill runs again on a database that already has history
- **THEN** no duplicate rows are created

### Requirement: State age rules are configurable per state

The system SHALL store one age rule per application state with a clock (`time in
state` or `time since last activity`), a warning threshold and a stale
threshold, in days. A threshold of zero SHALL disable that level. The rules
SHALL be readable and writable through the API and editable in a Tracking tab on
the Settings page.

#### Scenario: A rule is edited

- **WHEN** the user changes the applied warning threshold to 10 days
- **THEN** the API returns 10 for that rule and the Settings tab shows it after a reload

#### Scenario: A threshold is disabled

- **WHEN** a rule's stale threshold is zero
- **THEN** the rule can warn but never report stale

#### Scenario: Invalid rules are rejected

- **WHEN** a rule has a negative threshold or a warning threshold greater than its stale threshold
- **THEN** the request returns `400 validation_failed` and no rule changes

### Requirement: Age rules are seeded with documented defaults

The migration SHALL seed applied at 14/30 days in state, interview at 7/14 days
since last activity, offer at 5/10 days in state, and SHALL leave saved and
terminal states disabled.

#### Scenario: Defaults are seeded

- **WHEN** the migration completes
- **THEN** applied warns at 14 days and is stale at 30 days in state
- **AND** offer warns at 5 days and is stale at 10 days in state

#### Scenario: Interview uses activity

- **WHEN** the interview rule uses the activity clock
- **THEN** its age is measured from the later of entering interview and the last event

### Requirement: Staleness is computed from the configured rule

Each offer SHALL report a staleness level of ok, warn or stale plus the age in
days that produced it. A state without an enabled rule SHALL report ok. The
state clock SHALL measure from the time the current state was entered; the
activity clock SHALL measure from the later of that entry and the last event.

#### Scenario: Applied reaches warning

- **WHEN** an applied offer has been in that state for 14 days
- **THEN** it reports warn

#### Scenario: Offer reaches stale

- **WHEN** an offer-state application has been in that state for 10 days
- **THEN** it reports stale

#### Scenario: Terminal state is never stale

- **WHEN** an offer is accepted and the accepted rule is disabled
- **THEN** it reports ok

#### Scenario: Recent activity resets the interview clock

- **WHEN** an interview offer entered the state 20 days ago but has an event 2 days ago
- **THEN** its activity age is 2 days and it does not warn

### Requirement: Staleness is visible where applications are listed

The offers list, the dashboard Applications table and the offer header SHALL show
the staleness level as a badge whose tooltip names the clock and the age. A
warning SHALL be visually distinct from a stale warning and from the existing
state pills.

#### Scenario: Badge appears in the list

- **WHEN** an offer reports warn or stale
- **THEN** its row shows the matching badge

#### Scenario: Badge explains itself

- **WHEN** the user hovers the badge
- **THEN** the tooltip says how long the offer has been in the state or without activity

#### Scenario: Healthy offers show no badge

- **WHEN** an offer reports ok
- **THEN** no staleness badge is rendered

### Requirement: Dashboard toggle reports the closed count

The dashboard's "Hide closed applications" toggle SHALL show how many
applications are closed out of the total, and, when hiding is on, how many are
hidden out of the total. The count SHALL include every application, not only
the rows currently rendered.

#### Scenario: Count while showing everything

- **WHEN** the dashboard has 20 applications and 8 are negative
- **THEN** the toggle reads "Hide closed applications (8 of 20)"

#### Scenario: Count while hiding

- **WHEN** the hide-closed toggle is on
- **THEN** the toggle reports 8 hidden of 20 total

#### Scenario: Empty dashboard

- **WHEN** there are no applications
- **THEN** the toggle shows no count

### Requirement: State history survives an offer merge

Merging an offer SHALL move its state history to the kept offer in the same
transaction. When the kept offer adopts the absorbed offer's state, the moved
history and its adopted entry time represent the transition; no synthetic
merge row is required. A split SHALL leave history on the original offer and
start the new offer with no history.

#### Scenario: Merge moves history

- **WHEN** an offer with history is merged into another
- **THEN** the kept offer's history contains both offers' entries

#### Scenario: Adopted state keeps its age

- **WHEN** the kept offer adopts an applied state from the absorbed offer
- **THEN** its state entry time is the absorbed offer's applied time

#### Scenario: Split starts fresh

- **WHEN** provenance rows are split into a new offer
- **THEN** the new offer has no state history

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
