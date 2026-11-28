# Tasks

## 1. Source form and list

- [x] 1.1 Make the company field type-aware in `SourceForm`: single-employer types prefill from the source name while pristine, HTML/RSS show "optional, leave empty for an aggregator", and typed values are never overwritten; verify component tests cover type change, name change and a manually typed value
- [x] 1.2 Show a non-blocking warning when a non-manual source is saved without a company; verify the test asserts the warning appears and the save still succeeds
- [x] 1.3 Replace the source-name display fallback with declared company → resolved company → "unattributed"; verify the source list test covers all three states and no longer labels a source name as its company

## 2. Resolved company in the payload

- [ ] 2.1 Add `resolved_company` to the source payload through one aggregate query over provenance and offers, returning a name only when exactly one company is attached; verify API tests cover zero, one and several companies
- [ ] 2.2 Document the field in `docs/API.md` and the display rule in `docs/ARCHITECTURE.md`; verify the documented shape matches the handler

## 3. Backfill

- [ ] 3.1 Back up the live database with `jobwatch backup jobwatch.db.<timestamp>.bkp` before applying migration 0021, and verify the copy passes its integrity check
- [ ] 3.2 Add `migrations/0021_backfill_source_company.sql` using `json_set` guarded by `json_valid` and a single distinct company; verify migration tests cover one company, several companies, no offers, an existing declaration and a second run
- [ ] 3.3 Document the backfill and the declaration in `docs/USAGE.md` and `docs/DATA-MODEL.md`; verify the documented rule matches the SQL

## 4. Close-out

- [ ] 4.1 Run `go build ./...`, `go vet ./...`, `go test ./...` and `make test`; verify all pass
- [ ] 4.2 Write the `CHANGELOG.md` Unreleased entry and update the `docs/MILESTONES.md` known-gaps table; verify `openspec validate source-company-attribution` passes

## Workflow follow-up

- Archive the change after review and sync `source-normalization` into `openspec/specs/`.
- Replace any matching `docs/SPEC.md` section with a pointer if one exists.
