# place-preferences Specification

## Purpose

Defines the place vocabulary that location text is matched against, its
single-parent hierarchy and alias matching, and the single per-profile
`fit` value that location affinity is built from.

## Requirements

### Requirement: Places form a single-parent hierarchy

The system SHALL store places in one shared vocabulary. Every place SHALL
have exactly one parent except the single root, and SHALL have a kind of
globe, region, country, city or timezone. A place MUST NOT be its own
ancestor.

#### Scenario: Creating a child place

- **WHEN** a place is created with a parent and a known kind
- **THEN** the system stores it as a child of exactly that parent
- **AND** it appears under that parent when the hierarchy is listed

#### Scenario: Moving a place replaces its parent

- **WHEN** a place that already has a parent is given a different parent
- **THEN** the system moves it under the new parent
- **AND** it never has more than one parent
- **AND** a move that would make the place its own ancestor is rejected

#### Scenario: Rejecting a cycle

- **WHEN** an edit would make a place its own ancestor
- **THEN** the system rejects the edit and leaves the hierarchy unchanged

### Requirement: Names and aliases determine what a place matches

The system SHALL match place names through aliases, case-insensitively,
with diacritics folded and on whole tokens. A place SHALL have at least
one alias and the same alias MUST NOT resolve to two places. Two aliases
of one place MAY resolve to it.

#### Scenario: Diacritics and case are ignored

- **WHEN** a location segment is written with different case or accents than its alias
- **THEN** the system matches the place

#### Scenario: Ambiguous alias is rejected

- **WHEN** an alias is added to a place while another place already claims it
- **THEN** the system rejects the alias and keeps the existing owner

#### Scenario: Several aliases resolve to one place

- **WHEN** a place has more than one alias and a segment matches any of them
- **THEN** the system resolves that segment to that place

### Requirement: Matching chooses the most specific place

When several aliases match a segment, the system SHALL choose the most
specific ancestor-related place first; otherwise it SHALL choose the match
covering the longest token span, and when spans tie the deepest place in the
hierarchy. A segment MUST be charged to at most one place.

#### Scenario: Longer alias wins

- **WHEN** a segment contains both a short alias and a longer alias of another place
- **THEN** the system resolves the segment to the place with the longer alias

#### Scenario: City wins over its country

- **WHEN** a segment names a city and its country and both are in the vocabulary
- **THEN** the system resolves the segment to the city only

#### Scenario: No single-charge duplication

- **WHEN** a segment is resolved to a city
- **THEN** the city's country does not also contribute a value for that segment

### Requirement: Place values are absolute and per profile

The system SHALL store at most one `fit` value per profile and place. A value
MUST NOT be added to an ancestor's value: a place's contribution is the value
of the nearest place in the ancestor-or-self chain that has an explicit value.
Values SHALL be bounded to −100..100.

#### Scenario: Explicit value replaces inheritance

- **WHEN** a place and its ancestor both have a value
- **THEN** the place's contribution is its own value only

#### Scenario: No value anywhere makes no contribution

- **WHEN** neither a place nor any of its ancestors has a value
- **THEN** the place contributes nothing to the score

#### Scenario: Out-of-range value is rejected

- **WHEN** a value outside −100..100 is saved
- **THEN** the system rejects the save and reports the allowed range

### Requirement: A place value expresses employment fit

A place value SHALL express how plausible it is that an employer based in
that place can employ the user, given where the user lives. It MUST NOT be a
residence preference: offers naming the same place SHALL receive the same
value whatever their remote policy.

#### Scenario: Remote and onsite score the same place

- **WHEN** two offers name the same place and derive different remote policies
- **THEN** both receive the same place value

#### Scenario: The globe fits an unrestricted alternative

- **WHEN** an alternative reads `anywhere in the world`
- **THEN** it resolves to the globe and uses the globe's value

### Requirement: The vocabulary is shared while values are per profile

The system SHALL keep the place hierarchy and its aliases shared by all
search profiles. Place values SHALL belong to one profile and MUST NOT
affect another profile's scores.

#### Scenario: Adding a place affects every profile

- **WHEN** a place is added to the vocabulary
- **THEN** every profile can reference it

#### Scenario: A value change affects one profile

- **WHEN** a profile's place value changes
- **THEN** only that profile's location affinity changes

### Requirement: Unmapped location text is reported, never invented

When a location segment matches no place, the system SHALL report the
segment as unmapped and MUST NOT invent a place, alias or value for it.
An unmapped segment SHALL contribute no place value.

#### Scenario: Segment with no match

- **WHEN** a location segment matches no alias in the vocabulary
- **THEN** the system reports it as unmapped in the score reasons
- **AND** the segment contributes nothing to the score

### Requirement: Places and aliases can be edited

The system SHALL let the user create a place under an existing parent with a
known kind, rename it, add and remove its aliases, and delete it. A place
MUST have a parent and a kind while it exists. The seeded vocabulary SHALL be
a starting point, not a closed list.

#### Scenario: Adding a city under a country

- **WHEN** the user adds a city under an existing country
- **THEN** the system stores it under that country
- **AND** the city inherits the country's value until it is given one

#### Scenario: Adding a timezone under a region

- **WHEN** the user adds a timezone under an existing region
- **THEN** the system stores it under that region
- **AND** it can be matched from location text like any other place

#### Scenario: Renaming a place keeps its values

- **WHEN** the user renames a place
- **THEN** its aliases and every profile value that references it are unchanged

#### Scenario: A new alias takes effect on the next read

- **WHEN** the user adds an alias to a place
- **THEN** the next offer read resolves that alias to the place
- **AND** no reclassification step is required

### Requirement: Deleting a place is guarded and contained

Deleting a place SHALL be refused while it still has children. A permitted
delete SHALL remove the place's aliases and every profile value that
references it, and MUST NOT change any offer row, because offers store
location text rather than place identifiers.

#### Scenario: Refusing a delete with children

- **WHEN** the user deletes a place that has children
- **THEN** the system refuses the delete and reports the children
- **AND** the hierarchy is unchanged

#### Scenario: Deleting a leaf removes its values

- **WHEN** the user deletes a place with no children
- **THEN** the place, its aliases and its profile values are removed

#### Scenario: Deleting a place does not touch offers

- **WHEN** a place is deleted
- **THEN** no offer's title, location, description, state or history changes
- **AND** offers that referenced the place become unmapped on the next read
