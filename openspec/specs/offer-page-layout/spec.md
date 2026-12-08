# offer-page-layout Specification

## Purpose

Defines how the offer detail page is composed for density: its identity header,
description placement, collapsible link and duplicate evidence, section
arrangement, action affordances and note display.

## Requirements

### Requirement: Offer identity header

Every offer detail page SHALL start with a full-width identity header. The title
and its score, remote and staleness badges SHALL share one row that wraps on
narrow screens. Location, remote policy, first-seen time and description version
count SHALL form a secondary line. Application, offer, location and save
controls SHALL remain labelled text controls.

#### Scenario: Badges share the title row

- **WHEN** an offer detail page loads
- **THEN** the title and its score, remote and staleness badges appear in the same header row

#### Scenario: Metadata moves below the title

- **WHEN** the identity header renders
- **THEN** location, remote policy, first-seen time and version count appear on a secondary line without badges

#### Scenario: Narrow header wraps

- **WHEN** the viewport is at most 900px wide
- **THEN** the title and badges wrap without overlapping

#### Scenario: State controls stay textual

- **WHEN** the identity header renders
- **THEN** the application, offer and location controls and the save action keep their text labels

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

### Requirement: Provenance and duplicate evidence share one collapsible panel

The offer page SHALL present provenance links and possible-duplicate
suggestions together in one collapsible `Links & duplicates` panel. The summary
SHALL stay visible when collapsed and SHALL report the link count and, when
present, the possible-duplicate count. Expanding SHALL show provenance cards,
duplicate candidates, their sources, and the open, merge and dismiss actions.

#### Scenario: Summary reports both counts

- **WHEN** an offer has two links and one possible duplicate
- **THEN** the collapsed summary reports two links and one possible duplicate

#### Scenario: Duplicate count stays visible when collapsed

- **WHEN** the links and duplicates panel is collapsed
- **THEN** the possible-duplicate count remains visible in the summary

#### Scenario: Expanding shows the evidence

- **WHEN** the user expands the panel
- **THEN** provenance cards and duplicate candidates with their sources are shown

#### Scenario: Split controls live in the panel

- **WHEN** the user starts a split
- **THEN** the provenance selection and new-offer fields appear inside the panel

#### Scenario: No provenance still renders an empty state

- **WHEN** an offer has no provenance rows
- **THEN** the expanded panel says so without hiding the duplicate evidence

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

### Requirement: Secondary offer actions use labelled icons

Secondary offer actions SHALL be icon buttons with an accessible name and a
tooltip. This SHALL cover edit and delete for notes, contacts and events; detach
and download for documents; open and merge for duplicate candidates; split; and
hide or unhide. Primary and save actions SHALL keep text labels.

#### Scenario: Note actions are icons

- **WHEN** a note renders
- **THEN** its edit and delete actions are icon buttons with accessible names and tooltips

#### Scenario: Document actions are icons

- **WHEN** an attached document renders
- **THEN** its download and detach actions are icon buttons with accessible names and tooltips

#### Scenario: Duplicate actions are icons

- **WHEN** a possible duplicate renders
- **THEN** its open, merge and dismiss actions are icon buttons with accessible names and tooltips

#### Scenario: Primary actions keep text

- **WHEN** the header and forms render
- **THEN** save, add, upload and merge-confirmation actions keep their text labels

### Requirement: Long notes are clamped

The offer page SHALL render each note at a fixed preview height and SHALL offer
`Show more` and `Show less` when the note content overflows that height. A note
that fits MUST NOT show the toggle. Editing and deleting SHALL remain available
in both states.

#### Scenario: Long note is clamped

- **WHEN** a note exceeds the preview height
- **THEN** the note is clipped and a `Show more` control is shown

#### Scenario: Short note has no toggle

- **WHEN** a note fits within the preview height
- **THEN** no `Show more` control is shown

#### Scenario: Toggle expands and collapses

- **WHEN** the user activates `Show more`
- **THEN** the full note is shown and the control becomes `Show less`

#### Scenario: Actions remain available

- **WHEN** a note is clamped or expanded
- **THEN** its edit and delete actions remain available
