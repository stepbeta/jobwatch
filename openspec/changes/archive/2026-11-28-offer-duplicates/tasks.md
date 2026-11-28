# Tasks

## 1. Scan-side URL adoption

- [x] 1.1 Add `FindOfferByManualURL` (source-less provenance by exact URL) and call it from `applySighting` only after a normal identity miss; verify tests cover a manual-then-scan pair, scan-then-manual, a repaired manual offer, and a different URL that still creates an offer
- [x] 1.2 Verify the adopted offer keeps its company and application state and that the provenance row now names the scanning source; verify the sighting and provenance tests assert both
- [x] 1.3 Apply the same source-less URL adoption to `applyIncompleteSighting`, so an incomplete scan refreshes the existing offer/provenance instead of inserting a second incomplete row; verify with a test

## 2. Merge provenance fix

- [x] 2.1 Delete the absorbed duplicate provenance row before rewriting the kept row, combining first/last-seen and preferring the kept row's source/uid; verify the 3361→3365 and 3365→3361 directions both succeed in tests
- [x] 2.2 Verify a failed merge leaves both offers and every child row unchanged, and that events, notes, snapshots and attachments still move
- [x] 2.3 Before exercising the repaired merge or URL adoption against the live database, take a `jobwatch backup jobwatch.db.<timestamp>.bkp`; keep automated tests on temporary databases

## 3. Duplicate suggestions

- [x] 3.1 Add the same-company/same-normalized-title query returning candidate summaries with their source names, and include `possible_duplicates` in the offer detail; verify handler tests cover a pair, a different title, a different company and no candidates
- [x] 3.2 Document the suggestion rule and payload in `docs/API.md`, the identity exception in `docs/ARCHITECTURE.md`, and the provenance row change in `docs/DATA-MODEL.md`; verify the documented shape matches the handler

## 4. Web UI

- [x] 4.1 Show a possible-duplicate notice on the offer page and mark candidates in the merge picker with their sources; verify component tests cover a suggested pair, the preselect, no candidates and a confirmed merge
- [x] 4.2 Confirm the existing merge confirmation and offer page behavior are unchanged and verify the existing tests pass

## 5. Close-out

- [x] 5.1 Run `go build ./...`, `go vet ./...`, `go test ./...` and `make test`; verify all pass
- [x] 5.2 Write the `CHANGELOG.md` Unreleased entry and update the `docs/MILESTONES.md` known-gaps table; verify `openspec validate offer-duplicates` passes

## Workflow follow-up

- [x] Archive the change after review and sync `offer-lifecycle` into `openspec/specs/`.
- [x] Replace any matching `docs/SPEC.md` section with a pointer if one exists.
