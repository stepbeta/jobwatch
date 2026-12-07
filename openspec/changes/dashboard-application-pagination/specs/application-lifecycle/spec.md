# Spec Delta

## MODIFIED Requirements

### Requirement: Dashboard sections and application toggle

The dashboard SHALL show `saved` offers in a Saved section and all other
non-`none` offers in an Applications section. Both sections SHALL show offers
regardless of listing state. Applications SHALL provide one
`Hide closed applications` toggle, off by default, that hides `negative` offers
while keeping `accepted` and `turned_down` visible. Refresh SHALL scan only the
enabled sources behind all applications matching the filter. The toggle SHALL
persist in the dashboard URL as `closed=1`.

#### Scenario: Default shows every application

- **WHEN** the dashboard opens without a filter query
- **THEN** `negative` applications are visible alongside the other states

#### Scenario: Hide closed keeps accepted applications

- **WHEN** the `Hide closed applications` toggle is on
- **THEN** `negative` offers are hidden while `accepted` and `turned_down` remain visible

#### Scenario: Disappeared listings remain visible

- **WHEN** an offer's listing state is `disappeared`
- **THEN** it remains in its dashboard section
- **AND** its listing state is readable from the section table

#### Scenario: Refresh follows the visible applications

- **WHEN** the user refreshes with the hide-closed toggle on while page 2 is visible
- **THEN** only sources behind the applications matching the filter are scanned
- **AND** rows on page 1 and page 2 are both included
- **AND** sources behind hidden applications are not scanned

#### Scenario: Toggle survives a reload

- **WHEN** the dashboard URL contains `closed=1`
- **THEN** the hide-closed toggle is restored on load

## ADDED Requirements

### Requirement: Dashboard applications are paginated

The dashboard Applications section SHALL show 20 rows per page and provide
Previous and Next controls with a visible `start–end of total` range. A page
above 1 SHALL persist in the dashboard URL as `page=N`; page 1 SHALL be the
bare dashboard URL. Changing the hide-closed toggle SHALL reset the page to 1.
A page beyond the available range SHALL be clamped to the last page.

#### Scenario: Next page shows older applications

- **WHEN** the Applications section has more than 20 matching offers and the user activates Next
- **THEN** the next 20 offers are shown and the URL contains the new page

#### Scenario: Previous page returns to newer applications

- **WHEN** the user is on page 2 or later and activates Previous
- **THEN** the previous page of offers is shown

#### Scenario: Range names the visible rows and the total

- **WHEN** 57 applications match the filter on page 2
- **THEN** the pager reads `21–40 of 57`

#### Scenario: Page survives a reload

- **WHEN** the dashboard URL contains `page=2`
- **THEN** page 2 of the Applications section is restored on load

#### Scenario: Changing the toggle returns to the first page

- **WHEN** the user changes the hide-closed toggle while on page 2
- **THEN** the Applications section returns to page 1

#### Scenario: Out-of-range page is clamped

- **WHEN** the stored page is greater than the last page after the filter or data changes
- **THEN** the last available page is shown

#### Scenario: Single page hides the pager

- **WHEN** 20 or fewer applications match the filter
- **THEN** no Previous or Next control is shown
