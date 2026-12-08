# Spec Delta

## MODIFIED Requirements

### Requirement: Description is available near the top

The default Offer page template SHALL place the description directly below the
identity header. The description SHALL be collapsible, and its summary SHALL
show the version count, the last update time and a one-line preview. The active
template MAY move the description; expanding it SHALL reveal the existing
version navigation, description text and edit control.

#### Scenario: Description starts collapsed

- **WHEN** an offer with a captured description loads with the default template
- **THEN** the description panel is collapsed and its summary is visible

#### Scenario: Summary names versions and recency

- **WHEN** an offer has three description versions
- **THEN** the summary reports three versions and the last update time

#### Scenario: Expanding reveals the description

- **WHEN** the user expands the description panel
- **THEN** the selected version text, version navigation and edit control are shown

#### Scenario: Editing still records a snapshot

- **WHEN** the user edits and saves the description from the panel
- **THEN** a manual snapshot is appended as before

#### Scenario: Missing description still offers an entry point

- **WHEN** no description has been captured and the user expands the panel
- **THEN** an action to add one is shown

#### Scenario: Template may move the description

- **WHEN** the active template places another section before the description
- **THEN** the page follows the template order and the description is not required to be first

### Requirement: Offer detail sections are arranged for density

The default Offer page template SHALL place Timeline and State history side by
side, then Notes and Contacts side by side, with Documents full width. The
active template SHALL control the actual order, width span, collapse and
visibility of the registered sections. On viewports at most 900px wide every
section SHALL stack into one column in template order, while collapse and
visibility still apply.

#### Scenario: Wide layout pairs the sections

- **WHEN** the viewport is wider than 900px and the default template is active
- **THEN** Timeline and State history share a row and Notes and Contacts share a row

#### Scenario: Narrow layout stacks the sections

- **WHEN** the viewport is at most 900px wide
- **THEN** every section stacks in one column in template order

#### Scenario: Documents collapse

- **WHEN** the offer page renders attached documents
- **THEN** the Documents section is collapsible

#### Scenario: A saved template overrides the default arrangement

- **WHEN** the saved template changes a section's order, width, collapse or visibility
- **THEN** the Offer page follows the template instead of the default arrangement
