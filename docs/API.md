# REST API

Base path `/api`, JSON in and out. Every endpoint is served by
`jobwatch serve` on localhost. The SPA uses the same API.

For source configuration, the manual-import workflow and CLI usage, see
[USAGE.md](USAGE.md). The product specification is [SPEC.md](SPEC.md) and
the project overview is the [README](../README.md).

## Conventions

- **Errors** always use one shape:

  ```json
  { "error": { "code": "string", "message": "string" } }
  ```

- Unknown method/path under `/api/` returns `404` with code `not_found`.
- IDs are SQLite autoincrement integers, positive.
- Timestamps are RFC3339 strings in UTC (`2026-11-16T09:00:00Z`).
  Nullable timestamps are `null`.
- Enum-like fields are strings; unknown values are rejected with
  `400 validation_failed`.
- Request bodies must be a single JSON object; unknown fields are
  rejected with `400 invalid_json`.
- A request with a JSON body must send `Content-Type: application/json`
  (a `charset` parameter is allowed); otherwise the API answers
  `415 unsupported_media_type` before decoding. The multipart attachment
  upload is the only exception. Bodyless writes need no content type.
- The API accepts only local requests. An allowed `Host` is `localhost`,
  any name ending in `.localhost`, a loopback IP, the server's `--addr`,
  an entry passed with `--allow-host`, or - only when bound to a wildcard
  address - one of the machine's interface addresses or its hostname. Any
  port is accepted. Anything else is rejected with
  `403 forbidden_host` before routing, and the message names the rejected
  host and the `--allow-host` flag that would allow it. A state-changing
  request (POST/PATCH/PUT/DELETE) with a non-empty foreign `Origin` is
  rejected with `403 forbidden_origin`; requests without an `Origin`, such
  as `curl`, are accepted.
- **Partial updates**: a field that is absent is left unchanged. For
  nullable fields (`location`, `website`, event `description`,
  `pinned_event_id`, interview `display_order`), `null` clears the value.
  The offer detail `description` field is the exception: it accepts a
  string only and rejects `null` (see `PATCH /api/offers/:id`).
- Pagination: `limit` (bounded per endpoint) and `offset` (default 0).
  List responses include `total`, `limit` and `offset`.
- `config` on sources is a JSON object; unknown keys are preserved.

## Enumerations

| Field | Values |
|---|---|
| `source_type` | `greenhouse` `lever` `ashby` `personio` `workable` `bamboohr` `wttj` `rss` `html` `manual` |
| `last_scan_status` | `ok` `error` `blocked`; `null` = never scanned |
| `offer_state` | `active` `disappeared` |
| offer `incomplete_reason` | `missing_company` `missing_title` `missing_company_title`; `null` for a usable offer |
| `application_state` | `none` `saved` `applied` `interview` `offer` `accepted` `turned_down` `negative` |
| `remote_policy` | `remote` (labelled "Full remote" in the UI) `hybrid` `onsite` `unknown` |
| profile `bucket_scale` | `three` (`positive` `neutral` `negative`) `five` (`strong_positive` `mild_positive` `neutral` `mild_negative` `strong_negative`) |
| event `type` | `cv_sent` `message_received` `message_sent` `interview` `offer` `rejected` `ghosted` `other` |
| attachment `kind` | `cv` `cover_letter` `other` |
| snapshot `origin` | `scan` `manual` |
| state-change `source` | `manual` `event` `scan` `merge` `migration` |
| age-rule `clock` | `state` `activity` |
| staleness `level` | `ok` `warn` `stale` |
| interview `answer_format` | `markdown` |
| journey milestone `kind` | `none` `saved` `applied` `interview` `offer` `accepted` `turned_down` `negative` `inbound` |
| note `entity_type` | `offer` `company` |

Event `message_received` covers both a recruiter's inbound first contact
and a reply to an application; `message_sent` covers user-initiated
pings and follow-ups. Existing `reply_received` rows are renamed to
`message_received` by migration 0006 and the old value is no longer
accepted. Snapshot `origin` is `scan` for the scan pipeline and manual URL
imports, and `manual` for descriptions saved through
`PATCH /api/offers/:id`.

## GET /api/health

Pings the database. `200`:

```json
{ "status": "ok", "version": "dev", "db": "ok" }
```

`503` when the ping fails: `status` = `"degraded"`, `db` = the error.

## Sources

### GET /api/sources

All sources, ordered by ID. A fresh database includes 71 seeded rows:
the 39 sources decided in Milestones 5a/5b/6a/10a (ATS boards including
Semble on BambooHR, the Fabriq WTTJ company page, RSS feeds and HTML
listings) and 32 disabled rows (four known-hard
Workday/SuccessFactors/WTTJ-marketplace rows plus 28 not-trackable
URLs). Every disabled row has a `config.note` explaining why. Their IDs
sit before any source you add; migrations only insert missing URLs and
never overwrite edits.

```json
{ "sources": [ {
  "id": 1, "name": "Acme", "url": "https://boards.greenhouse.io/acme",
  "source_type": "greenhouse", "config": {}, "resolved_company": "Acme SAS",
  "enabled": true, "last_scan_at": "2026-11-16T09:00:00Z",
  "last_scan_status": "ok", "created_at": "2026-11-15T10:00:00Z"
} ] }
```

`resolved_company` is the display name of the single company attached to
the source's offers, or `""` when the source has no usable offers or its
offers resolve to more than one company. It is derived from provenance and
offers in one aggregate query and is never the source name. The same field
appears on every source object, including the create, get, patch and scan
responses.

### POST /api/sources

Body:

```json
{ "name": "Acme", "url": "https://boards.greenhouse.io/acme",
  "source_type": "greenhouse", "config": { "company": "Acme SAS" }, "enabled": true }
```

- `name` required.
- `source_type` optional; when omitted it is detected from the URL
  (Greenhouse, Lever, Ashby board URLs). A URL whose type cannot be
  detected requires an explicit `source_type`.
- `url` must be `http(s)` except for `manual`.
- `enabled` defaults to `true`; `config` defaults to `{}`.
- `201` with `{ "source": {...} }`.
- `409 duplicate_source` when another source has the same URL.
- `400 validation_failed` for invalid fields.

### GET /api/sources/:id

`200 { "source": {...} }`, `404 not_found`.

### PATCH /api/sources/:id

Any of `name`, `url`, `source_type`, `config`, `enabled`. Same
validation as POST, including the duplicate-URL check. Returns
`200 { "source": {...} }`.

### DELETE /api/sources/:id

`204`. The source row is removed; its provenance rows are kept (offers
and links are never deleted) and lose their `source_id` (they become
`null`, like manual imports).

### POST /api/sources/:id/scan

Runs the scan pipeline for one source **synchronously** and returns its
summary. Fetch failures are reported in the body with HTTP `200`; the
source's `last_scan_status` is updated to `error` or `blocked`. A source
type without an adapter is `skipped` and its status is left untouched.

```json
{
  "result": {
    "source_id": 1, "source_name": "Acme", "status": "ok",
    "fetched": 12, "skipped": 0, "new": 2, "seen": 9,
    "reappeared": 0, "disappeared": 1, "ghosted": 1, "incomplete": 1,
    "error": ""
  },
  "source": { "id": 1, "last_scan_status": "ok", "...": "..." }
}
```

`status` is `ok`, `error`, `blocked` or `skipped`. `incomplete` counts
items stored as incomplete offers (missing company and/or title) rather
than skipped. `ghosted` counts offers that were both transitioned to
`disappeared` and automatically closed: an `applied` or `interview`
offer gets one `ghosted` event and `application_state = negative` in the
scan transaction. It is always a subset of `disappeared`; other states
and already-disappeared offers are not ghosted, and no history is
backfilled. `error` is omitted when empty. `404 not_found` for an
unknown source.

## Offers

### GET /api/offers

Query parameters (all optional):

| Param | Meaning |
|---|---|
| `q` | Plain-text search over the offer title by default. Whitespace-separated terms must all match (AND), in any order, as case-insensitive substrings. Title terms fold case and diacritics; punctuation-bearing terms match literally |
| `search_in` | `title` (default) or `all`; `all` also matches the stored description by literal case-insensitive substring. Invalid values → `400 validation_failed` |
| `application_state` | one value or comma-separated list |
| `offer_state` | one value or comma-separated list |
| `remote_policy` | one value or comma-separated list (offer fact filter) |
| `remote_accepted` | `true`/`false`: only offers whose derived policy the selected profile accepts (or does not). Absent = no filter. Invalid values → `400 validation_failed` |
| `profile_id` | score offers with this search profile instead of the default. Unknown id → `404 not_found` |
| `min_title_affinity` | integer 0–100; only offers whose computed title affinity is at least this value |
| `min_location_affinity` | integer 0–100; same for location affinity |
| `company_id` | restrict to one company |
| `has_application` | `true`/`1`: only `application_state` not in (`none`, `saved`) |
| `incomplete` | `true`: only incomplete offers (missing company and/or title). Absent or `false` excludes them. Invalid values → `400 validation_failed` |
| `include_hidden` | `true`: return hidden and visible offers. Absent or `false` excludes hidden offers. Invalid values → `400 validation_failed` |
| `hidden_only` | `true`: return only hidden offers. Cannot be combined with `include_hidden=true` → `400 validation_failed` |
| `sort` | `last_seen` (default), `first_seen`, `recent_event`, `title`, `company`, `location`, `title_affinity`, `location_affinity`, `saved` |
| `order` | `asc` or `desc`; absent keeps the sort's historical default. Invalid values → `400 validation_failed` |
| `limit` | default 50, maximum 200 |
| `offset` | default 0 |

Incomplete offers (missing company and/or title) are excluded by
default. `incomplete=true` lists only them; the incomplete page uses
this filter and its `total` for the item count.

Hidden offers are excluded by default, and the response `total` reflects
the visibility filter. `include_hidden=true` returns both kinds; the UI
sends `hidden_only=true` for its "Hidden only" view. Other views (the
dashboard, company page, saved list, incomplete page, nav count and
merge-candidate picker) pass `include_hidden=true` and do not drop hidden
offers.

`recent_event` orders by the latest timeline event, falling back to
`updated_at` when an offer has no events (used by the dashboard's
Applications section). `saved` orders by `saved_at DESC` and is used by
the dashboard's Saved section, which filters with
`application_state=saved`. The old `saved=true|false` filter is removed;
an unknown `saved` parameter is ignored. Text sorts (`title`, `company`,
`location`) default to ascending; the other sorts default to descending.
`location` sorts by `COALESCE(location, '')`. `title_affinity` and
`location_affinity` are computed at read time from the selected profile
and sorted in Go; all sorts break ties on offer id in the same direction.

Fact filters, non-score sorts, pagination and the `total` run in SQL. Any
affinity filter or affinity sort loads the matching fact rows, computes
affinity once, then filters, sorts and paginates in Go; `total` is the
count after those filters. This keeps profile edits effective on the next
request without a reclassification pass.

```json
{
  "offers": [ {
    "id": 7, "company_id": 2, "company_name": "Acme",
    "title": "Site Reliability Engineer", "location": "Paris, France",
    "remote_policy": "remote", "remote_policy_accepted": true,
    "url": "https://boards.greenhouse.io/acme/jobs/7",
    "title_affinity": 85, "location_affinity": 50,
    "match_reasons": {
      "title": [
        { "term": "site reliability", "weight": 60, "bucket": "strong_positive" },
        { "term": "reliability", "weight": 25, "bucket": "mild_positive" }
      ],
      "location": {
        "score": 50,
        "winner": {
          "alternative": "Paris, France", "place": "Paris",
          "value": 50, "policy": "unknown"
        },
        "alternatives": [
          { "alternative": "Paris, France", "place": "Paris", "value": 50, "policy": "unknown" }
        ],
        "unmapped": [],
        "source": "location"
      }
    },
    "offer_state": "active", "application_state": "applied",
    "first_seen_at": "2026-11-10T08:00:00Z",
    "last_seen_at": "2026-11-16T09:00:00Z",
    "updated_at": "2026-11-16T09:00:00Z",
    "last_event_at": "2026-11-15T17:30:00Z",
    "interview_count": 2,
    "interview_dates": ["2026-11-05T10:00:00Z", "2026-11-15T17:30:00Z"],
    "saved_at": "2026-11-16T08:15:00Z",
    "hidden_at": null,
    "staleness": { "level": "warn", "days": 21, "clock": "state" }
  } ],
  "total": 1, "limit": 50, "offset": 0
}
```

`remote_policy` is the offer fact derived by the fixed detector;
`remote_policy_accepted` says whether the selected profile accepts it.
`title_affinity` and `location_affinity` are computed from the current
profile on every read (0–100) and are never stored. `match_reasons.title`
lists the profile terms that matched, with weight and bucket; neutral
terms appear with weight 0. `match_reasons.location` is not a term list:
it carries the score, the winning alternative (`alternative`, `place`,
`value`, `policy`), every resolved alternative, the unmapped alternatives
and `source` (`location`, `description`, or `""`). The value is the
place's employment-fit contribution; the policy never changes it. The
winner is `null` when nothing resolved. The legacy
`title_confidence`, `location_confidence` and stored reason JSON are gone
from the response.

`interview_count` is the number of `interview` events on the offer,
including future-dated ones. Every list payload carries it, zero
included; the detail and single-offer payloads omit it. A list payload
for an offer with interview events also carries `interview_dates`, the
event occurrence timestamps sorted oldest first (RFC3339 UTC, like every
other timestamp); the field is omitted when the offer has none.

`staleness` is computed at read time from `application_age_rules`:
`level` is `ok`, `warn` or `stale`, `days` is the whole 24-hour age that
produced it, and `clock` is `state` or `activity` (`""` when no rule
applies). The state clock measures from `state_changed_at`; the activity
clock from the later of that and `last_event_at`. A disabled rule, a
terminal state and an offer with no known entry time report `ok` with 0
days. The detail and single-offer payloads use the same computation.

An incomplete offer has `company_id: null` when the source reported no
company, and adds `incomplete_reason` (`missing_company`,
`missing_title`, `missing_company_title`) and `incomplete_raw` (the JSON
values the source reported). Both fields are omitted for a complete
offer.

### POST /api/offers/import

Manually add an offer seen elsewhere. Runs the same provenance identity
path as scans in one transaction: a URL already linked to an offer adds
the import to that offer instead of creating a duplicate, while a new URL
creates a new offer even when the company and title match another one.
Title and company are attributes, not identity.

Two input modes:

1. **Raw JSON** with the fields supplied. `company` and `title` are
   required in this mode; `url` must be `http(s)` when present.
2. **URL extraction**. If `url` is present and `company` or `title` is
   missing, JobWatch fetches the page politely (robots.txt, rate limit,
   JobWatch User-Agent) and reads JSON-LD `JobPosting`, Open Graph/meta
   tags and the page title. Explicit fields win over extracted values;
   the input URL is always kept as the provenance link. No JavaScript is
   executed.

```json
{ "company": "Qonto", "title": "SRE (H/F)", "location": "Paris",
  "url": "https://example.com/job/1", "description": "optional" }
```

```json
{ "url": "https://example.com/jobs/42" }
```

- `201 { "offer_id": 3, "created": true }` for a new offer.
- `200` with `created: false` when an existing company+title matched.
- `400 validation_failed` for an invalid URL, or when no URL and no
  company/title are supplied.
- `422 metadata_incomplete` when the page was fetched but company or
  title could not be extracted:
  ```json
  {
    "error": { "code": "metadata_incomplete", "message": "…" },
    "metadata": { "company": "", "title": "SRE (H/F)", "location": "Paris",
                  "url": "https://example.com/jobs/42", "description": "…" }
  }
  ```
- `422 metadata_unavailable` when the page could not be fetched (network,
  robots.txt, HTTP 4xx/5xx). `metadata` still carries the input URL. The
  UI uses it to prefill its manual form; the CLI suggests `--company`,
  `--title` or `--no-fetch`.

### GET /api/offers/:id

Full detail: offer, company, every provenance link (with source name),
advisory possible-duplicate offers, the timeline, the application-state
history, the offer's notes, the description version history, the latest
snapshot and the snapshot count. Optional query parameter
`snapshot_id=N` adds the full `raw_text` of that one version (the other
history entries stay metadata-only). Optional `profile_id=N` computes the
offer's affinity with that profile instead of the default; an unknown id
returns `404 not_found`.

```json
{
  "offer": { "...": "...", "raw_text": "latest description" },
  "company": { "id": 2, "name": "Acme", "name_normalized": "acme",
               "website": null, "created_at": "...", "offer_count": 3, "note_count": 0 },
  "provenance": [ {
    "id": 1, "source_id": 1, "source_name": "Acme",
    "external_uid": "gh-123", "url": "https://...",
    "first_seen_at": "...", "last_seen_at": "..."
  } ],
  "possible_duplicates": [ {
    "id": 9, "title": "Site Reliability Engineer", "location": "Lyon",
    "url": "https://...", "offer_state": "active",
    "application_state": "none", "last_seen_at": "...",
    "sources": ["Acme board", "Manual import"]
  } ],
  "events": [ { "id": 4, "offer_id": 7, "type": "cv_sent",
                "description": "sent", "occurred_at": "...", "created_at": "..." } ],
  "state_changes": [ {
    "id": 1, "offer_id": 7, "from_state": "none", "to_state": "applied",
    "occurred_at": "2026-11-01T09:00:00Z", "recorded_at": "2026-11-01T09:00:00Z",
    "source": "event", "event_id": 4, "duration_seconds": null
  } ],
  "notes": [ { "id": 2, "entity_type": "offer", "entity_id": 7,
               "body": "...", "pinned_event_id": 4,
               "created_at": "...", "updated_at": "..." } ],
  "attachments": [ {
    "id": 3, "offer_id": 7, "sha256": "9f2c…", "kind": "cv",
    "filename": "cv-2026.pdf", "size": 122880, "mime": "application/pdf",
    "attached_at": "2026-11-20T10:00:00Z",
    "first_uploaded_at": "2026-10-02T09:00:00Z",
    "pdf": { "title": "Acme CV", "author": "Alice Martin",
             "producer": "Test Producer 1.0",
             "creation_date": "2026-10-02T08:30:00Z",
             "modification_date": null, "page_count": 2, "version": "1.7" },
    "download_url": "/api/offers/7/attachments/3/file"
  } ],
  "contacts": [ {
    "id": 4, "offer_id": 7, "name": "Marie Dupont",
    "role": "Recruiter", "link": "mailto:marie@example.com",
    "created_at": "2026-11-18T09:00:00Z", "updated_at": "2026-11-20T14:00:00Z"
  } ],
  "snapshots": [
    { "id": 7, "origin": "scan",   "captured_at": "2026-11-10T09:00:00Z", "text_length": 812 },
    { "id": 8, "origin": "scan",   "captured_at": "2026-11-12T09:00:00Z", "text_length": 845 },
    { "id": 9, "origin": "manual", "captured_at": "2026-11-16T09:00:00Z", "text_length": 901 }
  ],
  "latest_snapshot": { "id": 9, "origin": "manual", "raw_text": "...", "captured_at": "..." },
  "snapshot_diff": {
    "from": { "id": 8, "captured_at": "2026-11-12T09:00:00Z" },
    "to": { "id": 9, "captured_at": "2026-11-16T09:00:00Z" },
    "lines": [
      { "op": "equal", "text": "About the team" },
      { "op": "removed", "text": "We use Kubernetes." },
      { "op": "added", "text": "We use Kubernetes and Terraform." }
    ]
  },
  "snapshot_count": 3
}
```

`source_id`/`source_name` are `null` for manual imports.
`possible_duplicates` lists other complete offers in the same company
with the same normalized title, newest seen first. Each candidate carries
its distinct `sources` (`Manual import` for a source-less row). The list
is advisory and read-only: it never merges, moves or rewrites anything,
and `POST /api/offers/:id/merge` still needs the user's explicit
confirmation. An empty array means no candidate. Events are ordered
chronologically. `state_changes` is the append-only application
history ordered by effective time (`occurred_at`, then `id`); `source` is
`manual`, `event`, `scan`, `merge` or `migration`, `event_id` is `null`
for manual, merge and migration rows, and `duration_seconds` is the time
since the previous entry (`null` on the first). A backdated entry keeps
its effective `occurred_at` and its later `recorded_at`. `snapshots` is
ordered **oldest → newest** and
version 1 is the oldest row; `text_length` counts Unicode characters.
`raw_text` is omitted for every entry unless `?snapshot_id=N` selects that
snapshot. `latest_snapshot` is `null` when no snapshot exists.
`snapshot_diff` is `null` until two snapshots exist; `op` is `equal`,
`added` or `removed`, and it always compares the two latest snapshots in
chronological order. For an incomplete offer with no company,
`offer.company_id` and `company` are `null`. `404 not_found` for an
unknown offer or a `snapshot_id` that does not belong to it; `400
validation_failed` for a malformed `snapshot_id`.

`attachments` is the offer's document list, oldest attachment first. Every
entry has its own `attached_at` (when this offer got the file) and the
blob's `first_uploaded_at` (when those bytes first entered JobWatch).
`pdf` carries the file's intrinsic metadata; every field may be `null`
(`page_count` and `version` included). `download_url` is the
offer-scoped download route.

`contacts` is the offer's people list, oldest contact first (ordered by
`created_at, id`). `name` is always present; `role` and `link` are
`null` when unset. A `link` is always an absolute `http`, `https`,
`mailto` or `tel` URI that the server validated on write; it is never
fetched. Contacts never create events and are not part of the application
state machine.

### GET /api/offers/:id/state-changes

Returns the same application-state history embedded in the offer detail,
ordered by effective time.

```json
{ "state_changes": [ {
  "id": 1, "offer_id": 7, "from_state": "none", "to_state": "applied",
  "occurred_at": "2026-11-01T09:00:00Z", "recorded_at": "2026-11-01T09:00:00Z",
  "source": "event", "event_id": 4, "duration_seconds": null
} ] }
```

`404 not_found` for an unknown offer; `400 invalid_id` for a malformed id.

### GET /api/offers/:id/snapshot-diff

Returns the line diff between any two snapshots of one offer. Both `from`
and `to` are required positive snapshot IDs and must belong to `:id`.
Arguments may be supplied in either order: the server orders the pair by
`captured_at`, then `id`, and always returns older → newer.

```json
{ "snapshot_diff": {
  "from": { "id": 7, "captured_at": "2026-11-10T09:00:00Z" },
  "to":   { "id": 9, "captured_at": "2026-11-16T09:00:00Z" },
  "lines": [
    { "op": "equal", "text": "About the team" },
    { "op": "removed", "text": "We use Kubernetes." },
    { "op": "added", "text": "We use Kubernetes and Terraform." }
  ]
} }
```

- `400 validation_failed` for a missing/malformed ID or `from == to`.
- `404 not_found` when the offer or either snapshot does not exist on it.

### PATCH /api/offers/:id

Body may contain any of:

```json
{ "application_state": "interview", "offer_state": "active",
  "location": "Remote - France", "description": "manual description",
  "hidden": true }
```

- `application_state`, `offer_state`: validated enum values. Setting
  `application_state` to `saved` records the server's current UTC time in
  `saved_at`; setting any other state clears it. A changed application
  state writes one `state_changes` row (`source = "manual"`, effective and
  recorded time = now) and moves `state_changed_at` in the same
  transaction; setting the same state writes no history. The old `saved`
  body field is removed and is rejected as unknown JSON.
- `location`: string to set, `null` to clear.
- `description`: string that replaces `raw_text`. The server recomputes
  `text_hash` and appends a `snapshots` row with `origin = "manual"` in
  the same transaction, so a manual edit is versioned like a scan-captured
  description. `null` is rejected with `400 validation_failed`; an empty
  string stores no description (NULL `raw_text`/`text_hash`) and appends
  an empty snapshot. A description edit does not change `offer_state`.
- `hidden`: `true` records `hidden_at = now`; `false` clears it. Hiding
  is independent of listing and application state: it writes no event,
  no `state_changes` row and no snapshot. A redeclared `true` refreshes
  the hidden time; scans never change `hidden_at`.
- The update bumps `updated_at`; that is the audit trail.
- Fingerprints are not recomputed on a location correction.
- `200 { "offer": {...} }` (including the current `raw_text` and
  `saved_at`); `400 validation_failed` when no field is given or a value
  is invalid (including the removed `saved` field);
  `404 not_found`.
- A later scan is not special-cased: a sighting whose description hash
  differs from the stored (including manual) hash records another
  snapshot and keeps the offer `active`; a sighting without a
  description leaves the stored text untouched.

### POST /api/offers/:id/merge

Explicitly merges offer `:id` **into** `into_id` after user confirmation.

```json
{ "into_id": 12 }
```

In one transaction: every provenance row, event, offer note, snapshot,
attachment and contact of `:id` moves to `into_id`; earliest
`first_seen_at`/latest `last_seen_at` are kept; duplicate provenance URLs
are collapsed (the absorbed duplicate row is removed before the kept
row's source/uid is rewritten, so either merge direction works); a file
both offers referenced stays once on the kept offer; contacts are moved
without de-duplication; the
target adopts the source application state when it is still `none`, and
a `saved` target yields to a real application carried by the absorbed
offer; `saved_at` follows the resulting state. The absorbed offer's
`state_changes` rows move to the kept offer, and an adopted state keeps
its `state_changed_at` (no synthetic merge row is added). An active offer
stays active, and only two disappeared offers stay disappeared. The kept
offer is hidden only when both offers were hidden, using the earlier
hidden time; otherwise it is visible. The absorbed offer row is removed
after its children have moved.

```json
{
  "offer": { "id": 12, "...": "..." },
  "merged_offer_id": 7,
  "moved_provenance": 2, "moved_events": 3,
  "moved_notes": 1, "moved_snapshots": 4, "moved_attachments": 1,
  "moved_contacts": 2, "moved_state_changes": 2
}
```

- `400 validation_failed` when merging an offer into itself.
- `404 not_found` when either offer does not exist.

### POST /api/offers/:id/split

Creates a second offer in the same company from selected provenance rows.

```json
{ "provenance_ids": [4, 5], "title": "SRE - Payments",
  "location": "Lyon, France" }
```

`provenance_ids` is required and every row must belong to `:id`. `title`
is optional (default: the original title). `location` is optional:
omitted copies the original location, `null` clears it. At least one
provenance row must remain on the original. Events, notes and snapshots
stay on the original; the new offer starts with application state
`none` and is `active` (or `disappeared` if the original was
disappeared). It copies the original's `hidden_at`, so splitting a hidden
offer does not silently reintroduce the new row into discovery. The
original canonical URL is repaired if the moved row owned it.

`201`:

```json
{ "offer": { "id": 13, "title": "SRE - Payments",
             "location": "Lyon, France", "...": "..." },
  "moved_provenance": 2 }
```

- `400 validation_failed` for no/foreign provenance rows, or when no row
  would remain on the original.
- `404 not_found` for an unknown offer.

The new offer may share the company, title and location of another
offer; identity is the provenance row, not the fingerprint.

### POST /api/offers/:id/repair

Assigns a company and title to an incomplete offer after user
confirmation.

```json
{ "company_id": 2, "title": "Site Reliability Engineer",
  "location": "Paris, France" }
```

`company_id` and `title` are required; `location` is optional (absent or
empty keeps the stored location). In one transaction the offer gets the
company, title and location, `incomplete_reason` is cleared, and the
classifier re-runs. `incomplete_raw` is kept: it is the marker that makes
later scans preserve the user's title and location.

```json
{ "offer": { "id": 7, "company_id": 2, "title": "Site Reliability Engineer",
             "incomplete_reason": "", "incomplete_raw": { "...": "..." },
             "...": "..." } }
```

- `400 validation_failed` when `company_id`/`title` is missing or the
  offer is not incomplete.
- `404 not_found` for an unknown offer or company.

### POST /api/offers/:id/attachments

Uploads one PDF as a document of the offer. The body is
`multipart/form-data` with two parts:

| Part | Required | Meaning |
|---|---|---|
| `file` | yes | the PDF bytes (at most 2 MiB). Only the content decides the type: it must start with `%PDF-` |
| `kind` | yes | `cv`, `cover_letter` or `other` |

The filename sent by the client is reduced to its basename (both `/` and
`\` are treated as separators). The server computes the SHA-256 of the
received bytes, stores one blob per distinct byte sequence and reuses an
existing copy, so `first_uploaded_at` stays the original upload time. A
PDF the offer already references is rejected and changes nothing.

`201`:

```json
{ "attachment": {
  "id": 3, "offer_id": 7, "sha256": "9f2c…", "kind": "cv",
  "filename": "cv-2026.pdf", "size": 122880, "mime": "application/pdf",
  "attached_at": "2026-11-26T22:00:00Z",
  "first_uploaded_at": "2026-11-26T22:00:00Z",
  "pdf": { "title": "Acme CV", "author": null, "producer": "…",
           "creation_date": "…", "modification_date": null,
           "page_count": 2, "version": "1.7" },
  "download_url": "/api/offers/7/attachments/3/file"
} }
```

Every `pdf` field is optional: a missing or unreadable information
dictionary leaves it `null` and never fails the upload. Attaching a
document creates no timeline event and does not change either state.

Errors:

- `400 unsupported_file_type` when the content does not start with `%PDF-`,
  whatever the filename says.
- `413 file_too_large` when the uploaded file exceeds 2 MiB. Nothing is
  stored.
- `400 validation_failed` when `file` is missing, `kind` is missing or not
  one of the three values, or the multipart body is malformed.
- `404 not_found` for an unknown offer.
- `409 already_attached` when the offer already references those exact
  bytes.

### DELETE /api/offers/:id/attachments/:attachmentID

`204`. Detaches the document from that offer. The stored content is
deleted when no other offer references it; a shared file stays available.
`404 not_found` when the attachment id is unknown or belongs to another
offer.

### GET /api/offers/:id/attachments/:attachmentID/file

Streams the stored bytes as a download. The response is always
`Content-Type: application/pdf`, `Content-Disposition: attachment;
filename="<stored name>"` and `X-Content-Type-Options: nosniff`; nothing
is rendered inline. `404 not_found` for an unknown attachment or an
attachment of another offer.

### GET /api/offers/:id/contacts

Returns the offer's contacts, oldest first (ordered by `created_at, id`).

```json
{ "contacts": [ {
  "id": 4, "offer_id": 7, "name": "Marie Dupont",
  "role": "Recruiter", "link": "mailto:marie@example.com",
  "created_at": "2026-11-18T09:00:00Z", "updated_at": "2026-11-20T14:00:00Z"
} ] }
```

`404 not_found` for an unknown offer.

### POST /api/offers/:id/contacts

Adds one contact to the offer and returns `201` with the stored row.

```json
{ "name": "Marie Dupont", "role": "Recruiter", "link": "mailto:marie@example.com" }
```

`name` is required and trimmed. `role` and `link` are optional; a blank
or `null` value is stored as `null`. `link`, when present, must be an
absolute `http`, `https`, `mailto` or `tel` URI. Returns `400
validation_failed` for an empty name or a rejected link, and `404
not_found` for an unknown offer. The server never fetches the link.

### PATCH /api/offers/:id/contacts/:contactID

Partial update; returns `200` with the stored row. Omitted fields keep
their value, while `"role": null` / `"link": null` (or an empty string)
clears that field. `name` may not be blank.

```json
{ "role": "Hiring manager", "link": null }
```

`400 validation_failed` for an empty name, a rejected link, or a
non-string/non-null `role`/`link`; `404 not_found` when the contact id is
unknown or belongs to another offer. An edit never changes `created_at`
or the contact's position.

### DELETE /api/offers/:id/contacts/:contactID

`204`. Removes the contact. `404 not_found` when the contact id is
unknown or belongs to another offer.

## Documents

### GET /api/documents

Read-only aggregate over the stored files: one entry per distinct byte
sequence, newest first upload first. It is not a managed resource; uploads
and detachments stay on the offer routes.

```json
{ "documents": [ {
  "sha256": "9f2c…", "size": 122880, "mime": "application/pdf",
  "first_uploaded_at": "2026-10-02T09:00:00Z",
  "pdf": { "title": "Acme CV", "author": null, "producer": "…",
           "creation_date": "…", "modification_date": null,
           "page_count": 2, "version": "1.7" },
  "download_url": "/api/documents/9f2c…/file",
  "offers": [ {
    "attachment_id": 3, "offer_id": 7, "offer_title": "Site Reliability Engineer",
    "company_name": "Acme", "kind": "cv",
    "attached_at": "2026-11-20T10:00:00Z"
  } ]
} ] }
```

A file referenced by three offers appears once, with three `offers`
entries. A file whose last attachment is detached disappears from the
list. `pdf` fields are `null` when unknown.

### GET /api/documents/:sha256/file

Streams a stored file by its content hash, with the same forced-download
headers as the offer-scoped route. `404 not_found` when the hash is
unknown or malformed.

## Search profiles

Profiles store weighted title terms, absolute employment-fit place values,
the bucket scale and the accepted remote policies.
Title affinity and location affinity are computed from a profile at read
time; changing a profile changes the next offer read with no
reclassification. Offer queries use the default profile when `profile_id`
is absent. The legacy `location` and `description` term rows are kept in
the database for rollback but are never returned, written or scored.

### GET /api/search-profiles

```json
{
  "profiles": [ {
    "id": 1, "name": "Default",
    "title_label": "Platform Engineer / SRE",
    "location_label": "France / full remote",
    "bucket_scale": "five", "is_default": true,
    "terms": [
      { "id": 1, "profile_id": 1, "affinity": "title", "bucket": "strong_positive",
        "term": "platform engineer", "weight": 60, "sort_order": 0 }
    ],
    "places": [
      { "place_id": 10, "value": 50 },
      { "place_id": 2, "value": 35 },
      { "place_id": 1, "value": 20 }
    ],
    "remote": [
      { "policy": "remote", "accepted": true },
      { "policy": "hybrid", "accepted": false },
      { "policy": "onsite", "accepted": false },
      { "policy": "unknown", "accepted": true }
    ],
    "created_at": "2026-11-22T14:00:00Z",
    "updated_at": "2026-11-22T14:00:00Z"
  } ]
}
```

Ordered default first, then by name. `terms` contains title terms only
(`affinity` is always `title` in a response). `places` is the profile's
absolute employment-fit value per place; the seeded default profile has
13 values. Use `GET /api/places` for names, kinds, aliases and the hierarchy.

### GET /api/search-profiles/:id

`200 { "profile": { … } }`, or `404 not_found` for an unknown id and
`400 invalid_id` for a non-positive id.

### PUT /api/search-profiles/:id

Replaces the profile's name, labels, bucket scale, title terms, place
values (when sent) and remote selection in one transaction; `id`,
`is_default` and timestamps are kept from the stored row. The body accepts
the same profile object returned by `GET` (`id`, `profile_id`,
`sort_order`, `is_default`, `created_at` and `updated_at` are ignored), so
a read-modify-write round trip is valid.

```json
{
  "name": "Platform / SRE", "title_label": "Platform", "location_label": "France",
  "bucket_scale": "three",
  "terms": [
    { "affinity": "title", "bucket": "positive", "term": "platform engineer", "weight": 60 }
  ],
  "places": [
    { "place_id": 10, "value": 50 },
    { "place_id": 100, "value": 60 },
    { "place_id": 2, "value": 35 }
  ],
  "remote": [
    { "policy": "remote", "accepted": true },
    { "policy": "hybrid", "accepted": false },
    { "policy": "onsite", "accepted": false },
    { "policy": "unknown", "accepted": true }
  ]
}
```

- `200 { "profile": { … } }` with the stored profile.
- `places` is replaced only when the field is present: omitted keeps the
  stored values, `[]` clears them, and an array replaces them.
- `terms` is stored as title terms only. A client may still send
  `location` or `description` terms; they are accepted for compatibility,
  ignored, never returned and never scored.
- `400 validation_failed` for an empty name, an empty term, a duplicate
  term after normalization, a bucket outside the selected scale, a neutral
  term with a non-zero weight, a non-neutral term with weight 0, an
  unknown policy, an unknown place id, a place value outside −100..100,
  or two values for the same place. The stored profile is unchanged.
- `404 not_found` for an unknown id.

### GET /api/places

The shared place vocabulary as one nested tree. Parents precede children;
leaf `children` arrays are empty. `aliases` is the matching vocabulary for
the place (lowercase, already normalized).

```json
{
  "places": [ {
    "id": 1, "name": "Globe", "kind": "globe", "sort_order": 0,
    "aliases": ["anywhere", "global", "worldwide"],
    "children": [
      {
        "id": 3, "name": "EMEA", "kind": "region", "sort_order": 10,
        "aliases": ["emea"],
        "children": [ {
          "id": 2, "name": "Europe", "kind": "region", "sort_order": 10,
          "aliases": ["eu", "europe", "european union"],
          "children": [ {
            "id": 10, "name": "France", "kind": "country", "sort_order": 10,
            "aliases": ["france"],
            "children": [ {
              "id": 100, "name": "Paris", "kind": "city", "sort_order": 10,
              "aliases": ["paris"], "children": []
            } ]
          } ]
        } ]
      },
      { "id": 4, "name": "APAC", "kind": "region", "sort_order": 20,
        "aliases": ["apac"], "children": [] },
      { "id": 5, "name": "LATAM", "kind": "region", "sort_order": 30,
        "aliases": ["latam", "south america"], "children": [] },
      { "id": 6, "name": "North America", "kind": "region", "sort_order": 40,
        "aliases": ["north america"], "children": [] }
    ]
  } ]
}
```

The example is abridged; the seeded tree also contains countries, cities
and timezones under these regions, with Europe's timezone rows ordered
after its countries. `kind` is `globe`, `region`, `country`, `city` or
`timezone`. The hierarchy is shared by every profile; values are read and
written through the profile's `places` field.

Allowed children by parent kind:

| Parent kind | Child kinds |
|---|---|
| `globe` | `region`, `timezone` |
| `region` | `region`, `country`, `timezone` |
| `country` | `city` |
| `city`, `timezone` | none (leaves) |

### POST /api/places

Creates a child place and its first alias (the name) immediately in the
shared vocabulary.

```json
{ "parent_id": 3, "name": "Lyon", "kind": "city" }
```

- `201 { "place": { … } }` with the new subtree node.
- `400 validation_failed` for an empty name, an unknown kind, a missing
  parent, a kind the parent does not allow, or a name whose normalized
  alias already belongs to a place. Nothing is created.
- `404 not_found` is not used for a missing parent; it is a validation
  error.

### PATCH /api/places/:id

Renames a place and optionally moves it or changes its kind. Omitted
fields are unchanged. Every referenced parent must exist.

```json
{ "name": "Paris Centre", "parent_id": 10, "kind": "city" }
```

- `200 { "place": { … } }`.
- `400 validation_failed` for an empty name, an unknown kind, a parent
  kind that does not allow the kind, moving a place under its own
  descendant (cycle), a kind that cannot hold the current children, or a
  parent/kind change on the globe root. Nothing changes.
- `404 not_found` for an unknown place id.

### DELETE /api/places/:id

`204`. Deletes a leaf place and removes its aliases and every profile
value that references it, in one transaction. Offers are untouched: they
store location text, so offers that used the place become unmapped on the
next read.

- `400 validation_failed` while the place still has children; the message
  lists them and nothing changes. The globe root cannot be deleted.
- `404 not_found` for an unknown place id.

### POST /api/places/:id/aliases

Adds one alias to a place and saves it immediately, because aliases
belong to the shared vocabulary rather than to a profile.

```json
{ "alias": "Ville Lumière" }
```

- `200 { "place": { … } }` with the updated alias list.
- `400 validation_failed` for an empty alias or one whose normalized form
  already belongs to any place.
- `404 not_found` for an unknown place id.

### DELETE /api/places/:id/aliases/:alias

Removes one alias (the path value is URL-decoded, then normalized).

- `200 { "place": { … } }` with the updated alias list.
- `400 validation_failed` when it is the place's only alias.
- `404 not_found` for an unknown place or alias.

## Settings

### GET /api/settings/application-age

```json
{
  "rules": [ {
    "state": "applied", "clock": "state",
    "warn_after_days": 14, "stale_after_days": 30,
    "updated_at": "2026-11-28T12:00:00Z"
  } ]
}
```

Returns one rule per application state, in lifecycle order (`none`,
`saved`, `applied`, `interview`, `offer`, `accepted`, `turned_down`,
`negative`). Seeded defaults: applied 14/30 in state, interview 7/14 since
last activity, offer 5/10 in state; none, saved and terminal states 0/0
(disabled). Zero disables a level.

### PUT /api/settings/application-age

Upserts the supplied rules in one transaction; omitted states keep their
stored rule. The body accepts the same objects as `GET` minus
`updated_at`.

```json
{ "rules": [ { "state": "applied", "clock": "state",
               "warn_after_days": 10, "stale_after_days": 30 } ] }
```

- `200 { "rules": [...] }` with all stored rules.
- `400 validation_failed` for no rules, a duplicate state, an unknown
  state or clock, a negative threshold, a non-integer threshold, or a
  warning greater than a non-zero stale threshold. No rule changes.
- A zero stale threshold with a positive warning is valid: the rule can
  warn but never report stale.

## Statistics

### GET /api/stats/journey

Returns the cohort's application journeys, derived at read time from
`events` and `state_changes`. The request writes nothing.

| Param | Meaning |
|---|---|
| `from` | Optional `YYYY-MM-DD`. Keeps only offers whose first application milestone is on or after the start of that day. Omitted means no cohort filter. |
| `to` | Optional `YYYY-MM-DD`. Caps the drawn milestones at the end of that day. Omitted means now. |

`from` and `to` are calendar days in the **server's local time zone**
(`time.Local`): `from` is the start of its local day and `to` is the end of
its local day (23:59:59), so an event stored late in UTC on the previous
day still belongs to the next local day. `from` equal to `to` is a valid
one-day range.

```json
{
  "cohort": 2,
  "offers": [
    {
      "id": 42,
      "title": "Site Reliability Engineer",
      "company": "Acme",
      "milestones": [
        { "at": "2026-11-02T08:00:00Z", "kind": "saved" },
        { "at": "2026-11-03T09:30:00Z", "kind": "applied" },
        { "at": "2026-11-10T14:00:00Z", "kind": "interview", "round": 1 },
        { "at": "2026-11-18T16:00:00Z", "kind": "negative", "cause": "rejected" }
      ]
    }
  ]
}
```

- The cohort is every complete offer whose history reached `applied` or a
  later application stage, or that has a `cv_sent`, `interview`, `offer`,
  `rejected` or `ghosted` event. Hidden offers are included; incomplete
  offers are excluded.
- `milestones` are ordered by effective time. `at` is RFC3339 UTC. `round`
  appears only on `interview` milestones and is the index of the offer's
  `interview` event (a manual interview without events is round 1).
  `cause` appears only on negative milestones (`rejected`, `ghosted`, or
  the state-change source).
- `inbound` is a derived entrance for a contact-first application: no
  `applied` milestone and a `message_received` event before the first
  application milestone. Its `at` is the first milestone's time.
- Milestones after `to` are absent, including interview rounds scheduled
  in the future. Round numbers are assigned before that cutoff, so a range
  can contain round 3 without round 2.
- `200` with `{ "cohort": 0, "offers": [] }` when the range holds no
  application.
- `400 validation_failed` for a malformed date or when `from` is after
  `to`.

## Events (offer timeline)

### GET /api/offers/:id/events

`200 { "events": [...] }`, chronological (`occurred_at`, then id).
`404` when the offer does not exist.

### POST /api/offers/:id/events

```json
{ "type": "cv_sent", "description": "optional",
  "occurred_at": "2026-11-01T10:30:00Z" }
```

`type` is required. `occurred_at` is optional (defaults to now) and may
be backdated; it accepts RFC3339, `YYYY-MM-DDTHH:MM` and `YYYY-MM-DD`
(interpreted as UTC).

Creating an event applies its application-state transition atomically with
the insert:

- `cv_sent`: `none`, `saved` or `negative` → `applied`; every other state
  is unchanged.
- `rejected`: any state → `negative` (already `negative` is a no-op).
- `ghosted`: `applied` or `interview` → `negative`; every other state is
  unchanged.
- `interview`: `none`, `saved`, `applied` or `negative` → `interview`;
  `interview`, `offer`, `accepted` and `turned_down` are unchanged.
- Every other event type leaves the state unchanged.

The transition depends on the state at creation time, not on
`occurred_at`; a backdated `cv_sent` still reopens a `negative` offer.
An event transition never takes effect in the future: its effective time
is `occurred_at` when that is not later than the recording time, and the
recording time otherwise. A scheduled interview dated ahead therefore
moves the offer to `interview` immediately, while the event keeps its
future `occurred_at`. When the state changes, `saved_at` is cleared (the
new state is never `saved`) and `updated_at` is bumped.

`201`:

```json
{ "event": { "id": 12, "offer_id": 7, "type": "cv_sent", "...": "..." },
  "application_state": "applied", "state_changed": true }
```

`state_changed` is `false` when the event was recorded without moving the
state. `404 not_found` when the offer does not exist.

### PATCH /api/offers/:id/events/:eventID

Any of `type`, `description`, `occurred_at`. `description: null` clears
it. The event must belong to `:id`, otherwise `404 not_found`. Editing an
event never recomputes the application state.

### DELETE /api/offers/:id/events/:eventID

`204`. Notes pinned to the event keep their text; `pinned_event_id`
becomes `null` (`ON DELETE SET NULL`). Deleting an event never recomputes
the application state.

## Notes

Notes are polymorphic: `entity_type` is `offer` or `company` and
`entity_id` points at that entity.

### GET /api/notes?entity_type=offer&entity_id=7

Both parameters are required. `200 { "notes": [...] }`, oldest first.
`404` when the entity does not exist.

### POST /api/notes

```json
{ "entity_type": "offer", "entity_id": 7, "body": "call back Monday",
  "pinned_event_id": 4 }
```

`body` required; `pinned_event_id` optional. The event must belong to
the offer, or (for a company note) to an offer of that company.
`201 { "note": {...} }`.

### GET /api/notes/:id

`200 { "note": {...} }`, `404 not_found`.

### PATCH /api/notes/:id

`body` and/or `pinned_event_id` (`null` removes the pin). Pinning is
validated against the note's entity. `200 { "note": {...} }`.

### DELETE /api/notes/:id

`204`.

## Companies

### GET /api/companies

Parameters: `q` (matches the display or normalized name), `limit`
(default 100, max 500), `offset`.

```json
{ "companies": [ { "id": 2, "name": "Acme", "name_normalized": "acme",
                   "website": null, "created_at": "...",
                   "offer_count": 3, "note_count": 1 } ],
  "total": 1, "limit": 100, "offset": 0 }
```

### POST /api/companies

```json
{ "name": "Acme", "website": "https://acme.example" }
```

`201 { "company": {...} }`. Names are not unique: a company with the
same normalized name is allowed. The new company claims a confirmed
global alias for its name only when no other company holds it.

### GET /api/companies/:id

Company, its offers (up to 200, most recently seen first), its
company-level notes, and conservative possible-duplicate candidates
that the UI may propose for merging:

```json
{
  "company": { "...": "..." },
  "offers": [ { "...": "..." } ],
  "notes": [ { "...": "..." } ],
  "possible_duplicates": [ { "id": 9, "name": "Acme France",
                             "name_normalized": "acme france",
                             "score": 75, "reason": "one name extends the other" } ],
  "keys": [ "greenhouse:acme", "lever:acme" ]
}
```

`keys` lists the attested company identifiers (`greenhouse:<board_token>`,
`lever:<site>`, …) and is `[]` when the company has none. The company
page shows them so same-named companies can be told apart.
Candidates are proposals only; nothing is merged automatically.

### PATCH /api/companies/:id

`name` and/or `website` (`null` clears the website). Renaming changes
the display and normalized name and records both the old and the new
name as global aliases; offers keep their identity, company and
fingerprint. Renaming to a name another company uses is allowed.
`200 { "company": {...} }`.

### DELETE /api/companies/:id

`204`. Refused with `409 company_has_offers` when the company still has
offers (offers are never deleted; merge the company instead). Company
notes of the deleted company are removed.

### POST /api/companies/:id/merge

Merges company `:id` **into** `into_id`; this is only ever called after
an explicit user confirmation.

```json
{ "into_id": 2 }
```

In one transaction: offers, company-level notes, keys and aliases move
to the target; the absorbed display name becomes a confirmed global
alias of the target; the target inherits the source website when it has
none, and the emptied company row is deleted. A key or alias the target
already holds is kept once. Offer fingerprints are not rewritten.

```json
{ "company": { "id": 2, "...": "..." },
  "merged_company_id": 1, "moved_offers": 4, "moved_notes": 1 }
```

- `400 validation_failed` when merging a company into itself.
- `404 not_found` when either company does not exist.

## Interview prep

A personal FAQ of anticipated interview questions and prepared answers.
Questions are plain text; answers are stored as **markdown plaintext**
(never HTML) and rendered escaped by the UI. Duplicate questions are
allowed: this is a personal notebook, not a deduplicated domain.
`answer_format` is enum-like and currently accepts only `markdown`.

```json
{
  "id": 1,
  "question": "Tell me about a production incident.",
  "answer": "**Situation**\n\n- alert fired\n- rolled back",
  "answer_format": "markdown",
  "category": "Behavioural",
  "display_order": null,
  "created_at": "2026-11-17T09:00:00Z",
  "updated_at": "2026-11-17T09:00:00Z"
}
```

`category` is a free-form display name or `null` (uncategorized). There is
no categories table and no `/categories` endpoint: the set of categories
is derived from the stored rows.

### GET /api/interview-entries

`200 { "interview_entries": [...] }`. Rows are grouped by category.
Categories sort alphabetically (case-insensitive) with uncategorized rows
last. Within each category, rows with an explicit `display_order` come
first in ascending order; rows without one follow by `id`.

### POST /api/interview-entries

```json
{
  "question": "Why this company?",
  "answer": "optional markdown",
  "category": "Motivation"
}
```

- `question` required and non-blank; it is trimmed.
- `answer` optional (defaults to the empty string). It may be empty at
  creation.
- `answer_format` optional, defaults to `markdown`; any other value is
  `400 validation_failed`.
- `category` optional: when supplied it is trimmed and must not be blank;
  omitted or `null` stores `null` (uncategorized). A blank string is
  `400 validation_failed`.
- `display_order` optional integer.
- `201 { "interview_entry": {...} }`.

### GET /api/interview-entries/:id

`200 { "interview_entry": {...} }`, `404 not_found`.

### PATCH /api/interview-entries/:id

Any of `question`, `answer`, `category`, `display_order`.

- `question` must be non-blank when supplied; it is trimmed.
- `answer` replaces the stored markdown; `""` clears it.
- `category` is a string (trimmed, must not be blank) or `null` to clear
  it back to uncategorized. `""` and non-string values are
  `400 validation_failed`.
- `display_order` is an integer, or `null` to remove the manual position.
- `answer_format` is not patchable (sending it is `400 invalid_json`).
- An empty patch is `400 validation_failed`.
- `200 { "interview_entry": {...} }`; `404 not_found`.

### DELETE /api/interview-entries/:id

`204`. Removes the entry permanently.

## Error codes

| HTTP | `code` | When |
|---|---|---|
| 400 | `invalid_json` | body is not one JSON object, or has unknown fields |
| 400 | `invalid_id` | path ID is not a positive integer |
| 400 | `validation_failed` | missing/invalid field, empty patch, self-merge |
| 400 | `unsupported_file_type` | an attachment upload does not start with the PDF header |
| 413 | `file_too_large` | an attachment upload exceeds 2 MiB |
| 422 | `metadata_incomplete` | URL import fetched the page but needs company/title from the user; response includes `metadata` |
| 422 | `metadata_unavailable` | URL import could not fetch or parse the page; response includes `metadata` |
| 404 | `not_found` | unknown endpoint, entity, child entity or document |
| 409 | `duplicate_source` | another source uses the URL |
| 409 | `company_has_offers` | deleting a company that still owns offers |
| 409 | `already_attached` | the offer already references those exact document bytes |
| 415 | `unsupported_media_type` | a JSON body does not declare `Content-Type: application/json` |
| 403 | `forbidden_host` | `Host` is not an allowed local host (see "Conventions" above); the message names the host and `--allow-host` |
| 403 | `forbidden_origin` | a state-changing request carries a foreign non-empty `Origin` |
| 500 | `internal` | unexpected storage error |
