# Spec Delta

## ADDED Requirements

### Requirement: Offers can be hidden by the user

An offer SHALL carry an optional hidden time independent of its listing state
and application state. Hiding or unhiding an offer SHALL NOT create an event,
change its application state or delete data. Scans SHALL NOT change the hidden
time.

#### Scenario: Hiding an offer

- **WHEN** the user hides an offer
- **THEN** its hidden time is recorded and its other fields are unchanged

#### Scenario: Hiding is not a state change

- **WHEN** an applied offer is hidden
- **THEN** it remains applied and gains no timeline event

#### Scenario: A scan keeps the hide

- **WHEN** a scan sees a hidden offer again
- **THEN** the offer stays hidden

#### Scenario: Undo restores visibility

- **WHEN** the user undoes a hide
- **THEN** the hidden time is cleared

### Requirement: Hidden offers are excluded from the offers list by default

The offers list SHALL exclude hidden offers unless the request asks to include
them or to show only them. The total in the response SHALL reflect the applied
filter. Other views MUST NOT be required to change.

#### Scenario: Default list omits hidden offers

- **WHEN** the offers list is requested without a hidden parameter
- **THEN** hidden offers are absent and the total excludes them

#### Scenario: Hidden offers can be reviewed

- **WHEN** the list requests hidden offers
- **THEN** only hidden offers are returned

#### Scenario: Included offers appear

- **WHEN** the list asks to include hidden offers
- **THEN** hidden and visible offers are returned together

### Requirement: Merge and split preserve visibility intent

Merging two offers SHALL keep the result hidden only when both offers were
hidden. Splitting SHALL give the new offer the original's hidden time.

#### Scenario: One visible offer keeps the merge visible

- **WHEN** a hidden offer is merged into a visible offer
- **THEN** the kept offer is visible

#### Scenario: Both hidden stay hidden

- **WHEN** two hidden offers are merged
- **THEN** the kept offer remains hidden

#### Scenario: Split keeps the hide

- **WHEN** provenance is split from a hidden offer
- **THEN** the new offer is hidden as well

### Requirement: Offer search matches titles by default

The `q` search SHALL match the offer title. It SHALL match the description only
when the request explicitly asks to include descriptions. An empty query SHALL
apply no text filter. Company filtering SHALL remain a separate parameter.

#### Scenario: A description mention does not match

- **WHEN** an offer titled "Enterprise Account Executive" mentions DevOps only in its description
- **THEN** searching "devops" does not return it by default

#### Scenario: Title match is returned

- **WHEN** an offer titled "DevOps Engineer" matches "devops"
- **THEN** the default search returns it

#### Scenario: Descriptions are opt-in

- **WHEN** the request enables description search
- **THEN** an offer whose description matches is returned

#### Scenario: Invalid query is a client error

- **WHEN** the text is not a valid full-text expression
- **THEN** the request returns `400 invalid_query`
