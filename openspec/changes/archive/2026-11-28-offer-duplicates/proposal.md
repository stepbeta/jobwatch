# Proposal

## Why

The same URL can become two offers: a manual import creates one with a
source-less provenance row, and a later scan of that URL creates another because
identity is `(source, uid)` first. Merging the pair then fails in one direction
with a real `UNIQUE constraint failed: job_offer_provenance.source_id,
job_offer_provenance.external_uid`, and nothing suggests the pair in the first
place. Fifteen same-company/title clusters exist in the current database, most
of them company ATS pages mirrored by We Work Remotely.

## What Changes

- On a scan miss, check whether the item's URL is already linked by a manual
  import (`source_id IS NULL`). When it is, attach the sighting and its source
  provenance to that offer instead of creating a second one.
- Fix the merge provenance step so duplicate URLs collapse in either direction:
  delete the absorbed duplicate before rewriting the kept row.
- Add duplicate suggestions: same company and normalized title, different
  offers, exposed for one offer and marked in the merge picker. The user still
  confirms the merge.
- Keep every other identity rule: no automatic cross-source merge, no company
  change, no location-based matching.
- No migration and no new dependency.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `offer-lifecycle`: a manual import and a later scan of the same URL share one
  offer, an explicit merge collapses duplicate provenance in either direction,
  and possible duplicates are suggested without changing data.

## Impact

- `internal/scan/sighting.go`: manual-URL adoption on a scan miss.
- `internal/db/queries.go`: URL lookup restricted to source-less provenance.
- `internal/db/offers_merge.go`: duplicate provenance ordering.
- `internal/api`: duplicate-suggestion endpoint and offer detail helper.
- `web/`: merge picker marking, suggestion panel and tests.
- Docs: `docs/ARCHITECTURE.md`, `docs/API.md`, `docs/DATA-MODEL.md`,
  `docs/USAGE.md`, `CHANGELOG.md`, `docs/MILESTONES.md`.
