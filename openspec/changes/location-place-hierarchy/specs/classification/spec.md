# Spec Delta

## ADDED Requirements

### Requirement: Location strings are read as alternatives

The system SHALL read a location string as a list of alternatives, split on
`;`, `,`, `·`, `|`, `/`, parentheses and ` - `, and SHALL evaluate each
alternative independently. Evaluating one alternative MUST NOT change
another's contribution, and adding an alternative MUST NOT lower the
returned location affinity.

#### Scenario: A semicolon list becomes alternatives

- **WHEN** an offer's location names several places separated by `;`
- **THEN** the system evaluates each place as its own alternative

#### Scenario: Order does not matter

- **WHEN** the same alternatives are presented in a different order
- **THEN** the location affinity is unchanged

#### Scenario: More alternatives never lower the score

- **WHEN** an alternative that scores higher than the current best is added
- **THEN** the location affinity rises to that alternative's score
- **AND** when a lower-scoring alternative is added, the location affinity is unchanged

#### Scenario: A repeated alternative changes nothing

- **WHEN** the same alternative appears twice in one location string
- **THEN** the location affinity equals the score of a single occurrence

### Requirement: Description geography is a fallback

The system SHALL use description geography only when the location yields no
place evidence. Description evidence MUST NOT affect remote policy
detection, and it MUST NOT be added to a location that already resolved a
place.

#### Scenario: Location resolves a place

- **WHEN** the offer location resolves to at least one place
- **THEN** description geography is not scored

#### Scenario: Location resolves nothing

- **WHEN** the offer location resolves to no place
- **THEN** the system scores the places found in the description

#### Scenario: Description never changes policy

- **WHEN** the description matches a place or a remote phrase
- **THEN** the location affinity may use the place
- **AND** the derived remote policy is unaffected by description geography

## MODIFIED Requirements

### Requirement: Location affinity is computed from the current profile

The system SHALL compute location affinity when an offer is read, from the
offer's location, its description and the current profile's place values.
Each alternative SHALL be scored on the axis its derived policy selects:
`window` for a remote alternative, and `live` for an onsite, hybrid or
unknown alternative. An unknown alternative SHALL use `window` only when it
has no `live` value. The returned score SHALL be the highest alternative
score.

#### Scenario: Remote alternative uses window values

- **WHEN** an alternative states a remote policy and names a region or timezone
- **THEN** its contribution comes from `window` values
- **AND** no city or country `live` values are charged for it

#### Scenario: Onsite alternative uses live values

- **WHEN** an alternative states an onsite or hybrid policy and names a place
- **THEN** its contribution comes from `live` values

#### Scenario: The best alternative wins

- **WHEN** a location lists several alternatives with different values
- **THEN** the location affinity equals the highest alternative's contribution

#### Scenario: Reading an offer with matching location terms

- **WHEN** an offer is read and its location or description matches places in the current profile
- **THEN** the system returns a location affinity equal to the highest alternative's contribution
- **AND** it returns the matched place, axis and value as reasons

#### Scenario: Description terms do not change remote policy

- **WHEN** an offer's description matches a place
- **THEN** the location affinity may include that place
- **AND** the offer's remote policy remains the value derived by the fixed detector

#### Scenario: Unknown alternative prefers live values

- **WHEN** an alternative names a place but states no policy
- **THEN** its `live` value is used
- **AND** its `window` value is used only when no `live` value is available

#### Scenario: Changing the profile changes location affinity

- **WHEN** the user changes a place value in the current profile
- **THEN** the next read computes location affinity from the new value
- **AND** no reclassification step is required

### Requirement: Remote policy detection is fixed

The system SHALL detect full remote, hybrid, onsite and unknown policies from
each location alternative and from the description using fixed phrase rules.
When alternatives disagree, the most permissive detected policy SHALL become
the offer policy, ordered full remote, hybrid, onsite, unknown. The user MUST
NOT edit the detection phrases through the application.

#### Scenario: Full remote detection

- **WHEN** an alternative or the description contains a full-remote phrase
- **THEN** that text yields the full remote policy

#### Scenario: Hybrid detection

- **WHEN** one alternative contains both a remote and an onsite phrase, or a hybrid phrase
- **THEN** that alternative yields the hybrid policy

#### Scenario: Onsite detection

- **WHEN** an alternative contains an onsite phrase and no remote or hybrid phrase
- **THEN** that alternative yields the onsite policy

#### Scenario: Unknown detection

- **WHEN** no text yields remote, hybrid or onsite
- **THEN** the offer policy is unknown

#### Scenario: A remote alternative beats a hybrid one

- **WHEN** one alternative yields remote and another yields hybrid
- **THEN** the offer policy is full remote
- **AND** the hybrid alternative does not make the offer hybrid

#### Scenario: Independent alternatives are not combined

- **WHEN** one alternative states remote and a different alternative states onsite
- **THEN** the offer policy is full remote
- **AND** it is not hybrid

### Requirement: Score reasons are available for title and location affinity

The system SHALL return the matched terms and weights that produced title
affinity, and for location affinity the winning alternative, the place it
resolved to, the axis used, that place's contribution and any unmapped
alternatives. Reasons SHALL be computed from the current profile and MUST NOT
be read from a stored field.

#### Scenario: Explaining a title affinity

- **WHEN** an offer's title affinity is returned
- **THEN** the response includes the title terms and weights that matched

#### Scenario: Explaining a location affinity

- **WHEN** an offer's location affinity is returned
- **THEN** the response names the winning alternative and its place
- **AND** it reports the axis and value that produced the score

#### Scenario: Explaining an unmapped alternative

- **WHEN** an alternative matches no place
- **THEN** the reasons list it as unmapped rather than omitting it silently
