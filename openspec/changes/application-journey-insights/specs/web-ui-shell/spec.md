# Spec Delta

## MODIFIED Requirements

### Requirement: Persistent navigation shell

The application SHALL present a full-width header and a left sidebar. The
header SHALL contain the brand mark and right-aligned controls: a
source-repository link and the theme control. The sidebar SHALL link to
Dashboard, Offers, Incomplete (with a pending count), Sources, Documents,
Interview prep, Your journey and Settings, in that order, each showing an
icon beside its visible label. It SHALL mark the section of the current
route, and the Documents route SHALL mark Documents. The sidebar order
SHALL place Documents next to the other record-browsing sections, not
among settings.

#### Scenario: Offer detail marks Offers

- **WHEN** the current route is an offer detail page
- **THEN** the sidebar marks Offers as the active section

#### Scenario: Company detail marks Offers

- **WHEN** the current route is a company detail page
- **THEN** the sidebar marks Offers as the active section

#### Scenario: Documents page marks Documents

- **WHEN** the current route is the Documents page
- **THEN** the sidebar marks Documents as the active section

#### Scenario: Journey page marks Your journey

- **WHEN** the current route is the journey page
- **THEN** the sidebar marks Your journey as the active section

#### Scenario: Your journey sits before Settings

- **WHEN** the sidebar is rendered
- **THEN** the Your journey link appears after Interview prep
- **AND** the Settings link appears after Your journey

#### Scenario: Incomplete badge shows the pending count

- **WHEN** one or more incomplete offers exist
- **THEN** the Incomplete sidebar link shows their count
- **AND** the count disappears when none remain

#### Scenario: Icons never replace labels

- **WHEN** any sidebar entry is rendered
- **THEN** it shows an icon beside its visible label
- **AND** the icon is hidden from assistive technology
- **AND** the link's accessible name is the label alone

#### Scenario: Header stays available

- **WHEN** any page is open
- **THEN** the header shows the brand and its right-aligned controls

#### Scenario: Header links to the source repository

- **WHEN** any page is open
- **THEN** the header shows a link to the source repository next to the theme control
- **AND** the link opens the repository in a new tab

#### Scenario: Narrow viewport collapses the sidebar

- **WHEN** the viewport is at most 900px wide
- **THEN** the sidebar collapses and the header controls remain available
