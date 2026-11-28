# Spec Delta

## ADDED Requirements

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
