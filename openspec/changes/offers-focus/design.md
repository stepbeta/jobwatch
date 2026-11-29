# Design

## Context

See `proposal.md` - Why. `offerWhere` puts the raw `q` into an FTS5 `MATCH`
against `job_offers_fts(title, raw_text)`. `UpdateOfferFields` builds a dynamic
SET list from a small `OfferUpdate`; `offerPatch` rejects a request that changes
nothing. `MergeOffers` has explicit precedence for state and timestamps, and
splits create a fresh `none` offer. The toast stack in `App.tsx` holds a kind and
text only, with an eight-second TTL.

## Goals / Non-Goals

**Goals:**

- A reversible, non-destructive way to remove irrelevant offers from the list.
- Title-first search that behaves the way a job seeker expects.
- No change to scan identity, application state or child data.

**Non-Goals:**

- Bulk hide by company, source or search result.
- Hiding from the dashboard, company page or saved list.
- A separate "ignored" application state or deletion.
- Company-name search, URL canonicalization or search ranking changes.

## Decisions

### `hidden_at` is a nullable timestamp, not a state

`offer_state` is the listing lifecycle owned by scans, and `application_state`
is the application lifecycle. Visibility is a third, user-owned axis, so it gets
its own nullable column. A timestamp also answers "when did I hide this" and
makes merge/split rules explicit. A boolean would need another column for the
same information.

### Only the offers list filters hidden offers

The default list adds `hidden_at IS NULL`; `include_hidden=true` removes that
predicate and `hidden_only=true` requires it. The dashboard is application-driven
and stays unchanged: a hidden offer the user is still tracking must not disappear
from the Applications table. The same applies to company, saved, incomplete and
merge-candidate views, which request `include_hidden=true`. This is deliberate:
"hidden" means "out of the discovery list", not "everywhere".

### Hiding is a PATCH, and undo is another PATCH

`offerPatch` accepts `hidden` and `UpdateOfferFields` writes `hidden_at = now` or
NULL. No event, no state change, no snapshot. The row action optimistically
removes the row; the toast's Undo sends the inverse PATCH. A failed hide
restores the row. A failed Undo leaves the row hidden, matching the still-hidden
server state, and the existing error path reports the failure; the Hidden filter
is the durable fallback.

The toast stack gains an optional action (`label` + callback) so the undo button
is rendered inside the existing toast, dies with it after eight seconds, and
does not add a second notification system. Existing callers keep the two-argument
form.

### Merge hides only when both sides were hidden

`updateMergedOffer` sets `hidden_at` to the earlier of the two hidden times only
when both offers are hidden, otherwise NULL. Hiding a visible offer because it
absorbed an ignored duplicate would surprise the user; keeping a hidden offer
visible is a smaller error and is easy to redo. Split copies the original's
`hidden_at` so the new row is not silently reintroduced into discovery.

### Search scope is an explicit request field

`q` keeps its meaning but the default now matches the FTS `title` column:
`title : (user query)`. When `search_in=all`, the raw query is used as before
(title + description). The expression is validated with the existing
`MATCH` probe, so malformed input remains a `400 invalid_query`. The UI exposes
the choice as a checkbox, not a hidden default.

Alternatives considered: LIKE on `title_normalized` (no token matching, slower
on 4k rows); dropping description search entirely (some users do want it).

### The search control is part of the offers filter bar

The checkbox "Include descriptions" is serialized as `search_in=all` in the
offers URL, so a filtered view is shareable and survives reloads like the other
filters. The placeholder changes from "title or description (FTS)" to "title".
No ranking change: results keep the selected sort.

## Risks / Trade-offs

- **FTS column syntax can break on user input.** Mitigation: wrap the query in
  `title : (...)` and run the existing validation probe before the real query.
- **Hidden offers can look deleted.** Mitigation: the toast and the "Hidden"
  filter make them recoverable; scans never remove them.
- **Users may expect hiding to apply everywhere.** Mitigation: documented as a
  discovery-list action; the dashboard keeps tracked applications visible.
- **Toast undo expires.** Mitigation: the Hidden filter is the durable way back.
- **Description search becomes opt-in.** Mitigation: the checkbox is visible in
  the filter bar and the URL keeps the choice.

## Migration Plan

`0022_offer_visibility.sql` adds the nullable column; existing offers are
visible. Take a `jobwatch backup jobwatch.db.<timestamp>.bkp` of the live
database before applying it; `BackupBeforeMigrate` then writes a validated
pre-migration copy. Rollback is a code revert; the column is inert.
