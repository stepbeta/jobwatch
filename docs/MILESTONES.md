# Milestones

Later milestones are defined by the user's milestone prompts and are
added here as they start.

## Current state

Milestones 1–11 are complete. The binary scans the 71 seeded sources
plus any sources the user adds, detects new and disappeared offers,
keeps every distinct description as a version, classifies offers
deterministically, and serves the React UI and REST API from one process.
The OpenSpec change `classification-profiles` (task groups 1-8) is
implemented: offer facts are separated from the search profile, title and
location affinity are computed at read time, and the profile is editable
in the SPA.
The OpenSpec change `offer-identity-from-source-uid` is implemented
through task group 8 and archived; its four capabilities now live under
`openspec/specs/` and the matching `docs/SPEC.md` sections are pointers.
The OpenSpec change `harden-wttj-discovery-and-query` is implemented and
archived; its `wttj-source` capability lives under `openspec/specs/` and
the WTTJ note in `docs/SPEC.md` is a pointer.
The OpenSpec change `offer-contacts` is implemented and archived; its
`offer-contacts` capability lives under `openspec/specs/`, and no
`docs/SPEC.md` section described the behavior, so none became a pointer.
The OpenSpec change `application-timeline` is implemented and archived;
its delta was synced into the existing `application-lifecycle` capability
under `openspec/specs/`. Application-state transitions have an
append-only history and a stage-entry time, existing history is
backfilled once, and configurable age rules drive staleness badges and
the dashboard's closed count.
The OpenSpec change `source-company-attribution` is implemented through
task group 4: source registration declares the company explicitly, source
payloads expose the resolved company, and migration 0021 backfills
existing single-employer sources. It is not archived yet; archiving is
the remaining workflow step.
The OpenSpec change `location-place-hierarchy` is implemented through
task group 11: a shared, editable place vocabulary replaces the flat
location and description term lists, each location alternative uses the
place's single employment-fit value, and the maximum wins. Policy is only
an acceptance gate. The Settings Places editor, the grouped offer reasons,
the `rederive-policy` command, migrations 0024–0027, the place/alias
editing endpoints and the polished tree controls are in place. The change
is archived; its `classification`, `place-preferences` and
`search-profiles` capabilities live under `openspec/specs/`.
End to end, a user can add sources, scan, filter and save offers (the
`saved` application state), set application states, keep a timeline and notes, browse description
versions, merge or split records after explicit confirmation, and build a
personal interview-prep FAQ with categorized markdown answers and
drag-and-drop ordering.
Milestone 8 reorganizes the README and adds `docs/USAGE.md`; it changes no
behavior, schema or API. Milestone 9 adds the standalone interview-prep
table, REST resource and page. Milestone 10 adds entry categories,
section/entry drag-and-drop, the redesigned answer dialog and a slightly
larger base font. Milestone 10a adds the Welcome to the Jungle company
page adapter and seeds the Fabriq source. Milestone 11 adds shared table
controls, the sources bulk workflow, the two-column offer header and the
root Makefile. The OpenSpec change `offer-documents` is implemented: an
offer can store its CV, cover letter and other PDFs (2 MiB each) inside
the database, every file is deduplicated by content hash, the offer page
labels the PDF's own dates apart from the upload and attach times, and a
read-only Documents page lists each stored file with the offers that use
it. The OpenSpec change `ci-and-hooks` is implemented: GitHub Actions
runs build, vet, tests, the frontend suite and production build, and
vulnerability/secret scans; `make test` mirrors the Go and frontend
checks locally, and opt-in committed hooks provide fast pre-commit and
full pre-push checks. A tag-triggered release workflow publishes
embedded-UI binaries for Linux, macOS and Windows, versioned archives
that include the README and the Apache-2.0 `LICENSE`, the stable
`jobwatch.skill` agent-skill package, and a `sha256sums.txt` covering all
of them. The OpenSpec change `local-access-resilience` is
implemented: the API allowlist follows the addresses the server actually
serves, `--allow-host` covers proxies and tunnels, a startup or
cache-restore hash change is applied, and a refused API is reported in one
shell banner. The OpenSpec change `dashboard-application-pagination` is
implemented and archived: the dashboard Applications table is paged at 20
rows, pages above 1 are URL-backed as `page=N` (page 1 is the bare dashboard
URL), the pager shows `start–end of total`, a filter
change returns to page 1, an out-of-range page clamps to the last page, and
Refresh still scans every filtered application. No API, schema or migration
changed. The repository is licensed under Apache-2.0: the unmodified license
text is in `LICENSE`, the README links it, and `web/package.json` declares it.
This replaces the earlier "no `LICENSE`" deviation. The OpenSpec change
`add-license-and-agent-skill` is implemented through task group 5 and
archived; its `agent-skill` and `licensing` capabilities live under
`openspec/specs/`, and the `docs/SPEC.md` section 12 pointers resolve.
The OpenSpec change `application-journey-insights` is implemented through
task group 8: `GET /api/stats/journey` derives per-offer milestones from
state history and events at read time. Its Flow map and Counts views were
never released and have been replaced by the story view of the OpenSpec
change `application-journey-story`, which is implemented through task groups
1-10 and archived as `2026-12-22-application-journey-story`; its
`application-journey` capability and the modified `web-ui-shell` navigation
live under `openspec/specs/`.
The insights change is therefore superseded before archive; both milestone
sections are below.
Open items and deliberate limitations remain in the known-gaps table
below.

## Classification profiles — DONE

OpenSpec change `classification-profiles`, implemented in task groups 1-8.

Done criteria (all met):
- [x] Migration 0015 creates `search_profiles`, `search_profile_terms`
  and `search_profile_remote` (additive; legacy score columns kept and
  unused) and seeds one default profile with the former 35/79/15 term
  tables and their exact weights.
- [x] `internal/classify` is a pure read-time scorer taking a profile:
  title affinity, location affinity (location + description terms),
  the fixed remote detector and a membership check, with structured
  reasons. The hardcoded term tables, policy points and caps are gone.
- [x] Scan, manual import, repair, split, merge and location/description
  edits store facts and re-derive only `remote_policy`; no affinity is
  written. `reclassify` and `scan.Reclassify` are removed.
- [x] Profile API (`GET` list/detail, `PUT` replace) and offer affinity
  filters/sorts with a Go-side score pass over SQL fact filters.
- [x] Search profile page and affinity/remote presentation in the offers
  table and detail; SPA tests and production build pass.
- [x] `go build ./...`, `go vet ./...`, `go test ./...`, `npm test` and
  `npm run build` pass; docs and changelog updated.
- [x] Known gap about stale scores after manual edits is closed.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| The SPA edits only the default profile; the API and schema support several | the change explicitly defers a profile selector; a second profile can be selected with `profile_id` in API/URL tests |
| Affinity filters and sorts run in Go after the SQL fact filters | scores are read-time values with no stored column; the personal dataset is small and this keeps profile edits immediately effective |
| `floor`/`ceil` weights are not used: bucket selection sets a default numeric weight that stays editable | the bucket is a display label; the numeric weight is the value the scorer uses, as the data model states |
| Offer responses use the stored `remote_policy` fact and compute acceptance from the profile | the detector runs at ingestion/edits; reads must not silently re-detect a fact |
| `docs/SPEC.md` §6 is updated now and becomes a pointer when the change is archived | ownership moves to `openspec/specs/classification` only at archive time |

## Milestone 1 — Core: bootstrap, database, sources, scan, CLI — DONE

Done criteria (all met):
- [x] Go module, directory layout, `.gitignore`, `web/` placeholder
- [x] SQLite (modernc) in WAL mode; migration runner with `schema_migrations`
- [x] Migration 0001: all SPEC §4 tables, indexes, FTS5 over
      `job_offers(title, raw_text)` and `notes(body)` with sync triggers
- [x] `internal/model` structs + `normalize.go` (company, title,
      location bucket, fingerprint, text hash) with unit tests
- [x] `Fetcher` interface, polite client (robots.txt, per-host/source
      rate limit, UA, timeout, blocked/error marking), greenhouse /
      lever / ashby adapters, fixture-based tests
- [x] Scan pipeline (company resolution, fingerprint dedup, provenance,
      snapshots, active/changed/disappeared transitions, one transaction
      per source) and manual import
- [x] CLI: `serve` (health endpoint), `scan`, `add-source`, `list`,
      `import`, `backup`
- [x] `go build`, `go vet`, `go test` green

### Deviations (permanent decisions; SPEC updated, see SPEC §11)

| Deviation | Reason |
|---|---|
| Ashby is fetched with `GET`, not `POST` | Ashby's public posting API documentation specifies GET |
| `remote_policy` is `NOT NULL DEFAULT 'unknown'`; `config_json` is `NOT NULL DEFAULT '{}'`; `enabled` is `INTEGER NOT NULL DEFAULT 1` | avoids NULL handling; same meaning; SQLite has no BOOLEAN type |
| No CHECK constraints on enum columns (validated in Go) | adding an enum value then needs no table rebuild, keeping migrations additive |
| Fingerprint fields joined with a 0x1F separator; location bucket defined as in DATA-MODEL.md | avoids ambiguous concatenation; deterministic collision rule |
| Rate limit applied per host, using the source's configured interval (or robots `Crawl-delay` if larger) | several sources on one ATS host must not burst it |
| State rules clarified: `disappeared` → `active` when seen again; `changed` stays `changed` on later unchanged sightings; an offer listed on several sources disappears only when no source still lists it | SPEC did not define these cases |
| New package `internal/scan` (added to the AGENTS.md layout afterwards) | the pipeline needs both `db` and `sources` and will be shared by CLI and API |

## Milestone 2 — REST API + React SPA — DONE

Done criteria (all met):
- [x] REST API under `/api` with the SPEC §8 surface: sources CRUD +
      synchronous per-source scan, offers list (filters, FTS5,
      pagination), offer detail, offer PATCH, nested event CRUD, note
      CRUD, companies CRUD + detail + explicit merge, manual import
- [x] Consistent `{ "error": { "code", "message" } }` error shape
- [x] Integration tests over a temp SQLite DB with `httptest`, grouped
      by handler: sources/scan, offers/import, events, notes, companies
- [x] React + TypeScript SPA (Vite): dashboard with Applications
      section and filtered offers, sources page, offer detail,
      company detail; English, dense layout
- [x] SPA embedded with `go:embed` for production (`-tags ui`) and
      proxied to the Go API in dev (Vite `/api` proxy)
- [x] `go build`, `go vet`, `go test` green; `npm run build` green
- [x] No schema migration needed (API and UI use migration 0001)

### Deviations (permanent decisions; SPEC updated, see SPEC §11)

| Deviation | Reason |
|---|---|
| SPA assets are embedded only with `-tags ui`; without the tag the binary serves a placeholder page | `web/dist` is a build artifact and gitignored; plain `go build ./...` must work on a fresh checkout |
| `POST /api/sources/:id/scan` answers `200` even when the scan failed, with the failure in `result.error` | the request itself succeeded and the UI needs the summary; `last_scan_status` is persisted and returned |
| ~~Company rename and merge rewrite the offers' fingerprints, and are rejected with `409 merge_conflict` on collision~~ — superseded by OpenSpec change `offer-identity-from-source-uid`: rename/merge move company keys and aliases and never rewrite offer fingerprints | fingerprints stopped being offer identity; same-title offers are legitimate, so a fingerprint conflict is no longer an error |
| Deleting a source detaches its provenance rows (`source_id = NULL`) instead of refusing or deleting links | offers and links are never deleted; a deleted source must not block cleanup |
| Notes are listed per entity (`entity_type` + `entity_id` are required) | there is no global notes view in the UI or SPEC |
| Extra list parameters `has_application`, `sort`, `limit`/`offset`; comma-separated enum filters | SPEC only says "filters" and "pagination"; the Applications section needs them |
| Offer PATCH does not recompute the fingerprint on a location correction | location is a display/collision-bucket field; keeping the identity stable avoids surprise duplicate offers |
| No new Go package for DTOs; API response types live in `internal/api/dto.go` | keeps the JSON contract separate from `model` without another package |

## Milestone 3 — Classification, dedup UX, changed-offer diff — DONE

Done criteria (all met):
- [x] Deterministic `internal/classify` engine: weighted title keyword
      sets, location/description scoring, derived `remote_policy`, and
      `match_reasons_json` with per-score human-readable terms
- [x] Classifier wired into every scan/import sighting; `jobwatch
      reclassify [--all]` backfills existing offers
- [x] Table-driven classifier tests incl. "Engineering Manager -
      Platform" vs "Marketing Platform Lead", locations/remote policies
- [x] Score badges use the matching reason list as tooltip; the
      title/location confidence filters work end to end
- [x] Possible-duplicate-company banner (dismissible) and explicit
      keep-which-company merge dialog
- [x] Offer merge and split endpoints + UI: merge moves all
      events/notes/snapshots/provenance; split creates a second offer and
      assigns selected provenance rows
- [x] `snapshot_diff` line diff between the two latest snapshots shown on
      the changed offer detail page
- [x] `go build`, `go vet`, `go test`, `npm run build` green
- [x] No schema migration needed (0001 already has the score columns)

### Deviations (permanent decisions; SPEC updated, see SPEC §11)

| Deviation | Reason |
|---|---|
| `match_reasons_json` is `{"title":[],"location":[]}`, not one flat array | each score needs its own tooltip; the SPEC only asked for "a list per score" |
| An explicit offer merge deletes the absorbed `job_offers` row after moving every child row | merging must leave one offer; all provenance, events, notes and snapshots are preserved. Scans still never delete offers |
| Splitting requires at least one provenance row to stay and a non-colliding company+title+location | otherwise it is not a split, or it would create a duplicate fingerprint |
| Split leaves events/notes/snapshots on the original | those describe the tracked application, not the link |
| Classifier adds French internship terms (`stage`, `alternance`) and a management penalty | the target market is France and manager titles are not hands-on Platform/SRE roles |
| Score caps by remote policy (onsite 50, hybrid 75, unknown 60) | `location_confidence` means "full remote in France", not just "France" |

## Milestone 4 — More sources, import ergonomics, polish — DONE

Done criteria (all met):
- [x] Personio adapter (`{tenant}.jobs.personio.de/xml`), Workable public
      widget adapter, generic RSS/Atom adapter with configurable item/field
      mapping, and a last-resort HTML adapter with per-source CSS selectors
      and a 5 s minimum poll interval
- [x] Fixture-based tests for every new adapter (recorded feeds/pages, plus
      hand-edited fixture details documented in
      `internal/sources/testdata/README.md`); no test hits the network
- [x] Seeded disabled sources for Datadog/Cisco (Workday), SAP
      (SuccessFactors) and Welcome to the Jungle with explanatory `note`
      values; no Workday/SuccessFactors/WTTJ adapter was added
- [x] `POST /api/offers/import` and `jobwatch import` accept a URL and
      extract lightweight metadata (JSON-LD, Open Graph, meta, title), with
      a manual-form fallback in the API (`422 metadata_*` + `metadata`) and
      the CLI (`--company`/`--title` or `--no-fetch`)
- [x] `jobwatch list` prints a compact table with offer/application states
      and both confidence scores; `list --sources` shows the disabled-source
      note
- [x] `jobwatch backup` validates the copy (read-only reopen, integrity
      check, foreign-key check, applied migrations) and removes a failed copy
- [x] UI polish: empty states (offers/sources/tables), auto-dismissing
      success/error toasts, loading indicators, shared confirm dialogs for
      every destructive action, and type-specific forms for the new adapters
- [x] End-to-end smoke test (`internal/api/e2e_test.go`) covering add source
      → scan through the real Workable adapter → classify → set application
      state → backdated timeline event; manual steps are documented in
      `docs/SMOKE-TEST.md`
- [x] `go build`, `go vet`, `go test`, `npm run build` green; migration 0002

### Deviations (permanent decisions; SPEC updated, see SPEC §11)

| Deviation | Reason |
|---|---|
| WTTJ is left disabled with a note instead of shipping an adapter | WTTJ exposes only an internal API with no public contract; a fragile scraper would break silently and risk blocking. Manual import and RSS/HTML sources cover the use case |
| Workday and SuccessFactors are not implemented; seeded rows are disabled `html`/`wttj` sources | SPEC §7 says to skip them in v1; the rows make the links visible with an explanation |
| The disabled known-hard rows are seeded by data-only migration 0002 | the user asked for the rows to exist; `INSERT … WHERE NOT EXISTS` makes it idempotent and keeps upgrades additive |
| URL metadata extraction performs a user-initiated page fetch | SPEC §2 only allowed source scanning; importing a URL cannot work otherwise. The fetch uses the same robots/rate-limit/UA client and is never automatic |
| HTML sources cannot poll faster than every 5 s | unknown page shapes are the most fragile target; a conservative floor protects the site |
| The HTML adapter fetches only the configured listing page by default | following per-offer pages would multiply requests. The opt-in `detail_description_selector` fetches one detail page per item that has no stored description or still holds the listing summary, then reuses the stored text; a blocked detail response stops the detail phase |
| RSS/Atom field mapping uses child-element local names plus `@attr`/`#text`, not full XPath | keeps the mapper small and dependency-free while covering real RSS/Atom feeds |
| `golang.org/x/net/html` and `github.com/andybalholm/cascadia` are new module dependencies | the standard library has no HTML parser and writing a correct CSS-selector engine in-house would add avoidable risk; both are small, stable, pure-Go libraries |
| `jobwatch backup` validates by reopening the copy read-only | `VACUUM INTO` is consistent, but an integrity/FK/schema check proves the copy is usable and catches truncated destinations |

## Milestone 5a — Bulk source registration — DONE

Done criteria (all met):
- [x] `jobwatch add-sources <file>`: one URL per line; blank lines and
      `#` comments ignored; inline `# comment` suffix stripped; URL
      fragments preserved
- [x] Every line uses the same detection, validation, config and name
      derivation as `add-source`, through a shared `sourceFromURL`
- [x] In-file duplicate URLs are refused; the remaining lines are still
      processed
- [x] Final report groups added / already registered / not detected and
      prints the not-detected URLs as a plain list on stdout
- [x] Table-driven tests over fixture files under
      `cmd/jobwatch/testdata/source-lists/`, plus parser cases for
      comments/fragments/line numbers
- [x] Ran on `docs/REMOTE-SOURCES.txt` (committed): 65 URLs read,
      8 recognized and registered, 0 already registered, 57 not
      detected
- [x] Scanned all 8 new sources: all `ok`, 315 offers (136, 27, 12, 6,
      3, 24, 47, 60 per source)
- [x] `go build`, `go vet`, `go test` green; no schema migration

### Deviations (permanent decisions)

| Deviation | Reason |
|---|---|
| An inline comment starts only at a `#` preceded by whitespace | most bookmark URLs carry a `#fragment` (`.../careers/#openings`); splitting at every `#` would register truncated URLs |
| `www.greenhouse.io` and `my.greenhouse.io` are no longer detected as boards | the corporate site and the candidate dashboard are not job boards; without this, `https://my.greenhouse.io/dashboard` registers a bogus board token `dashboard` |
| Duplicate lines are reported under "already registered" with a `duplicate of line N` reason; a duplicate of an undetected URL goes to "not detected" | the report keeps the requested three groups, and an unrecognized URL was never registered |
| `add-sources` exits 0 when some URLs are not detected | the report is the result; failing the batch would hide the sources that were added. File read and database errors still fail |
| `add-sources` also supports `--disabled` | keeps parity with `add-source`; the bulk list can be staged before enabling |

## Milestone 5b — Undetected source decisions — DONE

Done criteria (all met):
- [x] Every URL in `docs/REMOTE-SOURCES.txt` that `sources.Detect` could
      not classify was investigated with exactly one polite fetch
      through the shared client (robots.txt, rate limit, no retries, no
      anti-bot bypassing)
- [x] `docs/SOURCE-DECISIONS.md` records one action per URL
      (URL | company | action | reason)
- [x] 19 underlying ATS boards found, registered with `add-source`,
      scanned, and confirmed to return offers
- [x] 5 RSS/Atom feeds registered with the mapping they need; fixture
      tests cover the new Teamtailor nested-location and Homerun Atom
      shapes
- [x] 5 server-rendered HTML listings registered with selectors and
      verified with one real scan each
- [x] 28 not-trackable URLs registered with `add-source --disabled` and
      an explanatory `note`
- [x] README, CHANGELOG and MILESTONES updated; no schema migration
- [x] `go build`, `go vet`, `go test` green

### Deviations (permanent decisions)

| Deviation | Reason |
|---|---|
| Toggl is disabled even though `jobs.ashbyhq.com/toggl` exists | the Ashby public posting API returns 404 for that org; only the embed script is available, so the Ashby adapter cannot fetch it |
| Harvest is disabled although its page is server-rendered | the page currently lists no openings, so selectors cannot be verified; it can be revisited when roles appear |
| Murena tracks only the engineering table | the page has a second "Other positions" table with a different column layout; the engineering table is the relevant one and its selectors are stable |
| ~~We Work Remotely keeps the source name as the company~~ — closed by OpenSpec change `offer-identity-from-source-uid`: the RSS `employer` rule splits `Company: Role` into company and title, and `jobwatch reattribute` moves already-stored offers to the extracted employer | the feed has no company element; the live remediation moved 33 of 289 offers to 26 employers, and the other 256 have no current uid match so they stay under the feed as history |
| The 28 not-trackable rows are `html`/`wttj` sources with a `note` | consistent with the seeded Workday/SuccessFactors/WTTJ rows; they are never scanned and offers enter through manual import |

## Source seeding — migration 0003 — DONE

Done criteria (all met):
- [x] Exported the 69 sources from the working database (4 known-hard
      from 0002 + 65 registered in 5a/5b) instead of guessing any row
- [x] Data-only migration 0003 reproduces all 65 5a/5b rows with their
      name, URL, `source_type`, enabled flag and full `config_json`:
      37 enabled (11 Greenhouse, 11 Ashby, 4 Lever, 1 Personio, 5 RSS,
      5 HTML) and 28 disabled not-trackable rows with their notes
- [x] The four disabled known-hard rows from 0002 are left untouched and
      not duplicated
- [x] Every INSERT uses `WHERE NOT EXISTS` by URL; no row is ever
      updated, so re-applying the file and user-edited sources are safe
- [x] Tests assert the seed count/types/flags/configs, URL uniqueness,
      duplicate-free re-application, restoration of a deleted row and
      preservation of an edited row
- [x] Fresh temp database migrations apply and `jobwatch list --sources`
      shows all 69 rows with the expected type/config/enabled state;
      a real scan of enabled sources still works
- [x] `go build`, `go vet`, `go test` green; no adapter change

### Deviations (permanent decisions)

| Deviation | Reason |
|---|---|
| Seeding is a data-only migration rather than a built-in source registry | migrations already ship with the binary and run on first open; this keeps a single source of truth in SQLite and needs no new code path |
| The seed never updates a row with the same URL | the user may have changed the name, config or enabled flag; the seed must only fill a fresh or partially populated database |
| The 28 not-trackable rows are shipped disabled with their notes | they were decided as manual-import-only in 5b; re-enabling them would make scans fail repeatedly |

## Milestone 5c — Aggregator follow-ups — DONE

Done criteria (all met):
- [x] We Work Remotely uses its public RSS feed
      `https://weworkremotely.com/remote-jobs.rss` as an enabled `rss`
      source with `{"location_field":"region"}`; one real scan returned
      `ok` with 100 feed items and 99 offers (0 new, 0 changed, 0
      disappeared)
- [x] Fixture test for the WWR feed shape (`region`, `Company: Role`
      titles kept verbatim, empty company) using the recorded
      `internal/sources/testdata/rss_feed.xml`
- [x] Workable public search evaluated: the France+remote query URL is
      disallowed by robots.txt and the allowed category pages are
      per-category, capped and incomplete; no targeted adapter or `html`
      source was added and the disabled row stays with its note
- [x] `docs/SOURCE-DECISIONS.md` records the Aggregators review and
      states that offers from FlexJobs, RemoteMore, the
      `my.greenhouse.io` dashboard, The Product Crew, WTTJ matches and
      Jobgether enter JobWatch via `jobwatch import` / the UI import form
- [x] README has one paragraph describing that manual-import workflow
- [x] `go build`, `go vet`, `go test` green; no schema migration and no
      adapter change

### Deviations (permanent decisions)

| Deviation | Reason |
|---|---|
| The WWR row was not created by 5c | 5b already registered and scanned the same feed; 5c re-verified the row against migration 0003 and added the missing fixture test instead of creating a duplicate source |
| No `html` source for the allowed Workable category pages | the sitemap lists 36 France category URLs, each capped at 15 results, overlapping and without a Platform/SRE category; the complete search uses an undocumented API. Per-company `apply.workable.com/<account>` boards are the stable surface |
| Aggregator rows keep `source_type = html`, disabled, with the 5b `note` | they are documentation of why a URL is not tracked; the manual import path already exists and needs no new source type |
| No data migration updates the Workable note | it already states the correct reason; migrations never update existing rows, so changing it would only affect fresh databases |

## Source seeding — migration 0004 (5c audit) — DONE

Done criteria (all met):
- [x] `migrations/0003_seed_remote_sources.sql` already exists and was
      left untouched
- [x] The live database (69 rows) was compared with 0003: the 5c-decided
      rows were already present (We Work Remotely `rss` with
      `{"location_field":"region"}`, Workable search disabled note,
      FlexJobs, Jobgether, WTTJ matches, Greenhouse candidate dashboard,
      The Product Crew and RemoteMore disabled notes)
- [x] `migrations/0004_seed_5c_sources.sql` added as an audit-only,
      data-only no-op; it contains no INSERT or UPDATE and cannot
      duplicate, overwrite or restore a row
- [x] Fresh temp database: migrations 0001–0004 apply in order; all 69
      sources match the live database field for field (name, URL, type,
      enabled, full `config_json`); only migrations 0001–0004 are
      recorded
- [x] Applying `list --sources` twice and re-applying 0004 twice changes
      nothing; the re-apply test leaves a user-edited row and a deleted
      row as the user left them
- [x] One real `jobwatch scan 36` on the fresh database returns `ok`
      (100 feed items, 99 offers)
- [x] `go build`, `go vet`, `go test` green; no adapter change

Final seeded-source count: **69** (4 disabled known-hard rows from 0002
+ 65 rows from 0003). No source is intentionally left out: all 5c
decisions are covered by the existing 0003 rows.

### Deviations (permanent decisions)

| Deviation | Reason |
|---|---|
| 0004 contains no INSERT even though the prompt expected new 5c rows | the audit showed that 5c introduced no new source rows; WWR, Workable and all aggregator rows were already shipped by 0003. Duplicating the URLs in 0004 would break the "only sources introduced by 5c" rule and create two sources of truth |
| 0004 is still created and recorded in `schema_migrations` | it is the durable record that the 5c set was audited; a comment-only migration is accepted by the runner and makes the no-op explicit instead of silently skipping a migration number |
| The test asserts 68 rows after deleting a 5c source and re-applying 0004 | proves the audit migration does not resurrect a row the user deliberately removed, unlike the seed migrations 0002/0003 |

## Milestone 6a — BambooHR adapter — DONE

Done criteria (all met):
- [x] Endpoint investigation with one polite fetch per candidate through
      the shared client: `https://semble.bamboohr.com/careers/list`
      returns the public JSON listing (9 postings, `meta.totalCount` 9);
      `https://semble.bamboohr.com/careers/jobs_feed.xml` returns
      HTTP 404. The JSON listing is implemented.
- [x] `bamboohr` added to the source types (model constant + validation,
      API enum, UI type), without touching existing rows.
- [x] Adapter reads `{subdomain}.bamboohr.com/careers/list`: posting `id`
      → `ExternalUID`, detail URL `/careers/{id}`, `jobOpeningName` →
      title, `location`/`atsLocation` parts joined into the location
      (empty and repeated parts dropped), `isRemote` adds a remote
      marker; the company stays empty so the source name applies.
- [x] Missing/null location, department, `atsLocation` or `isRemote`
      never fails a scan; entries without an id or title are skipped.
      No per-offer request is made, so `Description` is empty.
- [x] Fixture `internal/sources/testdata/bamboohr_careers.json` recorded
      from the Semble board (no hand edits) and documented in the
      testdata README. No test hits the network.
- [x] Table-driven tests cover the fixture happy path, empty and null
      listings, missing optional fields, the remote flag and malformed
      JSON (error wraps a decode failure; the source is marked `error`
      by the scan pipeline without crashing).
- [x] URL detection for `{sub}.bamboohr.com/careers` (and `/list` or
      `/{id}`), `subdomain` config key, `add-source` help/example, and a
      Subdomain field in the sources-page form.
- [x] One real scan of source 70 (Semble): `ok`, 9 fetched, 9 new,
      0 changed, 0 disappeared; all offers belong to company `Semble`.
      Samples: “Senior Platform Engineer” (Paris, France) title score
      85; “Senior Platform Engineer” (London, United Kingdom) title
      score 85; “Senior Product Designer I” (Paris, ile de France,
      France) location score 60.
- [x] Data-only migration `0005_seed_bamboohr_sources.sql` inserts the
      Semble row (`bamboohr`, `{"subdomain":"semble"}`, enabled 1) with
      `INSERT … WHERE NOT EXISTS` by URL; no other source is added and
      existing rows are never updated.
- [x] Fresh temp database: migrations 0001–0005 apply in order;
      `jobwatch list --sources` shows Semble as row 70 with the right
      type/config/enabled state. `TestSeedBambooHRSource` re-applies the
      migration twice (no duplicate, user edit preserved) and restores a
      deleted seed row.
- [x] `go build`, `go vet`, `go test` green; no schema change.

### Deviations (permanent decisions)

| Deviation | Reason |
|---|---|
| The JSON `/careers/list` endpoint is implemented; the XML `jobs_feed.xml` variant is not | the XML endpoint answers 404 for the Semble tenant (and BambooHR's public careers pages use the JSON listing), so an XML adapter would have no working target |
| Descriptions stay empty and no per-offer detail page is fetched | the listing has no description; fetching one page per posting would multiply requests and break the one-listing-fetch-per-scan rule |
| `departmentLabel` is parsed but not stored | `RawOffer` has no department field, and mixing it into the description would pollute `raw_text`; the value is available if a later milestone adds a column |
| Location parts are deduplicated with a substring rule | BambooHR can return city `London` plus state `London, City of`; joining both verbatim reads badly. The country is kept even when a province name contains it |
| The Semble source ships in data-only migration 0005 | follows the 0002/0003 seed pattern; migrations are immutable, so 0005 is the next free number and a fresh database gets the verified source without `add-source` |

## Milestone 7b — Event vocabulary, manual description editing, collapsible provenance — DONE

Done criteria (all met):
- [x] Data-only migration 0006 renames `reply_received` to
      `message_received` in place (`UPDATE … WHERE type = 'reply_received'`);
      no CHECK constraint or table rebuild is involved and re-applying the
      file matches no rows.
- [x] Event enum in `internal/model`, API validation and the API/docs enum
      tables now list `cv_sent` `message_received` `message_sent`
      `interview` `offer` `rejected` `ghosted` `other`; the old
      `reply_received` value is rejected. `message_received` means either a
      recruiter's inbound first contact or a reply to an application;
      `message_sent` means a user-initiated ping/follow-up.
- [x] UI event dropdown/labels use "Message received" and "Message sent";
      the old label disappears.
- [x] `PATCH /api/offers/:id` accepts an optional `description` string. In
      one transaction it replaces `raw_text`, recomputes `text_hash`,
      appends a snapshot and bumps `updated_at`. `description: null` is
      rejected with `400 validation_failed`; the response still returns
      the refreshed offer.
- [x] The offer detail Description block has an Add/Edit action (textarea +
      Save/Cancel) for empty and non-empty descriptions and shows a success
      toast after saving.
- [x] Provenance is a disclosure after the header, collapsed by default,
      labelled "Provenance (N links)"; the expanded state persists per
      offer in `localStorage` (`jobwatch:provenance-open:<offer id>`). The
      explicit "Merge into another offer…" and split actions remain inside
      the expanded content.
- [x] Tests: fresh upgrade DB with a pre-0006 `reply_received` event reads
      `message_received` and keeps its other columns; 0006 is idempotent;
      API PATCH description appends snapshots and updates the hash; null,
      numeric and empty-patch requests are rejected; event create/patch
      accepts both message types and keeps occurred_at ordering; the
      dropped old value is rejected; a scan test proves that a sighting
      without a description keeps manual text while a differing source
      description marks the offer `changed` and appends a snapshot.
- [x] `go build`, `go vet`, `go test` and `npm run build` green; no note,
      application-state, classifier or adapter change.

### Deviations (permanent decisions)

| Deviation | Reason |
|---|---|
| An empty `description` string stores no description (NULL `raw_text`/`text_hash`) and appends an empty snapshot | the prompt only forbids `null`; an empty string is a legitimate edit and follows the existing scan/import convention for offers without text |
| ~~A manual description edit does not re-run the classifier~~ — superseded by `classification-profiles`: a manual location/description edit re-derives the remote policy, and title/location affinity is computed at read time, so no refresh command exists | the original 7b prompt kept the classifier unchanged; the later change moved scoring out of ingestion |
| Provenance expansion persists per offer in `localStorage` instead of per session | the user usually revisits the same offer; remembering the choice per offer is the least noisy option and survives reloads |
| The description editor lives inside the existing Description `<details>` block rather than a separate panel | keeps the diff, snapshot count and manual edit in one place without changing the established detail layout |

## Milestone 7c — Snapshot origins and version browsing — DONE

Done criteria (all met):
- [x] Additive migration `0007_snapshot_origin.sql` adds
      `snapshots.origin TEXT NOT NULL DEFAULT 'scan'`; existing rows keep
      their text and timestamps and read as `scan`.
- [x] Scan pipeline and manual URL imports write `scan`; description
      saves through `PATCH /api/offers/:id` write `manual`. The default
      keeps existing `InsertSnapshot` callers working as `scan`.
- [x] `GET /api/offers/:id` returns a `snapshots` version history ordered
      oldest → newest with `id`, `origin`, `captured_at`, `text_length`
      (Unicode characters) and no full text by default. `?snapshot_id=N`
      adds the full `raw_text` of that one version; unknown/foreign IDs
      return `404 not_found`.
- [x] `GET /api/offers/:id/snapshot-diff?from=N&to=M` diffs any two
      versions on demand through `internal/diff`, validates ownership of
      both IDs, and orders the pair by `captured_at` then `id`
      (older → newer). Missing/malformed IDs and `from == to` are `400`.
- [x] `latest_snapshot` also carries its `origin`.
- [x] UI Description block is a single-version viewer (never a list),
      defaulting to the latest version: prev/next arrows disabled at the
      ends, a version dropdown, "Version X of N", captured time and a
      Scan/Manual origin badge. The removed/added diff against the
      previous version is fetched from the snapshot-diff endpoint on
      demand; the oldest version shows a "first captured version" hint.
- [x] Add/Edit still appends a `manual` snapshot; after saving, the viewer
      selects the new latest version.
- [x] Tests: pre-0007 upgrade keeps every snapshot and marks it `scan`;
      the snapshots array/table metadata and conditional full text;
      arbitrary and reversed diffs; foreign snapshot rejection; origin
      recorded by both a real scan path and PATCH. Existing snapshot tests
      keep passing through the default `scan`.
- [x] `go build`, `go vet`, `go test` and `npm run build` green; no
      classifier, adapter, event-type or note change.

### Deviations (permanent decisions)

| Deviation | Reason |
|---|---|
| Every pre-0007 snapshot is backfilled as `scan` | the old schema has no reliable marker: scan and manual inserts both set `captured_at` at write time, and scans also bump `updated_at` in the same transaction. The only partial signal identifies at most the latest manual snapshot per offer, not older ones, so a heuristic would be misleading |
| Snapshot history is metadata-only; full text is returned for one version through `?snapshot_id=N` | a long ATS description can be tens of kilobytes and an offer can have many versions, so returning every full text would inflate the common detail payload |
| Versions are ordered oldest → newest with `id` as the tie-break within the same second | matches the "Version 1 = first captured" UI wording and gives a stable order when `captured_at` has second precision |
| `snapshot-diff` rejects `from == to` | a self-diff is not a version comparison and is almost certainly a UI bug |
| Older versions are fetched by reusing `GET /api/offers/:id?snapshot_id=N` instead of adding a separate snapshot endpoint | keeps the API surface small; the detail response is local and bounded, and only one extra fetch happens when the user opens an older version |

## Milestone 7d — Editable events and note↔event linking — DONE

Done criteria (all met):
- [x] Every timeline event row has Edit and Delete icon actions. Edit
      turns the row into an inline form with type, description and a
      required date + optional time; Save calls
      `PATCH /api/offers/:id/events/:eventID` with all three fields and
      Cancel sends no request.
- [x] Backdating accepts a date alone in both the edit and create forms;
      the API value is `YYYY-MM-DD` when no time is given.
- [x] Delete keeps the shared ConfirmDialog. Deleting a pinned event
      reloads the offer, so the note keeps its text and loses its pin
      badge (`ON DELETE SET NULL`).
- [x] Direction A: a pinned note card has a coloured left border and a
      badge with the event type icon and date; clicking it scrolls to and
      briefly highlights the event row.
- [x] Direction B: an event with pinned notes shows a note icon and
      count; clicking it expands the pinned notes inline under the event
      row (chosen interaction).
- [x] Both directions are built client-side from `notes.pinned_event_id`
      in the offer detail response; no API or schema change.
- [x] Component tests (Vitest + jsdom + Testing Library, mocked API)
      cover the backdated save, cancel-without-request, the pinned-note
      cue, the note-count marker and pin clearing after deletion.
- [x] `go build`, `go vet`, `go test`, `npm run build` and `npm test`
      green; no classifier, adapter, migration, event-enum,
      note-pinning-contract or application-state change.

### Deviations (permanent decisions)

| Deviation | Reason |
|---|---|
| The create form was changed to the same date + optional time inputs as the edit form | the prompt refers to a Milestone 7a input format that is not present in this repository; the existing create form used a single `datetime-local` field, which cannot express a date-only backdate. Aligning both forms satisfies the date-only requirement and keeps the two flows identical |
| The PATCH sends all three editable fields, not only the changed ones | the inline form always shows the complete event, so sending the full state avoids diffing and makes clearing the description explicit (`null`) |
| Direction B expands the pinned notes inline under the event row | keeps the note text next to its event without moving the notes column or adding a second scroll target |
| Frontend tests add Vitest, jsdom and Testing Library as dev dependencies | the repository had no browser test runner and the milestone requires UI-level tests; these are dev-only and do not affect the single-binary build |

## Milestone 7e — Dashboard/layout restructuring and saved offers — DONE

Done criteria (all met):
- [x] Add source opens a modal dialog (shared `Modal`, same `.modal-*`
      styling) instead of an inline panel. The list stays mounted, all
      type-dependent config fields, validation and submit behavior are
      unchanged. Edit source reuses the same modal.
- [x] Migration 0008 adds nullable `job_offers.saved_at`; old databases
      open with every offer unsaved. `PATCH /api/offers/:id` accepts
      `saved`, and `GET /api/offers` accepts `saved=true|false`.
- [x] Bookmark toggles on offers rows and the offer detail header; saved
      rows are visually marked.
- [x] Dashboard Saved section lists all bookmarked offers
      (`saved_at DESC`, independent of application state) with an
      un-bookmark toggle and a "Show all" link to
      `#/offers?saved=true`.
- [x] The full offers table moved to a dedicated `#/offers` route; `#/`
      is Applications + Saved only. Hash routing stays in `router.ts`.
- [x] Refresh all moved from the top bar to the Sources header; the top
      bar is navigation only. Per-source Refresh remains.
- [x] Company notes render above the offers list with unchanged
      add/delete, rename/website edit and duplicate-banner behavior.
- [x] Applications Refresh scans only enabled sources that own at least
      one `application_state != todo` offer, sequentially through the
      existing scan endpoint. Sources with only `todo` offers are not
      scanned; manual provenance contributes nothing and is reported.
- [x] Tests: migration upgrade, saved PATCH/filter, add-source modal,
      Dashboard sections and un-bookmark, applications refresh fan-out,
      and the new routes.
- [x] `go build`, `go vet`, `go test`, `npm run build` and `npm test`
      green; no classifier, adapter, scan-pipeline, notes-pinning or
      event-type change.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| Edit source reuses the add-source modal | one form, one validation path and one visual language; the modal receives the existing source as its initial state |
| The manual import form moved from the dashboard to `#/offers` | the dashboard is specified as Applications + Saved only, and import belongs with the full offers table |
| Dedicated `#/offers` route rather than a collapsible dashboard section | keeps the dashboard short and gives the table a stable, linkable URL; `#/offers?saved=true` carries the Saved filter preset |
| The top-bar Refresh-all loop was removed, not kept dormant | the same sequential batch helper now serves the Sources header and the Dashboard Applications refresh, so there is no dead code |
| Applications refresh resolves provenance with one detail request per application | `GET /api/offers?has_application=true` has no provenance field and the milestone forbids a new endpoint; the detail payload already returns `source_id`s |
| Applications refresh includes every enabled source behind an application, including `manual`/`wttj` types | the scope is defined by enabled + application ownership; those adapters report `skipped` through the existing scan endpoint |
| `sort=saved` was added to the offers API | the Saved section needs a server-side `saved_at DESC` order that is complete before the UI cap |

## Milestone 7f — Company two-column header and modal manual import — DONE

Done criteria (all met):
- [x] Company detail header and notes form one unified block:
      identity (name, website link, offer count, created_at, Edit/Delete
      company, possible-duplicate banner) on the left and company notes
      (list, new-note textarea, Add note) on the right.
- [x] Company notes keep add/delete only; edit/pin is still not offered
      for company notes.
- [x] The block collapses to vertical stacking (identity first, notes
      below) at `max-width: 900px`, reusing the existing
      `.detail-columns` breakpoint.
- [x] The company offers list remains a separate panel below the block,
      unchanged.
- [x] The inline import panel is removed from `#/offers`; an **Add offer**
      button in the Offers header opens the import form in the shared
      `Modal` from 7e.
- [x] Import behavior parity: bare URL fetch-and-prefill, explicit
      fields, inline validation, error toasts, and the
      `422 metadata_*` prefill fallback.
- [x] On success the modal closes, the existing success toast appears,
      app data refreshes, and the UI navigates to the new or matched
      `#/offers/:id` detail page so the returned id is reachable.
- [x] Tests: Offers import modal open/submit/422 fallback/close+navigate;
      Company two-column DOM structure and the 900px collapse contract.
- [x] `go build`, `go vet`, `go test`, `npm run build` and `npm test`
      green; no schema, API, classifier, adapter, scan-pipeline, notes or
      event change.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| The Add offer button lives on `#/offers`, not the Dashboard | the prompt described the pre-7e layout; 7e had already moved manual import from the Dashboard to `#/offers`. The user explicitly chose "Offers page header only" when asked |
| Post-import navigation opens the offer detail page instead of adding a link to the toast | the toast component is text-only; navigation makes the returned id immediately reachable and shows the imported offer without extending the toast contract |
| The possible-duplicate banner moved into the header's left column | requested by the prompt; the merge dialog and its explicit keep-which-company confirmation are untouched |
| The shared `Modal` component was reused; no second modal abstraction was added | 7e already extracted the modal shell, and the import form is the only new consumer |
| `vitest.config.ts` enables CSS processing | the Company layout test reads `styles.css?raw` to assert the 900px breakpoint contract; dev-only config, no runtime effect |

## Milestone 8 — Documentation overhaul — DONE

Documentation-only milestone: no Go, SQL, API or UI change.

Done criteria (all met):
- [x] `README.md` rewritten visitor-first: title and factual intro,
      Requirements and Quick start immediately after it, a Core workflow
      section with a Mermaid flowchart, a trimmed command table, short
      page summaries and one-sentence reference teasers with links.
- [x] The milestone-status paragraph moved from the second line to a
      bottom "Status" section; `docs/MILESTONES.md` gained a "Current
      state" summary at the top.
- [x] New `docs/USAGE.md` holds the moved reference material: source
      types and config keys, recognized URLs, bulk registration, source
      decisions, polite fetching, web UI details, manual import, offer and
      application states, classification, backups, the full CLI reference
      and the smoke test.
- [x] Cross-links are relative and updated between README, USAGE, API,
      SPEC, ARCHITECTURE, DATA-MODEL, MILESTONES, SMOKE-TEST and
      SOURCE-DECISIONS.
- [x] README examples verified against the built CLI: build commands,
      quick-start sequence, `--help` flags, `add-source`/`add-sources`,
      `scan`, `list`, `import`, `reclassify` and `backup`.
- [x] Mermaid block uses only basic `flowchart TD` syntax and reflects the
      documented scan pipeline, dedup, classification, offer states,
      review, bookmark, application tracking and manual-import branch.
- [x] No information was dropped: moved sections are preserved in
      `docs/USAGE.md`; no feature or behavior was invented.
- [x] `go build`, `go vet`, `go test`, `npm run build` and `npm test`
      remain green (documentation-only change).

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| The README keeps the eight-command table with one-line descriptions | commands are the main CLI surface; the full flag reference and long examples live in USAGE so the landing page stays scannable |
| Web UI page details moved to USAGE, README keeps five one-line bullets | a visitor needs to know what the pages are, not every modal and disclosure behavior |
| Source config tables, bulk-file rules and per-URL decisions moved to USAGE; SOURCE-DECISIONS.md remains the decision record | avoids two copies of the same table while preserving the detailed reference |
| API details stay in API.md; README links to it instead of repeating endpoint shapes | API.md is already the endpoint reference required by AGENTS.md |
| No screenshots or images; the workflow is text plus one Mermaid diagram | the repository is text-first and the prompt forbids images |

## Milestone 9 — Interview prep section — DONE

Done criteria (all met):
- [x] Additive migration 0009 creates `interview_entries` with question,
      markdown answer (`answer` TEXT NOT NULL DEFAULT ''), enum-like
      `answer_format` defaulting to `markdown`, nullable `display_order`
      for manual ordering, and created/updated timestamps. No applied
      migration is edited and no existing table or row changes.
- [x] CRUD under `/api/interview-entries`: list (explicit
      `display_order` first, then id), create (question required, answer
      may be empty), get one, partial PATCH (`question`, `answer`,
      `display_order`; unknown fields rejected; `null` clears the manual
      position) and DELETE. Duplicate questions are allowed. Errors use
      the shared `{ "error": { "code", "message" } }` shape.
- [x] Dedicated `#/interview-prep` route and top-bar "Interview prep"
      entry; the dashboard is untouched.
- [x] Accordion list: the question is the header row, expanding shows the
      rendered answer. Per-entry Edit and Delete actions sit on the header
      row; Delete uses the shared `ConfirmDialog`.
- [x] Add opens a modal (shared `Modal`); Edit reuses the same modal.
      Both have a single-line question input, a markdown textarea and a
      live preview pane. No WYSIWYG engine or formatting toolbar.
- [x] Markdown rendering covers headings, bold, italic, inline code,
      fenced code blocks and lists. It is a small in-house React renderer
      that never injects HTML, so `<script>` and other raw HTML in an
      answer are displayed literally and cannot execute. No dependency
      was added.
- [x] Tests: API integration tests for full CRUD, ordering, duplicate
      questions and validation errors; a migration-upgrade test; and
      Vitest component tests for expand/collapse, the add modal, escaped
      markdown, edit and delete.
- [x] `go build`, `go vet`, `go test`, `npm run build` and `npm test`
      green; offers/events/notes/companies, the classifier, adapters,
      scan pipeline and existing migrations are unchanged.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| The REST resource is `/api/interview-entries` with `interview_entries` / `interview_entry` response keys | follows the existing plural-noun resource naming (`/api/sources`, `/api/notes`) and avoids overloading `/api/interview` as both section and resource |
| Add and Edit share one modal; editing is not inline | one form, one validation path and one live-preview implementation, matching the 7e source modal pattern |
| A hand-rolled markdown renderer is used instead of a parser dependency | the supported subset is small and fixed; emitting React text nodes makes HTML injection impossible without a sanitizer dependency, and no new runtime package is needed |
| `display_order` is supported by the API but there are no up/down reordering controls yet | the prompt marks reordering optional and forbids drag-and-drop; adding reliable mixed-NULL ordering controls was not cheap enough for this milestone |
| Rows with an explicit `display_order` sort before rows without one | SQLite's default would put NULLs first, which makes a partially ordered list confusing; the fallback to id stays defined |

## Milestone 10 — Interview prep categories, reordering and dialog UX — DONE

Done criteria (all met):
- [x] Additive migration 0010 adds nullable `interview_entries.category`;
      existing entries keep every column and read as uncategorized. No
      categories table, no `/categories` endpoint: the category set is
      derived from the rows.
- [x] `category` is returned by list/single responses and accepted by
      POST (trimmed, non-blank; omitted/`null` means uncategorized) and
      PATCH (string replaces, `null` clears, `""`/non-string rejected).
      Unknown fields are still rejected.
- [x] List ordering is per section: categories alphabetically
      (case-insensitive), uncategorized last, and within each section the
      existing explicit-`display_order`-then-id rule.
- [x] The interview-prep page groups entries into visible category
      sections, flags empty answers with an amber cue, and supports native
      HTML5 drag-and-drop: entries reorder within a section, cross-section
      drops change the category, and fresh `display_order` values plus the
      moved category are persisted through PATCH.
- [x] Section headers are draggable; the presentation-only section order
      is stored in `localStorage`, restored on load, ignores stale names,
      appends new categories alphabetically and keeps "Uncategorized"
      last. "Reset to alphabetical" restores the default.
- [x] Add/Edit modal now has a question input, a category dropdown with an
      inline "Add new category…" option, and one large markdown area with
      an Edit/View toggle (no side-by-side panes). Save/Cancel,
      validation, errors and the shared Modal shell are unchanged.
- [x] Base font size raised from 14px to 15px for body and inherited form
      controls, keeping tables, badges and dialogs dense.
- [x] Tests: migration-upgrade test for 0010, API tests for category
      round-trips/validation and per-section ordering, and Vitest tests
      for section grouping, the empty-answer cue, both drag-and-drop
      payloads, the Edit/View toggle and new-category creation.
- [x] `go build`, `go vet`, `go test`, `npm run build` and `npm test`
      green; offers/events/notes/companies, the classifier, adapters,
      scan pipeline and migrations 0001–0009 are unchanged.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| Categories are free-form row values, not a table | the prompt forbids a categories table and a `/categories` endpoint; deriving the set keeps the schema additive and avoids orphan cleanup |
| Native HTML5 drag-and-drop, no dependency | fits the zero-dependency UI constraint; the drag state is held in React rather than relying on `DataTransfer`, which jsdom does not fully implement |
| Entry drops always rewrite `display_order` for the affected section(s) | guarantees a deterministic order that survives reload even when some rows previously had no explicit position |
| Section order is browser-local only | it is a presentation preference; keeping it out of the API/database avoids inventing a second persistence model |
| The "No answer" cue is the literal empty-string check (after trim) | whitespace-only answers are just as unprepared, and the badge is only a scan aid |

## Milestone 10a — Welcome to the Jungle (WTTJ) source adapter — DONE

Done criteria (all met):
- [x] `wttj` source type registered in model validation, the adapter
      registry, the API enum and the UI type list; `add-source` detects
      any `welcometothejungle.com` URL whose path contains `/companies/`
      (the marketplace paths stay unrecognized) and names the source
      after the company slug.
- [x] Two-call adapter: one bootstrap `GET
      https://api.welcometothejungle.com/api/v1/pages?path=<careers path>`
      per scan, then `POST
      https://{app_id}-dsn.algolia.net/1/indexes/*/queries` per result
      page. Both requests go through the shared polite client, so
      robots.txt and the per-host rate limit apply to each host; the
      browser User-Agent is used only for these two endpoints.
- [x] Algolia request reproduces the verified quirks: mandatory
      `Referer`, form content type with a JSON body, `params` built as
      `filters=<discovered filters>&hitsPerPage=50&page=N` (filters
      joined with spaces, key never decoded), pagination until
      `page >= nbPages`.
- [x] Mapping: `reference` → `ExternalUID` (`objectID` as a string when
      absent), `name` → title, `organization.name` → company,
      `offices[]`/`office` → location, `profile` markdown verbatim
      (`summary` fallback), URL from the discovery language, company
      slug and `hit.slug`; salary/remote/contract_type are ignored (no
      offer column, no schema change).
- [x] Discovery failure modes: a missing `jobs-search` block returns the
      permanent `URL is not a WTTJ careers page`; HTTP/network errors and
      undecodable JSON are retryable and surface in the scan result.
- [x] Fixtures: `wttj_page_fabriq.json` (trimmed live bootstrap),
      `wttj_hits_page0.json` (reference-UUID shape) and
      `wttj_hits_page1.json` (`FABRI_wqJ1xND`, numeric `objectID`, salary
      and contract fields) under `internal/sources/testdata`, documented
      in its README. No test touches the network (httptest only).
- [x] Tests: hit mapping (UID and `objectID` fallback, offices/office,
      empty profile → summary, several offices, slug fallback, language
      fallback, dropped hits, both timestamps, null extras), bootstrap
      parsing (live shape, direct properties, missing block, malformed
      JSON, bad filters), params/body builders, the full fetch over
      httptest (exact headers, form content type with JSON body, page 0
      and 1 only), config credential overrides and the error matrix.
- [x] Data-only migration `0011_seed_wttj_sources.sql` inserts Fabriq
      (`wttj`, `{}`, enabled) with `INSERT … WHERE NOT EXISTS` by URL.
      The 0002 WTTJ marketplace row keeps its own URL and is untouched;
      `TestSeedWTTJSource` proves there is no collision, that re-applying
      preserves user edits and restores a deleted row.
- [x] Live verification (2026-11-18): discovery returned app id
      `CSEKHVMS53`, index `wk_cms_jobs_production`, language `en`,
      filters `organization.slug:fabriq`; Algolia returned `nbHits` 7;
      the first scan of source 76 created 7 offers with the expected
      titles, locations and URLs and a `profile`-filled description; the
      constructed URL
      `.../en/companies/fabriq/jobs/senior-full-stack-engineer-front-end-focus_paris`
      answers HTTP 200; a second scan reported 0 new, 7 seen, 0 changed,
      0 disappeared, 7 provenance rows and 7 snapshots.
- [x] `go build`, `go vet`, `go test ./...`, `npm run build` green; no
      schema change.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| The parser searches the whole `jobs-search` block for the `algolia_*` keys instead of reading `block.properties` directly | on the live response the credentials are in `block.contents[*].properties` while `block.properties` only holds layout keys; searching the subtree accepts both that shape and the documented one |
| The Algolia `params` string is prefixed with `filters=` | verified live: without the prefix Algolia replies `400 Unknown parameter: organizationslugfabriq`; the prefix is what the site's client sends |
| The offer URL uses the discovered page language, not `hit.language` | follows the verified construction (and the expected Fabriq URL); French-language hits still resolve under `/en/`, and a per-hit language would make the URL depend on a mutable hit attribute. The hit language is the fallback when discovery has none |
| The company slug falls back to the discovered `organization.slug` filter (and `website_organization.slug`) | one observed index shape omits `organization.slug` from the hits, and the URL cannot be built without it |
| `published_at` is decoded but not stored | `job_offers` has no publication-date column and 10a adds no schema change; `first_seen_at` remains the scan time |
| Salary, `remote` and `contract_type` are ignored | no offer column exists for them and mapping them into an unrelated field (description, location) would corrupt data |
| The discovery response is not cached beyond the scan | the prompt asks for in-memory, per-run caching only; one extra GET per scan is acceptable and credentials can rotate between runs |
| `algolia_app_id`/`algolia_api_key` config overrides still trigger discovery | the index name, filters and language are only available from the bootstrap; the overrides are documented as a debug tool |

## Milestone 10a fix-up — WTTJ discovery and query hardening — DONE

Done criteria (all met):
- [x] Discovery walks the whole bootstrap tree for the first `properties`
      object carrying `algolia_app_id`, including nested `contents[]`
      blocks. Block `kind` no longer gates the search, so a layout-only
      outer `jobs-search` block with credentials in its contents is
      handled; a response with no credentials object stays the permanent
      `URL is not a WTTJ careers page`.
- [x] The discovered filters are sent as URL-encoded `facetFilters` (one
      JSON group per attribute, several values OR-ed) instead of a
      space-joined `filters=`. The `website.reference` filter embedded in
      the secured key is omitted, and the key is never decoded. `Referer`,
      browser User-Agent, form content type with raw JSON body and
      50-hit paging are unchanged.
- [x] Job URLs and company keys use the hit's `organization.slug`; the
      discovered page slug is only a fallback for hits that omit it.
      Multi-organization pages therefore link each offer to its owner.
- [x] A stale organization filter is resolved: when page 0's `nbHits`
      differs from `items_count` (above zero), the canonical slug of every
      `organization.slug` value is read from
      `/api/v1/organizations/{slug}` and page 0 is retried once if any
      value changed (Swile: `swile` → `lunchr`, 15 offers; also covers a
      renamed brand on a multi-organization page). A page reporting no
      jobs skips the lookup, a mismatch without a rename returns the
      received hits, and a lookup failure is retryable.
- [x] Fixtures: `wttj_page_partoo.json` (nested layout-only block, three
      organization slugs) and `wttj_hits_partoo.json` (one real hit),
      documented in `internal/sources/testdata/README.md`. No test touches
      the network (httptest only).
- [x] Tests: nested/direct/generic-container discovery, the permanent and
      retryable discovery errors, multi-organization and key-filter
      `facetFilters` params, exact per-page params in the full fetch,
      org-slug precedence in the table and fixture mapping, plus the
      existing error matrix.
- [x] Live verification (2026-11-21): Fabriq re-scan fetched 7 offers
      (0 new, 7 seen, status ok). The pre-existing Partoo `wttj` source
      (id 82, `/fr/companies/partoo/jobs`, previously `error`) scanned
      `ok` with 15 fetched and 15 new, 0 incomplete; all 15 offers belong
      to company Partoo and their URLs use
      `/en/companies/partoo/jobs/...` (the discovered page language), and
      a spot-checked URL answered HTTP 200. No duplicate source was
      created.
- [x] Live verification (2026-11-21, stale slug): the `/swile/jobs`
      source previously fetched 0 offers because its page filter said
      `swile` while the index still used `lunchr`. The organization record
      returned `lunchr`, the retry fetched 15 offers (0 incomplete), and
      the URLs use `/companies/lunchr/jobs/...` and resolve with HTTP 200.
- [x] `go build ./...`, `go vet ./...` and `go test ./...` green; no
      schema, API, CLI or UI change.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| Discovery selects the first `properties` object with `algolia_app_id` anywhere in the tree and ignores block `kind` | live pages nest a layout-only `jobs-search` block around the credentialed block; the property is the real contract, and `kind` is a CMS detail |
| Multi-value filters become `facetFilters` JSON arrays with URL-encoded params | a space-joined `filters=` ANDs the values and returns no hits; the secured key embeds only `website.reference`, so the page's filters must be sent explicitly or the query returns the whole site |
| `website.reference` is dropped when building params | the key already enforces it; repeating it is redundant and the adapter deliberately never decodes keys |
| The page-slug fallback prefers `website_organization.slug`, then a single filter value, then the careers path | on a multi-organization page the first filter value is a sibling (`localoo`), not the page itself |
| The Partoo hit fixture keeps `organization.slug: partoo` | all 15 live hits belonged to `partoo` that day; the sibling-slug precedence is covered by a table case (`partoo-italia` fallback) and the fixture test (`localoo` fallback) instead of fabricating a fixture |
| The organization lookup runs only when `nbHits` differs from `items_count` | keeps the two-call flow for healthy pages; the CMS filter is normally correct and only lags after a rename, and a count mismatch without a rename returns the received hits |

The change is archived as OpenSpec change
`harden-wttj-discovery-and-query`; its `wttj-source` capability is synced
to `openspec/specs/wttj-source/spec.md` and the WTTJ note in
`docs/SPEC.md` section 7 points there.

## Milestone 11 — table controls, sources upgrade, detail layout, Makefile — DONE

Done criteria (all met):
- [x] Offers and Sources both have a persisted column picker, header-click
      sorting, debounced search-as-you-type, URL query-string state and a
      10/20/50 per-page selector. The picker stores hidden ids, ignores
      unknown saved names, appends newly added columns and refuses to hide
      the last visible one. Offers sorting is server-side; Sources sorting
      is client-side.
- [x] `GET /api/offers` supports `sort=location`, `sort=title_confidence`,
      `sort=location_confidence` and `order=asc|desc`; all previous sort
      values and their default directions still work. Invalid values are
      rejected with `400 validation_failed`.
- [x] Sources filters (enabled/disabled/all, type present in the list,
      status ok/error/blocked/never, debounced name), right-aligned enable
      switch, left selection checkbox, select-all-visible, sequential bulk
      delete with one confirmation and sequential bulk refresh through the
      shared batch helper. Row actions are icon-only with accessible labels.
- [x] Source names link to `#/companies/:id` when the effective name
      (`config.company` override, else source name) matches a company;
      otherwise they render as plain text. No new endpoint.
- [x] Offers company filter is a searchable combobox; the `company_id`
      parameter is unchanged.
- [x] Offer detail has a two-column header (identity + always-visible
      compact provenance) that stacks at `max-width: 900px`, with merge and
      split still reachable. The description Add/Edit flow uses the shared
      `EditViewEditor`; the save payload, manual snapshot selection and
      version browser are unchanged.
- [x] The company-page offers panel has debounced FTS search, header-click
      server sorting, pagination, a per-page selector and URL state.
      (Superseded by `offers-substring-search`: substring search.)
- [x] Root `Makefile` provides `ui`, `build` and `serve`, documented in the
      README.
- [x] `go build ./...`, `go vet ./...`, `go test ./...`, `npm test` and
      `npm run build` green; no schema change.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| `order` is an explicit `GET /api/offers` parameter alongside the new sort values | server-side header toggling needs a direction; defaults reproduce the old ordering exactly when it is absent, and the URL example in the prompt includes `order` |
| Sources enabled filter defaults to `all` | preserves the current "every source visible" behavior and avoids hiding disabled seeded rows that carry explanations |
| Sources name link resolves against the local company list by exact normalized name | the sources payload has no board-reported company, and adding an endpoint for a display-only link was out of scope; a mismatch leaves plain text |
| The offer provenance disclosure was removed, not kept in the two-column header | the right column already gives the list permanent space; an always-visible compact list keeps merge/split easier to reach and avoids a per-offer localStorage key |
| Offers score cells are split into Title score and Location score | each new confidence sort needs its own clickable header; a combined "Scores" header could only sort one of the two |
| Company-page offers default to 20 rows; Offers keeps 50 and Sources uses 20 | the company panel previously showed every offer and had no page size; 20 keeps it compact, while Offers preserves the existing default |
| Company-page offers reuse the `offers.perPage` row size only through its own `companyOffers.perPage` key | the company panel is a different table and its per-page choice should not silently change the full Offers page |

## Offer documents — DONE

OpenSpec change `offer-documents`, implemented in task groups 1-7.

Done criteria:

- [x] Migration `0018_offer_documents.sql` adds `attachment_blobs` and
      `offer_attachments`; every existing row count is unchanged.
- [x] PDF bytes live in SQLite and are deduplicated by a server-computed
      SHA-256; detach deletes a blob only after its last reference, and
      `jobwatch backup` carries every document.
- [x] Upload accepts only content beginning with `%PDF-`, caps the file at
      2 MiB, requires a valid kind and stores the client's basename.
- [x] `internal/pdfmeta` extracts title, author, producer, creation and
      modification date, page count and PDF version best-effort; no parse
      failure can reject an upload.
- [x] Offer detail embeds the document list and serves byte-identical
      downloads with `Content-Disposition: attachment` and `nosniff`.
- [x] The offer page uploads, lists, downloads and detaches documents and
      labels the PDF's own dates apart from the JobWatch upload and attach
      times.
- [x] The read-only Documents page (`#/documents`) lists each stored file
      once with its referencing offers, and the sidebar marks it active.
- [x] Offer merge moves attachments, collapses a duplicate file/offer pair
      and keeps every referenced blob.
- [x] `go build ./...`, `go vet ./...`, `go test ./...` and the frontend
      suite pass; a manual smoke test on a backup copy covered upload,
      both download routes, shared content, detach and `/documents`.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| Only PDFs are accepted, with a 2 MiB hard cap | the feature exists to keep the exact CV/cover letter sent; a magic-byte check makes the stored media type a fact, and the cap bounds database and backup growth |
| Deduplication is exact bytes, not normalized content | two exports of the same CV are genuinely different documents; normalization could hide the version actually sent |
| The PDF's information dictionary is read with a small in-repo scanner instead of a PDF library | no new dependency, and the fields are presentational; PDFs hiding `/Info` in a compressed object stream report unknown metadata |
| Browser file modification time is not stored | it is a claim about the local disk, unrecoverable later, and the three meaningful dates already come from the PDF or JobWatch |
| The Documents page is a read-only aggregate over blobs | attachment management already belongs to the offer page; a separate managed library entity would duplicate ownership |

## CI and hooks — DONE

OpenSpec change `ci-and-hooks`, implemented through task group 4; task
5.3 re-runs the integration check after the release work. F-03 of the
2026-11-26 review (no CI, no pre-commit, no vulnerability scan) is fixed.

Done criteria (all met):
- [x] `.github/workflows/ci.yml` runs on pull requests and pushes to
      `main` with three jobs: Go (`go build`, `go vet`, `go test
      -count=1`), Web (`npm ci`, `npm test`, `npm run build`, then
      `go build -tags ui` so `go:embed` is compiled) and Security
      (`govulncheck` plus a `gitleaks` scan of the pushed/PR commits).
- [x] `make test-go` runs the Go checks and `make test` adds the
      frontend suite, matching the CI commands.
- [x] `.githooks/pre-commit` checks staged Go files with `gofmt`, runs
      `go vet`, `tsc --noEmit` when `web/node_modules` exists and
      `gitleaks protect --staged` when gitleaks is installed; missing
      optional tools are reported and skipped.
- [x] `.githooks/pre-push` runs the full Go suite and `npm test`.
- [x] `make hooks` installs the committed hooks
      (`core.hooksPath=.githooks`) and their executable bits; hooks are
      opt-in and bypassable, with CI as the gate.
- [x] README, `docs/ARCHITECTURE.md`, `AGENTS.md` and `CHANGELOG.md`
      document the CI checks, the `-tags ui` build and hook setup.
- [x] Integration re-check with the hooks installed: `make test` (Go
      plus 121 frontend tests), a clean `go build -tags ui -o
      /tmp/jobwatch ./cmd/jobwatch`, `govulncheck ./...` (no
      vulnerabilities) and `npm audit` (0) all pass.
- [x] `.github/workflows/release.yml` runs on `v*` tags with
      job-level `contents: write`, installs Go and Node, builds the
      frontend once, gates on `go test -count=1 ./...`, then builds
      linux/amd64, linux/arm64, darwin/amd64, darwin/arm64 and
      windows/amd64 with `-tags ui -trimpath` and `-ldflags "-s -w -X
      main.version=<tag without v>"`.
- [x] Each target is attached as a raw, stably named binary and as a
      versioned archive with the binary and README
      (`jobwatch_<version>_<os>_<arch>.tar.gz`, `.zip` on Windows);
      `sha256sums.txt` covers both forms and archives preserve the
      executable bit.
- [x] `gh release create "$GITHUB_REF_NAME" ... --generate-notes` is the
      final step, so a failed step leaves no release. A hyphenated tag
      (for example `v0.0.0-test`) is published with `--prerelease` and
      never becomes `releases/latest`; a re-run uses
      `gh release upload --clobber`.
- [x] README, `docs/ARCHITECTURE.md` and `CHANGELOG.md` document the
      prebuilt download, checksum verification, macOS quarantine caveat,
      asset names and the `git tag` + `git push` release procedure.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| `golangci-lint`, a coverage threshold and Dependabot/Renovate are not included | the change deliberately establishes the green baseline first; these remain open and are listed in the known gaps |
| `gitleaks` is optional locally and required in CI | a contributor without the binary still gets build/vet/type checks; CI always scans and is authoritative |
| Actions are pinned to major tags, not commit SHAs | with no Dependabot yet, SHA pins would go stale; supply-chain pinning belongs with the dependency-bot change |
| `gitleaks-action` reads the automatic `GITHUB_TOKEN` | it is free for personal repositories; no repository secret is configured |
| The release is one `ubuntu-latest` job with a shell loop, not a matrix | it builds the frontend once and keeps archive naming and checksums in one place; a matrix fed by an uploaded `dist` artifact is the next step if the target list grows |
| The Windows `.zip` is produced with `python3 -m zipfile` | Python is available on the runner and stores the Unix mode, so the workflow needs no extra archive package |
| Binaries are unsigned, with no notarization, Homebrew formula or package-manager publishing | signing identities have a recurring cost; the caveat is documented and checksums cover download integrity |
| Release assets use `releases/latest/download/<raw name>` | the raw binaries have stable names, so one download command keeps working across versions; archives carry the version in their name |
| Every release also publishes the stable `jobwatch.skill` package, and archives contain `LICENSE` | the skill is built from the tagged source with the same `scripts/package-skill.sh` as `make skill`; the license is copied from the root so it cannot drift, and the checksum file covers the skill too |

## Scan and API hardening — DONE

OpenSpec change `scan-and-api-hardening`, implemented through task groups
1–6. Fixes F-01, F-04, F-09, F-14 and F-19 of the 2026-11-26 review, and
the local-API and redirect parts of F-02 and F-11.

Done criteria (all met):
- [x] `ScanSource` rejects an empty observation while the source has
      active offers, and fewer than half of four or more known offers,
      before opening a transaction: the source is `error`, listings and
      application states are unchanged, and no `ghosted` event exists.
      Two known offers returning one, and a first scan of an empty
      source, keep the normal behavior.
- [x] The automatic `ghosted` event uses the offer's `last_seen_at`,
      while `updated_at` still records the scan.
- [x] The API rejects a non-loopback `Host` (`403 forbidden_host`) and a
      foreign non-empty write `Origin` (`403 forbidden_origin`) before
      routing; `localhost:5173` still works through the Vite proxy.
- [x] JSON bodies require `Content-Type: application/json`
      (`415 unsupported_media_type`); the multipart upload and bodyless
      scan keep working.
- [x] `serve` refuses a non-loopback `--addr` without `--unsafe-bind`,
      accepts it with the flag and warns on stderr.
- [x] The CLI opens through `db.OpenWithOptions` with
      `BackupBeforeMigrate`: an existing database with a pending migration
      gets a validated `<db>.<timestamp>.pre-<version>.bkp`; fresh and
      current databases are skipped, a retry gets a new name, and a backup
      failure aborts before migrating.
- [x] Date-only timeline events are sent as local midnight and keep the
      entered calendar date; date-time events keep the entered instant.
- [x] The shared client follows at most five GET redirect hops, each with
      robots and the per-host interval re-applied; non-HTTP schemes,
      repeated URLs and POST redirects fail without replaying. A
      redirected `robots.txt` uses a separate bounded loop with the same
      checks.
- [x] `go build ./...`, `go vet ./...`, `go test -count=1 ./...` and
      `cd web && npm test` pass.
- [x] `docs/ARCHITECTURE.md`, `docs/API.md`, `docs/USAGE.md`, `README.md`
      and `CHANGELOG.md` document the new rules.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| The ratio guard starts at four known offers and accepts exactly half | a two-offer source may legitimately shrink to one; the zero rule already protects every source, and N-consecutive-miss state needs a schema change that is deferred |
| The ghost event uses the offer's `last_seen_at`, not a per-source timestamp | the offer timestamp is already stored and truthful across sources; per-provenance ghost state would need a migration |
| CORS is handled by rejecting foreign writes, not by adding headers | the API is local and needs no cross-origin browser clients; rejecting is smaller than a CSRF library and cannot be bypassed by a new route |
| A wildcard bind (`0.0.0.0`/`::`) accepts only loopback Hosts or the literal bound address | the host allowlist stays exact as specified; bind the machine's LAN address when remote browsers need access |
| Pre-migration backup names include fractional seconds and a numeric suffix | two attempts in the same second cannot overwrite each other, and `VACUUM INTO` refuses an existing destination |
| SSRF filtering (F-02b) and retries/failure counters (F-11b) are out of scope | both need their own design; the change closes the rebinding/write and redirect-politeness gaps first |

## Local access resilience — DONE

OpenSpec change `local-access-resilience`, implemented through task group 5.
It closes the access gap the previous change left open: `--unsafe-bind`
with a wildcard address used to accept only the literal `0.0.0.0` in
`Host`, which no browser sends, so the UI loaded and then failed every
API call. It also makes a dropped startup hash change impossible and
reports a refused API once at the top of the shell.

Done criteria (all met):
- [x] The API allowlist is derived from what the server serves:
      `localhost`, any name ending in `.localhost`, loopback addresses,
      the bound address and, for a wildcard bind, every local interface
      address plus the machine hostname. `--allow-host` adds exact
      entries; `Host` and write `Origin` share the list.
- [x] `serve --allow-host` is repeatable and validated before the
      database opens; empty, URL, path, wildcard and non-numeric-port
      values abort with an error naming the flag.
- [x] `403 forbidden_host` names the rejected host and the
      `--allow-host` value that would allow it; a request without a
      `Host` keeps the generic message.
- [x] The shell probes `GET /api/health` on start, `pageshow` and
      visibility restore, and renders one banner: address plus flag for a
      refused host, "not responding" otherwise; a later success clears it.
- [x] `useRoute` re-reads the hash when it subscribes and on `pageshow`;
      a query-only rewrite still keeps the page and its state.
- [x] `make test` passes; `go build ./...`, `go vet ./...`, `go test
      -count=1 ./...` and the frontend suite pass.
- [x] End-to-end against a rebuilt `-tags ui` binary: loopback serves the
      dashboard with no banner; `--addr 0.0.0.0 --unsafe-bind` answers 200
      for the LAN address (192.168.1.73), the docker bridge address and
      the hostname, and 403 for 203.0.113.9; a mapped `foreign.test` host
      shows the banner and is accepted after `--allow-host foreign.test`
      with the dashboard rendered again. The wildcard wiring is also
      covered by `TestWildcardBindWiresAllowlistIntoAPI`, which runs the
      expanded allowlist through the real API policy for `Host` and
      `Origin`.
- [x] `docs/API.md`, `docs/ARCHITECTURE.md`, `docs/USAGE.md`, `README.md`,
      `CHANGELOG.md` and the known-gaps table are current.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| `serve` computes the allowlist; `internal/api` only enforces it | interface enumeration at startup is CLI work and stays out of every request; the API keeps the rules that need no discovery (`localhost`, `*.localhost`, loopback) |
| Every `*.localhost` name is accepted without a flag | RFC 6761 reserves the domain for loopback and browsers resolve it locally, so it cannot be rebound; this makes `jobwatch.localhost` aliases work |
| A wildcard bind expands into the interface addresses and `os.Hostname()` at startup, with no DNS lookup | a browser sends the address the user typed, never `0.0.0.0`; resolving an FQDN at startup would add network I/O and wrong answers behind a proxy |
| `--allow-host` matches exactly and ignores the port | patterns silently over-permit; the port never distinguishes a legitimate local client, and the message names the exact value to pass |
| The health probe runs only on start, `pageshow` and visibility change | one cheap request per entry, no polling, and a server restart is noticed when the user returns to the tab |
| A refused `Host` also gets a shell banner, not only the 403 | the SPA is served outside the API policy, so a refused host used to look like a broken interface rather than a refused request |

## Offer contacts — DONE

OpenSpec change `offer-contacts`, implemented through task group 4 and
archived as `openspec/changes/archive/2026-11-28-offer-contacts`; its
`offer-contacts` capability is synced to
`openspec/specs/offer-contacts/spec.md`. It adds the per-offer people
list without touching scanning, offer identity or the application state
machine.

Done criteria (all met):
- [x] Migration 0019 creates `offer_contacts` with a required name,
      optional role/link, an `offer_id` index and `ON DELETE CASCADE`.
- [x] Contacts are listed in creation order, created, partially updated
      and deleted through `internal/db`; an edit keeps the position.
- [x] The offer detail payload includes `contacts`; nested
      `GET/POST/PATCH/DELETE /api/offers/{id}/contacts[/{contactID}]`
      routes return the stored shape.
- [x] Links are validated as absolute `http`, `https`, `mailto` or
      `tel` URIs with `net/url`; other schemes, relative and malformed
      values are `400 validation_failed` and are never fetched.
- [x] An offer merge moves contacts in the same transaction without
      de-duplication and reports `moved_contacts`; an aborted merge moves
      none; a split leaves every contact on the original.
- [x] The offer page has a Contacts panel with add, inline edit and
      delete after confirmation, showing name, role and a safe link.
- [x] `go build ./...`, `go vet ./...`, `go test -count=1 ./...` and
      `make test` pass; the frontend suite is green with the new panel.
- [x] `docs/DATA-MODEL.md`, `docs/API.md`, `docs/ARCHITECTURE.md`,
      `CHANGELOG.md` and the known-gaps table are current.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| Contacts are a separate table, not JSON on the offer | keeps the offer row stable, lets merge move rows with one `UPDATE`, and makes a future company directory queryable without parsing documents |
| No de-duplication on merge | two different people can share a name; the user can delete a duplicate instead of trusting a guess |
| PATCH distinguishes omitted from null | an omitted field keeps its value while `null` or an empty string clears an optional role/link |
| Links are validated but role is plain text | only the `link` field becomes a clickable anchor; a URL pasted into the role can never become a link |

## Application timeline — DONE

OpenSpec change `application-timeline`, implemented in task groups 1-6.
The change is archived and its delta is synced into the
`application-lifecycle` capability.

Done criteria (all met):
- [x] Migration 0020 adds `job_offers.state_changed_at`, the
  `state_changes` table and index, and `application_age_rules` seeded
  with applied 14/30 in state, interview 7/14 since activity, offer 5/10
  in state and the other states off. The live database was backed up
  with `jobwatch backup` and the copy passed its integrity check.
- [x] One `recordStateChange` path writes history and
  `state_changed_at` for manual PATCHes, event transitions and scan
  ghosting; a merge moves history and adopts the absorbed entry time;
  no-op writes record nothing and a rolled-back transaction leaves no
  row. Ghost rows use the last-seen time, event rows the event time.
- [x] The first open after 0020 backfills history from events once, in
  one transaction: event chain, manual-state reconciliation, saved offer,
  empty database and a second run are covered by tests. Reconciliation
  uses the offer's last update time, never the backfill run time.
- [x] The offer detail and `GET /api/offers/{id}/state-changes` expose
  the ordered history with durations; the offer page renders a second
  compact timeline with from → to, source, effective and recorded dates,
  previous-stage duration and current-stage age.
- [x] `GET/PUT /api/settings/application-age` validates and stores the
  rules; Settings → Tracking edits them with its own Save and
  client-side validation; defaults match the migration seed.
- [x] Offer JSON carries `staleness`, and warn/stale badges with
  clock-aware tooltips appear in the offers table, dashboard
  Applications table and offer header; ok renders nothing.
- [x] The dashboard toggle shows the closed count over the full total
  ("N of M", "N hidden of M"), including when the visible list is
  truncated or there are zero applications.
- [x] `go build ./...`, `go vet ./...`, `go test ./...` and `make test`
  pass; `openspec validate application-timeline` passes.

## Source company attribution — DONE

OpenSpec change `source-company-attribution`, implemented through task
group 4. The change is not archived yet; its `source-normalization`
delta is still under `openspec/changes/source-company-attribution/`.

Done criteria (all met):
- [x] Single-employer source types suggest the source name in the
  company field while it is pristine, never overwrite a typed value, and
  RSS/HTML stay optional and empty for an aggregator.
- [x] A non-manual source saved without a company shows a non-blocking
  warning that company-less offers will be stored incomplete.
- [x] Source payloads carry `resolved_company`, filled for the list by
  one aggregate query and on demand for single-source responses; a name
  appears only when exactly one company is attached.
- [x] The source row shows declared → resolved → "unattributed" and never
  presents the source name as its company.
- [x] The live database was backed up with
  `jobwatch backup jobwatch.db.<timestamp>.bkp` before migration 0021
  and the copy passed its integrity check.
- [x] Migration 0021 backfills `config.company` only for a source without
  a declaration whose usable offers resolve to one company; several
  companies, no offers, an existing declaration and a second run are
  covered by tests.
- [x] `go build ./...`, `go vet ./...`, `go test ./...` and `make test`
  pass; `openspec validate source-company-attribution` passes.
- [x] `docs/API.md`, `docs/ARCHITECTURE.md`, `docs/USAGE.md`,
  `docs/DATA-MODEL.md`, `CHANGELOG.md` and the known-gaps table are
  current.

## Offer duplicates — DONE

OpenSpec change `offer-duplicates`, implemented in task groups 1-5 and
archived as `openspec/changes/archive/2026-11-28-offer-duplicates`. Its
`offer-lifecycle` delta is synced into
`openspec/specs/offer-lifecycle/spec.md`, and section 5 of `docs/SPEC.md`
now points there for manual merge behavior. It has no migration.

Done criteria (all met):
- [x] A scan miss adopts an exact URL linked by a source-less manual import,
      keeps the offer's company and application state, and records the scanning
      source/UID on the same provenance row. The incomplete-item path does the
      same instead of inserting a second incomplete row. A different URL still
      creates an offer.
- [x] An explicit merge deletes the absorbed duplicate provenance row before
      rewriting the kept row, so both the 3361→3365 and 3365→3361 directions
      succeed and keep one row with the earliest first-seen and latest
      last-seen.
- [x] A failed merge leaves both offers and every event, note, snapshot,
      attachment, provenance and state-history row unchanged; successful merges
      still move every child row.
- [x] Offer detail exposes `possible_duplicates` for the same company and
      normalized title, with source names; the read changes nothing and the
      merge endpoint still requires explicit confirmation.
- [x] The offer page shows the advisory notice, marks merge candidates with
      their sources and preselects the first suggestion; component tests cover
      the pair, preselect, no candidates and confirmed merge.
- [x] `go build ./...`, `go vet ./...`, `go test ./...`, `make test` and
      `openspec validate offer-duplicates` pass. The live database was backed
      up before inspection; automated tests use temporary databases.
- [x] `docs/API.md`, `docs/ARCHITECTURE.md`, `docs/DATA-MODEL.md`,
      `docs/USAGE.md`, `CHANGELOG.md` and this known-gaps table are current.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| Only a source-less URL is adopted on a scan miss | matching every URL would auto-merge two real sources, which stays an explicit user action |
| Duplicate suggestions use the exact normalized title | a near-miss title is a different role; location differences are common for the same posting |
| No URL canonicalization | tracking parameters and trailing slashes still create a second offer; the same-company/title suggestion is the fallback and canonicalization would affect provenance identity |
| No global duplicates dashboard or background dedupe | duplicates are rare and the detail-page suggestion keeps the decision beside the evidence |

## Offers focus — DONE

OpenSpec change `offers-focus`, implemented through task group 5 and
archived. Its `offer-lifecycle` delta is synced into
`openspec/specs/offer-lifecycle/spec.md`; the change lives under
`openspec/changes/archive/2026-11-29-offers-focus/`.

Done criteria (all met):
- [x] The live database was backed up with
  `jobwatch backup jobwatch.db.<timestamp>.bkp` before migration 0022
  and the copy passed its integrity check.
- [x] Migration 0022 adds nullable `job_offers.hidden_at`; existing rows
  read as visible.
- [x] `PATCH /api/offers/:id` accepts `hidden`, writes `hidden_at` without
  touching state or history, and offer JSON exposes it.
- [x] The offers list excludes hidden offers by default, can include them
  or show only them, and its total follows the filter.
- [x] Merge keeps the result hidden only when both offers were hidden;
  split copies the original hidden time.
- [x] Search matches titles by default and descriptions with
  `search_in=all`; malformed queries stay `400 invalid_query`.
  (Superseded by `offers-substring-search`: plain-text substring matching,
  no `invalid_query`.)
- [x] The offers rows and offer header hide with optimistic removal and
  toast Undo; a failed hide restores the row.
- [x] The Hidden filter and Include descriptions checkbox round-trip in
  the offers URL.
- [x] `go build ./...`, `go vet ./...`, `go test ./...` and `make test`
  pass; `openspec validate --specs` passes after the archive sync.

## Dashboard application pagination — DONE

OpenSpec change `dashboard-application-pagination`, implemented through task
group 4 and archived. The Applications section is paged at 20 rows and the
page is URL-backed; Refresh keeps paging through the whole filtered set. Its
`application-lifecycle` delta is synced into
`openspec/specs/application-lifecycle/spec.md`; the change lives under
`openspec/changes/archive/2026-12-07-dashboard-application-pagination/`.
`docs/SPEC.md` §9 already pointed at that capability, so no section was
replaced.

Done criteria (all met):
- [x] The Applications table requests `limit: 20` and
  `offset: (page - 1) * 20`, and the response `total` drives the pager.
- [x] `page=N` is restored from the dashboard URL and written together with
  `closed=1` by one query writer.
- [x] The hide-closed toggle resets the page to 1.
- [x] A page past the last page clamps to the last page without a refetch
  loop.
- [x] The pager shows Previous/Next and `start–end of total`, hides at 20 or
  fewer matches, and disables the boundary buttons.
- [x] Refresh on page 2 still reaches sources behind page-1 applications.
- [x] Toggle counts come from the count-only requests, not the visible page.
- [x] No API, schema, migration or dependency change; no database backup was
  needed.

## Offer page density — DONE

OpenSpec change `offer-page-density`, implemented through task groups 1-5. It
recomposes the offer detail page for density; no backend, API or schema
change, so no database backup was needed.

Done criteria (all met):
- [x] `web/src/pages/offer/` holds the presentational sections (header,
  description, links, timeline, state history, notes, contacts, documents)
  with the fixed ids `description`, `links`, `timeline`, `state-history`,
  `notes`, `contacts`, `documents`; `OfferPage.tsx` keeps every handler and
  editor state.
- [x] The identity header is full width: the title and its score, remote and
  staleness badges share a wrapping row, metadata moved to a secondary line,
  and the Application/Offer/Location/Save controls stay textual.
- [x] The description sits directly under the header as a collapsed panel
  whose summary shows the version count, the last update and a one-line
  preview.
- [x] Provenance and possible duplicates share a collapsed
  `Links & duplicates` panel whose summary keeps the link and duplicate
  counts; split controls and the merge picker live inside.
- [x] Possible duplicates can be dismissed per candidate or all at once from
  `localStorage` (`jobwatch.dismissed-offer-duplicates:<offer id>`);
  dismissal is per offer, survives a reload and changes no data.
- [x] A 12-column `.section-grid` places description, links and documents
  full width, pairs timeline/state history and notes/contacts at half width,
  and stacks every section at 900px.
- [x] Secondary actions are icon buttons with an accessible name and tooltip;
  primary and save actions keep their text labels.
- [x] Documents is a collapsed panel whose summary shows the file count, with
  the list, kind filter, add-another action and upload form inside.
- [x] Long notes clamp to four lines with `Show more` / `Show less`; a note
  that fits shows no toggle.
- [x] `go build ./...`, `go vet ./...`, `go test ./...`, `make test`,
  `cd web && npm run build` and `openspec validate offer-page-density` pass.
- [x] `docs/ARCHITECTURE.md`, `CHANGELOG.md` and this section are current; the
  `offer-page-layout` and `offer-lifecycle` capability specs are synced when
  the change is archived.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| Sections receive data and callbacks; the page keeps all state | a note pins to an event, a document reloads the detail and a merge changes the route, so lifting state into sections would split one source of truth |
| Description, Links & duplicates and Documents start collapsed; timeline, state history, notes and contacts stay open | keeps the page short without hiding the working surfaces; each collapsed summary still reports its counts and a preview |
| The summary carries no buttons | a control inside `<summary>` competes with the native toggle; the add/edit entry point lives in the expanded body |
| Duplicate dismissal is browser-local | same pattern and limitation as the company page; the merge picker still lists every same-company offer |
| Long notes use a 280-character fallback when layout cannot be measured | keeps the toggle deterministic in jsdom and other non-layout environments |
| Fixed section order and spans | per-user templates were the next change (`offer-page-templates`); the fixed ids are already stable |

## Offer page templates — DONE

OpenSpec change `offer-page-templates`, implemented through task groups 1-4.
It makes the Offer page section arrangement user-configurable; no backend, API
or schema change, so no database backup was needed.

Done criteria (all met):
- [x] `web/src/layout/offerTemplate.ts` holds the ordered section registry,
  the default template, version/span validation, merge-on-read (known sections
  keep settings, new sections append with defaults, unknown ids drop) and
  `readOfferTemplate` / `writeOfferTemplate` under
  `jobwatch.offerPage.template`.
- [x] Malformed values, a version mismatch and unavailable storage all fall
  back to the default template; unit tests cover each path.
- [x] The Offer page renders the fixed identity header first, then the
  visible sections in template order with their span and initial collapse
  state; a hidden section does not render.
- [x] At 900px or narrower every section stacks in template order; collapse
  and visibility still apply.
- [x] Settings has a Layout tab listing every registry section, including
  sections with no content on the current offer, with width (`1/3`, `1/2`,
  `2/3`, Full), Collapsed and Visible controls.
- [x] Reordering works with native drag-and-drop and with Move up / Move down;
  the boundary controls are disabled.
- [x] Every editor change persists immediately; `Reset to default` restores
  order, widths, collapse and visibility after confirmation.
- [x] The v1 scope is Offer page only: the registry and storage shape can
  support Dashboard and Company templates later, but no such editor exists.
- [x] The `offer-page-layout` delta reconciles its fixed description placement
  and density arrangement with the active template, so archiving leaves no
  contradictory fixed-layout requirement.
- [x] `make test`, `cd web && npm run build` and
  `openspec validate offer-page-templates` pass.
- [x] `docs/ARCHITECTURE.md`, `CHANGELOG.md` and this section are current;
  `AGENTS.md` lists the new `web/src/layout/` module.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| The template lives in `localStorage`, not SQLite | layout is a personal per-browser UI preference like theme and table columns; a schema/API change would buy nothing for a single-user local app |
| Width uses four presets mapped to the 12-column grid | precise and accessible, with no freeform pointer handling or rounding rules |
| Collapse sets the section's initial open state | matches the native `<details>` behavior and avoids a second controlled-state source |
| Sections with their own headings put the heading row in the summary | keeps every section collapsible without duplicating a panel header |
| New registry sections append at the end | deterministic merge for later releases; placement can be refined then |

## Location place hierarchy — all task groups done

OpenSpec change `location-place-hierarchy`, implemented through task
group 11. It replaces the flat location/description term lists with a
shared single-parent place vocabulary, scores each location alternative
independently with one employment-fit value per place, and makes every
score explainable as one alternative, one place and one value. The first
two-axis design was built and then superseded by the single `fit` value:
the remote policy is an acceptance gate, not a score axis.

Done criteria for groups 9–11 (all met):
- [x] Migration 0024 creates `places`, `place_aliases` and the first
      place-value table; migration 0025 rebuilds
      `search_profile_places` as `(profile_id, place_id, value)`, moves
      the timezones under Europe, and reseeds the 13-value fit ladder.
      Data-only 0026 then orders Europe's timezones after its countries,
      and 0027 moves Europe under EMEA and orders the globe's children.
- [x] `internal/places` loads and validates the graph, resolves one place
      per segment, and returns the nearest ancestor's single fit value.
- [x] `internal/classify` scores each top-level alternative with that
      place's value, takes the maximum and clamps to 0–100. The detected
      remote policy never changes the score. Description geography is a
      fallback only; description phrases still drive policy.
- [x] Result reasons carry the winner, every resolved alternative, the
      value/policy, the unmapped list and the source; the API and offer
      badge group them.
- [x] The CLI `rederive-policy` dry run, `--apply` and idempotent second
      apply re-derive stored facts without bumping `updated_at`.
- [x] The Settings Places editor edits the shared tree with one `fit`
      column, inherited values, the weaker-child hint and the required
      explanations, including the eligibility caveat; the old term and
      axis controls are gone.
- [x] The vocabulary is editable: create under an allowed parent, rename,
      move/change kind with parent/child-kind/cycle checks, add/remove
      aliases immediately, and delete a leaf after confirmation. A delete
      with children is refused and lists them; a leaf delete removes its
      aliases and profile values in one transaction. Offers are untouched
      and become unmapped on the next read.
- [x] The Places tree uses icon-only rename/alias/delete/clear actions with
      accessible names, a caret that collapses a subtree with the
      collapsed ids kept in `localStorage`, and an `Add under` menu limited
      to parents whose kind accepts a child, shown with dash indentation in
      the same order as the table.
- [x] Corpus dry run on a copy of the 2026-12-09 database (4,989
      offers): no offer, company or provenance row was lost or changed.
      Stored policy mismatches: 0.
- [x] `go build ./...`, `go vet ./...`, `go test ./...`, `cd web && npm
      test` and `cd web && npm run build` pass.

### Corpus affinity distribution

The single fit ladder replaces the two-axis score on the same 4,989
offers:

| Measure | Two-axis | Single fit |
|---|---|---|
| Average location affinity | 17.1 | 23.8 |
| Affinity 0 | 1,759 | 1,581 |
| 1–34 | 2,179 | 1,260 |
| 35–69 | 1,051 | 2,148 |
| 70–100 | 0 | 0 |

Average by `;`-separated alternatives rises with the count: 1 → 22.5,
2 → 23.1, 4 → 33.5, 6 → 40.2, 10 → 38.2. Offer 4628 scores 35 with
`Amsterdam, Netherlands` as the first maximum, 4620 scores 25 through the
United Kingdom, and `anywhere in the world` scores the globe's 20.

Policy re-derive from the pre-rederive backup changed 409 of 4,989
offers: `hybrid -> remote` 386, `unknown -> hybrid` 13,
`unknown -> remote` 10. The second `--apply` changed 0.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| Alternatives split on `;`, `·`, `\|`, `/` and parentheses; comma and `" - "` bind a qualifier | keeps `Paris, France`, `Prague, Czech Republic` and `Remote - Europe` whole, which the winner and unmapped reasons require |
| Description phrases still drive remote policy; description places do not | the fixed detector always read the description; only description geography is excluded from values and scoring |
| The score measures employability, not residence | it is identical for remote and onsite offers in the same place, and a hybrid/onsite offer is filtered by policy acceptance instead |
| Timezones hang under Europe | `CET` inherits Europe's 35 rather than the globe's 20, matching the region it describes |
| The vocabulary is seeded but editable | the seed is a starting point; add/rename/alias/delete are part of this change, and deleting a leaf never touches offers |
| The fit value is an upper bound | the posting text cannot prove work authorization or whether the employer hires only in its own country |
| Migration 0025 drops and recreates `search_profile_places` | the value's meaning changed from two residence/work axes to one employment-fit value; copying the old rows would preserve a residence penalty, so the table is rebuilt and rollback is the pre-migration backup |

## Interview stage tracking — DONE

OpenSpec change `interview-stage-tracking`, implemented through task
groups 1-5. It makes an `interview` event advance the application stage,
guards event transitions against future effective times, and surfaces
interview progress as tally bars beside the state pill. No migration and
no new dependency: the bars, count and dates are derived from existing
`events` rows. The change is archived as
`openspec/changes/archive/2026-12-10-interview-stage-tracking/`, and its
`application-lifecycle` delta is synced into
`openspec/specs/application-lifecycle/spec.md`.

Delivered behavior:
- `model.NextApplicationState` maps `none`, `saved`, `applied` and
  `negative` to `interview` on an `interview` event and leaves
  `interview`, `offer`, `accepted` and `turned_down` unchanged. The
  existing `saved_at` and state-history machinery applies unchanged.
- `db.InsertEventWithTransition` takes effect at
  `min(occurred_at, recorded_at)` while the event keeps its own
  `occurred_at`, so a scheduled interview advances the stage immediately
  and no `state_changes` row is future-dated. The clamp applies to every
  event transition, not only interviews.
- `db.QueryOffers` aggregates `interview` event timestamps per offer
  (future-dated included), derives `interview_count` from them, and
  exposes `interview_dates` sorted oldest first on list payloads; the
  detail payload omits both.
- `InterviewCountBadge` renders one tally bar per interview (`I`, `II`,
  `III`, …) in the monospace stack and lists the dates in its tooltip,
  only when the application state is `interview` and the count is positive.
  It is used in `OfferTable` (offers list, company page, dashboard Saved)
  and the dashboard Applications table.
- Existing offers are not backfilled; event edits and deletions keep their
  behavior (no state recomputation).

Done criteria (all met):
- [x] Transition matrix covers every source state, and `go test ./internal/model`
  passes.
- [x] Tests assert the effective time for a backdated, same-day and future
  interview (`state_changed_at`, `state_changes.occurred_at`, stored event
  time), and `go test ./internal/db` passes.
- [x] The count query covers 0, 1 and 2 interviews, a future-dated event and
  a non-interview event, and asserts the chronological dates; the API test
  asserts `interview_count` and `interview_dates` on a list payload and
  their absence on the detail payload.
- [x] Badge tests cover the tally bars, the date tooltip, the fallback
  count label and both hidden cases; offers-table, company and dashboard
  tests assert the bars appear for an interviewing offer and not in
  another state.
- [x] Follow-up scenario tests cover interview-from-saved clearing
  `saved_at`, editing an event into an interview leaving the state
  unchanged, the state-history backfill skipping interview events, and the
  company-page badge.
- [x] Tally-bar rendering, `interview_dates` sorted oldest first and the
  date tooltip are covered by component, page, DB and API tests, and no
  doc still describes an icon plus a bare digit.
- [x] `npm test -- --run` and `npm run build` pass.
- [x] `docs/DATA-MODEL.md`, `docs/ARCHITECTURE.md`, `docs/USAGE.md`,
  `docs/API.md`, `CHANGELOG.md` and this section are current.
- [x] Integration verification (task group 4): `go build ./...`,
  `go vet ./...`, `go test ./...`, `npm test -- --run` and `npm run build`
  pass. A smoke run on a temporary database created a future-dated
  interview on an `applied` offer: the state became `interview`, the
  transition was recorded today, the timeline kept the future date, and the
  offers, dashboard and company payloads reported `interview_count: 2` and
  an oldest-first `interview_dates` pair after a backdated second interview
  whose history entry is dated in the past. Badge rendering (two tally
  bars and the date tooltip) is covered by the component and page tests.
  The known-gaps table gains no stale gap.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| `interview_count` is a pointer with `omitempty` in `offerJSON` | every list payload carries the count, zero included, while detail payloads omit the listing-only field instead of reporting a misleading 0 |
| The clamp applies to every event transition | a simple invariant that cannot change past or normal same-day events; only future-dated rows were inconsistent |
| The badge guard lives in the component | offers table, company page and dashboard share one rule and cannot drift |
| The badge shows tally bars instead of a digit | the user prefers the visual length of the process; one bar per interview makes a single interview stand out among twos and shows progress at a glance, at the cost of a wider badge at high counts |
| `interview_dates` is sorted in Go | SQLite does not define `GROUP_CONCAT` input order, so the parsed timestamps are sorted oldest first for a stable tooltip |
| The count counts events, not interview rounds | a loop logged as three events shows three bars; the event description carries the label and no round entity is introduced |
| Existing offers are not backfilled | a stored state is user data; the transition applies on the next event the user records |

## Application journey insights — SUPERSEDED BEFORE ARCHIVE

OpenSpec change `application-journey-insights`, implemented through task
group 9. No schema change, migration or data rewrite: milestones are
derived on every read, so no database backup was needed for the change.
It was never archived: its backend projection and the `#/journey` route ship,
but its Flow map and Counts views were replaced before release by the story
view of `application-journey-story`, so the view criteria below are history.

Done criteria (all met):
- [x] `internal/db/journey.go` loads the complete offers with application
  evidence (applied-or-later state history or a `cv_sent`/`interview`/
  `offer`/`rejected`/`ghosted` event), keeps hidden offers, and groups the
  cohort's events and state history in two queries with table-driven
  coverage for cohort membership, ordering, rounds, reopening, manual
  interviews and the inbound rule. Editing an interview event's date moves
  its round on the next read without writing history.
- [x] `GET /api/stats/journey?from=&to=` returns `{cohort, offers}` with
  `id`, `title`, `company` and ordered `{at, kind, round?, cause?}`
  milestones. Dates are `YYYY-MM-DD` in the server's local zone (`from` is
  the start, `to` the end of its day), `to` defaults to now, a malformed
  date or `from > to` is `400 validation_failed`, and an empty cohort is
  `200` with `[]`.
- [x] `#/journey` exists with a `Your journey` sidebar entry between
  Interview prep and Settings, a route title, a range control with an
  explicit All option, a note shown only while `from` is set, a Flow/Counts
  tablist and URL persistence of `view`/`from`/`to`.
- [x] The Flow view is a fixed-layout SVG map with every state node,
  `Interview 1..N` from the range's highest round, a smaller dashed
  `Inbound` node only when used, hop aggregation with width from volume,
  bypass edges (including a rejection after round 2), no edge for an unseen
  transition, and greyed unreached nodes. The Inbound entrance stays in the
  node set throughout playback. Each node exposes its label and reaching
  count and the map has a textual summary.
- [x] The Counts view has one bar per state and round node (no `None` or
  `Inbound` bar), scales every bar against the cohort size of the range,
  keeps bars fixed and greyed until the stage first holds an offer, and
  captions started applications.
- [x] One clock drives both views: finished picture on open, no autoplay,
  play/pause/replay, one day per second at 1× with 1×/2×/4×, a scrubber, a
  polite date announcement, a stop at `to`, a cursor-preserving stop on a
  view switch, and a reset to the new finished picture on a range change.
- [x] Every sidebar entry shows a decorative `aria-hidden` icon; the link's
  accessible name stays its label and the Incomplete count is a
  description. The collapsed row keeps icons and labels on one line.
- [x] `go build ./...`, `go vet ./...`, `go test ./...`, `npm test` (294
  tests) and `npm run build` pass; `openspec validate
  application-journey-insights --strict` is valid; docs and changelog are
  current.

### Group 9 corrections

The final review corrected three behaviours:

- **Ordering.** The entrance is the origin of the earliest recorded
  transition (any state, `None` with no history) and a transition is
  accepted only when its `from_state` equals the journey's current stage.
  A `cv_sent` backdated before the save that recorded it now leaves the
  journey on `Applied`; the local offers 3191 and 4087 had ended on `Saved`
  and now render `Saved → Applied`.
- **Colours.** Every state has one CSS custom property per theme,
  consumed by node strokes/labels, edge strokes/arrowheads and bar fills.
  Rounds share the interview property; Inbound stays muted and dashed. The
  stylesheet test asserts eight distinct values per theme and a per-kind
  property for each view.
- **Scale.** Counts bars use the range's cohort size as the denominator,
  not the largest bar at the cursor; `Negative` at 12 of 23 spans about
  52%, and a bar whose count does not change keeps its width during
  playback.

### Verification against the local database

A fresh UI-embedded binary was run against a copy of the local database
(23 applications). `GET /api/stats/journey?to=2026-12-13` returns all 23
and the ending stages are `Saved 0`, `Applied 6`, `Interview 1 5`,
`Negative 12`; a read-only SQL count of the cohort's
`application_state` gives `applied 6`, `interview 5`, `negative 12`.
Offers 3191 and 4087 both end `Saved → Applied` instead of `Saved`.

The four contact-first candidates stay inbound: 1609 and 1980 render
`Inbound → Interview 1 → Negative`, while 4628 and 4754 render
`Inbound → Saved → Interview 1` at the Dec 13 cutoff (and reach
`Interview 2` when the range includes rounds dated Dec 14–16).
Offer 1609's detail payload records `message_received` contacts, an
`interview` event on 2026-11-12 and a `rejected` event on 2026-11-18 with
a `none → negative` history row; cutting at `to=2026-11-15` drops the
negative milestone while keeping the interview, as designed.

The old "Saved 2" screenshot does not reproduce: the fixed projection
shows `Saved 0`. "Missing Interview 2" is not a defect on a range that
includes the scheduled rounds: with `to=2026-12-31` the ladder reaches
round 2 and a Dec 13 cursor leaves the `Interview 2` node unreached. With
the default `to=today` (Dec 13) the API cuts the rounds dated Dec 14–16
by design, so no `Interview 2` node exists for that range. The SPA index
is served from the embedded UI at the same address.

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| The entrance milestone carries the first milestone's time | every API milestone reports an effective time; `Inbound` has no event of its own, and playback needs a day for it |
| Inbound requires a `message_received` before the first application milestone | inferring it from "no applied stage" would label a hand-moved saved offer inbound; the contact keeps the label honest |
| Counts bars hold the current stage at the cursor, not cumulative reach | the spec compares them while the cursor moves; a rejection must shrink the state it left and grow Negative |
| The node set is fixed at the range's `Interview 1..N` throughout playback | a growing ladder would make the map jump every round; unreached rungs stay greyed instead |
| Empty-before-start uses the earliest milestone day when `from` is unset | the whole cohort's history is the range; only an explicit `from` starts playback earlier |
| The whole map and counts projections run client-side | the cohort is small, the views need per-day distribution and hover drill-down, and a cached server aggregate would go stale on event edits |

## Application journey story — DONE

OpenSpec change `application-journey-story`, implemented through task groups
1-10 and archived as `2026-12-22-application-journey-story`. No schema or
endpoint change: the page reads the existing
`GET /api/stats/journey`; the one backend change is that a round scheduled
after the range end no longer pulls the interview stage entry out of the
range. No database backup was needed.

Done criteria:
- [x] `pages/journey/story.ts` derives, per application, the applied date, the
  inbound entrance, the ordered rounds, the terminal outcome (`accepted`,
  `turned_down`, `waiting`, or a sink from the terminal negative `cause`), the
  last stage reached and the silent days against the range end. Table-driven
  tests cover a rejected, a ghosted, a migration/manual negative, a waiting, an
  accepted, a turned-down and an inbound application.
- [x] The model has a cohort node and one node per stage (`Interview 1..N`,
  `Offer`) with the outcomes that stopped at the previous stage, every node
  carries a count, the zero tail stays with count 0, and one global order
  (outcome group, depth, first stop, id) fixes every slot. The synthetic
  23-offer reference picture gives a 23-application cohort, 9 at round 1, 4
  at round 2, 0 at offer, 15 rejected, 2 ghosted and 6 waiting.
- [x] Coordinates and slot assignments are fixed and cursor-free;
  `revealSegments` returns the links dated on or before the cursor, and a
  waiting link is disclosed with the stage it waits in.
- [x] `JourneyStory` renders the SVG: the cohort node, then a stage node per
  column with the outcome nodes that stopped at the previous stage below it,
  each node's label and count, the zero lanes, a 3px cap on a sink node and
  none on the waiting node, the today rule with the range end, the totals
  gutter, one stroked ribbon per application using the colour of the stage it
  leaves, a 12px transparent hit stroke, hover and keyboard focus with a
  polite detail panel, and a visually hidden summary of the cohort and node
  counts.
- [x] `JourneyPage` renders the story as its only view: no tablist, `view`
  state or `enumParam`; the range control with All, the note, the cohort count,
  the empty state and the clock stay, and only `from`/`to` persist in the URL. A
  stale `view` parameter is ignored.
- [x] The clock discloses the fixed picture: each ribbon is drawn to its last
  dated link, node counts stay fixed, a day without milestones changes nothing
  and is not skipped, the final step matches the static SVG, a polite progress
  line appears only before the range end, and a range change resets to the new
  finished picture.
- [x] The abandoned views are gone: `JourneyFlow`, `JourneyCounts`, their tests
  and projections are deleted, the map/bar CSS is pruned, the story rules are in
  the stylesheet, and the palette test asserts the story classes consume the
  state variables while there is no inbound colour or band.
- [x] Final verification (task groups 7 and 11): `go build ./...`,
  `go vet ./...`, `go test ./...`, `npm test`, `npm run build` and
  `openspec validate application-journey-story --strict` pass. A render
  against a copy of the local database reproduces the cohort picture at the
  current range (23 applications; the cohort column decomposes into
  `Interview 1 10`, `Waiting 4`, `Rejected 7`, `Ghosted 2`; totals 0 / 0 / 7
  / 14 / 2 with no separate inbound inlet).

### Deviations and implementation choices

| Choice | Reason |
|---|---|
| Outcome bands are lanes from the outcome column to the today rule; ribbons stop at the column's left edge | keeps one visible total per sink and a single boundary at the range end; a sink ends on a solid cap and the waiting band has none |
| The waiting lane itself is neutral | the applications in it wait at different stages, and design decision 4 gives each waiting ribbon the colour of the stage it waits in, so the lane cannot carry one stage colour |
| The Offer-to-zero-tail guide is not drawn | the design left it open ("a dashed line or a pair of labels"); the zero lanes already read with their labels and counts |
| The story is built inside `JourneyStory` from the offer list | one build serves both the reveal and the counts, so playback cannot drift from the static picture on a different layout |
| The sink cap is markup, not CSS | SVG cannot express one border side; a 3px rect closes every sink and the waiting band gets none |
| The outcomes sit in the column after the stage they stopped at | the shared right-edge sink forced every early death across the whole picture; one node per (stage, outcome) makes each link span a single gap, so no link can cross another |
| A link is stroked with the stage it leaves, and with the sink's colour when it dies | colouring by the target made the interview bundle start at Applied; source colouring keeps only the applied colour at the left and starts the interview colour at the interview column |
| The gutter keeps the cohort's outcome totals | the per-stage outcome nodes fragment a sink; the gutter is the one place that always reads the whole story |
| The first column is the cohort, not `Applied` | the four contact-first applications never applied, so an Applied node made the column add up to 23 with only 19 in the bar; the cohort adds up exactly and the applied stage stays its entry state |
| A negative end is Rejected unless its cause is a ghosting | a migration or manual row carries no second distinction the user can read; showing it as Unrecorded named a bookkeeping source instead of the end state |
| The projection takes the range end | an interview event dated after `to` moved the stage entry beyond the range and fell back to an earlier negative row, so a stored interview was shown as a death |
| The chart keeps its intrinsic size and scrolls | one ribbon stays exactly one unit thick; scaling the SVG to the container would shrink ribbons below their minimum |

## Known gaps (current)

| Gap | SPEC ref | Status / behavior |
|---|---|---|
| `hybrid retrieval` false positives | §6 | Open by design after OpenSpec change `location-place-hierarchy`: the fixed phrase lists are unchanged, so a description that mentions "hybrid retrieval" can still yield the hybrid policy. Lexical remote/hybrid/onsite tuning is a separate change |
| ~~Location affinity falls as alternatives grow~~ — closed by OpenSpec change `location-place-hierarchy`: each alternative is scored independently and the maximum wins, so adding an alternative never lowers the score | §6 | monotone/commutative/idempotent properties are tested; the old sum of mutually exclusive alternatives is gone |
| ~~`anywhere in the world` scores 0~~ — closed by OpenSpec change `location-place-hierarchy`: the globe aliases resolve to the globe and its seeded fit is 20 | §6 | the common unrestricted location now contributes positively and appears in the reasons |
| ~~Flat location and description term configuration~~ — closed by OpenSpec change `location-place-hierarchy`: the profile edits place values on the shared hierarchy and the legacy term rows stay unread | §6, §9 | the old tabs are replaced by Places; the legacy rows remain only for rollback |
| ~~Place vocabulary editing is limited to the seeded values~~ — closed by OpenSpec change `location-place-hierarchy` group 10: the Places tab creates, renames, re-aliases and deletes places, with parent/kind/cycle checks and a guarded transactional delete | §6 | offers store location text, so deleting a place only changes future scoring and makes those offers unmapped |
| The fit score cannot verify work authorization or in-country-only hiring | §6 | By design after OpenSpec change `location-place-hierarchy`: a place value is an upper bound on employability inferred from the offer text. It does not prove the employer can hire from the user's country or actually does; the Places explanation states this caveat |
| ATS workplace hints discarded | §6 | Open. Lever/Ashby `workplaceType` is not carried in `RawOffer`; Workable's `telecommuting` and BambooHR's `isRemote` are used, and `remote_policy` is otherwise derived from location and description text |
| BambooHR offers have no description | §7 | Open. The public listing has no description and per-offer pages are not fetched; `raw_text` stays empty unless the offer is imported from its detail URL |
| ~~Title change of a posting creates a new offer~~ — closed by OpenSpec change `offer-identity-from-source-uid`: identity is provenance `(source, uid)` then `(source, url)`, so a title edit updates the existing offer | §5 | the fingerprint is no longer read for matching |
| ~~RSS/Atom item heuristics~~ — closed by OpenSpec change `offer-identity-from-source-uid`: the declarative `employer` rule splits `Company: Role` or reads a separate field/selector, and it is configured for We Work Remotely | §7 | remaining feed-specific mappings are still configurable per source |
| Offers with no current sighting keep their adapter-era company | §5 | Open data artifact. `jobwatch reattribute` matches by `(source, uid)`; an offer the source no longer lists has no current sighting, so it stays as history until explicitly merged or deleted |
| URL matching is exact; near-duplicates still need a manual merge | §5 | By design after OpenSpec change `offer-duplicates`: a trailing slash or tracking parameter creates a second offer. Same-company/same-normalized-title suggestions surface likely pairs, but there is no URL canonicalization, global duplicates dashboard or automatic merge |
| Workday/SuccessFactors adapters missing | §7 | By design for v1. Disabled seeded rows carry an explanation |
| HTML descriptions beyond the listing are opt-in | §7 | Partial. The listing is one request per scan; `detail_description_selector` fetches an offer page once for items without stored text or still holding the listing summary (Murena, Wazuh), then reuses it. Later description edits are not detected, and a selector miss silently falls back to the listing text |
| WTTJ adapter has undocumented dependencies | §7 | Open. Credentials are found by walking the bootstrap page tree for a `properties` object with the `algolia_*` keys; layout-only `jobs-search` blocks and nested `contents[]` are handled, but a CMS rename breaks discovery (permanent scan error). The query is scoped by copying the page's `filters` as `facetFilters`; on a count mismatch every `organization.slug` is canonicalized from the organization record and page 0 is retried once, while a mismatch without a rename returns the received hits. The secured key embeds `website.reference` and is referrer-restricted, and two index shapes are known. See `docs/SOURCE-DECISIONS.md` |
| WTTJ descriptions depend on the offer page's JSON-LD | §7 | Open. When the index has neither `profile` nor `summary` and the offer has no stored text, the adapter fetches the offer page with the fixed WTTJ browser User-Agent (the WAF challenges the JobWatch UA) and stores `JobPosting.description` as plain text; stored descriptions are skipped on later scans. A missing block, a failed page or a WAF challenge leaves `raw_text` empty while the source stays `ok`, so a systemic failure is silent. Joko was moved to its Ashby board instead (46 roles, full descriptions); Partoo uses the fallback with a 90 s interval. See `docs/SOURCE-DECISIONS.md` |
| Import metadata extraction is heuristic | §3 | Open. JSON-LD/Open Graph/meta/title only; pages without them need the manual form |
| Host allowlist is a startup snapshot | §2 | Open by design after OpenSpec change `local-access-resilience`: a wildcard bind accepts the interface addresses and hostname present when `serve` started, so a VPN address added later or an FQDN/mDNS name needs `--allow-host` or a restart |
| Local API SSRF filtering and source retry counters | §2, §7 | Open by design after OpenSpec change `scan-and-api-hardening`: the API rejects rebinding/foreign writes/non-JSON bodies and redirects re-apply robots and rate limits, but source/import URLs may still target private addresses and there are no retries, backoff or `consecutive_failures` (F-02b, F-11b) |
| No "N consecutive failures" counter | §7 | Open. One failed scan marks the source `error`/`blocked`; the next success resets it. The error text is in the scan summary but not stored |
| ~~`notes_fts` not exposed~~ — closed by OpenSpec change `offers-substring-search`: the unused FTS index is dropped and offer search is substring-based | §4 | there is no notes search |
| Description search does not fold diacritics | §4 | By design after OpenSpec change `offers-substring-search`: title terms use `title_normalized`, but descriptions have no normalized column, so `developpeur` matches a title with "Développeur" and not a description with "développeur". Description search scans the stored text and grows linearly |
| Hiding is a discovery-list action | §4 | By design after OpenSpec change `offers-focus`: the default offers list excludes hidden offers, but the dashboard, company page and saved views keep them. There is no bulk hide by company/source/search, no automatic hiding and no separate ignored state |
| No full-text search over company names in the UI | §9 | Open. `GET /api/companies?q=` matches the display or normalized company name only; the company offers panel searches offer titles within that company |
| Offer page templates are Offer-only and browser-local | §9 | By design for v1 after OpenSpec change `offer-page-templates`: section order, width, collapse and visibility are configurable for the Offer page and stored per browser in `localStorage`; Dashboard and Company templates, multiple named templates and import/export are deferred. Height resizing is not supported. Duplicate dismissal remains per browser (same limitation as company dismissal) |
| Contacts are per offer and have no history | §4, §9 | By design after OpenSpec change `offer-contacts`: no company-level directory, no sharing one person across offers and no audit trail; a merge can leave two rows for the same person and the user deletes one by hand. A stored link is rendered but never fetched |
| Pre-0020 state history is approximate | §9 | By design after OpenSpec change `application-timeline`: history is derived from existing events, and a stored state the events cannot explain gets one labelled `migration` row at the offer's last update time. A manual change made before the migration has no true transition time, so it is never fabricated |
| Staleness is a read-time, 24-hour-day calculation | §9 | By design. Rules are evaluated against the server's current UTC time with whole 24-hour days; changing a threshold applies on the next read without rewriting history. Terminal states never report stale even if a rule is enabled |
| A merge adoption adds no synthetic history row | §9 | By design after OpenSpec change `application-timeline`: the absorbed offer's history is moved to the kept offer and its `state_changed_at` is adopted, so the moved last row explains the state. Only an adopted state with no known entry time leaves the kept offer's stage age unknown |
| Pre-7c snapshot origins are all `scan` | §9 | By design after 7c. The old schema had no reliable manual marker; only snapshots written from 7c onward carry an exact origin |
| ~~Manual description edits do not refresh classifier scores~~ — closed by OpenSpec change `classification-profiles`: affinity is computed at read time from the current search profile, and the remote policy is re-derived on every location/description edit | §6 | the stored score columns are deprecated and unused; a profile edit applies on the next read |
| ~~Offer merge does not carry the absorbed offer's bookmark~~ — closed by OpenSpec change `simplify-application-lifecycle`: `saved` is a state, so merge promotes a `saved` target to a real application carried by the absorbed offer and carries the source `saved_at` when the target is `none`; `saved_at` follows the resulting state | §9 | the bookmark is no longer independent |
| Frontend component tests cover the offer timeline/notes, add-source modal, Dashboard sections/pagination/refresh, offers import modal, offers table controls (columns, sort requests, URL round-trip, debounced search, page size, company combobox), offers hide/undo/failure, Hidden and description-scope filters, toast action/expiry, incomplete list/repair, sources filters/bulk/switch/icons/company links, company two-column layout, company keys and offers-table controls, offer header/provenance layout and description Edit/View save, offer hide/unhide, offer documents upload/filter/detach and PDF dates, offer contacts panel (empty list, add, list, inline edit, delete), hash routing and interview prep (sections, cue, drag-and-drop payloads, Edit/View, new category, accordion, add/edit/delete, escaped markdown) | §9 | Open. Vitest + jsdom + Testing Library run with a mocked API (`npm test`); real-browser drag-and-drop, company note mutations and the company merge flow still rely on `tsc`/`vite build` and backend tests |
| ~~Source names link by override/source name only~~ — closed by OpenSpec change `source-company-attribution`: the source payload carries `resolved_company` and the row shows declared → resolved → "unattributed" | §9 | the source name is never presented as a company; an aggregator without a declaration shows "unattributed" and its company-less items still stay incomplete |
| Company notes can be pinned through the API but the UI only pins offer notes | §4, §9 | Open. The company page supports add/delete, not edit/pin |
| robots.txt cache is in memory | §2 | Open. Refetched once per process (24 h TTL within a long-running `serve`) |
| Some career-page bookmarks remain untrackable | §7 | By design after 5b. 19 boards, 5 RSS feeds and 5 HTML listings are tracked, plus the Fabriq (10a) and Partoo (10a fix-up) WTTJ company pages; 28 URLs are disabled with a `note` (JS-only SPAs, Notion, candidate logins, Workday/SuccessFactors/iCIMS/Pinpoint/Zoho, WTTJ marketplace pages, robots.txt disallows, aggregators). See `docs/SOURCE-DECISIONS.md` |
| Workable public search is not tracked | §7 | By design after 5c. The France+remote query URL is robots-disallowed; allowed category pages are incomplete. Track the company's `apply.workable.com/<account>` board instead |
| Aggregator offers require manual import | §7 | By design after 5c. FlexJobs, RemoteMore, the `my.greenhouse.io` dashboard, The Product Crew, WTTJ marketplace pages and Jobgether are never scraped; use `jobwatch import` or the UI import form |
| Teamtailor offers created before the mapping fix have no location | §7 | Open data artifact. The `locations/location/name` mapping is correct and fixture-tested; scans do not update the location of an existing offer, so only new offers carry it |
| Murena "Other positions" table is not tracked | §7 | By design. The second table has a different column layout; the engineering table is tracked |
| No scheduled scans or notifications | §10 | Out of scope for v1 |
| ~~Empty-but-`ok` scan can ghost real applications~~ — closed by OpenSpec change `scan-and-api-hardening`: empty observations and drops below half of four or more known offers are rejected as `error` before any write, and the automatic ghost event uses the last-seen time | §5, §9 | no listing, application state or timeline changes on a rejected scan; N-consecutive-miss state remains deferred |
| Documents are PDF-only and capped at 2 MiB | §9 | By design. The upload checks the `%PDF-` header and rejects anything else; DOCX, images and larger files are not stored. The cap bounds the database and every `VACUUM INTO` backup |
| PDF metadata can be unknown | §9 | Open, by design. `/Info` values inside a compressed object stream are not decompressed, so title/author/dates/page count may be null while the file itself is stored and downloadable. The UI shows "Unknown" rather than guessing |
| No document re-tagging, renaming or version history | §9 | By design. A document's kind/filename belong to one attachment; detaching and re-uploading is the way to change them. Two exports with different bytes are separate documents, which is the point of keeping the exact file sent |
| Stored documents are not scanned for malware | §9 | By design for a local single-user tool. Downloads are always forced attachments with `nosniff` and never rendered inline |
| Journey coverage depends on recorded evidence | §9 | By design after OpenSpec change `application-journey-story`: the cohort and milestones come from `state_changes` and application events; an offer with neither is excluded, and nothing is backfilled. A manual interview without events is round 1 |
| No duration statistics on the journey page | §9 | By design for the story: it shows conversion (how many entered, reached each round, died and still wait), not median days per stage. The derived milestones would support a later duration view without a schema change |
| No condensed journey view for large cohorts | §9 | By design after OpenSpec change `application-journey-story`: one ribbon per application at a fixed unit keeps every application visible, so a few hundred make the chart tall and the panel scrolls. A condensed mode is a separate change |
| CI has no linter, coverage gate or dependency bot | — | Open by design after OpenSpec change `ci-and-hooks`, which fixed F-03's build/vet/test/type-check/vulnerability/secret gap. `golangci-lint`, a coverage threshold and Dependabot/Renovate remain deferred to a later change; the workflow uses major-tag action pins until then |
