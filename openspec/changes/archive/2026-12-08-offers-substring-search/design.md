# Design

## Context

See `proposal.md` for motivation. Current state that shapes the approach:

- `job_offers_fts` is an external-content FTS5 table over `title` and
  `raw_text`, kept in sync by three triggers. `notes_fts` exists but no Go
  code queries it.
- `offerWhere` builds a `MATCH` expression, probes it for syntax errors and
  maps failures to `ErrInvalidQuery`.
- `job_offers.title_normalized` already stores a lowercased, accent-folded,
  punctuation-stripped title used for fingerprints and duplicate detection.
- The live database has 4,989 offers and 33.5 MB of description text. The
  FTS index is 26 MB of a 132 MB file. A trigram index over the same text
  measured 102 MB.
- Migrations run inside a transaction; `VACUUM` cannot run there.
- `db.Backup` already uses `VACUUM INTO`, which produces a compact copy.
- `OffersPage` renders every filter as one flat `.filters` flex row. The
  "Include descriptions" label uses `className="checkbox"` while the CSS
  styles `.checkbox-inline`, so it stacks vertically.
- `ColumnPicker` already opens a checkbox list; only its trigger is a text
  button. `SortHeader` already sorts from the column headers.
- `.column-option` sets `flex-direction: row` without `!important`, but the
  more specific `.filters label` rule forces a column. The column menu
  therefore stacks each checkbox above its label and centers both.

## Goals / Non-Goals

**Goals:**

- Match the title (and optionally the description) by case-insensitive
  substring, with every whitespace-separated term required.
- Remove the FTS tables, triggers and invalid-query error path.
- Reclaim the index space with an explicit `jobwatch vacuum` command.
- Make the offers filter bar readable: a clear primary row, collapsible
  advanced filters, visible active-filter chips and one sort control.

**Non-Goals:**

- Relevance ranking, fuzzy matching or typo tolerance.
- Searching company names through `q`; company filtering stays a separate
  parameter.
- A notes search feature; `notes_fts` is removed because it is unused.
- Trigram indexing.
- Changing the API `sort`/`order` parameters; only the redundant UI select is
  removed.

## Decisions

### Use `instr()` for literal substring matching

Each term becomes a condition on the normalized title:

- terms made only of letters and digits: `instr(title_normalized, normalize(term)) > 0`
- terms containing punctuation: `instr(lower(title), lower(term)) > 0`

and, when `search_in=all`, `instr(lower(raw_text), lower(term)) > 0` as well.
Terms are joined with `AND`; with description search enabled each term is
`(title condition OR description condition)`.

`instr()` is preferred over `LIKE` because the input is literal: `%` and `_`
need no escaping and there is no wildcard surprise.

Alternatives considered:

- **Trigram FTS5**: indexed and fast, but a 102 MB index for this corpus and a
  three-character minimum; rejected on size.
- **`LIKE '%term%'`**: equivalent result, but requires escaping `%` and `_`;
  no advantage over `instr`.
- **Keeping unicode61 FTS with a prefix wildcard**: fixes `eng` but not `ale`
  → "sales", and keeps the 26 MB index.

### Fold title terms, match description terms literally

`title_normalized` gives accent- and case-insensitive title matching for free.
The description has no normalized column, so it uses SQLite `lower()`, which
is ASCII-only. Searching `developpeur` therefore matches a title containing
"Développeur" but not a description containing "développeur". Storing a second
normalized description column would cost roughly as much as the FTS index and
is not worth it.

### Drop both FTS tables in migration 0023

The migration drops the triggers first, then `job_offers_fts` and `notes_fts`.
The base tables (`job_offers`, `notes`) keep all data. Historical migrations
stay untouched; a fresh database creates the FTS tables and immediately drops
them, which is cheap because they are empty.

### Reclaim space with an explicit `jobwatch vacuum` command

Dropping a table moves its pages to the freelist; the file does not shrink.
`VACUUM` rewrites the database and reclaims them. The command opens the
database, runs `VACUUM`, and reports the before/after file size. It requires
exclusive access, so `serve` must be stopped; the help text and docs say so.

Alternatives considered:

- **Automatic `VACUUM` after the migration**: the migration runner commits
  inside a transaction, and `VACUUM` cannot run there. Running it after commit
  would make startup slow and could fail after the migration is already
  recorded.
- **Rely on `jobwatch backup`**: it produces a compact copy, but replacing the
  live file is a manual and error-prone swap.

### Remove the invalid-query error

Plain text cannot be invalid. `ErrInvalidQuery` and the `invalid_query` API
error code are removed, and the API documentation says the query is substring
text rather than an FTS5 expression.

### Filter bar: compact toolbar, collapsible filters, active chips

The bar becomes three layers:

1. **Toolbar**: one wrapping row with a compact search input (max ~320px)
   carrying a leading search icon and an inline clear button, the
   "Include descriptions" checkbox, the company combobox with its label
   visually hidden, a `Filters (N)` toggle, a text `Reset filters` action,
   a flexible spacer, and the columns icon at the far right. The columns
   icon is a table-display control, so it is separated from the filters
   instead of sitting between `Filters` and `Reset filters`.
2. **Advanced panel**: Application, Offer, Hidden, Remote policy, Remote
   accepted, Title affinity and Location affinity, grouped as Status,
   Remote and Affinity. It is collapsed by default and rendered only while
   open.
3. **Active-filter chips**: below the toolbar whenever at least one filter
   is set.

The search input is deliberately narrower than the panel so the clear
button stays close to the typed text. Active-filter chips appear below the
toolbar whenever at least one filter is set. Each chip names its filter and
removes only that filter. The "Include descriptions" checkbox is not
chipped because it stays visible in the toolbar. The `Filters (N)` badge
counts active advanced filters, so a collapsed panel still shows that
filters are applied. A URL that restores filters does not force the panel
open; the chips explain the narrowed result.

The search field keeps a visually hidden label for accessibility. The
result count uses locale grouping (`1,274 matches`).

### Remove the Sort select

The table headers already call `handleSort` and expose `aria-sort`. The
redundant `Sort` select is removed; `sort` and `order` stay in the URL and the
API. `Reset filters` no longer resets the sort, because sort is no longer a
filter control; it clears `q`, `search_in` and every filter, and returns to
page 1.

### Columns icon opens the existing checkbox list

`ColumnPicker` keeps its menu, checkboxes and "Reset columns" action. Its
trigger becomes an icon button with `aria-label="Choose columns"` and the
existing tooltip. A new `columns` glyph is added to `ActionIcon` so it follows
`currentColor` in both themes. The menu stays right-aligned to the trigger.

The checkbox rows are fixed at the same time: scope the row layout to
`.column-menu .column-option` so it outranks `.filters label`, set
`justify-content: flex-start`, and reset the checkbox `min-width` so it does
not inherit the filter input width. The result is a left-aligned checkbox
followed by its label on one line.

### Chips are derived from the view, not stored

A small helper maps the current `OffersView` to chip descriptors (`label`,
`clear`). This keeps the URL as the single source of truth: removing a chip
calls the same `patchView` used by the controls, and a reload rebuilds the
chips from the URL.

## Risks / Trade-offs

- **Description search scans 33.5 MB per query** (~70–100 ms at current size)
  and grows linearly. Mitigation: description search stays opt-in behind
  "Include descriptions", and the input remains debounced. Revisit trigram only
  if the database grows enough to make it painful.
- **Description search does not fold diacritics.** Mitigation: documented
  limitation; title search does fold them.
- **A punctuation term on the title uses ASCII `lower()`.** A title with an
  uppercase accented character and a punctuation query can miss. Rare;
  acceptable.
- **Dropping FTS is destructive to the index.** Mitigation: the index is
  rebuildable from the base tables, and the pre-migration backup is the
  rollback path.
- **`VACUUM` needs free disk and exclusive access.** Mitigation: the command
  checks and reports errors clearly; docs tell the user to stop `serve` and
  keep a backup.
- **Collapsed filters can hide what is applied.** Mitigation: the active count
  badge and the removable chips stay visible.
- **Removing the Sort select could surprise keyboard users.** Mitigation: the
  column-header buttons already expose `aria-sort` and the sort direction;
  `SortHeader` remains the single control.

## Migration Plan

1. Take a `jobwatch backup` of the live database before the first start with
   migration 0023.
2. Start the binary; migration 0023 drops the FTS tables and triggers.
3. Stop `serve` and run `jobwatch vacuum` once to shrink the file from about
   132 MB to about 84 MB.
4. Rollback: restore the pre-migration backup and revert the code. Recreating
   the FTS tables on an already-migrated database would need a new migration,
   so the backup is the supported rollback.

## Open Questions

None.
