# Design

## Context

See `proposal.md` - Why. Three mechanisms shape the fix:

- `FindOfferByProvenance` resolves a scan by `(source, uid)`, then `(source,
  url)`; a source-less manual import matches its URL globally. A scan never
  consults another source's or a manual row.
- `UpsertProvenance` finds a row by `(source, uid)` then by `(offer_id, url)`,
  so adopting a manual offer's URL turns that manual row into the sourced one.
- `mergeProvenance` updates the target row before deleting the absorbed row,
  which is what trips `idx_provenance_source_uid`.

`applySighting` already skips title/location rewrites when the found offer has
`incomplete_raw`, and never rewrites company or canonical URL from a sighting.

## Goals / Non-Goals

**Goals:**

- One offer per URL when a manual import and a scan meet.
- A merge that works regardless of which side is the manual import.
- Duplicate suggestions that are cheap, local to one offer, and advisory.

**Non-Goals:**

- Automatic merging across two real sources or two different URLs.
- URL canonicalization (tracking parameters, trailing slashes, redirects).
- A global "duplicates" dashboard or a background dedupe job.
- Changing company resolution or the application state machine.

## Decisions

### A scan adopts a source-less URL, not every URL match

On a scan miss, both `applySighting` and the incomplete-item path
`applyIncompleteSighting` ask a new `FindOfferByManualURL(ctx, q, link)` for
provenance rows with `source_id IS NULL AND url = ?`. A hit becomes the found
offer; `UpsertProvenance` then attaches the scan to it and records the source
on the same row. Matching every URL globally would auto-merge two real sources,
which the project deliberately leaves to explicit confirmation.

Alternatives considered: treating URL as the first identity key for all sources
(auto-merges ATS + aggregator duplicates, contradicts the manual-merge rule);
doing nothing and relying on the user to merge (the current pain).

### The merge deletes the absorbed duplicate before rewriting the kept row

When both offers carry the same URL, `mergeProvenance` now deletes the absorbed
row first, then updates the kept row with the combined first/last-seen times and
the preferred source/uid (the kept row's values win when both are present). The
transaction makes the order invisible on failure. Dropping the unique index
would hide the bug and weaken provenance identity.

### Suggestions are same company + normalized title

The query is `company_id = ? AND title_normalized = ? AND id <> ?`, excluding
incomplete offers. It is exact by design: a near-miss title is a different role,
and location differences are common for the same posting. The detail payload
gains `possible_duplicates` with each candidate's sources so the user can see
"ATS + WWR" and decide. No pagination: duplicates are rare (15 clusters today).

### The suggestion never mutates

The detail endpoint only reads. The merge modal marks candidates and preselects
the first, but `POST /api/offers/{id}/merge` is unchanged and still requires the
existing confirmation. There is no automatic merge endpoint, timer or scan step.

### Exact URL matching is accepted debt

The scan and the import both store the URL the source or user supplied. A
tracking parameter or a trailing slash still produces a second offer, which the
suggestion handles. Canonicalizing URLs needs redirect and query rules that
would affect provenance identity; it stays out of this change.

## Risks / Trade-offs

- **A manual import can be adopted by the wrong source.** Only a URL match
  within the same exact string triggers it; a different URL still creates a new
  offer. Mitigation: the source provenance is visible on the offer.
- **Suggestions can be noisy for generic titles.** "Software Engineer" at a
  large company may repeat legitimately. Mitigation: the list is advisory and
  shows sources; the user confirms.
- **Merge direction still matters for state adoption.** The fix makes both
  directions succeed, but the kept offer's state precedence is unchanged.
  Mitigation: existing merge tests cover the precedence.
- **No URL normalization.** Documented; the suggestion is the fallback for
  near-duplicate URLs.

## Migration Plan

No schema change. Deploy the binary; existing duplicate pairs can be merged with
the fixed endpoint, and the suggestion appears on the detail page. Take a
`jobwatch backup jobwatch.db.<timestamp>.bkp` before using the repaired merge or
the new URL adoption on the live database; automated tests use temporary
databases. Rollback is the previous binary; the manual-URL adoption only affects
future sightings.
