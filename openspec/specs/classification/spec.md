# classification Specification

## Purpose

Defines how JobWatch separates offer facts from user search preferences and how it computes title affinity, location affinity and remote policy acceptance at read time.

## Requirements

### Requirement: Offer facts are stored independently of preferences

The system SHALL store title, location, description and remote policy as offer facts. It MUST NOT store title affinity or location affinity as offer facts. The system SHALL derive remote policy from the offer text using a fixed detector.

#### Scenario: Ingesting an offer stores facts only

- **WHEN** an offer is ingested from a source
- **THEN** the system stores its title, location, description and derived remote policy
- **AND** it does not store a title or location affinity score for that offer

#### Scenario: Manual edit refreshes remote policy

- **WHEN** the user changes an offer's location or description
- **THEN** the system derives and stores the offer's remote policy again
- **AND** it does not store title or location affinity scores

### Requirement: Title affinity is computed from the current profile

The system SHALL compute title affinity when an offer is read, using the offer title and the current search profile's title terms. The score SHALL be the sum of the weights of matching title terms. The system MUST NOT use a stored title score.

#### Scenario: Reading an offer with matching title terms

- **WHEN** an offer is read and its title matches title terms in the current profile
- **THEN** the system returns a title affinity equal to the sum of those term weights
- **AND** it returns the matched terms and weights as reasons

#### Scenario: Changing the profile changes title affinity

- **WHEN** the user changes the title terms in the current profile
- **THEN** the next read of an offer computes title affinity from the new terms
- **AND** no reclassification step is required

### Requirement: Location affinity is computed from the current profile

The system SHALL compute location affinity when an offer is read, from the
offer's location, its description and the current profile's place values.
Each alternative SHALL be resolved to one place and scored with that place's
value. The returned score SHALL be the highest alternative value, clamped to
0..100. The offer's remote policy MUST NOT change the score.

#### Scenario: Remote and onsite alternatives score alike

- **WHEN** two offers name the same place but derive different remote policies
- **THEN** their location affinity is the same

#### Scenario: The best alternative wins

- **WHEN** a location lists several alternatives with different values
- **THEN** the location affinity equals the highest alternative's value

#### Scenario: Reading an offer with matching location terms

- **WHEN** an offer is read and its location or description matches places in the current profile
- **THEN** the system returns a location affinity equal to the highest alternative's value
- **AND** it returns the matched place and value as reasons

#### Scenario: Description terms do not change remote policy

- **WHEN** an offer's description matches a place
- **THEN** the location affinity may include that place
- **AND** the offer's remote policy remains the value derived by the fixed detector

#### Scenario: Changing the profile changes location affinity

- **WHEN** the user changes a place value in the current profile
- **THEN** the next read computes location affinity from the new value
- **AND** no reclassification step is required

### Requirement: Remote policy is a fact and a user preference

The system SHALL derive each offer's remote policy from its text using a fixed detector. The user SHALL select which remote policies are acceptable. The system SHALL report the offer's remote policy and whether the current profile accepts it. It MUST NOT compute a weighted remote score.

#### Scenario: Accepted remote policy

- **WHEN** an offer's derived remote policy is selected in the current profile
- **THEN** the system reports the offer as remote-policy accepted

#### Scenario: Unaccepted remote policy

- **WHEN** an offer's derived remote policy is not selected in the current profile
- **THEN** the system reports the offer as remote-policy not accepted

#### Scenario: Unknown remote policy is accepted by default

- **WHEN** a default profile is created and the user has not changed its remote selection
- **THEN** the unknown remote policy is accepted by default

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
resolved to, that place's value and any unmapped alternatives. Reasons SHALL
be computed from the current profile and MUST NOT be read from a stored
field.

#### Scenario: Explaining a title affinity

- **WHEN** an offer's title affinity is returned
- **THEN** the response includes the title terms and weights that matched

#### Scenario: Explaining a location affinity

- **WHEN** an offer's location affinity is returned
- **THEN** the response names the winning alternative and its place
- **AND** it reports the value that produced the score

#### Scenario: Explaining an unmapped alternative

- **WHEN** an alternative matches no place
- **THEN** the reasons list it as unmapped rather than omitting it silently

### Requirement: Stored affinity scores are not used

The system SHALL ignore any legacy stored title or location score fields. It MUST NOT expose them in offer responses and MUST NOT use them for filtering, sorting or display.

#### Scenario: Legacy score fields are ignored

- **WHEN** an offer is read
- **THEN** the response does not include legacy title or location score fields
- **AND** the system computes title and location affinity from the current profile

### Requirement: Profile changes take effect on the next read

The system SHALL use the current search profile whenever title or location affinity is computed. A change to the profile SHALL affect the next read without a separate reclassification command.

#### Scenario: Profile change applies immediately

- **WHEN** the user saves a changed search profile
- **THEN** the next offer read computes title and location affinity from the changed profile
- **AND** no reclassification command is required

### Requirement: Offer queries use computed affinity

The system SHALL allow offers to be filtered and sorted by title affinity and location affinity. It SHALL apply those filters and sorts to the affinity computed from the current profile. It MUST NOT use a stored score for those operations.

#### Scenario: Filtering by title affinity

- **WHEN** the user filters offers by a minimum title affinity
- **THEN** the system returns only offers whose computed title affinity meets the minimum

#### Scenario: Sorting by location affinity

- **WHEN** the user sorts offers by location affinity
- **THEN** the system orders offers by their computed location affinity

### Requirement: Location strings are read as alternatives

The system SHALL read a location string as a list of alternatives separated
by `;`, `·`, `|`, `/` and parentheses, and SHALL evaluate each alternative
independently. A comma and the `" - "` sequence MUST stay inside an
alternative, so `Paris, France` and `Remote - Europe` remain one
alternative. Adding an alternative MUST NOT lower the returned location
affinity.

#### Scenario: A semicolon list becomes alternatives

- **WHEN** an offer's location names several places separated by `;`
- **THEN** the system evaluates each place as its own alternative

#### Scenario: A qualifier stays with its place

- **WHEN** a location alternative reads `Paris, France` or `Remote - Europe`
- **THEN** the comma or dash does not split it into separate alternatives

#### Scenario: Parenthesised workplace hint separates

- **WHEN** a location alternative reads `London (hybrid)`
- **THEN** the parenthesised text is evaluated as its own alternative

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
place evidence, splitting the description on `;`, `·`, `|`, `/`, parentheses,
commas and `" - "` because prose separates place mentions with commas.
Description place evidence MUST NOT affect remote policy detection, while
fixed remote, hybrid and onsite phrases in the description SHALL still be
detected. Description places MUST NOT be added to a location that already
resolved a place.

#### Scenario: Location resolves a place

- **WHEN** the offer location resolves to at least one place
- **THEN** description geography is not scored

#### Scenario: Location resolves nothing

- **WHEN** the offer location resolves to no place
- **THEN** the system scores the places found in the description

#### Scenario: Description mentions are split on commas

- **WHEN** the fallback description says `offices in Paris, Berlin and Rome`
- **THEN** each mentioned place is a separate alternative

#### Scenario: Description never changes policy

- **WHEN** the description matches a place
- **THEN** the location affinity may use the place
- **AND** the derived remote policy is unaffected by description places

#### Scenario: Description policy phrases still count

- **WHEN** the description contains a full-remote phrase and the location resolves a place
- **THEN** the location affinity uses only the location's place
- **AND** the offer policy is full remote
