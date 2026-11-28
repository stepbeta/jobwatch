# Proposal

## Why

A company career page that the HTML or RSS adapter scans has no company in its
payload, so every new offer is stored as `incomplete_missing_company` unless the
source declares one. The source form calls that field "Company override" and its
placeholder says "defaults to the source name", but the pipeline deliberately
does not use the source name (an aggregator would collapse into one company).
The result is recurring unattributed offers, manual repairs, and then duplicates
when the repaired offer and a later scan meet. The declaration exists; the
registration flow just does not tell the truth about it.

## What Changes

- Make the company declaration explicit in the source form: a required-feeling
  "Company" for single-employer types, an optional "Company (leave empty for an
  aggregator)" for HTML/RSS, and no suggestion that the source name is used.
- Prefill or offer to prefill the company from the source name for
  single-employer types; never overwrite a value the user typed.
- Warn at registration when an HTML/RSS source has no company, and show that
  warning on the source row after creation.
- Backfill `config.company` for existing sources whose offers already resolve to
  exactly one company and whose config has none. Sources with zero or several
  companies are left alone.
- Show the declared company on the source row, and "unattributed" when there is
  none, instead of displaying the source name as if it were the company.
- Keep the existing rule: an aggregator's items without company evidence remain
  incomplete and are never attributed to the source name.
- No adapter changes and no automatic company merge.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `source-normalization`: single-employer sources declare their company during
  registration, existing declarations are backfilled safely, and the source
  name is never implied to be a company.

## Impact

- `web/src/pages/SourcesPage.tsx`: form labels, prefill, warnings and row display.
- `migrations/0021_backfill_source_company.sql`: `json_set` on `sources.config_json`
  for single-company sources.
- `internal/api`: no new endpoint; a source's config is already writable.
- Docs: `docs/USAGE.md`, `docs/ARCHITECTURE.md`, `docs/DATA-MODEL.md`,
  `CHANGELOG.md`, `docs/MILESTONES.md`.
- No new dependency and no scan behavior change.
