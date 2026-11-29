# Proposal

## Why

The database holds about four thousand offers, most of them irrelevant to the
search, and there is no way to put one aside without changing its application
state or deleting it. Search makes this worse: `q` runs an FTS match over title
and description, so "devops" returns an Enterprise Account Executive because the
job description mentions DevOps in a nice-to-have list. Both problems are about
focus, not about the data.

## What Changes

- Add a user-controlled `hidden_at` flag on offers, independent of listing and
  application state. Hidden offers are still scanned, kept and merged; they are
  excluded from the offers list by default.
- PATCH accepts `hidden`; the offers list filter can include hidden offers or
  show only hidden ones.
- Add a hide action on each offers-list row and on the offer detail page, with a
  toast that offers Undo.
- Change offer search to match the **title** first. Descriptions are searched
  only when the user explicitly enables "Include descriptions"; company
  filtering stays on the existing company picker.
- Preserve hidden state through merge and split according to explicit rules.
- No deletion, no change to scanning, no automatic hiding.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `offer-lifecycle`: offers gain a user visibility flag, and the search scope is
  title-first with descriptions opt-in.

## Impact

- `migrations/0022_offer_visibility.sql`: nullable `job_offers.hidden_at`.
- `internal/db`: offer update, filters, search expression, merge/split.
- `internal/api`: PATCH field, list parameters, offer JSON.
- `web/`: row/detail actions, toast undo, hidden filter, search-scope control.
- Docs: `docs/DATA-MODEL.md`, `docs/API.md`, `docs/ARCHITECTURE.md`,
  `docs/USAGE.md`, `CHANGELOG.md`, `docs/MILESTONES.md`.
- No new dependency.
