# Proposal

## Why

The dashboard Applications table is hard-capped at 20 rows and never shows the
total or a way to reach older applications, so everything beyond the newest 20
is effectively invisible from the dashboard. The API already returns `total`,
and the Refresh action already pages through the full filtered set, so the gap
is presentation only.

## What Changes

- Add Previous/Next pagination to the Applications table with a visible
  `start–end of total` range.
- Keep 20 rows per page and store the current page in the dashboard URL as
  `page=N` for pages above 1 (page 1 is the bare URL), alongside the existing
  `closed=1` filter.
- Reset to page 1 when the hide-closed toggle changes, and clamp a page that
  falls out of range after the data changes.
- Keep Refresh scoped to every source behind the visible applications
  (the filter), not only the rows on the current page.
- No API, schema, or dependency change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `application-lifecycle`: the dashboard Applications section gains URL-backed
  pagination while preserving the existing hide-closed filter, counts and
  refresh scope.

## Impact

- `web/src/pages/Dashboard.tsx`: page state, total, range and pager controls.
- `web/src/pages/Dashboard.test.tsx`: paging, URL restoration, filter reset,
  range display and refresh scope.
- `web/src/styles.css`: pager styling if the existing controls are not reused.
- Docs: `CHANGELOG.md`, `docs/MILESTONES.md`; replace the matching
  `docs/SPEC.md` section with a pointer when the change is archived.
