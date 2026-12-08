# Proposal

## Why

The offers search uses SQLite FTS5, which matches whole tokens. Searching
`eng` returns no title even though 1,716 offers contain "Engineer"; with
descriptions enabled it returns only 9 visible offers, because only those
contain the literal token `eng`. Users expect substring matching: `ale` should
find "Sales". The FTS index also occupies 26 MB of a 132 MB database, and the
only indexed way to get substring matching (a trigram index) would add about
76 MB more.

The filter bar around that search is also hard to read: thirteen controls
share one flat row, "Include descriptions" is laid out vertically because of a
class mismatch, the Sort select duplicates the column-header sorting, and the
Columns text button is easy to miss.

## What Changes

- Replace FTS5 token matching with case-insensitive substring matching over the
  offer title, and over the description when `search_in=all`.
- Split the query on whitespace and require every term (AND). Title terms are
  accent-folded through `title_normalized`; punctuation-bearing terms are
  matched literally; description terms are matched literally.
- **BREAKING** Remove the `400 invalid_query` response: the search input is
  plain text, not an FTS5 expression.
- Drop `job_offers_fts`, `notes_fts` and their triggers in migration `0023`;
  `notes_fts` is unused by the application.
- Add a `jobwatch vacuum` CLI command to reclaim the pages freed by the drop.
- Run `jobwatch vacuum` once on the live database after the change ships.
- Rebuild the offers filter bar:
  - a primary search row with a wide input, a clear button and a correctly
    inline "Include descriptions" checkbox;
  - a collapsible advanced-filter panel grouped into Status, Remote and
    Affinity;
  - removable active-filter chips;
  - no Sort select, because the column headers already sort;
  - an icon button for the existing column-visibility checkbox list;
  - "Reset filters" that clears the search and filters but keeps the sort.
- Update `docs/API.md`, `docs/ARCHITECTURE.md`, `docs/DATA-MODEL.md`,
  `docs/USAGE.md`, `docs/SPEC.md` and `CHANGELOG.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `offer-lifecycle`: the offer search requirement changes from FTS5 token
  matching (title by default, description opt-in) to per-term substring
  matching, and the invalid-query client error is removed.

## Impact

- `internal/db/offers_query.go`: query builder and `ErrInvalidQuery`.
- `internal/api/offers.go`: remove the `invalid_query` mapping.
- `internal/db/db_test.go`, `internal/db/api_queries_test.go`,
  `internal/db/visibility_test.go`, `internal/api/offers_test.go`: FTS-specific
  tests replaced with substring-search coverage.
- `migrations/0023_drop_fts.sql`: drop the FTS tables and triggers.
- `cmd/jobwatch/`: new `vacuum` subcommand.
- `web/src/pages/OffersPage.tsx`, `web/src/components/TableControls.tsx`,
  `web/src/components/icons.tsx`, `web/src/styles.css` and their tests: filter
  bar layout, chips, icon column picker.
- `docs/`, `CHANGELOG.md`.
- No new dependency.
