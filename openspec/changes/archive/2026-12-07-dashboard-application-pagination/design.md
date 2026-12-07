# Design

## Context

See `proposal.md` - Why. The dashboard already calls `listOffers` with
`has_application: true`, `include_hidden: true`, `sort: recent_event` and a
hardcoded `limit: 20`; the response carries `total`, `limit` and `offset`. The
Refresh action uses `fetchAllApplications`, which pages through every matching
application, so it is independent of what the table renders. The URL already
stores `closed=1`, and this page rewrites its query through `replaceRouteQuery`.

## Goals / Non-Goals

**Goals:**

- A visible, URL-backed page position for the Applications table.
- Preserve the existing hide-closed filter, counts and Refresh scope.
- Keep the change frontend-only.

**Non-Goals:**

- A server-side cursor, infinite scroll or a configurable page size.
- Paginating the Saved section.
- Changing the API, the scan loop or the database.

## Decisions

### Reuse `limit`/`offset` and the existing `total`

No new endpoint is needed. The Applications request uses
`limit: 20, offset: (page - 1) * 20`; `total` drives the range and the Next
button. Client-side slicing of a larger response was rejected because it makes
the initial request larger for no benefit, and infinite scroll was not
requested.

### One query writer for `closed` and `page`

`writeHideClosed` currently replaces the whole query with only `closed=1`. A
second writer for `page` would clobber it (and vice versa), so the page uses one
helper that writes both keys from current state. Changing the toggle sets the
page to 1 in the same update. Page 1 is canonicalized to the bare URL
(`page=1` is not written), matching the Offers page. `replaceRouteQuery` keeps
history clean, matching the existing filter behavior.

### Fixed page size of 20

The dashboard is a summary; 20 rows is the current density and a page-size
selector would add another stored preference. If a larger view is needed, the
existing Offers page already has a page-size control.

### Clamp after the response, not before the request

The page is derived from the URL on mount. After a response, if `total > 0`
and the requested offset is beyond the last page, the page state is set to
`ceil(total / 20)` and the effect refetches once. The clamp is guarded by a
page-value comparison so a clamped response does not loop. This covers both a
shrinking filter and applications changing under the user.

### Pager markup mirrors the Offers page

Previous/Next buttons and a `start–end of total` range follow the existing
`OffersPage` pattern. The pager is hidden when `total <= 20`. A shared `Pager`
component was considered; the dashboard's pager is small and extracting one now
would touch the Offers page tests for little gain, so the controls stay inline
and can be extracted later.

### Refresh keeps paging through the filter

`fetchAllApplications(hideClosed)` is unchanged. The pager controls only the
visible table request; Refresh must still scan every source behind every
application matching the filter, including rows on other pages.

## Risks / Trade-offs

- **URL keys clobber each other** -> one writer for `closed` and `page`, with a
  test that toggling preserves the other key's intent (toggle resets page).
- **Clamp loop** -> set the page only when it differs from the computed last
  page; the next effect sees the corrected value.
- **Wrong total** -> the list response already computes `total` from the same
  filter; the count-only requests for the toggle stay separate and are not
  reused for the pager.
- **Refresh expectation** -> a test asserts that Refresh with page 2 active
  still reaches sources behind page 1 rows.

## Migration Plan

No schema, API or data change. Deploy the frontend bundle; rollback is the
previous bundle. No database backup is required because this change does not
write to SQLite.
