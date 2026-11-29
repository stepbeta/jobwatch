# Spec Delta

## ADDED Requirements

### Requirement: Single-employer sources declare their company

The source registration flow SHALL make the company declaration explicit for
any source type that publishes for one employer. It SHALL prefill or offer the
source name as a suggestion, SHALL NOT overwrite a value the user entered, and
SHALL NOT state or imply that the pipeline uses the source name when the
declaration is empty. For HTML and RSS sources, an empty declaration SHALL
mean an aggregator.

#### Scenario: Single-employer type is prefilled

- **WHEN** the user selects a board type that always publishes for one employer
- **THEN** the company field suggests the source name
- **AND** the help text does not claim the name is used automatically

#### Scenario: Aggregator keeps an empty declaration

- **WHEN** the user registers an HTML or RSS source and leaves the company empty
- **THEN** the source is treated as an aggregator and its company-less items stay incomplete

#### Scenario: Typed value wins over the suggestion

- **WHEN** the user edits the company field and then changes the source type
- **THEN** the typed company is preserved

### Requirement: Missing declarations are warned about

The source form SHALL warn when a non-manual source is saved without a company
declaration, because its company-less items will be stored incomplete. The
source list SHALL make the attribution visible by showing the declared company,
then the single company the source's offers resolve to, and "unattributed" when
it has neither. Neither warning MUST block registration.

#### Scenario: Form warns before saving

- **WHEN** an HTML source is saved with no company
- **THEN** the form shows a warning about unattributed offers but still saves

#### Scenario: Source row shows the state

- **WHEN** a source has no company declaration and no resolved company
- **THEN** its row shows "unattributed" instead of the source name as the company

#### Scenario: Resolved company is shown

- **WHEN** a source has no company declaration but its offers resolve to exactly one company
- **THEN** its row shows that resolved company

#### Scenario: Declared company is shown

- **WHEN** a source declares "Eclipse Foundation"
- **THEN** its row shows "Eclipse Foundation"

### Requirement: Existing single-employer sources are backfilled once

The upgrade SHALL set `config.company` on an existing source without a
declaration only when every resolved offer attached to that source belongs to
exactly one company. It SHALL use that company's display name. Sources with no
resolved offers or with offers from more than one company MUST NOT be changed.
The backfill MUST be idempotent.

#### Scenario: One company is inferred

- **WHEN** a source without a declaration has five offers that all resolve to Eclipse Foundation
- **THEN** its config gains the company "Eclipse Foundation"

#### Scenario: Aggregator is skipped

- **WHEN** a source without a declaration has offers from twenty companies
- **THEN** its config is unchanged

#### Scenario: No offers is skipped

- **WHEN** a source without a declaration has no resolved offers
- **THEN** its config is unchanged
