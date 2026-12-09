# search-profiles Specification

## Purpose

Defines how JobWatch stores user search profiles, how term weights and remote policy preferences are chosen, and how profiles are seeded, validated and selected for scoring.

## Requirements

### Requirement: Search profiles are persisted

The system SHALL store search profiles. Each profile SHALL contain a name,
title terms, place values and a remote policy selection. The system SHALL
support more than one profile in storage.

#### Scenario: Reading a profile

- **WHEN** the user opens a search profile
- **THEN** the system returns its name, title terms, place values and remote policy selection

#### Scenario: Multiple profiles in storage

- **WHEN** more than one search profile exists
- **THEN** the system can list and select each profile by its identifier

### Requirement: A default profile is seeded from the current hardcoded decisions

The system SHALL create a default search profile during migration. The
default profile SHALL contain the title terms currently hardcoded in the
classifier and a seeded place-fit ladder: the user's own country highest,
Europe and nearby countries below it, the globe lower, and zero for distant
regions, with cities inheriting their country. It SHALL select the remote
policies that match the current target, with unknown accepted.

#### Scenario: Default profile preserves current terms

- **WHEN** the migration creates the default profile
- **THEN** its title terms and weights match the current hardcoded classifier tables

#### Scenario: Default profile seeds place values

- **WHEN** the migration creates the default profile
- **THEN** `France` carries the highest seeded value and the United States carries 0
- **AND** every city inherits its country's value instead of storing its own

#### Scenario: Default remote selection

- **WHEN** the migration creates the default profile
- **THEN** full remote and unknown policies are accepted
- **AND** hybrid and onsite policies are not accepted

### Requirement: Profile editor is organized as tabs

The Settings page SHALL present the search profile editor as tabs: Profile,
Title terms, Places and Remote. Switching tabs SHALL preserve unsaved edits,
and one Save SHALL apply the whole profile. The active tab SHALL be part of
the page URL.

#### Scenario: Switching tabs preserves edits

- **WHEN** the user edits a title term and switches to the Remote tab
- **THEN** the title term edit is still present when the user returns

#### Scenario: Switching tabs preserves a place value

- **WHEN** the user sets a place value and switches to another tab
- **THEN** the place value is still present when the user returns

#### Scenario: One save applies every tab

- **WHEN** the user changes a term and a remote policy, then saves
- **THEN** both changes are stored in the same profile update

#### Scenario: Validation reveals a hidden tab

- **WHEN** the user saves while a field on another tab is invalid
- **THEN** the editor switches to the tab containing the field
- **AND** the error is shown there

#### Scenario: Active tab survives a reload

- **WHEN** the Settings URL names a tab
- **THEN** the editor opens on that tab

### Requirement: Term weights use selectable buckets

The system SHALL offer three or five weight buckets for title terms. The
buckets SHALL map to numeric weights. The system SHALL allow advanced users
to enter numeric weights for a title term. Place values SHALL use direct
numeric entry instead of buckets.

#### Scenario: Choosing a five-bucket scale

- **WHEN** the user selects the five-bucket scale
- **THEN** the system offers strong positive, mild positive, neutral, mild negative and strong negative buckets

#### Scenario: Choosing a three-bucket scale

- **WHEN** the user selects the three-bucket scale
- **THEN** the system offers positive, neutral and negative buckets

#### Scenario: Entering a numeric weight

- **WHEN** the user opens the advanced weight option for a title term
- **THEN** the system accepts a numeric weight for that term

#### Scenario: Place values are numeric

- **WHEN** the user edits a place value
- **THEN** the editor accepts a number within the allowed range
- **AND** it does not offer weight buckets

### Requirement: Remote policy is selected with checkboxes

The system SHALL present remote policies as a multi-select checkbox set. The system SHALL allow selecting full remote, hybrid, onsite and unknown. The system MUST NOT assign numeric weights to remote policies.

#### Scenario: Selecting accepted policies

- **WHEN** the user checks full remote and unknown
- **THEN** the profile accepts offers with full remote or unknown policy
- **AND** it does not accept offers with hybrid or onsite policy

### Requirement: The profile editor explains term effects

The system SHALL provide concise explanatory text for title terms, place
values and remote policy selection. The text SHALL state that positive
terms raise title affinity, negative terms lower it, neutral terms only
appear in reasons, place values drive location affinity, and remote policy
is a membership check.

#### Scenario: Reading the title terms explanation

- **WHEN** the user opens the title terms section
- **THEN** the system explains that positive terms raise title affinity and negative terms lower it

#### Scenario: Reading the remote policy explanation

- **WHEN** the user opens the remote policy section
- **THEN** the system explains that the policy is detected from the offer text and the user selects which policies are acceptable

#### Scenario: Reading the place values explanation

- **WHEN** the user opens the Places tab
- **THEN** the system explains that place values drive location affinity and never the remote policy

### Requirement: Profile input is validated

The system SHALL reject empty terms, invalid numeric weights and place values
outside the allowed range. It SHALL keep the profile unchanged when validation
fails.

#### Scenario: Rejecting an empty term

- **WHEN** the user saves a profile containing an empty term
- **THEN** the system rejects the save and reports the invalid term

#### Scenario: Rejecting an invalid weight

- **WHEN** the user saves a profile with a non-numeric weight
- **THEN** the system rejects the save and reports the invalid weight

#### Scenario: Rejecting an invalid place value

- **WHEN** the user saves a place value that is out of range
- **THEN** the system rejects the save and reports the offending place

### Requirement: A profile can be selected for offer scoring

The system SHALL allow an offer query to use a selected search profile. When no profile is selected, the system SHALL use the default profile.

#### Scenario: Using the default profile

- **WHEN** an offer query does not specify a profile
- **THEN** the system computes affinity using the default profile

#### Scenario: Using a selected profile

- **WHEN** an offer query specifies a profile
- **THEN** the system computes affinity using that profile

### Requirement: The Places tab edits the shared hierarchy with one value

The Settings editor SHALL present the place hierarchy as a tree grouped by
region, with countries, cities and timezones under their parent. For each
place it SHALL show its `fit` value, mark a value inherited from an
ancestor, and allow setting, changing or clearing a value.

#### Scenario: Browsing the hierarchy

- **WHEN** the user opens the Places tab
- **THEN** the system shows places nested under their parent region
- **AND** each place shows its `fit` value

#### Scenario: Inherited value is marked

- **WHEN** a place has no value of its own
- **THEN** the editor shows the value inherited from its nearest ancestor
- **AND** it marks that value as inherited

#### Scenario: Overriding an inherited value

- **WHEN** the user sets a value on a place that inherited one
- **THEN** the editor shows the new value as explicit
- **AND** the inherited value no longer applies to that place

#### Scenario: Clearing an explicit value

- **WHEN** the user clears an explicit value
- **THEN** the place falls back to its ancestor's value

### Requirement: The Places editor explains the place model

The Places tab SHALL explain, in plain language next to the controls: that
a value expresses how plausible it is that an employer based there can
employ the user, why a deeper place carries the stronger value, that a
place without its own value inherits from its parent, that the result
drives location affinity only and never the remote policy, that unmapped
text scores nothing, and that the value does not verify work authorization
or whether the employer actually hires abroad.

#### Scenario: Reading the value explanation

- **WHEN** the user opens the Places tab
- **THEN** the editor states that the value expresses employment fit
- **AND** it states that a higher value means a more plausible employer base for the user

#### Scenario: Reading the eligibility caveat

- **WHEN** the user opens the Places tab
- **THEN** the editor states that the value does not verify work authorization or whether the employer hires abroad

#### Scenario: Reading the inheritance explanation

- **WHEN** the user opens the Places tab
- **THEN** the editor explains that a place without its own value inherits the nearest ancestor's value

#### Scenario: Reading the effect explanation

- **WHEN** the user opens the Places tab
- **THEN** the editor states that these values affect location affinity only
- **AND** that they never change the detected remote policy

#### Scenario: Explaining unmapped places

- **WHEN** the user opens the Places tab
- **THEN** the editor explains that location text matching no place scores nothing and is reported as unmapped

### Requirement: The Places tab manages the vocabulary

The Settings editor SHALL let the user add a place under an existing node
with a kind the parent allows, rename it, edit its aliases, and delete it.
A delete SHALL ask for confirmation and SHALL show why it is refused while
the place still has children.

#### Scenario: Adding a place from the tree

- **WHEN** the user adds a place under a node
- **THEN** the editor offers the kinds that parent allows
- **AND** the new place appears under that parent with an inherited value

#### Scenario: Confirming a delete

- **WHEN** the user deletes a place that has no children
- **THEN** the editor asks for confirmation before removing it

#### Scenario: Refused delete explains the children

- **WHEN** the user tries to delete a place that has children
- **THEN** the editor refuses and lists the children that must be removed first

#### Scenario: Editing aliases

- **WHEN** the user adds or removes an alias on a place
- **THEN** the editor stores it immediately, because aliases belong to the shared vocabulary rather than to one profile

#### Scenario: Add-under lists only parents that accept children

- **WHEN** the user opens the `Add under` menu
- **THEN** it lists only globe, region and country places
- **AND** it never lists a city or a timezone

#### Scenario: Collapsing a place hides its subtree

- **WHEN** the user collapses a region or country
- **THEN** its children are hidden
- **AND** the collapsed state survives reopening the Settings page

#### Scenario: Icon-only actions expose an accessible name

- **WHEN** a place action is shown as an icon
- **THEN** it exposes an accessible name naming both the action and the place
