# Spec Delta

## Purpose

Defines the place vocabulary that location text is matched against, its
single-parent hierarchy and alias matching, and the per-profile absolute
values on the live and window axes that location affinity is built from.

## ADDED Requirements

### Requirement: Places form a single-parent hierarchy

The system SHALL store places in one shared vocabulary. Every place SHALL
have exactly one parent except the single root, and SHALL have a kind of
globe, region, country, city or timezone. A place MUST NOT be its own
ancestor.

#### Scenario: Creating a child place

- **WHEN** a place is created with a parent and a known kind
- **THEN** the system stores it as a child of exactly that parent
- **AND** it appears under that parent when the hierarchy is listed

#### Scenario: Rejecting a second parent

- **WHEN** a place that already has a parent is given a different parent
- **THEN** the system rejects the change and keeps the original parent

#### Scenario: Rejecting a cycle

- **WHEN** an edit would make a place its own ancestor
- **THEN** the system rejects the edit and leaves the hierarchy unchanged

### Requirement: Comments and aliases determine what a place matches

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

The system SHALL store at most one value per profile, place and axis. A
value MUST NOT be added to an ancestor's value: the place's score
contribution is the value of the nearest place in the ancestor-or-self
chain that has an explicit value on that axis. Values SHALL be bounded to
−100..100.

#### Scenario: Explicit value replaces inheritance

- **WHEN** a place and its ancestor both have a value on the same axis
- **THEN** the place's contribution is its own value only

#### Scenario: No value anywhere makes no contribution

- **WHEN** neither a place nor any of its ancestors has a value on the axis
- **THEN** the place contributes nothing to the score

#### Scenario: Out-of-range value is rejected

- **WHEN** a value outside −100..100 is saved
- **THEN** the system rejects the save and reports the allowed range

### Requirement: Place values are carried on two axes

The system SHALL support two value axes: `live`, meaning willingness to be
based in the place, and `window`, meaning ability to work from the current
location. Cities and countries SHALL carry `live` values, timezones SHALL
carry `window` values, regions MAY carry both, and the globe SHALL carry a
`window` value.

#### Scenario: City carries only live

- **WHEN** a value is saved on a city for the `window` axis
- **THEN** the system rejects it and explains that cities use `live`

#### Scenario: Timezone carries only window

- **WHEN** a value is saved on a timezone for the `live` axis
- **THEN** the system rejects it and explains that timezones use `window`

#### Scenario: Region carries both

- **WHEN** a region is given a `live` value and a different `window` value
- **THEN** the system stores both and reports them separately

#### Scenario: Globe carries a window value

- **WHEN** the globe place has a `window` value
- **THEN** an unrestricted alternative such as "anywhere in the world" can use it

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
