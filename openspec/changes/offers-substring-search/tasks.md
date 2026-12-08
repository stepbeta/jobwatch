# Tasks

## 1. Substring matching

- [x] 1.1 Replace the FTS `MATCH` builder in `internal/db/offers_query.go` with per-term `instr()` conditions: title via `title_normalized` for alphanumeric terms, literal `lower(title)` for punctuation terms, and `lower(raw_text)` when `SearchIn = all`; verify table-driven tests cover `eng`, `ale`, `gineer`, `C++`, accented titles, multi-term AND and term order
- [x] 1.2 Remove `ErrInvalidQuery` and the `invalid_query` mapping in `internal/api/offers.go`; verify `go test ./internal/api ./internal/db` passes and no `invalid_query` response remains
- [x] 1.3 Update `docs/API.md`, `docs/ARCHITECTURE.md` and `docs/USAGE.md` to describe substring text search instead of FTS5, and add the `CHANGELOG.md` entry; verify the docs no longer promise FTS syntax or `invalid_query`

## 2. Offers filter bar

- [x] 2.1 Restructure `web/src/pages/OffersPage.tsx`: one compact toolbar with a search input (leading icon, inline clear button), an inline "Include descriptions" checkbox, a compact company combobox, a `Filters (N)` toggle, a text `Reset filters` action and the columns icon at the far right; collapsed advanced panel grouped as Status/Remote/Affinity; removable active-filter chips (the descriptions checkbox is not chipped); remove the Sort select and keep sort to the column headers; verify tests cover panel expand/collapse, chip removal, reset keeping the sort, and every existing filter still reaching the API
- [x] 2.2 Replace the `ColumnPicker` text trigger in `web/src/components/TableControls.tsx` with an icon button, adding a `columns` glyph to `web/src/components/icons.tsx`; keep the checkbox menu and Reset columns action; verify the component tests find the button by `Choose columns` and still toggle, persist and protect the last visible column
- [x] 2.3 Fix the column menu rows in `web/src/styles.css`: `.column-menu .column-option` must outrank `.filters label`, use a left-aligned row, and reset the checkbox `min-width`; verify each row shows the checkbox and its label on one line with no inherited filter width
- [x] 2.4 Add the compact toolbar, search field, panel, chip and responsive styles in `web/src/styles.css`; verify the bar wraps cleanly at wide and narrow widths and the collapsed panel leaves no empty row
- [x] 2.5 Update the `OffersPage` entry in `docs/ARCHITECTURE.md` and the `CHANGELOG.md` entry with the new filter bar, removed Sort select, icon column picker and fixed checkbox rows; verify the docs match the rendered controls

## 3. Remove the FTS index

- [x] 3.1 Add `migrations/0023_drop_fts.sql` dropping the `job_offers_fts_*` and `notes_fts_*` triggers plus the `job_offers_fts` and `notes_fts` tables; verify a migrated test database has neither table and `PRAGMA foreign_key_check` is clean
- [x] 3.2 Replace FTS-specific tests (`TestFTSTriggers`, the migration FTS rebuild checks, `ErrInvalidQuery` assertions and the malformed-query API cases) with substring-search coverage; verify `go test ./...` passes
- [x] 3.3 Update `docs/DATA-MODEL.md` (migration 0023, remove the FTS table and trigger entries) and replace the `docs/SPEC.md` FTS paragraph with a pointer to `openspec/specs/offer-lifecycle/spec.md`; verify no doc still lists the FTS tables
- [x] 3.4 Add the `vacuum` subcommand to `cmd/jobwatch` (run `VACUUM`, report the file size before and after, refuse with a clear message when the database is busy); verify `go build ./...` and `./jobwatch vacuum --help`
- [x] 3.5 Document `jobwatch vacuum` in `docs/USAGE.md` and the README command table; verify the documented command matches `--help`

## 4. Integration and live database

- [x] 4.1 Run `go build ./...`, `go vet ./...`, `go test -count=1 ./...`, `cd web && npm test` and `npm run build`; verify all pass
- [x] 4.2 Take a `jobwatch backup` of the live `jobwatch.db`, start the new binary to apply migration 0023, stop `serve`, run `jobwatch vacuum`, and verify the file shrinks from about 132 MB to about 84 MB and `GET /api/offers?q=eng` returns results

## Workflow follow-up

- Archive the change after review and sync the `offer-lifecycle` delta into `openspec/specs/offer-lifecycle/spec.md`.
