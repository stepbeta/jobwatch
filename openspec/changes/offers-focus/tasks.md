# Tasks

## 1. Hidden flag

- [ ] 1.1 Back up the live database with `jobwatch backup jobwatch.db.<timestamp>.bkp` before applying migration 0022, and verify the copy passes its integrity check
- [ ] 1.2 Add `migrations/0022_offer_visibility.sql` with nullable `hidden_at` and verify the migration test asserts the column and that existing rows are visible
- [ ] 1.3 Accept `hidden` in the offer PATCH, write `hidden_at` in `UpdateOfferFields` and return it in offer JSON; verify handler and db tests cover hide, unhide, a no-op request and the "nothing to update" error
- [ ] 1.4 Add the list filter (`default`, `include_hidden`, `hidden_only`) and verify query tests assert the default total excludes hidden offers and each mode returns the right rows

## 2. Merge and split

- [ ] 2.1 Keep the merged offer hidden only when both offers were hidden, and copy the original hidden time to a split offer; verify merge and split tests cover hidden+visible, hidden+hidden and split-from-hidden

## 3. Search scope

- [ ] 3.1 Add `search_in` (`title` default, `all`) and build the FTS expression accordingly, keeping the up-front validation; verify query tests cover a title-only hit, a description-only miss by default, a description hit when enabled and a malformed query
- [ ] 3.2 Document the parameter and the default in `docs/API.md`, the filter semantics in `docs/ARCHITECTURE.md` and the search behavior in `docs/USAGE.md`; verify the documented query strings match the handler

## 4. Web UI

- [ ] 4.1 Extend the toast notice with an optional action and render its button; verify tests cover an action, expiry and the existing two-argument callers
- [ ] 4.2 Add a hide action to each offers row and the offer header, with optimistic removal and Undo; verify component tests cover hide, undo, a failed hide restoring the row and a hidden offer on the detail page
- [ ] 4.3 Add the Hidden filter and the "Include descriptions" checkbox to the offers filter bar, serialized in the URL; verify tests cover the URL round-trip, the hidden-only view and search scope

## 5. Close-out

- [ ] 5.1 Run `go build ./...`, `go vet ./...`, `go test ./...` and `make test`; verify all pass
- [ ] 5.2 Write the `CHANGELOG.md` Unreleased entry and update the `docs/MILESTONES.md` known-gaps table; verify `openspec validate offers-focus` passes

## Workflow follow-up

- Archive the change after review and sync `offer-lifecycle` into `openspec/specs/`.
- Replace any matching `docs/SPEC.md` section with a pointer if one exists.
