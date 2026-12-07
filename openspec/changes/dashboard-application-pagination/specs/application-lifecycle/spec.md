# Spec Delta

## ADDED Requirements

### Requirement: Dashboard applications are paginated

The dashboard Applications section SHALL show 20 rows per page and provide
Previous and Next controls with a visible `start–end of total` range. The
current page SHALL persist in the dashboard URL as `page=N`. Changing the
hide-closed toggle SHALL reset the page to 1. A page beyond the available range
SHALL be clamped to the last page. Refresh SHALL keep its existing scope: every
source behind the visible applications, not only the rows on the current page.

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

#### Scenario: Refresh ignores the current page

- **WHEN** the user refreshes while page 2 is visible
- **THEN** sources behind every application matching the filter are scanned, not only those on page 2

#### Scenario: Single page hides the pager

- **WHEN** 20 or fewer applications match the filter
- **THEN** no Previous or Next control is shown
