# Proposal

## Why

An application is a conversation with people, but JobWatch stores only free
text: a recruiter or interviewer can be mentioned in a note, never named,
searched or clicked. The offer page has events, notes, documents and
attachments, and no place to keep "who do I talk to at this company". Adding a
small per-offer contact list closes that gap without touching scanning or the
application state machine.

## What Changes

- Add a per-offer contact list: `name` (required), `role` and `link` (optional),
  one row per person, ordered by creation.
- Expose contacts in the offer detail payload and through nested CRUD
  endpoints under `/api/offers/{id}/contacts`.
- Validate links to `http`, `https`, `mailto` and `tel` only; never fetch them.
- Move contacts to the kept offer on a merge, in the same transaction, and leave
  them on the original after a split.
- Add a Contacts panel to the offer page with add, edit and delete.
- No contact history, no company-level contacts, no interaction with scanning.

## Capabilities

### New Capabilities

- `offer-contacts`: the per-offer people list, its fields, link safety, API
  behavior and merge handling.

### Modified Capabilities

None.

## Impact

- `migrations/0019_offer_contacts.sql` (additive table and index).
- `internal/db`: contact queries and the merge path.
- `internal/api`: nested contact endpoints, validation, offer detail payload.
- `web/`: types, API client, offer page panel and tests.
- Docs: `docs/DATA-MODEL.md`, `docs/API.md`, `docs/ARCHITECTURE.md`,
  `CHANGELOG.md`, `docs/MILESTONES.md`.
- No new dependency, no scan change and no change to existing offer fields.
