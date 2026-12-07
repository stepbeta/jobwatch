# Tasks

## 1. Page state and data

- [x] 1.1 Read `page` from the dashboard URL on mount and add one query writer that preserves `closed` and `page`; verify Dashboard tests cover restoring `page=2`, writing both keys, and the toggle resetting the page to 1
- [x] 1.2 Request the Applications page with `limit: 20` and `offset: (page - 1) * 20`, store the response `total`, and clamp a page beyond the last page without a refetch loop; verify tests assert the offset, the range total and the clamped page
- [x] 1.3 Keep the existing count-only requests separate from the pager total; verify the toggle counts still include every application and are not derived from the visible page

## 2. Pager UI

- [x] 2.1 Render Previous/Next and a `start–end of total` range under the Applications table, hide the pager when `total <= 20`, and disable the boundary buttons; verify tests cover the range text, disabled states and the hidden single-page case
- [x] 2.2 Keep Refresh scoped to every source behind the filtered applications; verify a page-2 refresh test still reaches a source that only owns page-1 offers

## 3. Documentation

- [x] 3.1 Write the `CHANGELOG.md` Unreleased bullet and update `docs/MILESTONES.md`; verify the entry says the page is URL-backed and that no API or schema changed

## 4. Integration

- [x] 4.1 Run `make test`, `cd web && npm run build` and `openspec validate dashboard-application-pagination`; verify all pass

## Workflow follow-up

- Archive the change after review and sync `application-lifecycle` into `openspec/specs/`.
- Replace the matching `docs/SPEC.md` section with a pointer if one exists.
