# Tasks

## 1. Schema and queries

- [x] 1.1 Back up the live database with `jobwatch backup jobwatch.db.<timestamp>.bkp` before applying migration 0019, and verify the copy passes its integrity check
- [x] 1.2 Add `migrations/0019_offer_contacts.sql` with the `offer_contacts` table (`offer_id` FK `ON DELETE CASCADE`, index on `offer_id`) and verify the migration test asserts the table, index and cascade on a fresh database
- [x] 1.3 Add `internal/db` contact list/create/update/delete functions ordered by `created_at, id` and verify table-driven tests cover empty role/link, unknown contact and cascade delete
- [x] 1.4 Move contacts during `MergeOffers` in the same transaction and verify the merge tests assert contacts from both offers survive and an aborted merge moves none

## 2. API

- [x] 2.1 Add `GET/POST/PATCH/DELETE /api/offers/{id}/contacts[/{contactID}]` and include `contacts` in the offer detail payload; verify handler tests cover create, edit, delete, empty name, unknown contact and a foreign offer
- [x] 2.2 Validate contact links with `net/url` (absolute `http`, `https`, `mailto`, `tel` only) and verify table-driven tests reject `javascript:`, `data:`, relative and malformed values with `400 validation_failed`
- [x] 2.3 Document the table in `docs/DATA-MODEL.md`, the endpoints and error codes in `docs/API.md`, and the read/write path in `docs/ARCHITECTURE.md`; verify the documented paths match the router and payload

## 3. Web UI

- [ ] 3.1 Add the contact type, `api` client calls and detail typing, and verify `tsc`/`npm test` pass with the new payload field
- [ ] 3.2 Add a Contacts panel to the offer page with add, inline edit and delete, showing name, role and a safe link; verify component tests cover add, edit, delete and an empty list
- [ ] 3.3 Confirm the panel is reachable from the offer page without changing existing notes/events/documents behavior and verify the existing offer page tests still pass

## 4. Close-out

- [ ] 4.1 Run `go build ./...`, `go vet ./...`, `go test ./...` and `make test`; verify all pass
- [ ] 4.2 Write the `CHANGELOG.md` Unreleased entry and update the `docs/MILESTONES.md` known-gaps table; verify `openspec validate offer-contacts` passes

## Workflow follow-up

- Archive the change after review and sync `offer-contacts` into `openspec/specs/`.
- Replace any matching `docs/SPEC.md` section with a pointer if one exists.
