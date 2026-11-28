# Design

## Context

See `proposal.md` - Why. The scan pipeline already treats `config.company` as
the last company evidence: `scan.ScanSource` builds `Company` from
`firstNonEmpty(raw.Company, cfg.Company)`, and `sources.IncompleteReasonFor`
reports `missing_company` when both are empty. The source form exposes the key
as "Company override" with the placeholder "defaults to the source name", and
the source list falls back to the source name for display. Both imply a
fallback the pipeline does not implement. Company-name resolution is scoped to
the source first, so a name declared in config resolves to the company the
source's existing offers already use.

## Goals / Non-Goals

**Goals:**

- Make the single-employer declaration obvious and honest at registration.
- Fix the recurring incomplete offers for one-employer HTML/RSS pages.
- Repair existing sources that already demonstrate one company.
- Never attribute an aggregator's offers to the source name.

**Non-Goals:**

- A `company_id` foreign key on `sources` or a new company-resolution rule.
- Parsing a company from every career page's HTML.
- Automatically inferring a company from the source name for HTML/RSS.
- Changing adapters, scanning or the incomplete-offer repair flow.

## Decisions

### `config.company` stays the declaration

A hard `sources.company_id` would need resolution at registration, would have
to survive company merges, and would bypass the existing name-scoped resolution
logic. The config key is already consumed by the pipeline, is editable, and is
carried in backups and exports. The change is about making it explicit, not
replacing it.

### The form prefills only a pristine field

The form tracks whether the user touched the company field. While it is
pristine, selecting a single-employer type or typing the source name fills the
suggested company; once touched, nothing overwrites it. For HTML/RSS the field
stays empty and is labelled as optional for aggregators. A non-blocking warning
appears when a non-manual source is saved with no company:
"Offers without company evidence will be stored incomplete."

### The warning is non-blocking

The API cannot know whether an HTML page lists one employer or many, and an
aggregator is a legitimate source. Blocking registration would break the
aggregator path, so the warning is advisory and the incomplete-offer flow
remains the safety net.

### The row shows the resolved company, not the source name

The source payload gains `resolved_company`: the single company name attached
to the source's offers, or empty when there are none or several. One aggregate
query over provenance and offers fills it for the whole list, so the UI does
not issue a request per source. The row shows the declared company, then the
resolved company, then "unattributed"; it never presents the source name as a
company. This also makes a missing declaration visible instead of hiding it.

Alternatives considered: keeping the source-name fallback (hides the defect);
showing only `config.company` (makes well-behaved ATS boards look unattributed).

### The backfill is data-driven and conservative

`0021_backfill_source_company.sql` sets `config.company` only when a source has
no declaration and exactly one distinct non-null `company_id` across its
provenance. It copies that company's display name through `json_set`, guarded
by `json_valid(config_json)`. The `json_extract(... ) IS NULL` predicate makes a
second run a no-op. Aggregators have many companies and are skipped; sources
with no offers are skipped and rely on the form warning.

### The name is resolved by the existing scoped rule

A backfilled name is the name the source's offers already carry, so the next
scan's name-only resolution finds the per-source mapping first and attaches new
offers to the same company. No new resolution rule is introduced.

## Risks / Trade-offs

- **A prefill can be wrong for a renamed board.** Mitigation: the field is
  editable and the adapter's reported company always wins over the fallback.
- **A source with one company today could list more later.** Mitigation: the
  declared company remains a fallback; items that report their own company keep
  it.
- **The backfill cannot help an empty source.** Mitigation: the form warning
  and the "unattributed" row state make the missing declaration visible.
- **`resolved_company` adds one aggregate query to the source list.**
  Mitigation: one grouped query for all sources, no per-row request.
- **A company name can be shared by two companies.** Mitigation: resolution is
  scoped to the source's own recorded names first; the backfill copies the name
  the source already resolved to.

## Migration Plan

`0021_backfill_source_company.sql` updates `sources.config_json` in place for
qualifying rows. Take a `jobwatch backup jobwatch.db.<timestamp>.bkp` of the
live database before applying it; `BackupBeforeMigrate` then writes a validated
pre-migration copy. The update is idempotent and only touches `config_json`, so
rollback is a code revert plus, if desired, removing the added `company` key. No
offer, provenance or company row changes.
