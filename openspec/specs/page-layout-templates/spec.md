# page-layout-templates Specification

## Purpose

Defines configurable page templates: which sections appear, in what order and
width, whether they start collapsed or hidden, and how the user edits, persists
and resets that arrangement.

## Requirements

### Requirement: Offer page follows the active template

The Offer page SHALL render its registered sections in the order, width span,
collapsed state and visibility defined by the active template. A section hidden
by the template MUST NOT render. A width span SHALL be one of `1/3`, `1/2`,
`2/3` or full.

#### Scenario: Template order controls the page

- **WHEN** the template places Notes before Timeline
- **THEN** the Offer page renders Notes before Timeline

#### Scenario: Width span controls the grid

- **WHEN** a section has a half-width span on a wide viewport
- **THEN** it occupies half of the section grid

#### Scenario: Hidden section does not render

- **WHEN** the template hides Contacts
- **THEN** the Offer page renders no Contacts section

#### Scenario: Collapsed section starts closed

- **WHEN** the template marks Documents as collapsed
- **THEN** the Offer page renders Documents collapsed

#### Scenario: No stored template uses defaults

- **WHEN** no template has been saved for the Offer page
- **THEN** the default section order, widths and collapse states are used

### Requirement: Identity header stays fixed

The offer identity header SHALL remain at the top of the Offer page. The
template MUST NOT reorder, resize, collapse or hide it.

#### Scenario: Header is always first

- **WHEN** any Offer page template is active
- **THEN** the identity header renders above every configured section

#### Scenario: Editor does not list the header

- **WHEN** the Layout tab opens
- **THEN** the identity header is not offered as a configurable section

### Requirement: Settings provides a template editor

Settings SHALL provide a Layout tab with an Offer page template editor. The
editor SHALL list every registered section, including sections with no content
on the current offer, and SHALL let the user reorder it, change its width span,
collapse it and hide it. The editor SHALL offer Reset to default.

#### Scenario: Layout tab lists every section

- **WHEN** the user opens Settings and the Layout tab
- **THEN** every registered Offer page section is listed once

#### Scenario: Width is changed from the editor

- **WHEN** the user sets a section to one third width
- **THEN** the Offer page renders it at that span on a wide viewport

#### Scenario: Collapse is changed from the editor

- **WHEN** the user marks a section collapsed
- **THEN** the Offer page renders it collapsed

#### Scenario: A section can be hidden and restored

- **WHEN** the user hides a section and later marks it visible
- **THEN** the Offer page stops and then resumes rendering it

#### Scenario: Reset restores the defaults

- **WHEN** the user activates Reset to default
- **THEN** the Offer page returns to the default order, widths, collapse and visibility

#### Scenario: Empty section remains configurable

- **WHEN** the current offer has no contacts
- **THEN** the Contacts section still appears in the editor

### Requirement: Reordering supports pointer and keyboard

The template editor SHALL support native drag-and-drop reordering and SHALL also
provide Move up and Move down controls for every section. The first section's
Move up and the last section's Move down SHALL be disabled.

#### Scenario: Dragging reorders sections

- **WHEN** the user drags a section onto another position
- **THEN** the editor and the Offer page use the new order

#### Scenario: Move down reorders without dragging

- **WHEN** the user activates Move down on a section
- **THEN** it swaps with the next section

#### Scenario: Boundary controls are disabled

- **WHEN** the first or last section is focused
- **THEN** its out-of-range move control is disabled

### Requirement: Templates persist and merge with the section registry

A stored template SHALL persist across reloads in the same browser profile. On
load it SHALL be merged with the current section registry: known sections keep
their stored settings, new sections are appended with defaults, and unknown
section IDs are dropped. Invalid or unavailable storage SHALL fall back to the
default template.

#### Scenario: Arrangement survives a reload

- **WHEN** the user reloads the application after saving a template
- **THEN** the Offer page keeps the saved order, widths, collapse and visibility

#### Scenario: A new section appears with defaults

- **WHEN** a later release adds a registered section
- **THEN** an existing stored template shows it at its default position and width

#### Scenario: An unknown section is dropped

- **WHEN** a stored template names a section that no longer exists
- **THEN** that entry is ignored

#### Scenario: Malformed storage falls back

- **WHEN** the stored template cannot be parsed or validates as invalid
- **THEN** the Offer page uses the default template

#### Scenario: Storage is unavailable

- **WHEN** the browser refuses local storage access
- **THEN** the Offer page uses the default template and remains usable

### Requirement: Templates are responsive

On viewports at most 900px wide the Offer page SHALL ignore width spans and
stack sections in template order. Collapsed and hidden states SHALL still apply.

#### Scenario: Narrow viewport stacks in template order

- **WHEN** the viewport is at most 900px wide
- **THEN** sections stack in one column in template order

#### Scenario: Collapse still applies when narrow

- **WHEN** a section is marked collapsed and the viewport is narrow
- **THEN** it still renders collapsed

#### Scenario: Hidden still applies when narrow

- **WHEN** a section is marked hidden and the viewport is narrow
- **THEN** it still does not render
