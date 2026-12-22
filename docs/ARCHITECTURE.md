# Architecture

Single Go binary (`cmd/jobwatch`), SQLite via `modernc.org/sqlite`
(pure Go), CLI via Cobra. No external services.

## Packages

| Package | Role |
|---|---|
| `cmd/jobwatch` | Cobra root + subcommands: `serve`, `scan`, `add-source`, `add-sources`, `list`, `import`, `backup`, `vacuum`, `rederive-policy` |
| `migrations` | Numbered `NNNN_name.sql` files embedded with `go:embed` |
| `internal/db` | `Open`/`OpenWithOptions` (DSN pragmas: WAL, foreign_keys, busy_timeout 5s, `_txlock=immediate`), migration runner and pending-migration detection, `Backup` (`VACUUM INTO`), queries over a `Querier` (`*sql.DB` or `*sql.Tx`) |
| `internal/model` | Table structs, enum constants, `normalize.go` (company/title keyword normalization, shared location splitter and bucket, fingerprint, text hash), time helpers |
| `internal/places` | Shared place vocabulary: loads and validates the single-parent graph and its aliases, resolves a location segment to one place, and looks up a profile's nearest absolute employment-fit value. Pure after load |
| `internal/sources` | `Fetcher` interface, `RawOffer`, `Config` (config_json), `Registry`, polite HTTP `Client`, robots.txt parser, URL type detection, adapters |
| `internal/scan` | Scan pipeline and manual import; depends on `db`, `classify` and `sources`, shared by CLI and API |
| `internal/importmeta` | Lightweight metadata extraction from a job page (JSON-LD, Open Graph, meta tags, title) for URL imports |
| `internal/pdfmeta` | Best-effort PDF metadata extraction for offer documents: header version, `/Info` strings and dates, page count. Standard library only; never fails an upload |
| `internal/classify` | Pure read-time scoring: title affinity, location affinity, fixed remote-policy detector and term reasons, from a search-profile value |
| `internal/diff` | Small line diff used for snapshot version comparisons |
| `internal/api` | REST handlers under `/api`: sources, offers, events, notes, companies, search profiles, places, import, health |
| `web/` | React + TypeScript SPA source and its Go embedding (`Handler`) |

## Place vocabulary (`internal/places`)

`internal/places` owns the shared place graph used for location affinity.
`Load` reads the `places` and `place_aliases` rows once; `NewVocabulary`
then validates that the graph has exactly one globe root, one parent per
place, no cycle, at least one alias per place and one owner per
normalized alias, and rejects the input otherwise. `Resolve` normalizes a
location segment with `model.NormalizeKeywords`, matches whole tokens,
prefers the most specific ancestor-related place and otherwise the longest
alias span, returning at most one place per segment (so `Berlin, Germany`
charges Berlin alone and `London, United Kingdom` resolves to London).
`Value` walks the ancestor-or-self chain and returns the nearest explicit
employment-fit value without adding anything along the path.
`LoadValues` reads one profile's absolute values. Only `Load` and
`LoadValues` perform I/O; resolution and value lookup are pure.

Places and aliases are editable through the API and the Places tab. A new
place needs an existing parent and a kind the parent allows (globe →
region/timezone; region → region/country/timezone; country → city; cities
and timezones are leaves). Moves that would create a cycle, a kind that
cannot hold the current children, and a parent/kind change on the globe
root are rejected. Deleting a leaf removes its aliases and profile values
in one transaction; a delete with children is refused and lists them.
Offers are never touched because they store location text, not place IDs.

## Fetching

```go
type Fetcher interface {
    Fetch(ctx context.Context, src model.Source) ([]RawOffer, error)
}
type RawOffer struct {
    ExternalUID, Title, Location, URL, Description string
    Company    string                  // display-name evidence
    CompanyKey string                  // namespaced attested identifier
    IncompleteReason model.IncompleteReason // set when the item is unusable
}
```

Every adapter emits a stable uid, the canonical title and location, and
company evidence. Typed adapters set `CompanyKey` to their existing token
(`greenhouse:<board_token>`, `lever:<site>`, `ashby:<org>`,
`personio:<tenant>`, `workable:<account>`, `bamboohr:<subdomain>`,
`wttj:<org slug>`); RSS/HTML have no token and rely on the declared
`company` or the employer rule. An item missing a title or company is
returned with `IncompleteReason` (`missing_title`, `missing_company`,
`missing_company_title`) instead of being silently dropped.

Adapters (`sources.NewRegistry`):

| Type | Request | Notes |
|---|---|---|
| greenhouse | `GET https://boards-api.greenhouse.io/v1/boards/{board_token}/jobs?content=true` | `content` is entity-escaped HTML → unescaped → plain text; `company_name` fills `RawOffer.Company` |
| lever | `GET https://api.lever.co/v0/postings/{site}?mode=json` (`api.eu.lever.co` when `region=eu`) | description = `descriptionPlain` + lists + `additionalPlain`; multiple `allLocations` joined with `; ` |
| ashby | `GET https://api.ashbyhq.com/posting-api/job-board/{org}` | `isListed=false` skipped; secondary locations joined with `; ` |
| personio | `GET https://{tenant}.jobs.personio.{de,com}/xml` | `position` elements; office is the location, `id` builds `{tenant}/job/{id}`, `jobDescriptions` joined as titled HTML→text blocks; optional `language` query |
| workable | `GET https://apply.workable.com/api/v1/widget/accounts/{account}?details=true` | keyless widget API; entries with the same `shortcode` are grouped, all `locations` joined, `telecommuting` adds a remote marker; `name` is the company |
| bamboohr | `GET https://{subdomain}.bamboohr.com/careers/list` | public JSON listing; `id` is the external UID and builds `/careers/{id}`, `jobOpeningName` the title, `location`/`atsLocation` fields joined (empty parts and repeated city/state dropped), `isRemote` adds a remote marker; no per-offer description fetch, so `Description` stays empty |
| wttj | `GET https://api.welcometothejungle.com/api/v1/pages?path={careers path}`, then `POST https://{app_id}-dsn.algolia.net/1/indexes/*/queries`, plus one `GET` per description-less offer | credentials, index, filters and page language are discovered from the page tree at every scan; the Algolia call sends a browser `User-Agent`, the fixed `Referer` and the form content type with a JSON body; `reference` is the external UID (`objectID` fallback), `profile` markdown is stored verbatim, offers are paged at 50 hits with the page's own filters sent as `facetFilters`; when the first page's `nbHits` differs from the page's job count, the canonical slug of every filter value is read from `/api/v1/organizations/{slug}` and the page is retried once; when `profile` and `summary` are both blank and the offer has no stored description, the offer page is fetched through the shared client with the fixed WTTJ browser User-Agent and its JSON-LD `JobPosting.description` is stored as plain text (a failed or WAF-challenged page leaves the description empty without failing the source) |
| rss | `GET <source url>` | RSS 2.0 and Atom; item/field mapping in config (`item`, `title_field`, `link_field`, `description_field`, `location_field`, `company_field`, `uid_field`); paths are child local names joined with `/` (e.g. `locations/location/name`) with `@attr` and `#text`; Atom alternate links and HTML descriptions handled; optional `employer` rule splits `Employer: Role` or reads a separate field |
| html | `GET <source url>`, plus one `GET` per eligible offer when `detail_description_selector` is set | last resort: CSS selectors for the listing page (`item_selector`, `title_selector`, …); cascadia supports `:has()` and `:haschild()` for row containers; one listing request per scan; minimum interval 5 s (also for detail pages); optional `employer` rule (`separator` and/or `selector`) rewrites company and title; the optional detail selector fetches an offer page only when the offer has no stored description or its stored text still equals the listing summary (so a first scan or upgrade makes one request per item, later scans none), falls back to the listing text on a per-item miss, and stops the detail phase after a blocked response while the source stays `ok` |

`manual` has no fetcher; manual offers come from the import path.
Redirects are followed by `fetch`, not by Go's client
(`CheckRedirect` returns `ErrUseLastResponse`). A `GET` may follow at most
five `Location` hops; each hop resolves relative URLs, must stay on
`http`/`https`, and re-runs `robots.txt` and the per-host interval before
the request. A repeated URL or a sixth redirect fails with an error naming
the original URL, and a redirect on any non-GET method becomes an
`HTTPError` instead of replaying the request. `robots.txt` itself is
fetched by a separate bounded loop with the same scheme, loop and hop
checks and the per-host interval on every hop, so a canonical-host or
HTTP→HTTPS redirect still yields usable rules. This applies to every
adapter and to URL metadata during manual import, because they share the
client.
Disabled seeded rows are `html`/`wttj` sources with a `note` in`config_json`: the known-hard Workday/SuccessFactors and WTTJ
marketplace rows from migration 0002 and the 28 not-trackable decisions
from 5b. Migration 0003 seeds the 65 sources
registered in 5a/5b with their decided config. Migration 0004 is an
audit-only no-op: the 5c-decided rows (We Work Remotely, Workable search
and the aggregator notes) were already in 0003, so it inserts nothing.
Migration 0005 is a data-only seed for the BambooHR source added in 6a
(Semble, `bamboohr`, `{"subdomain":"semble"}`). Migration 0006 is a
data-only, in-place rename of the old `reply_received` event value to
`message_received`; no schema or source rows change. Migration 0011 is a
data-only seed for the WTTJ source added in 10a (Fabriq,
`wttj`, empty config; the page URL is the only setting).

`sources.Detect(url)` maps public board URLs (`boards.greenhouse.io/x`,
`job-boards[.eu].greenhouse.io/x`, `jobs[.eu].lever.co/x`,
`jobs.ashbyhq.com/x`, `{tenant}.jobs.personio.{de,com}`,
`apply.workable.com/{account}`, `{account}.workable.com`,
`{subdomain}.bamboohr.com/careers[/list|/{id}]`,
`www.welcometothejungle.com/<lang>/companies/<slug>/jobs`, and the API
URLs) to a type + config. Adapters use config keys first, then fall back
to detection on the source URL. The Greenhouse corporate site and the
candidate dashboard (`www.greenhouse.io`, `my.greenhouse.io`) are not
boards and are rejected.

## Source registration (CLI)

`add-source` and `add-sources` share `sourceFromURL` in
`cmd/jobwatch/addsource.go`: HTTP(S) validation, `sources.Detect`, the
`--type` override (single URL only), config merging and the default
name (`board_token` / `site` / `org` / `tenant` / `account`, else the
WTTJ company slug or the hostname). Both reject `manual` and check `sources.url` for duplicates
through `db.FindSourceByURL`.

`add-sources` first parses the file: blank lines and `#`-prefixed lines
are skipped, and a `#` preceded by whitespace starts an inline comment,
so URL fragments survive. It keeps exact-URL duplicates out (first line
wins) and never stops on a bad line. Each line ends up in one of three
buckets: added, already registered (including in-file duplicates) or
not detected (invalid URL or no known adapter). The report and a plain
list of undetected URLs go to stdout.

### Polite client (`sources.Client`)

- User-Agent `Mozilla/5.0 (compatible; JobWatch/0.1; personal job-search tracker; +https://github.com/stepbeta/jobwatch)`; robots token `JobWatch`.
- robots.txt per scheme+host, cached 24 h per process. RFC 9309
  handling: 2xx parsed (specific group over `*`, longest match, `*`/`$`
  wildcards, `Crawl-delay`); 4xx = allow all; 429 = blocked; 5xx/network
  error = error, not cached.
- Rate limit: requests to the same host are spaced by the source's
  `rate_limit_ms` (default 2 s) or the robots `Crawl-delay`, whichever is
  larger. The limiter is keyed by host so several sources on one ATS
  share it. The robots.txt fetch counts as a request. HTML sources never
  run faster than every 5 s, even if `rate_limit_ms` asks for less.
- 30 s timeout, 20 MiB body cap. HTTP 401/403/429 and robots disallow
  wrap `ErrBlocked`.

## Scan pipeline (`scan.Scanner`)

Per source (`ScanSource`), `ScanAll` iterates enabled sources by ID and
never stops on a failing one:

1. `now` = scan start (UTC, seconds); fetch outside any transaction.
2. Fetch error → `last_scan_status = blocked|error`, `last_scan_at = now`, stop.
3. Trust guard, still outside any transaction. `CountActiveSourceOffers`
   counts the source's known active offers (provenance joined to
   `offer_state = 'active'`), and the items carrying a URL are counted
   after the empty-URL filter. If the source has known active offers and
   the observation is empty, or has at least four known offers and the
   observation is smaller than half, the scan is rejected: nothing is
   written except `last_scan_status = error` and `last_scan_at = now`, and
   the result error wraps `scan.ErrUntrustworthyScan`. A source with no
   known offers (first scan) is never rejected by the ratio rule.
4. One transaction:
   - for each `RawOffer`: resolve the offer through provenance,
     `(source, external_uid)` first and `(source, url)` second. After a
     normal identity miss, an exact URL linked by a source-less manual
     import is adopted instead of creating a second offer; the sighting
     then records the scanning source on that same provenance row. The
     incomplete-item path applies the same rule, so it refreshes the
     existing offer instead of inserting a second incomplete row. An item
     without a URL has no provenance identity and is skipped. The
     pipeline recomputes usability from the fields rather than trusting
     the adapter hint: a missing company or title (or both) stores an
     **incomplete offer** instead of skipping the item. The incomplete
     row keeps the known company, its URL/provenance and any snapshot,
     and stores the values the source reported as JSON in
     `incomplete_raw`; `incomplete_reason` records what is missing and
     `Result.Incomplete` is incremented. A rescan of the same identity
     only refreshes `last_seen_at`/provenance.
   - for a usable item, company evidence is `RawOffer.CompanyKey`
     (adapter token) and/or `RawOffer.Company` → `config.company`;
     `ResolveCompany` tries the key, then the source alias, then the
     confirmed global alias, and creates a company only when none
     matches. The source name is not a company fallback. Insert the
     offer (+ snapshot with `origin = scan`). On a hit, update the title
     and a reported location, re-derive the remote policy when the
     location or description changed, apply the offer_state machine
     (DATA-MODEL.md), keep a new description as a snapshot, and
     never rewrite the company or canonical URL from the sighting.
     Classify only the remote policy fact from the location and
     description, store it with the other facts, and upsert provenance by
     `(source, external_uid)` first, then `(offer_id, url)`, with
     `last_seen_at = now`. Title and location affinity are not computed or
     stored during ingestion; they are read-time values. A
     repaired offer is identified by `incomplete_raw` still being set
     after `incomplete_reason` was cleared: scans then keep the user's
     company, title and location instead of the sighting's values.
   - `MarkDisappeared(source, now)` returns the offers it transitioned
     with their application state and `last_seen_at`. For each `applied`
     or `interview` offer, insert one `ghosted` event dated at the offer's
     last-seen time (not the scan time), set `negative`, and record a
     `state_changes` row with `source = scan` and that same effective time
     in the same transaction; other states are left untouched. The
     `offer_state != 'disappeared'` predicate makes this idempotent, and
     no backfill runs for offers that disappeared before this behavior
     existed.
   - `last_scan_status = ok`, `last_scan_at = now`; commit.
5. A failure inside the transaction rolls back and marks the source `error`.

Incomplete offers are stored, not displayed: the offers list, dashboard
and search exclude `incomplete_reason IS NOT NULL` by default
(`OfferQuery.IncompleteOnly` lists them for the repair view), and the CLI
`list` hides them. `POST /api/offers/:id/repair` assigns a company and
title, re-derives the remote policy, and clears `incomplete_reason` while
keeping `incomplete_raw` as the repair marker.

## Re-attribution (`jobwatch reattribute`)

`scan.ReattributeSource` re-fetches one source and corrects offers whose
company or title predates an adapter change. It reads the stored
provenance rows for the source with a non-empty uid, matches the
adapter's current `RawOffer` by `(source, uid)`, and for each match:

- resolves the target company with the scan order (attested key, source
  alias, confirmed global alias, create);
- writes only `company_id`, `title`/`title_normalized` and `updated_at`,
  then re-derives the offer's remote policy;
- leaves events, notes, snapshots, `application_state`, `offer_state`,
  `last_seen_at` and provenance untouched.

It skips user-repaired offers (`incomplete_raw` non-null), offers with
no current uid match, and adapter items that are still incomplete. The
pass is idempotent: a second run with the same source output changes
nothing. Per source it reports fetched, re-attributed, unchanged and
skipped counts plus the companies left without offers; an emptied
company stays visible for the user to delete. `ReattributeAll` loops the
enabled sources; the CLI adds `--all` and `--source <id>`.

## Classification (`internal/classify`)

The classifier is deterministic and pure. It holds no term tables and has
no I/O: title term weights are user preferences stored in
`search_profile_terms`, place values in `search_profile_places`, and the
caller passes a `model.SearchProfile` plus the loaded `places.Vocabulary`.
The same facts, profile and vocabulary always produce the same result.
Nothing is scored by an LLM or in the background.

The model separates three things:

- **Facts** on `job_offers`: title, location, description and
  `remote_policy`.
- **Preferences** in a search profile: weighted title terms, absolute
  employment-fit place values, a 3/5 bucket display scale and the accepted
  remote policies. Legacy location and description term
  rows stay in the database but are not loaded or scored.
- **Scores** computed at read time: title affinity, location affinity and
  remote policy acceptance. No affinity score is written to an offer.

`classify.Score(title, location, description, profile, vocabulary)`
returns the three signals:

- **Title affinity** (`ScoreTitle`): the offer title is normalized with
  `model.NormalizeTitle`, each `title` term of the profile is matched as a
  whole-token phrase, and the matching weights are added and clamped to
  0–100. Negative terms therefore lower the score and can bury an
  otherwise good title, while neutral terms (weight 0) only appear in the
  reasons.
- **Location affinity** (`ScoreLocation`): the location is split into
  top-level alternatives (`;`, `·`, `|`, `/`, parentheses; a comma and
  `" - "` stay inside an alternative). Each alternative is resolved to one
  place with the shared vocabulary: the deepest ancestor-related match
  wins, otherwise the longest alias span. Every alternative uses that
  place's single employment-fit value; the offer's remote policy never
  changes the value, because policy is a separate acceptance gate. Values
  are nearest-ancestor absolute values, never sums. The highest
  alternative wins and the score is clamped to 0–100. Description
  geography is scored only when the location resolves no place; it splits
  on commas and `" - "` in addition to the hard separators, because prose
  separates place mentions with commas. It runs through the same place
  model, never changes a place value or the remote policy, and sets the
  reason `source` to `description`.
- **Remote policy** (`DeriveRemotePolicy`): a fixed phrase detector runs
  on each location alternative independently and on the description as
  one text. When alternatives disagree, the most permissive policy wins
  (`remote` > `hybrid` > `onsite` > `unknown`); remote in one alternative
  and onsite in another do not combine into hybrid. The user cannot edit
  the phrase lists. `RemoteAccepted` is a profile membership check on the
  derived policy: remote is a fact plus a checkbox preference, never a
  weighted score.

Location reasons carry the winning alternative, the resolved place, its
value and that alternative's policy, plus every resolved alternative and
the unmapped alternatives. Title reasons carry the
matched term, weight and bucket. The API serializes them; the SPA only
displays them.

The removed pieces: the Go title/location/description term tables, the
policy points and caps on the location score, the stored `title_confidence`
/ `location_confidence` / `match_reasons_json` writes, and the
`jobwatch reclassify` command. A profile edit changes the next read with
no reclassification pass; stored `remote_policy` facts are re-derived by
the later explicit command.

## Search profiles

User preferences are stored in three additive tables (migration 0015),
separate from the offer facts in `job_offers`:

| Table | Columns | Relationship |
|---|---|---|
| `search_profiles` | `id`, `name`, `title_label`, `location_label`, `bucket_scale`, `is_default`, `created_at`, `updated_at` | root |
| `places` | `id`, `parent_id`, `name`, `kind`, `sort_order` | shared single-parent vocabulary, one globe root |
| `place_aliases` | `id`, `place_id`, `alias`, `alias_normalized` | `place_id → places` ON DELETE CASCADE; one owner per normalized alias |
| `search_profile_terms` | `id`, `profile_id`, `affinity` (`title`/`location`/`description`), `bucket`, `term`, `weight`, `sort_order` | `profile_id → search_profiles` ON DELETE CASCADE; only `title` rows are loaded or written |
| `search_profile_places` | `profile_id`, `place_id`, `value` | both columns cascade; one absolute employment-fit value per profile and place |
| `search_profile_remote` | `profile_id`, `policy`, `accepted` | `profile_id → search_profiles` ON DELETE CASCADE |

A partial unique index enforces at most one `is_default = 1` profile;
`search_profile_terms` is unique on `(profile_id, affinity, term)`,
`place_aliases` is unique on `alias_normalized` and
`search_profile_places` is keyed on `(profile_id, place_id)`.
Migration 0015 seeds one default profile, name `Default`, five-bucket
scale, with the former classifier term tables; migration 0024 seeds the
place graph and migration 0025 reseeds the default profile with the
13-value fit ladder. Legacy `location` and
`description` term rows stay in the database for rollback and are never
loaded, written or scored; their tabs are replaced by the Places editor.
The `bucket` column is a display label (three- or five-bucket scale); the
scorer adds `weight`.

The legacy `job_offers.title_confidence`, `location_confidence` and
`match_reasons_json` columns are deprecated and unused from 0015 on: the
schema keeps them for rollback, no code path reads or writes them, and no
API response exposes them. `internal/db/search_profiles.go` provides the
default-profile lookup, list, get and the transactional replace used by
the API; validation lives in `model.SearchProfile.Validate` so the API
and the database reject the same input.

## Manual import and URL metadata (`scan.Import`, `importmeta`)

Input: `{company?, title?, location?, url?, description?}`. When a URL is
present and company or title is missing, `importmeta.Extract` fetches the
page through the same polite client (robots.txt, rate limit, UA, timeout)
and reads JSON-LD `JobPosting`, Open Graph/meta tags and the page title.
Explicit fields win; the canonical JSON-LD URL is used only when the
input has no URL. A complete result runs the same sighting logic
(including classification) in one transaction with `source_id = NULL`;
a URL already linked to an offer attaches the import to that offer, while
a new URL creates a new offer even when the company and title match
another one (title and company are attributes, not identity). A manual
import does not rewrite the title or location of an offer it attaches to.
If metadata is incomplete the API returns `422` with the extracted fields
for the UI's manual fallback; the CLI asks for `--company`/`--title` or
`--no-fetch`. Import never scans a source.

## PDF metadata (`internal/pdfmeta`)

`pdfmeta.Extract(data)` runs at upload and returns a
`model.PDFMetadata`; it has no error return, so malformed input yields an
empty result instead of failing the request. It reads the `%PDF-x.y`
header, scans the information dictionary for `/Title`, `/Author`,
`/Producer`, `/CreationDate` and `/ModDate`, decodes literal and hex
strings (including UTF-16BE/LE BOMs and PDF escapes), converts
`D:YYYYMMDDHHmmSS±hh'mm'` dates to RFC3339 UTC, and counts `/Type /Page`
objects for the page count. Indirect `/Info` values (`/Title 12 0 R`) are
resolved one level deep. A missing value stays nil and the page count is
0 when no page object is visible; metadata inside a compressed object
stream is therefore reported as unknown rather than guessed. The package
depends only on the standard library and `internal/model` and makes no
network or filesystem call.

## REST API (`internal/api`)

`api.Server{DB, Version, AllowedHosts, Fetcher, Now}` mounts Go 1.22
`ServeMux` patterns under `/api/`. The fallback `/api/` pattern answers
unknown methods and paths with `404 not_found`. Bodies are decoded
strictly (unknown fields rejected, 1 MiB cap); responses use snake_case
DTOs defined in `internal/api/dto.go`, independent of the `model`
structs. Errors always use `{"error":{"code","message"}}`.

Before routing, `requestPolicy` enforces the local-request rules:

- `Host` must be an allowed local host: `localhost`, any name ending in
  `.localhost` (RFC 6761, resolved locally by browsers), a loopback IP
  (`127.0.0.0/8`, `::1`), or an entry in `Server.AllowedHosts`. `serve`
  fills that list from its bind address, from the machine's interface
  addresses and hostname when the bind is a wildcard, and from
  `--allow-host` values. Any port is accepted, and entries compare by
  host, case-insensitively, so the Vite proxy's `Host: localhost:5173`
  works. Anything else is `403 forbidden_host`, the message names the
  rejected host and the `--allow-host` flag, and no handler runs.
- A state-changing method (anything except GET, HEAD and OPTIONS) with a
  non-empty `Origin` must name an allowed host, compared without the
  port; a foreign origin is `403 forbidden_origin`. A request with no
  `Origin` (curl, CLI, tests) is accepted.
- `decodeJSON` requires `Content-Type: application/json` (parameters
  such as `charset` allowed) and answers `415 unsupported_media_type`
  before reading the body. The multipart attachment upload does not call
  `decodeJSON`, and handlers that take no JSON body
  (`POST /api/sources/{id}/scan`, all DELETE routes) never need a content
  type.

| Group | Routes |
|---|---|
| health | `GET /api/health` |
| sources | `GET/POST /api/sources`, `GET/PATCH/DELETE /api/sources/{id}`, `POST /api/sources/{id}/scan` |
| offers | `GET /api/offers`, `POST /api/offers/import`, `GET/PATCH /api/offers/{id}`, `POST /api/offers/{id}/attachments`, `DELETE /api/offers/{id}/attachments/{attachmentID}`, `GET /api/offers/{id}/attachments/{attachmentID}/file`, `GET/POST /api/offers/{id}/contacts`, `PATCH/DELETE /api/offers/{id}/contacts/{contactID}`, `GET /api/offers/{id}/snapshot-diff`, `POST /api/offers/{id}/merge`, `POST /api/offers/{id}/split` |
| documents | `GET /api/documents`, `GET /api/documents/{sha256}/file` |
| statistics | `GET /api/stats/journey` |
| events | `GET/POST /api/offers/{id}/events`, `PATCH/DELETE /api/offers/{id}/events/{eventID}` |
| notes | `GET/POST /api/notes`, `GET/PATCH/DELETE /api/notes/{id}` |
| companies | `GET/POST /api/companies`, `GET/PATCH/DELETE /api/companies/{id}`, `POST /api/companies/{id}/merge` |

`POST /api/sources/{id}/scan` builds a `scan.Scanner` from the server's
fetcher and runs one source synchronously, returning the `scan.Result`
plus the refreshed source row. A fetch failure is part of the summary
(HTTP 200) and is recorded in `last_scan_status`; an unimplemented
adapter is reported as `skipped` without touching the status. The
default fetcher is one `sources.Registry` with one shared
`sources.Client`, created lazily per server so the robots cache and
per-host rate limiter survive across requests. The same client is used
for import URL metadata, so a user-triggered import also honors
robots.txt and the per-host interval.

Offer listing is `db.QueryOffers`: a shared WHERE builder for the count
and page queries, per-term substring conditions, enum lists, score minima,
`has_application`, company filter, the supported sort orders (`last_seen`,
`first_seen`, `recent_event`, `title`, `company`, `location`, `saved`,
`title_affinity`, `location_affinity`), `limit`/`offset`. Search splits `q`
on whitespace and requires every term (AND, any order). Alphanumeric terms
match `instr(title_normalized, ...)`, so case and diacritics are folded;
punctuation-bearing terms match `instr(lower(title), lower(...))` literally.
`SearchIn = all` also matches `instr(lower(raw_text), lower(...))`, which is
literal and does not fold diacritics. There is no FTS5 index and no
invalid-query path. The visibility filter
(`HideDefault`, `HideInclude`, `HideOnly`) is applied in SQL; only the
offers list uses the default exclusion. The company endpoint opts into
`HideInclude`, and the dashboard Applications/Saved requests, incomplete
page and count, and merge-candidate picker pass `include_hidden=true`, so
hidden offers stay visible outside discovery.
`recent_event` sorts by `MAX(events.occurred_at)` with `updated_at` as
fallback. Detail responses join provenance with source names, events,
application-state history, offer notes, the snapshot version history
(metadata only), the latest snapshot, the snapshot count and a line diff
between the two latest snapshots (`snapshot_diff`) when two exist.
`GET /api/offers/{id}/state-changes` returns the same history alone.
`?snapshot_id=N` adds the full text of that version;
`GET /api/offers/{id}/snapshot-diff?from=N&to=M` reuses `internal/diff`
for any two versions (ordered older → newer).
`PATCH /api/offers/{id}` applies application/offer state, location and
description changes in one transaction; setting `application_state =
saved` records `saved_at` and any other state clears it. A changed
application state also writes a `state_changes` row and moves
`state_changed_at`; an unchanged state writes no history. A description
edit recomputes `text_hash`
and appends a snapshot with `origin = manual`. Scan and manual-import snapshots use
`origin = scan`. Event types are validated in Go; `message_received`
replaced `reply_received` (migration 0006) and `message_sent` was added.

Creating an event applies its application-state transition atomically with
the insert (`cv_sent`, `rejected`, `ghosted`, `interview`; see
`DATA-MODEL.md#application_state`), writes a linked `state_changes` row
whose effective time is the event occurrence (clamped to the recording
time when the event is dated in the future) and recorded time is now,
and returns `application_state` and `state_changed`; event edits and
deletions never recompute the state or rewrite history (see `API.md`). The scan summary includes a `ghosted` count: a scan that
transitions an `applied` or `interview` offer to `disappeared` inserts one
`ghosted` event and sets `negative` in the same transaction, and the count
is always a subset of `disappeared`.

### Offer documents (`internal/api`, `internal/db`, `internal/pdfmeta`)

`POST /api/offers/{id}/attachments` reads a multipart body through
`http.MaxBytesReader` with a 2 MiB file cap plus a small multipart
allowance, sniffs the `%PDF-` header, requires `kind` to be `cv`,
`cover_letter` or `other`, and reduces the client filename to its basename.
The JSON endpoints keep their 1 MiB cap; uploads have their own route and
limit. `db.AttachOfferDocument` computes the SHA-256 server-side, inserts
the blob with `ON CONFLICT DO NOTHING` and then the attachment row in one
transaction, so identical bytes are stored once and the first upload time
survives reuse. `pdfmeta.Extract` fills the nullable metadata columns; no
parse failure can reject the upload. A duplicate `(offer, blob_sha256)` is
`409 already_attached`.

`GET /api/offers/{id}` embeds the attachment list joined with the blob
metadata (never the bytes). Downloads come from the offer-scoped alias or
`GET /api/documents/{sha256}/file` and always stream with
`Content-Disposition: attachment`, the PDF media type and `nosniff`.
`DELETE` removes the attachment and then the blob only when no other row
references it. `GET /api/documents` is a read-only aggregate over the same
two tables, one entry per referenced blob with the offers that use it.
Offer merge moves attachment rows to the kept offer, collapses a file both
offers already referenced, and leaves every blob that still has a
reference in place.

### Offer contacts (`internal/api`, `internal/db`)

`GET /api/offers/{id}` embeds `db.ListOfferContacts`, so the offer page
needs no extra round trip. Writes use the nested
`POST/PATCH/DELETE /api/offers/{id}/contacts[/{contactID}]` routes,
mirroring attachments. Every write re-reads the stored row and returns it;
an edit keeps `created_at`, so the list order (`created_at, id`) is stable.

`normalizeContactLink` parses the value with `net/url`, requires an
absolute URI and accepts only the `http`, `https`, `mailto` and `tel`
schemes; anything else (including `javascript:`, `data:`, relative and
malformed values) is `400 validation_failed`. A stored link is only ever
rendered, never fetched or previewed. The name is required and trimmed;
optional role and link are stored as NULL when blank.

Offer merge moves `offer_contacts` rows to the kept offer in the merge
transaction, without de-duplicating: two rows for the same name are
allowed, because guessing identity from a name is unreliable. A split
creates no contacts on the new offer and leaves the original's list
untouched. Deleting the absorbed offer row cascades to any contact still
pointing at it, which is a safety net after the rows have moved.

## Application state history and age rules (`internal/db`, `internal/model`)

One unexported `recordStateChange` helper writes both a `state_changes`
row and `job_offers.state_changed_at` inside the caller's transaction.
Manual PATCHes, event transitions, scan ghosting and an adopted merge
state use it (or the same column update), and a `from == to` write records
nothing. This is the only writer of the stage-entry time, so history and
the denormalized column cannot drift. The history is append-only and
independent of events: deleting the causing event clears `event_id` but
keeps the row.

On the first open after migration 0020, `BackfillStateHistory` runs in one
transaction when `state_changes` is empty. It replays `cv_sent`,
`rejected` and `ghosted` per offer with `model.NextApplicationState`,
starting from `saved` for a saved offer with `saved_at` and otherwise from
`none`. Event rows use the event time. A stored state the events do not
explain gets one `migration` row at the offer's last update time, never a
fabricated transition time. `state_changed_at` follows the last derived
row, `saved_at` for an untouched saved offer, or stays NULL. A second open
sees history and adds nothing.

`application_age_rules` stores one rule per state with a `state` or
`activity` clock and warn/stale day thresholds (zero disables a level).
`model.ComputeStaleness` applies the rule at read time with 24-hour day
arithmetic: the state clock anchors on `state_changed_at`, the activity
clock on the later of that and the last event; terminal states and
disabled rules report `ok`. The offers list loads the rules once per
request and computes each row; the detail and single-offer responses use
the same helper.

### Application journey projection (`internal/db`, `internal/api`)

`GET /api/stats/journey?from=&to=` returns the application cohort and each
offer's ordered milestones. Nothing is stored: `db.LoadJourneyCohort`
picks complete offers with application evidence — a `state_changes.to_state`
in the applied-or-later set, or a `cv_sent`/`interview`/`offer`/`rejected`/
`ghosted` event — and loads their events and state history in two grouped
queries. Hidden offers stay in; incomplete offers are excluded.

`db.BuildJourney` visits the rows by `(occurred_at, id)` and maps them to
milestones: stages from `state_changes`, `cv_sent` → `applied`, `offer` →
`offer`, `rejected`/`ghosted` → `negative`, `interview` events → round `k`,
and contact events ignored. The state chain, not the clock, decides which
transitions connect: the entrance is the origin state of the earliest
transition (any of the eight states, `none` with no history), and a
transition is accepted only when its `from_state` equals the stage the
journey currently holds; out-of-order rows are skipped. That keeps a
`cv_sent` backdated before the save that recorded it from ending the
journey on `saved`. A transition into `interview` supplies round `k` only
when no event defines that episode, so a hand-set interview is round 1 and
reopening continues the count. Adjacent repeats collapse. A journey with no
`applied` milestone and a `message_received` before its first application
milestone is prefixed with `inbound` instead of its origin entrance. `from`
keeps only offers whose first application
milestone is on or after the start of that local day, and `to` caps
milestones at the end of its local day. Round numbers are assigned before
the cap, so a range can show round 3 without round 2. A malformed date or
`from > to` is `400 validation_failed`. The projection is pure and writes
nothing.

## Offer merge and split (`internal/db`)

An explicit offer merge (`POST /api/offers/{id}/merge`) moves every
provenance row, event, offer note, snapshot, attachment, contact and
state-history row of
the absorbed offer to the target, keeps the earliest `first_seen_at` and
latest `last_seen_at`,
adopts the source application state when the target is still `none`,
promotes a `saved` target to a real application carried by the absorbed
offer, keeps `saved_at` consistent with the resulting state, adopts the
absorbed `state_changed_at` when the state is adopted, and keeps
the offer active if either side was active; only two disappeared
offers stay disappeared. No synthetic merge history row is added: the
moved rows explain how the adopted state was reached. Duplicate provenance URLs are
collapsed into one row with the earliest first-seen and latest last-seen;
the absorbed duplicate row is deleted before the kept row's source/uid is
rewritten, so a manual-import/scanned pair cannot trip the partial unique
index. The absorbed offer row is then deleted after all children have
moved; nothing is lost. Only the UI's explicit merge action calls this.

Offer detail also returns `possible_duplicates`: other complete offers in
the same company with the same normalized title, each with its source
names. This is a read-only identity exception (same company and title,
different provenance), not an automatic merge. The offer page shows the
candidates and marks them in the existing merge picker; the merge
endpoint is unchanged and still requires confirmation.

A split (`POST /api/offers/{id}/split`) takes the selected provenance
rows and creates a second offer in the same company, with an optional
title/location override. Events, notes, snapshots and contacts stay on the
original because they belong to the tracked application. At least one link
must remain on the original. The new offer gets a base fingerprint; a
company+title+location match with another offer is allowed because
identity is provenance, not the fingerprint.

## Company matching, rename and merge (`internal/db`)

`model.SimilarCompanyNames` is a conservative pure function used for
the UI's "possible duplicate" prompt: token containment (`qonto` /
`qonto france`, at most two extra tokens) or edit distance ≤ 2 on names
of 5+ characters with ≤ 20% changes. Scores below
`model.MinCompanyCandidateScore` (60) are dropped. Nothing merges
automatically.

`db.ResolveCompany` takes `{Key, Name, SourceID}`. It tries the
namespaced adapter key, then the name alias for that source, then the
confirmed global alias, and creates a company only when none matches.
A name-only claim is recorded for its source, so the same name from two
sources creates two companies until the user merges them; the source
name is never used as a fallback. A new company gets a source alias
(or a global alias for a manual import), and a key/alias that resolves
an existing company is linked to it.

`db.MergeCompanies` moves offers, company notes, keys and aliases to the
target, records the absorbed display name as a confirmed global alias,
copies the website when the target has none, and deletes the emptied
company. A key or alias the target already holds is kept once. Rename
changes `name`/`name_normalized` and records both the old and new name
as global aliases. Neither operation rewrites offer fingerprints: names
are attributes and identity is provenance. Deleting a company is
refused while it owns offers; deleting a source detaches its provenance
rows (`source_id` becomes NULL) instead of deleting offers.

## Web UI (`web/`)

React 19 + TypeScript built by Vite. Source in `web/src`:

| Path | Content |
|---|---|
| `App.tsx` | application shell wiring, document title for list routes, source loading, sequential scan helpers (single source and batch), auto-dismissing toast stack with an optional inline action (Undo), routing, connection banner |
| `health.ts` | `useConnectionIssue` probes `GET /api/health` on start, on `pageshow` and when the tab becomes visible; `connectionMessage` turns a refused host into the address to open plus the `--allow-host` hint, and any other failure into a "not responding" notice |
| `components/Shell.tsx` | persistent full-width header (brand mark and right-aligned controls: a source-repository icon link and the theme control) plus left sidebar navigation in a full-height column with a sticky inner nav; every entry shows a decorative icon beside its label, maps the current route to the active section, and renders the Incomplete pending count |
| `brand.ts`, `components/BrandMark.tsx` | shared radar-mark geometry; the header mark follows the active palette through CSS variables |
| `title.ts` | route labels and `useDocumentTitle`; detail pages own their entity title |
| `favicon.ts` | runtime SVG favicon with the application-state badges, plus the link writer and `useOfferFavicon` |
| `router.ts` | hash routing (`#/`, `#/offers`, `#/incomplete`, `#/sources`, `#/documents`, `#/interview-prep`, `#/journey`, `#/settings`, `#/offers/:id`, `#/companies/:id`) plus helpers to read and `replaceState` the current route's query string. `useRoute` re-reads the hash when it subscribes and on `pageshow`, so a change that lands during startup or a back/forward-cache restore is applied without another click; a query rewrite alone does not remount the page |
| `api.ts` | typed fetch wrapper and API error mapping |
| `pages/Dashboard.tsx` | Applications section (`has_application`, `sort=recent_event`) with one default-off `Hide closed applications` toggle (`closed=1`; sends the explicit non-negative state set when on) whose label reports the closed/total count from two `limit=1` count-only requests, a staleness badge and an interview tally badge per row, a Refresh button that fans out over the enabled sources behind the visible applications, and a Saved section (`application_state=saved`, `sort=saved`) with no filter |
| `pages/OffersPage.tsx` | full offers table: one compact toolbar with a search input (leading icon, inline clear button, visually hidden label), an inline "Include descriptions" checkbox, a compact company combobox, a `Filters (N)` toggle, a text `Reset filters` action and the columns icon at the far right, a collapsed advanced panel grouped as Status (application, offer, hidden), Remote (policy, acceptance) and Affinity (minimum title/location), removable active-filter chips derived from the view, row hide with optimistic removal and toast Undo, header-click server sorting (including `title_affinity`/`location_affinity`), per-page selector and pagination, and a header "Add offer" button that opens the manual import dialog (URL fetch-and-prefill plus manual fields). There is no Sort select: the column headers are the only sort control, and `Reset filters` keeps the sort |
| `pages/IncompletePage.tsx` | incomplete offers with the count, the source-reported company/title/location, the reason and source link; a repair modal reuses the manual import layout and company combobox and calls `POST /api/offers/:id/repair` |
| `pages/SourcesPage.tsx` | source list with enabled/type/status/name filters, URL-restored client sorting and pagination, column picker, row selection with bulk refresh/delete, right-aligned enable switch, icon row actions, a company line showing declared → resolved → "unattributed", header Refresh all, and an add/edit modal with type-dependent config fields (personio/workable/rss/html included), a source-name company suggestion for single-employer types, an aggregator-optional label, a non-blocking missing-company warning, and explanatory notes on seeded sources |
| `layout/offerTemplate.ts` | page layout template model: the ordered `OFFER_SECTION_REGISTRY` (id, label, default span/collapse/visibility), `defaultOfferTemplate`, `parseOfferTemplate` validation (shape, version, allowed spans), `mergeOfferTemplate` (known sections keep their settings, missing sections append with defaults, unknown ids drop), `readOfferTemplate`/`writeOfferTemplate` under `jobwatch.offerPage.template` with malformed/unavailable-storage fallback, and the pure `moveSection` reorder helper |
| `pages/OfferPage.tsx` | orchestrator of the offer detail: loads the detail, owns every editor/dialog/form state and passes data and callbacks to the section components in `pages/offer/`. It composes a full-width identity header (editable states/location, title, title/location affinity badges with grouped reasons, remote policy and staleness badges in one wrapping row, location/remote/first-seen/version metadata on a secondary line, hide/unhide action with toast Undo, a hidden marker, merge/split actions), a collapsed description panel directly below it (version count, last update and one-line preview in the summary; version navigation, on-demand diff and Add/Edit manual save through the shared Edit/View editor inside), a collapsed Links & duplicates panel (provenance cards, duplicate suggestions dismissed per candidate or all at once into `localStorage`, split controls, and a merge picker that marks candidates with their sources and preselects the first), then the timeline with backdating, inline event editing and message event labels, a second compact state-history timeline (from → to pills, source, effective/recorded date, previous-stage duration, current-stage age), notes with event pin, bidirectional note↔event cues (pinned-note badge scrolls to and highlights the event; an event's note-count marker expands its pinned notes inline), a collapsed documents panel (file count in the summary) that lists each attached PDF with kind, size, pages and the three labelled dates, filters the list by kind when more than one kind is attached, downloads a file, detaches it after confirmation, and reveals a one-row upload control (kind select, styled picker that becomes a removable filename chip, upload disabled until a file is chosen) through `+ Add another` or by default when the offer has no document, and a contacts panel that lists each person with role and a safe link, adds a contact, edits it inline and deletes it after confirmation. The sections sit on a 12-column `.section-grid`: the page reads the saved Offer page template from `layout/offerTemplate.ts`, keeps the identity header first, and maps each visible template section to its component in the stored order with its span, initial collapse and visibility; every section stacks at 900px and collapse/visibility continue to apply. The location badge tooltip groups reasons by alternative, marks the winner with its value and policy, lists unmapped text and names whether the score came from the location or the description fallback |
| `pages/offer/` | presentational sections of the offer detail, each a plain props-in component with an `id` matching the layout registry and a `collapsed` initial state: `OfferHeader` (identity, state form, header actions), `OfferDescription` (`description`), `OfferLinks` (`links`, provenance, duplicate suggestions and split controls), `OfferTimeline` (`timeline`), `OfferStateHistory` (`state-history`), `OfferNotes` (`notes`), `OfferContacts` (`contacts`), `OfferDocuments` (`documents`, a collapsed panel with the file count in the summary); `ClampedText` renders a four-line note preview with a measured `Show more`/`Show less` toggle (character-count fallback when no layout is available); `utils.ts` holds the shared hostname/source-summary helpers and the per-offer duplicate dismissal storage |
| `pages/DocumentsPage.tsx` | read-only Documents aggregate: one card per stored file with its intrinsic PDF metadata, first upload time, download link and every referencing offer (title link, company, kind, attach time); kind filters count distinct files by the kinds their references carry, so a file used with two kinds appears under both; no upload, rename or delete action |
| `pages/JourneyPage.tsx` | the Your journey page: range control (`from`, `to`, explicit All), explanatory note while a start date narrows the cohort, the cohort count, the empty state and URL persistence of `from`/`to` only (a stale `view` parameter is dropped, not redirected); owns the shared day cursor (`day`, `playing`, `speed`) with play/pause/replay, a scrubber, 1×/2×/4× speeds, a polite date announcement, no autoplay, and a stopped clock on a range change; the story is its only view |
| `pages/journey/` | the journey projection and its one view: `story.ts` derives each application's applied date, inbound entrance, ordered rounds, terminal outcome (from the last milestone's `cause`), first stop and last stage reached, and silent days against the range end, then lays out the fixed node-and-link story (a cohort node, one stage node per column with the outcome nodes of the previous stage below it, one contiguous bundle per link, the global ribbon order, fixed coordinates and the `revealSegments` playback prefix); `clock.ts` adds/diffs local calendar days and builds the inclusive end-of-day cursor; `JourneyStory.tsx` renders the SVG story (stage headers, node bars with a solid cap on a sink, outcome labels, the totals gutter, the today rule, one stroked ribbon per application from the cohort to its outcome, a 12px transparent hit stroke, the link reveal, hover/keyboard focus with a polite detail panel and a visually hidden summary) |
| `components/icons.tsx` | dependency-free inline SVG event-type, action, sidebar-section and theme icons (system, light, dark) |
| `pages/CompanyPage.tsx` | one two-column header block: company identity (including its attested keys), actions and possible-duplicate banner on the left, company notes (list, new-note form, add/delete) on the right; a separate offers panel below with URL-restored substring search, server-side sorting, per-page selector and pagination. The grid collapses at 900px (same breakpoint as `.detail-columns`) |
| `pages/SettingsPage.tsx` | edits the default search profile in six tabs (Profile, Title terms, Places, Remote, Tracking, Layout) with one shared form state and one Save, plus a Tracking tab with its own Save for per-state age clocks and warning/stale thresholds (client-side non-negative/integer/warn≤stale validation) and a Layout tab that edits the Offer page template (drag or Move up/down, width span, collapse and visibility, immediate `localStorage` persistence, Reset to default with confirmation); the active tab lives in `tab=<id>` in the hash query and the old `location`/`description` ids open Places. Name/labels and the 3/5 bucket scale are on Profile, title terms on Title terms (bucket plus numeric weight), the shared place tree on Places with one `fit` value column, inherited values shown muted with their ancestor, explicit values editable and clearable through icon buttons, add/rename/delete controls and per-place alias editing (aliases save immediately), a confirmation for leaf deletes and a children refusal, a caret that collapses a subtree and persists the collapsed ids in `localStorage`, an `Add under` menu limited to parents whose kind accepts a child, a non-blocking hint when a child is weaker than its parent, and the plain-language explanation of employment fit, inheritance, deeper-is-stronger, the affinity-only effect and the eligibility caveat; remote policy checkboxes on Remote, and the eight age rules on Tracking. Validation switches to the first offending tab and marks every invalid tab. It is a display/edit layer: the API computes affinity and staleness |
| `pages/InterviewPrepPage.tsx` | personal interview FAQ grouped into category sections, with an empty-answer cue, native HTML5 drag-and-drop for entries and sections (persisting `display_order`/`category` through PATCH; section order in `localStorage`), per-entry Edit/Delete, and an Add/Edit modal with a category dropdown and the shared Edit/View answer editor |
| `components/Markdown.tsx` | deliberately small markdown renderer for interview answers: headings, bold, italic, inline code, fenced code blocks and lists, emitted as React elements (never HTML) |
| `components/ConfirmDialog.tsx` | shared confirmation dialog used for every destructive action (delete source(s)/event/note/company) |
| `components/Modal.tsx` | shared dialog shell (fixed backdrop, titled head, Escape/backdrop close, wide variant) used by the source add/edit form, the offer import dialog and the incomplete repair dialog |
| `components/OfferTable.tsx` | reusable offers table with optional/selectable columns, optional company/application columns, title/location affinity score badges, a remote policy badge with its profile acceptance, a staleness badge and an interview tally badge next to the application pill, and clickable sortable headers driven by the caller's server sort key |
| `components/InterviewCountBadge.tsx` | monospace tally bars (`I`, `II`, `III`, …), one per interview event, with a tooltip listing the interview dates oldest first and a count-based accessible label; renders nothing outside the interview state or at zero |
| `components/StalenessBadge.tsx` | amber Warn / red Stale badge with a clock-aware tooltip ("Applied for 23 days", "No activity for 9 days"); renders nothing for ok |
| `components/TableControls.tsx` | shared column picker with localStorage persistence of hidden columns, `SortHeader`, per-page selector, debounced-value hook and sort toggle helper |
| `components/CompanyCombobox.tsx` | searchable client-side company selector for the offers filter; keeps the `company_id` parameter unchanged |
| `components/EditViewEditor.tsx` | shared Edit/View tabbed editor (textarea plus caller-rendered view), used by interview answers and offer descriptions |

The shell (`components/Shell.tsx`) renders a full-width header with the
brand and right-aligned controls, plus a 220px left sidebar. The controls
hold a source-repository icon link (`GithubIcon` in
`components/icons.tsx`) next to the theme control; the link is labelled
"View source on GitHub" and opens the repository in a new tab with
`rel="noreferrer"`. The sidebar
column paints the full page height; its inner nav is sticky under the
header and scrolls on its own when the viewport is short. Offer and
company detail routes highlight Offers, the Documents route highlights
Documents, and the journey route highlights Your journey. Every entry
renders a `NavIcon` beside its label; the icon is `aria-hidden`, the link's
accessible name is the label, and the Incomplete count stays a description
so it does not change that name. At `max-width: 900px` the sidebar
becomes a horizontal scrollable nav row below the header while the header
controls stay visible. `App.tsx` keeps data and scan state and passes the
current route and incomplete count to the shell.

One shell-level banner reports a shared API failure so the app does not
look broken panel by panel: `useConnectionIssue` (`health.ts`) probes
`GET /api/health` when the shell starts, when `pageshow` fires and when the
document becomes visible again. A `403 forbidden_host` renders the address
to open (`http://127.0.0.1:8080` or the one `serve` printed) and the
`--allow-host` flag for the current host; any other failure renders a "not
responding" notice. A later successful probe removes the banner without a
reload. Per-page error boxes and toasts are unchanged.

The header theme control (`components/ThemeControl.tsx`, state in
`theme.ts`) is a single icon button that cycles System → Light → Dark;
its tooltip and accessible label name the current mode and the next one.
The choice is stored in `localStorage` under `jobwatch.theme`;
`index.html` applies it in a pre-paint inline script that sets
`data-theme` and `color-scheme`, so a reload never flashes the other
palette. System is the default and follows `prefers-color-scheme`.

Browser identity has one owner per surface. `title.ts` maps every list
route to `<label> — JobWatch` and `App.tsx` applies it; `OfferPage` and
`CompanyPage` own their detail titles (`<offer title> — <company> ·
JobWatch` and `<company> — JobWatch`) and show `Offer — JobWatch` /
`Company — JobWatch` until the entity loads. The application state never
appears in the title. `favicon.ts` builds a data-URI SVG from the shared
radar mark (`brand.ts`) plus the open offer's application-state badge;
only `OfferPage` writes it, and its effect cleanup restores
`public/favicon.svg` on unmount or state change. That static file is the
no-JS default and is copied into `dist/` by Vite, so the embedded SPA
serves it at `/favicon.svg`.

The Settings page (`#/settings`) edits the default profile through
`GET`/`PUT /api/search-profiles` and `GET /api/places`. The editor is
split into Profile, Title terms, Places, Remote, Tracking and Layout tabs
while keeping one profile form state and one Save; switching tabs
preserves unsaved edits and the active tab is stored as `tab=<id>` in the
hash query. Choosing a bucket sets a default numeric weight and the
number stays editable; switching the bucket scale maps existing buckets
(strong/mild positives collapse to `positive`, strong/mild negatives to
`negative`). The Places tab renders the shared hierarchy as a tree with
one `fit` value column: an inherited value is shown muted with its
ancestor, explicit values are editable and clearable, and a child weaker
than its parent gets a non-blocking hint. Its explanation states that a
value measures employment fit, that a higher value is a more plausible
employer base, why deeper is stronger, how inheritance works, that values
affect location affinity only and never the detected remote policy, that
unmapped text scores nothing, and that the value does not verify work
authorization or in-country-only hiring. The old Location terms and
Description tabs are gone; `tab=location` and `tab=description` open
Places. Client validation switches to the first offending tab and marks
every tab that has an error; a server validation message is mapped to its
tab, including place errors to Places.
Saving a profile does not rewrite offers: the SPA reloads affinities from
the API, which computes them from the current profile.

The dashboard (`#/`) contains only Applications and Saved. The full
filtered/paginated offers table and the manual import dialog live on
`#/offers`; the Saved section's "Show all" link opens
`#/offers?application_state=saved&sort=saved`. The Offers header "Add offer" button opens the
import form in the shared `Modal`. A successful import closes the
dialog, toasts the offer id, refreshes the app data and navigates to the
new or matched `#/offers/:id` detail page, so the id is always
reachable. A `422 metadata_*` response keeps the dialog open and
prefills the extracted fields for manual entry. Saving is the `saved`
application state: `saved_at` is set exactly when the state is `saved`
and cleared otherwise, and a saved offer is not an application.

The Incomplete page (`#/incomplete`) lists the offers a source could not
normalize (`GET /api/offers?incomplete=true`) with the item count, the
reported values, the reason and the source link. Its Repair dialog
reuses the import form layout and the company combobox, calls
`POST /api/offers/:id/repair`, and refreshes the list and the navigation
count. Incomplete offers are absent from the Offers table, dashboard and
search until repaired.

The Offers and Sources tables share `components/TableControls.tsx`.
Column pickers persist the hidden column ids (`offers.columns`,
`sources.columns`) rather than the visible set, so an unknown saved name
is ignored and a column added later is visible by default; the last
visible column cannot be hidden. Header clicks toggle ascending and
descending order. On Offers and the company page the sort is server-side
(`GET /api/offers?sort=...&order=...`); on Sources it is a client-side
sort of the already loaded list. Search inputs are debounced by 300 ms
before they trigger a request or a URL rewrite. Active filters, sort,
order, page and `per_page` live in the hash-route query string and are
restored on load via `replaceState`, so the page state does not depend on
the URL parser in `App.tsx`.

The source row shows its company as declared `config.company`, else the
payload's `resolved_company` (the one company all its offers resolve to),
else the muted word "unattributed"; the source name is never presented as
the company. The company text is linked when it matches the local company
list (`GET /api/companies?limit=500`, exact normalized name). The list
handler fills `resolved_company` with one aggregate query over provenance,
offers and companies, so there is no per-source request; single-source
responses resolve it separately. Deleting sources (single or bulk) keeps
offers and provenance rows; the provenance URL and external UID are
untouched and `source_id` is detached by the existing delete endpoint.
Bulk refresh reuses `scanBatch` and runs one request at a time.

The company page (`#/companies/:id`) renders identity and notes in one
two-column header panel: company name/website/offer count/created time
and the attested keys, Edit and Delete company, and the
possible-duplicate banner on the left; the unchanged company-note list
and new-note form on the right. The
offers table remains a separate panel below. Both columns stack at
`max-width: 900px`, the breakpoint already used by `.detail-columns`.

The interview-prep page (`#/interview-prep`) is independent of offers and
companies. It groups the personal FAQ into one section per category
(alphabetically, uncategorized last) and shows a small amber "No answer"
badge on entries whose answer is empty. The question is the always-visible
header row with Edit and Delete actions; expanding it renders the stored
markdown answer. Entries and section headers use native HTML5 drag-and-drop
(no dependency). Dropping an entry assigns fresh `display_order` values in
the affected section(s) and PATCHes its `category` when it crosses
sections; dropping a section header reorders the presentation-only section
list, saved as a JSON category array in `localStorage` with a "Reset to
alphabetical" control. Add and Edit share one modal with a question input,
a category dropdown (existing names plus an inline "Add new category…"
input) and a single large answer area with an Edit/View toggle; View uses
the same markdown renderer. The renderer in `components/Markdown.tsx`
supports only headings, bold, italic, inline code, fenced code blocks and
lists, and returns React text nodes instead of HTML, so raw HTML in an
answer is shown literally and never executed. Delete goes through the
shared `ConfirmDialog`.

The journey page (`#/journey`) reads `GET /api/stats/journey` and keeps its
range in the hash query (`from`, `to`; All omits `from`). `pages/journey/story.ts`
turns the cohort's milestones into the story: a cohort node (`Applications`),
then one stage node per column (`Interview 1..N` up to the range's highest
round, `Offer`) with the outcome nodes that stopped at the previous stage
below it (`Accepted`, `Turned down`, `Waiting`, `Rejected`, `Ghosted`), one
ribbon per application and a fixed coordinate for every link. A journey's
terminal outcome comes from its last milestone: `accepted` and `turned_down`
close the story, a `negative` row is Ghosted when its `cause` is `ghosted` and
Rejected otherwise, and an application without a terminal milestone waits with
its silent days measured against the range end. Ribbons are ordered by outcome group, the deepest stage reached, first stop
and id; a node's links are stacked by the node they enter and leave, so every
bundle is contiguous and no link crosses another. A node's height is the
number of applications it holds, a link takes the colour of the node it
leaves (the cohort is the applied colour; a link into a sink takes the sink's
colour), the zero tail (`Offer`,
`Accepted`, `Turned down`) keeps a short dashed lane labelled 0, and the
gutter prints the cohort's outcome totals. `JourneyStory` draws the fixed layout as
inline SVG at its intrinsic size (one ribbon is one unit thick, and the panel
scrolls), prints every node's and total's count, and strokes each ribbon
segment with the `--journey-<state>` property it carries; interview rounds
share the interview property, Ghosted adds a dash texture, and a contact-first
application enters through the cohort like any other: there is no Inbound
band. Hover and keyboard focus
share one selection: the active ribbon stays opaque, the others dim to 0.15,
and a polite detail panel prints the company, title, applied or inbound date,
each round date and the outcome date or silent days, while a visually hidden
summary lists the cohort, every stage and every total. `JourneyPage` keeps the
range
control in the page header and puts the shared clock under the figure: it
opens at `to`, never autoplays, advances one day per second at 1×
(2×/4× faster), stops at `to`, and supports pause, replay and a scrubber.
Playback is a prefix of the fixed stop list: each ribbon is drawn up to its
last stop dated on or before the cursor, the undated waiting tail is disclosed
with it, band counts never change, a day without milestones changes nothing,
and the final step is the static picture. Before `to`, a polite progress line
reports how many applications are drawn; a range change stops playback on the
new finished picture. Milestones are bucketed by their local calendar day,
matching the endpoint's local-day range bounds.

The Sources header owns "Refresh all"; the sidebar only navigates and the
application header carries the brand and its controls. The
Dashboard's Applications Refresh is a client-side fan-out over
`POST /api/sources/:id/scan`: it pages through the same filtered query as
the visible Applications section (`has_application` and, when the
hide-closed toggle is on, the explicit non-negative state list), resolves
their provenance `source_id`s via
the offer detail endpoint, keeps the enabled sources, and scans them
sequentially (one request at a time) so the per-host rate limiter is
respected. Manual provenance rows (`source_id` NULL) contribute no
source; partial failures are reported per source and never abort the
batch.

`vite.config.ts` proxies `/api` to `127.0.0.1:8080` in development.
`vitest.config.ts` runs the component tests in jsdom; they mock `api.ts`
and need no server or network.

In production the built `web/dist` is embedded by `web/embed.go`
(`//go:build ui`, `//go:embed all:dist`). `web/spa.go` serves the files
with immutable caching for `assets/` and an `index.html` fallback for
client-side routes. Without the `ui` build tag, `web/noui.go` serves a
placeholder page explaining how to build the SPA, so plain
`go build ./...` works on a fresh checkout.

## Verification (`Makefile`, `.githooks/`, CI)

Tooling only; it changes no runtime behavior.

- `make test-go` runs `go vet ./...` and `go test -count=1 ./...`.
  `make test` adds the frontend suite (`cd web && npm test`). These are
  the same commands CI uses, so a green `make test` reproduces CI.
- `.githooks/pre-commit` checks staged Go files with `gofmt`, runs
  `go vet ./...`, runs `web/node_modules/.bin/tsc --noEmit` when
  `web/node_modules` exists, and runs `gitleaks protect --staged` when
  `gitleaks` is on `PATH`. Missing optional tools are reported and
  skipped.
- `.githooks/pre-push` runs `go vet ./...`, `go test -count=1 ./...` and
  the frontend `npm test`.
- `make skill` runs `scripts/package-skill.sh`, which validates the
  `SKILL.md` frontmatter as required plain-scalar fields (rejecting
  leading YAML indicators including `- `, `? `, `]`, `}`, `,`, `: `
  inside a value, comment markers, tabs, duplicate fields and trailing
  whitespace), requires `zip` and `unzip`,
  stages `SKILL.md`, `references/`, `scripts/` and the root `LICENSE`,
  excludes `evals/`, writes `dist/jobwatch.skill` with a top-level
  `jobwatch/` folder and checks the resulting manifest. `dist/` is
  gitignored.
- Hooks are committed but opt-in: `make hooks` sets
  `core.hooksPath=.githooks` and the executable bits. `--no-verify`
  bypasses them; CI is authoritative.
- `.github/workflows/ci.yml` runs on pull requests and pushes to `main`
  in four parallel jobs: Go (build, vet, test), Web (`npm ci`, `npm
  test`, `npm run build`, then `go build -tags ui` to exercise
  `go:embed`), Skill (packages `jobwatch.skill` with
  `scripts/package-skill.sh` and asserts the archive contains `SKILL.md`,
  `LICENSE`, `references/` and `scripts/` but no `evals/`), and Security
  (`govulncheck` plus a `gitleaks` scan of the pushed/PR commits). The
  Skill job also runs a negative fixture that must fail on malformed
  frontmatter. It uses public actions and no configured secret.
- `.github/workflows/release.yml` runs on `v*` tags with job-level
  `contents: write`. One `ubuntu-latest` job builds the frontend, gates
  on `go test -count=1 ./...`, then cross-compiles five targets
  (linux/darwin amd64+arm64, windows/amd64) with `CGO_ENABLED=0` and
  `-tags ui -trimpath -ldflags "-s -w -X main.version=<tag>"`. Before
  the checksum step it builds the stable `dist/jobwatch.skill` with
  `scripts/package-skill.sh <tag>`. It then packages raw, stably named
  binaries and versioned archives that contain the binary, the README and
  the root `LICENSE`, and writes a `sha256sums.txt` covering the raw
  binaries, the archives and `jobwatch.skill`. The final `gh` step
  attaches everything to a GitHub Release; hyphenated tags become
  prereleases. See the README for the download and release procedure.

## Backup

`db.Backup` uses `VACUUM INTO` (safe with a live WAL database, dest must
not exist), then reopens the copy read-only and runs `PRAGMA
integrity_check`, `PRAGMA foreign_key_check` and a `schema_migrations`
check. A copy that fails validation is removed and the command exits
non-zero. Document bytes live in `attachment_blobs` inside the same
database file, so one backup copy carries every attached PDF.

### Pre-migration backup

The CLI opens the database through
`db.OpenWithOptions(ctx, path, db.Options{BackupBeforeMigrate: true})`.
Before the first pending migration runs, `PendingMigrations` compares the
embedded files with `schema_migrations`. When the database already has
schema history and a migration is pending, `backupBeforeMigrate` writes a
validated copy named `<db>.<UTC timestamp>.pre-<version>.bkp` next to the
database, where `<version>` is the first pending migration (for example
`jobwatch.db.20261128T101500.123456789Z.pre-0019.bkp`). A numeric suffix
before `.bkp` is added if that exact name already exists, so a retried
failed migration keeps the first backup. A fresh database (no
`schema_migrations` rows), a current database, `:memory:` and DSN paths
are never backed up. If the backup cannot be written or validated, the
open fails before `Migrate` runs and the database is left untouched.
Tests and embedded callers that use plain `db.Open` keep the old
behavior.

## Server

`jobwatch serve` binds `127.0.0.1:8080` by default. `/api/` is the REST
API; everything else is the SPA (embedded when built with `-tags ui`,
placeholder otherwise).

`--addr` is validated before the database is opened: `localhost`,
`127.0.0.0/8` and `::1` are accepted, any other address (including the
wildcards `0.0.0.0` and `::`) is refused unless `--unsafe-bind` is
passed. With the flag the server prints a warning on stderr and the bound
address is added to the API's `Host`/`Origin` allowlist; the API still
has no authentication, so exposing it is the operator's explicit choice.
The web page itself is served without the API's host policy.
