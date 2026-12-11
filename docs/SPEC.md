# JobWatch — Local Job Offer Tracker for Job Search

## 1. Overview

JobWatch is a local, single-user web application that tracks job offers
(aggregator sites and individual company career pages) for a person
actively looking for a full-remote **Platform Engineer / SRE** permanent
position in **France**.

It periodically (manually triggered) scans configured sources, finds new
offers, keeps each changed description as a version, marks offers that
disappeared, classifies each offer with a deterministic scoring engine,
and lets the user track the full application lifecycle (timeline, notes,
states) per offer and per company.

Practical usage — source configuration, import, states, CLI and backups —
is documented in [USAGE.md](USAGE.md). The endpoint reference is
[API.md](API.md); build and quick-start instructions are in the
[README](../README.md).

## 2. Core principles & constraints

- **Single binary, zero external dependencies.** Go backend, SQLite
  database (pure-Go driver preferred, e.g. `modernc.org/sqlite`, for
  trivial cross-compilation; fall back to `mattn/go-sqlite3` if needed),
  frontend assets embedded in the binary via `go:embed`.
- Runs on WSL2 / Ubuntu 24.04. The web UI listens on localhost only
  (bind 127.0.0.1 by default). No authentication: it is a local-only tool.
- Database is a single SQLite file (WAL mode). Include a `backup` CLI
  command that copies the DB file safely.
- The HTTP server serves both the REST API and the embedded SPA.
- Respectful crawling only: honor `robots.txt`, rate-limit requests per
  source (default ~1 req/2s, configurable per source; enforced per host,
  so sources sharing an ATS host share the limit, and a larger robots
  `Crawl-delay` wins), set a realistic
  User-Agent, never attempt to bypass anti-bot systems. If a source
  blocks or fails repeatedly, mark it `error` and move on.
- Everything (CRUD on sources, offers, states, notes, scanning, import)
  must be achievable from the web UI. The CLI is a convenience layer,
  not a requirement.

## 3. CLI & server

One binary, subcommands:

- `jobwatch serve [--port 8080] [--db ./jobwatch.db]` — starts the server
- `jobwatch scan [all|<source-id>]` — runs scans headlessly
- `jobwatch add-source <url> [--name ...]` — registers a source
- `jobwatch list` — quick terminal listing of offers and states
- `jobwatch import <url-or-json>` — manually add an offer seen elsewhere
  (a bare URL is fetched for lightweight metadata unless `--no-fetch`)
- `jobwatch reattribute [--all | --source <id>]` — re-fetch a source and
  move offers matched by `(source, uid)` to the company and title the
  adapter now reports, preserving their history
- `jobwatch backup <dest>`

Future-proofing: subcommand architecture (e.g. Cobra) so more commands
can be added later without refactoring.

Migration ordering and the automatic pre-migration backup are specified
by the `database-migrations` capability
([openspec/specs/database-migrations/spec.md](../openspec/specs/database-migrations/spec.md)).
The `serve` loopback default and the `--unsafe-bind` gate are specified
by `local-api-security`
([openspec/specs/local-api-security/spec.md](../openspec/specs/local-api-security/spec.md)).

## 4. Data model (SQLite)

```sql
companies (
  id INTEGER PK,
  name TEXT NOT NULL,                     -- display only, not unique
  name_normalized TEXT NOT NULL,          -- lowercased, punctuation stripped, legal suffixes removed
  website TEXT,
  created_at TEXT
)
-- Company identity is carried by company_keys and company_aliases; see
-- openspec/specs/company-resolution/spec.md and docs/DATA-MODEL.md.

sources (
  id INTEGER PK,
  name TEXT NOT NULL,
  url TEXT NOT NULL,
  source_type TEXT NOT NULL,      -- greenhouse | lever | ashby | personio | workable | bamboohr | wttj | rss | html | manual
  config_json TEXT NOT NULL DEFAULT '{}',  -- per-type config: board token, tenant, selectors, etc.
  enabled INTEGER NOT NULL DEFAULT 1,      -- boolean (SQLite has no BOOLEAN type)
  last_scan_at TEXT,
  last_scan_status TEXT,          -- ok | error | blocked
  created_at TEXT
)

job_offers (
  id INTEGER PK,
  company_id INTEGER NULL REFERENCES companies(id),  -- NULL only for an incomplete item
  title TEXT NOT NULL,
  title_normalized TEXT NOT NULL,
  location TEXT,                  -- free text as parsed
  remote_policy TEXT NOT NULL DEFAULT 'unknown',  -- remote | hybrid | onsite | unknown
  url TEXT,                       -- canonical (first-seen) link
  fingerprint TEXT NOT NULL DEFAULT '',  -- legacy column, no longer unique or identity
  first_seen_at TEXT NOT NULL,
  last_seen_at TEXT NOT NULL,
  offer_state TEXT NOT NULL DEFAULT 'active',  -- active | disappeared
  application_state TEXT NOT NULL DEFAULT 'none',
      -- none | saved | applied | interview | offer | accepted | turned_down | negative
  raw_text TEXT,                  -- latest snapshot of the offer description
  text_hash TEXT,                 -- hash to detect description changes
  title_confidence INTEGER,       -- 0..100, probability it's a platform/SRE role (from classifier)
  location_confidence INTEGER,    -- 0..100, probability it matches "full remote in France"
  match_reasons_json TEXT,        -- human-readable list explaining the scores
  saved_at TEXT,                  -- set iff application_state = 'saved'; UTC time it entered saved
  incomplete_reason TEXT,         -- NULL, or missing_company | missing_title | missing_company_title
  incomplete_raw TEXT,            -- JSON of the values the source reported, kept for repair
  created_at TEXT, updated_at TEXT
)

job_offer_provenance (           -- one row per (source, offer sighting); carries offer identity
  id INTEGER PK,
  offer_id INTEGER NOT NULL REFERENCES job_offers(id) ON DELETE CASCADE,
  source_id INTEGER NULL REFERENCES sources(id),  -- NULL for manual imports
  external_uid TEXT,              -- ATS posting id, when available
  url TEXT NOT NULL,              -- exact link where it was seen
  first_seen_at TEXT, last_seen_at TEXT,
  UNIQUE(offer_id, url),
  -- Partial unique index on (source_id, external_uid) for non-empty uids
)
-- The user may see the same offer under two different links (company site +
-- aggregator): the UI must surface all provenance rows so the user can open
-- both side by side and manually decide "same offer" vs "split into two".

events (                          -- timeline, per offer
  id INTEGER PK,
  offer_id INTEGER NOT NULL REFERENCES job_offers(id) ON DELETE CASCADE,
  type TEXT NOT NULL,             -- cv_sent | message_received | message_sent | interview | offer | rejected | ghosted | other
  description TEXT,               -- optional free text
  occurred_at TEXT NOT NULL,      -- user-editable (backdating is normal)
  created_at TEXT
)

notes (                           -- timestamp-less notes, on offers AND companies
  id INTEGER PK,
  entity_type TEXT NOT NULL,      -- offer | company
  entity_id INTEGER NOT NULL,
  body TEXT NOT NULL,
  pinned_event_id INTEGER NULL REFERENCES events(id) ON DELETE SET NULL,
      -- optional anchor to a timeline step ("recruiter mentioned X, review before next step")
  created_at TEXT, updated_at TEXT
)

snapshots (                       -- historical description snapshots
  id INTEGER PK,
  offer_id INTEGER NOT NULL REFERENCES job_offers(id) ON DELETE CASCADE,
  origin TEXT NOT NULL DEFAULT 'scan',  -- scan | manual
  raw_text TEXT NOT NULL,
  captured_at TEXT NOT NULL
)
```

Offer search is specified by the `offer-lifecycle` capability
([openspec/specs/offer-lifecycle/spec.md](../openspec/specs/offer-lifecycle/spec.md)):
case-insensitive substring matching over the title, and over the
description when `search_in=all`. There is no full-text index.

Enum-like TEXT columns are validated in application code, not with
CHECK constraints, so that adding a value never requires a table
rebuild (migrations stay additive). `docs/DATA-MODEL.md` is the
column-level reference for the implemented schema.

## 5. Deduplication & company matching

Company resolution is specified by the `company-resolution` capability
([openspec/specs/company-resolution/spec.md](../openspec/specs/company-resolution/spec.md)):
resolution by an attested identifier, then per-source name claims, then
confirmed global names, then creation. A possible duplicate is only ever
proposed; names are not unique and companies are never merged
automatically.

Offer identity and listing transitions are specified by the
`offer-lifecycle` capability
([openspec/specs/offer-lifecycle/spec.md](../openspec/specs/offer-lifecycle/spec.md)):
`(source, external_uid)` then `(source, url)`, `active | disappeared`
only, every distinct description kept as a snapshot, and empty or
suspiciously small scan observations leaving listing states unchanged.

Manual offer merge, duplicate provenance collapse and possible-duplicate
suggestions are specified by the `offer-lifecycle` capability
([openspec/specs/offer-lifecycle/spec.md](../openspec/specs/offer-lifecycle/spec.md)).
Manual split remains not yet captured as a capability.

## 6. Classification engine (deterministic, read-time)

Classification and search profiles are specified by the `classification`,
`search-profiles` and `place-preferences` capabilities
([openspec/specs/classification/spec.md](../openspec/specs/classification/spec.md),
[openspec/specs/search-profiles/spec.md](../openspec/specs/search-profiles/spec.md),
[openspec/specs/place-preferences/spec.md](../openspec/specs/place-preferences/spec.md)):
offer facts separate from user preferences, read-time title and location
affinity, remote policy as a fact plus a profile membership check, a
shared editable place hierarchy with one absolute employment-fit value
per profile and place, per-alternative best-value aggregation, description
geography as a fallback, and the title terms, buckets, validation and
seeded fit ladder.

## 7. Sources & fetching architecture

Adapter pattern: one Go interface, one implementation per source type.
The adapter contract is specified by the `source-normalization`
capability
([openspec/specs/source-normalization/spec.md](../openspec/specs/source-normalization/spec.md)):
an adapter emits a stable uid, a canonical title, location, URL,
description and company evidence, reports an item it cannot normalize as
incomplete instead of failing the source, and the pipeline never
invents a company.

The shared client's redirect politeness — `robots.txt` and the per-host
interval on every hop — is specified by the `source-fetching` capability
([openspec/specs/source-fetching/spec.md](../openspec/specs/source-fetching/spec.md)).

Priority of implementations for v1:

1. `greenhouse`  — GET `https://boards-api.greenhouse.io/v1/boards/{token}/jobs?content=true`
2. `lever`       — GET `https://api.lever.co/v0/postings/{company}?mode=json`
3. `ashby`       — GET `https://api.ashbyhq.com/posting-api/job-board/{org}`
4. `personio`    — XML feed at `{tenant}.jobs.personio.de/xml`
5. `workable`    — public widget API
6. `bamboohr`    — JSON listing at `{subdomain}.bamboohr.com/careers/list`
7. `rss`         — generic RSS/Atom
8. `html`        — last resort, CSS-selector config per source; behavior
   specified by the `html-source` capability
   ([openspec/specs/html-source/spec.md](../openspec/specs/html-source/spec.md))
9. `wttj`        — WTTJ company pages: page bootstrap + Algolia index
10. `manual`     — no fetch; user-entered offers only

Notes on known sources:
- Datadog & Cisco run on Workday, SAP on SuccessFactors: skip in v1
  (complex POST APIs); leave the rows disabled with a comment.
- Welcome to the Jungle company pages are specified by the `wttj-source`
  capability
  ([openspec/specs/wttj-source/spec.md](../openspec/specs/wttj-source/spec.md)):
  credentials are discovered at runtime, the query is scoped by the page's
  filters, renamed organizations are resolved through the organization
  record, and each job URL names its owning organization. Operational
  decisions and known gaps stay in `docs/SOURCE-DECISIONS.md`; the
  marketplace rows stay disabled with an explanation.
- A source that fails N consecutive times is flagged `error` in the UI
  (visible indicator on the sources list) without blocking other sources.

Scan lifecycle (per source):
1. fetch → parse → RawOffer list
2. resolve the sighting through provenance identity, resolve its company,
   then insert or update the offer and its provenance row
3. classify (scores + reasons)
4. capture a snapshot when the description is new or differs
5. commit transaction; update `sources.last_scan_at/status`

An item a source cannot normalize is stored as an incomplete offer
instead of being skipped or attributed to a guessed company; see
[openspec/specs/incomplete-listings/spec.md](../openspec/specs/incomplete-listings/spec.md).

Scans are manual only: a "Refresh" button per source and a "Refresh all"
on the Sources page, plus the applications-scoped Refresh on the
dashboard. Optionally trigger via `jobwatch scan`.

## 8. REST API (JSON, under /api)

- CRUD `/api/sources`, `POST /api/sources/:id/scan`
- `GET /api/offers?filters...` (state, scores, remote policy, company,
  substring text query, `incomplete=true`); incomplete items are excluded by
  default
- `GET /api/offers/:id` (with snapshot version history;
  `?snapshot_id=N` returns that version's full text)
- `PATCH /api/offers/:id` (states, location edit, description edit,
  manual merge/split)
- `POST /api/offers/:id/repair` (assign company and title to an
  incomplete item)
- `GET /api/offers/:id/snapshot-diff?from=N&to=M` (any two versions,
  ordered older → newer)
- CRUD `/api/offers/:id/events`, CRUD `/api/notes`
- CRUD `/api/companies`, `GET /api/companies/:id` (offers + notes)
- `POST /api/offers/import`, `POST /api/companies/:id/merge`
- Serve SPA from embedded FS for everything else.

The API's local request policy — loopback or bound `Host`, foreign write
`Origin`, and JSON content type before decoding — is specified by
`local-api-security`
([openspec/specs/local-api-security/spec.md](../openspec/specs/local-api-security/spec.md)).

## 9. Web UI (SPA, React + TypeScript, English)

The SPA shell, sidebar navigation, theme selection, browser titles and
favicon are specified by the `web-ui-shell` capability
([openspec/specs/web-ui-shell/spec.md](../openspec/specs/web-ui-shell/spec.md)).
The dashboard sections and the hide-closed toggle are specified by
`application-lifecycle`
([openspec/specs/application-lifecycle/spec.md](../openspec/specs/application-lifecycle/spec.md)).
Application state transitions, their append-only history, per-state age
rules and staleness, automatic ghosting and date-only timeline event times
are specified there too.
The tabbed Settings editor is specified by `search-profiles`
([openspec/specs/search-profiles/spec.md](../openspec/specs/search-profiles/spec.md)).
Page-level behavior, endpoints, components and procedures remain in
`docs/USAGE.md`, `docs/ARCHITECTURE.md` and `docs/API.md`.

## 10. Out of scope (v1)

- Scheduled/automatic scans, notifications
- CV version tracking
- Anti-bot evasion, proxy rotation, headless browsers
- Multi-user, auth, deployment anywhere but localhost
- Auto-merging companies or offers without explicit user confirmation

## 11. Spec revisions

- 2026-11-15 (after Milestone 1): Ashby endpoint corrected from POST to
  GET (per Ashby's public posting API docs); `sources.config_json`,
  `sources.enabled` and `job_offers.remote_policy` made NOT NULL with
  defaults; enum validation moved to application code; fingerprint
  separator, location-bucket collision rule and missing offer-state
  transitions (reappearance, sticky `changed`, multi-source
  disappearance) specified; per-source rate limit clarified as enforced
  per host. Open gaps against this spec are tracked in
  `docs/MILESTONES.md`.
- 2026-11-16 (after Milestone 2): the REST API is implemented with the
  parameters documented in `docs/API.md` (including `has_application`,
  `sort` and `limit`/`offset`, which the spec only described as
  "filters" and "pagination"). Company rename and explicit merge
  rewrite the offers' fingerprints and are rejected with a conflict
  when that would duplicate an existing offer; deleting a source keeps
  its provenance rows but clears their source reference. The SPA is
  embedded only when the binary is built with `-tags ui`; without it a
  placeholder page is served. Milestone 2 needs no schema change.
- 2026-11-16 (after Milestone 3): `match_reasons_json` is stored as
  `{"title":[],"location":[]}` so each score has its own tooltip.
  `remote_policy` is derived by the classifier from location and
  description; location confidence is capped for hybrid (75) and onsite
  (50) roles, and remains ≤ 60 when the policy is unknown. The title
  table also penalizes management titles and French internship words.
  Explicit offer merge moves every provenance/event/note/snapshot row
  and then deletes the absorbed offer row (scans still never delete
  offers). Split requires at least one provenance row to remain and a
  non-colliding company+title+location; events/notes/snapshots stay on
  the original. New endpoints `POST /api/offers/:id/merge` and
  `POST /api/offers/:id/split`; detail responses include `snapshot_diff`
  for the two latest snapshots. `jobwatch reclassify [--all]` backfills
  scores. Milestone 3 needs no schema change.
- 2026-11-16 (after Milestone 4): Personio, Workable, RSS/Atom and
  CSS-selector HTML adapters are implemented; HTML sources have a 5 s
  minimum poll interval and fetch only their listing page. WTTJ,
  Workday and SuccessFactors remain unimplemented and are seeded as
  disabled rows with explanatory notes. Manual import may fetch a URL to
  extract JSON-LD/Open Graph/meta/title metadata; this is the only
  outbound request besides source scanning and it uses the same polite
  client. API errors `metadata_incomplete`/`metadata_unavailable` carry a
  `metadata` object for the UI's manual fallback. `jobwatch backup`
  validates its copy (integrity, foreign keys, applied migrations).
  `jobwatch list` shows both confidence scores. Migration 0002 is
  data-only (seed rows), so the schema is unchanged.
- 2026-11-16 (after Milestone 6a): `bamboohr` is added as a source type.
  Its listing endpoint `GET https://{subdomain}.bamboohr.com/careers/list`
  returns the posting id, title, department and structured location but
  no description; the XML feed variant answers 404. Scans therefore use
  only the JSON listing and leave `RawOffer.Description` empty rather
  than fetching one page per posting. Migration 0005 seeds the Semble
  source (data only, schema unchanged).
- 2026-11-16 (after Milestone 7b): the event vocabulary is `cv_sent`,
  `message_received`, `message_sent`, `interview`, `offer`, `rejected`,
  `ghosted`, `other`. `message_received` covers both a recruiter's
  inbound first contact and a reply to an application; `message_sent`
  covers user-initiated pings and follow-ups. Migration 0006 renames
  existing `reply_received` rows in place (data only, no schema change).
  `PATCH /api/offers/:id` may replace the description; it recomputes the
  text hash and appends a snapshot, and rejects `null`. A manual
  description follows the same changed-detection rules as a scan: a
  later differing source description marks the offer `changed` and
  appends a snapshot, while a sighting without a description never
  clears the stored text.
- 2026-11-16 (after Milestone 7c): `snapshots` gains `origin`
  (`scan` | `manual`) via additive migration 0007. Scan/import inserts
  write `scan`; `PATCH /api/offers/:id` writes `manual`. Pre-0007
  snapshots are backfilled as `scan` because the old schema has no
  reliable manual marker. `GET /api/offers/:id` exposes the version
  history (oldest → newest) as metadata and returns one version's full
  text with `?snapshot_id=N`; `GET /api/offers/:id/snapshot-diff` diffs
  any two versions on demand. The UI shows exactly one version at a time
  with origin badge, navigation and a diff against the previous version.
- 2026-11-16 (after Milestone 7e): the top bar is navigation only; the
  global Refresh all moved to the Sources header. The dashboard shows
  Applications and Saved only; the full offers table and import form
  live on `#/offers` (`#/offers?saved=true` presets the saved filter).
  `job_offers.saved_at` (additive migration 0008) is a personal bookmark
  orthogonal to both state machines: saving never changes
  `offer_state`/`application_state`, and a saved offer that becomes an
  application stays in Saved until un-bookmarked. The Applications
  Refresh scans only the enabled sources behind non-`todo` applications,
  sequentially through the existing per-source endpoint.
- 2026-11-18 (after Milestone 10): interview-prep entries may carry one
  free-form category via the nullable `interview_entries.category` column
  (additive migration 0010). There is deliberately no categories table or
  `/categories` endpoint; the category set is derived from the rows and
  `NULL` means "Uncategorized". List responses group rows by category
  (case-insensitive alphabetical, uncategorized last) and keep the
  existing explicit-`display_order`-then-id rule inside each section. The
  page groups entries into sections, allows entry drag-and-drop to
  reorder or change category (persisted through `display_order` and
  `category` PATCHes) and section drag-and-drop whose order is a
  browser-local `localStorage` preference, never API data. The Add/Edit
  dialog uses one large markdown editor with an Edit/View toggle and a
  category dropdown instead of side-by-side textarea/preview panes; the
  application base font size is 15px.
- 2026-11-18 (after Milestone 10a): `wttj` is implemented for company
  careers pages (`/<lang>/companies/<slug>/jobs`). Each scan performs one
  bootstrap `GET https://api.welcometothejungle.com/api/v1/pages?path=...`
  to discover the Algolia index, the filters, the page language and the
  secured credentials, then pages the Algolia index
  (`https://{app_id}-dsn.algolia.net/1/indexes/*/queries`, 50 hits per
  request). Credentials are never hardcoded and the secured key is never
  decoded; `algolia_app_id`/`algolia_api_key` in `config_json` are
  debug-only overrides. Offers are identified by `hit.reference`
  (`objectID` fallback). `published_at` is not stored because 10a adds no
  schema change; salary, remote and contract type are ignored. Migration
  0011 seeds the Fabriq page (data only).
- 2026-11-18 (after Milestone 11): table views are a URL contract. The
  hash-route query string on `#/offers`, `#/sources` and
  `#/companies/:id` carries active filters, `q`, `sort`, `order`, `page`
  and `per_page`; pages restore valid values on load, ignore unknown or
  invalid ones, and rewrite the URL with `replaceState` as the view
  changes. `#/offers?saved=true` remains a valid preset. Per-page values
  are limited to 10/20/50 and also stored in `localStorage`
  (`offers.perPage`, `sources.perPage`, `companyOffers.perPage`); column
  visibility is presentation-only (`offers.columns`, `sources.columns`,
  hidden-column ids). `GET /api/offers` gains the sort values `location`,
  `title_confidence` and `location_confidence` and the optional `order`
  parameter (`asc`/`desc`); absent `order` preserves each sort's
  historical direction. Sources bulk delete and bulk refresh are
  client-side sequences over the existing `DELETE /api/sources/:id` and
  `POST /api/sources/:id/scan` endpoints; no bulk endpoint, no schema
  change. The offer detail provenance list is always visible in the
  header's right column (the per-offer disclosure preference is removed),
  and the company page's offers panel is server-paged with the same sort
  values.
- 2026-11-21 (OpenSpec change `offer-identity-from-source-uid`,
  implemented; archive pending): task group 1 lands migration 0012 —
  company keys and aliases, provenance `(source_id, external_uid)`
  uniqueness, nullable `job_offers.company_id`, the incomplete marker,
  and the removal of the `changed` state. Task group 2 resolves each
  sighting through provenance `(source, uid)` then `(source, url)`,
  updates title/location in place, and removes the `changed` scan
  vocabulary. Task group 3 makes company names non-unique, resolves
  companies by attested key then source/global alias, removes the
  source-name fallback, and makes company rename/merge move keys and
  aliases without rewriting offer fingerprints. Task group 4 extends
  `RawOffer` with `CompanyKey` and `IncompleteReason`, makes every typed
  adapter emit its token, adds the declarative RSS/HTML `employer` rule
  and configures it for We Work Remotely, and adds fixture tests for
  stable uids. Task group 5 stores items with a missing company and/or
  title as incomplete offers (raw values in `incomplete_raw`), excludes
  them from list/dashboard/search, adds
  `POST /api/offers/:id/repair`, keeps the user's repair safe from later
  scans, and reports an `incomplete` count in the scan result. Task
  group 6 adds `jobwatch reattribute`, which re-fetches a source and
  moves offers matched by `(source, uid)` to the adapter's current
  company and title while preserving their history. Task group 7 exposes
  the `incomplete=true` list filter, adds the Incomplete page and repair
  form, removes `changed` from the UI state/filter/badge in favour of a
  description version count, and shows company keys on the company page.
  Task group 8 synchronizes DATA-MODEL, ARCHITECTURE, API, README,
  USAGE, MILESTONES and CHANGELOG.
- 2026-11-21 (OpenSpec change `offer-identity-from-source-uid`,
  archived): the change is archived and its four deltas were synced to
  `openspec/specs/offer-lifecycle`, `openspec/specs/company-resolution`,
  `openspec/specs/source-normalization` and
  `openspec/specs/incomplete-listings`. Sections 4, 5, 7, 8 and 9 above
  now point at those capabilities for the behavior this change captured;
  obligations they do not cover (manual offer merge/split and its history
  moves) remain written here.
- 2026-11-21 (OpenSpec change `harden-wttj-discovery-and-query`,
  archived): the change is archived and its delta was synced to
  `openspec/specs/wttj-source`. The WTTJ note in section 7 is now a
  pointer; the two-call flow, request quirks, alias resolution and known
  gaps remain in `docs/SOURCE-DECISIONS.md`.
- 2026-11-22 (OpenSpec change `classification-profiles`, archived): the
  change is archived and its deltas were synced to
  `openspec/specs/classification` and `openspec/specs/search-profiles`.
  Section 6 is now a pointer; the schema, endpoints and profile
  procedure remain in `docs/DATA-MODEL.md`, `docs/API.md` and
  `docs/USAGE.md`.
- 2026-11-22 (OpenSpec change `wttj-description-fallback`, archived): the
  change is archived and its delta was synced to
  `openspec/specs/wttj-source`. The WTTJ description fallback and the
  detail-request rules are now owned by that capability; the section 7
  pointer above remains, and operational details stay in
  `docs/SOURCE-DECISIONS.md`.
- 2026-11-23 (OpenSpec change `html-detail-descriptions`, archived):
  the HTML adapter's behavior now belongs to
  `openspec/specs/html-source`: listing selectors, the opt-in
  `detail_description_selector` fetch, the stored-text skip and one-time
  summary upgrade, per-item failure isolation, the fail-fast on a blocked
  detail page, and the polite request budget. The section 7 `html` entry
  is now a pointer. The config key and schema notes remain in
  `docs/DATA-MODEL.md` and `docs/USAGE.md`.
- 2026-11-25 (OpenSpec change `simplify-application-lifecycle`): the
  application vocabulary is `none`, `saved`, `applied`, `interview`,
  `offer`, `accepted`, `turned_down`, `negative`; `none` is the default
  and `todo`, `responded`, `maybe` and `positive` are rejected. `saved`
  replaces the independent star bookmark: `saved_at` is set exactly when
  the state is `saved`, and `has_application` excludes both `none` and
  `saved`. Migration 0017 rebuilds `job_offers` to change the default and
  map the old values. The dashboard Saved section filters on
  `application_state=saved` and the removed `saved` query/body fields are
  gone. Event-driven transitions and automatic ghosting are specified by
  the `application-lifecycle` capability delta and documented in
  `docs/API.md` and `docs/USAGE.md`.
- 2026-11-26 (OpenSpec change `ui-shell-refresh`, archived): the SPA
  shell is a full-width header plus sidebar, with System/Light/Dark theme
  selection, per-page document titles, an application-state favicon and a
  brand mark. The dashboard listing filter is gone and Applications has a
  default-off `closed=1` hide-closed toggle. The profile editor moved to
  `#/settings` with five URL-restored tabs and tab-mapped validation. The
  deltas were synced to `openspec/specs/web-ui-shell`,
  `openspec/specs/application-lifecycle` and
  `openspec/specs/search-profiles`; section 9 is now a pointer.
- 2026-11-28 (OpenSpec change `scan-and-api-hardening`, archived): the
  change is archived and its deltas were synced to
  `openspec/specs/application-lifecycle`,
  `openspec/specs/offer-lifecycle`,
  `openspec/specs/database-migrations`,
  `openspec/specs/local-api-security` and
  `openspec/specs/source-fetching`. Sections 3, 5, 7, 8 and 9 now point
  at those capabilities for the scan trust guard, last-seen ghost event
  time, date-only event times, pre-migration backups, local request
  policy, bind gate and per-hop redirect politeness. The schemas,
  endpoints and operational procedures remain in `docs/DATA-MODEL.md`,
  `docs/API.md`, `docs/ARCHITECTURE.md`, `docs/USAGE.md` and
  `README.md`.
- 2026-12-08 (OpenSpec change `offer-page-density`, archived): the offer
  detail page composition, density layout, icon actions, note clamping and
  browser-local duplicate dismissal are now owned by
  `openspec/specs/offer-page-layout` and
  `openspec/specs/offer-lifecycle`. This supersedes the earlier
  "provenance always visible in the header's right column" rule. Components
  and the section grid remain documented in `docs/ARCHITECTURE.md`; no API
  or schema change.
- 2026-12-08 (OpenSpec change `offer-page-templates`, archived): configurable
  Offer page templates are owned by the new `page-layout-templates` capability.
  The change also carries a MODIFIED delta for `offer-page-layout` so its
  description placement and fixed density arrangement defer to the active
  template; the default template preserves the density layout and the 900px
  stack behavior. Components and the section grid remain documented in
  `docs/ARCHITECTURE.md`; no API or schema change. The synced
  `page-layout-templates` spec is authoritative for template behavior while
  `offer-page-layout` keeps the default composition.
- 2026-12-08 (OpenSpec change `readme-refresh-and-repo-link`, archived):
  the header carries a labelled source-repository link beside the theme
  control. The delta was synced to `openspec/specs/web-ui-shell`, where the
  header controls now include the link; section 9 remains a pointer. The
  README is a short generic overview. No API or schema change.
- 2026-12-11 (OpenSpec change `add-license-and-agent-skill`): JobWatch
  and every artifact it distributes are licensed under Apache-2.0, and the
  maintained Agent Skill ships as a stable `jobwatch.skill` release asset.
  Section 12 points at the `licensing` and `agent-skill` capabilities; no
  API, schema or runtime behavior changes.

## 12. Distribution and licensing

JobWatch and every artifact it distributes are licensed under the Apache
License, Version 2.0; the full text is in
[`LICENSE`](../LICENSE). The obligations are owned by the `licensing`
capability:
[`openspec/specs/licensing/spec.md`](../openspec/specs/licensing/spec.md).

The Agent Skill source and the stable `jobwatch.skill` release asset are
owned by the `agent-skill` capability:
[`openspec/specs/agent-skill/spec.md`](../openspec/specs/agent-skill/spec.md).
Package contents, `make skill` and the CI check are documented in
[ARCHITECTURE.md](ARCHITECTURE.md) and the skill's
[README](../skill/README.md).
