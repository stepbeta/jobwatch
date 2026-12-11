# Usage

Practical reference for running JobWatch: sources and their configuration,
the web UI, manual import, states, classification, backups and the CLI.
The [README](../README.md) covers what the project is and how to build it;
the endpoint reference is [API.md](API.md) and the product specification is
[SPEC.md](SPEC.md).

## Sources

A fresh database already contains the 71 sources decided in Milestones
5a/5b/6a/10a: 39 enabled ATS/RSS/HTML/WTTJ sources and 32 disabled rows
with a `note` explaining why they are not tracked. Add your own with
`add-source` or register a bookmark list with `add-sources`. Existing
rows are never overwritten by the seed migrations, so local edits
survive upgrades.

The source name is not used as a company fallback. A single-employer
source must declare `company` in its config unless the adapter reports
one (Greenhouse, Workable, WTTJ, or an RSS/HTML `company_field` /
`company_selector`). Migration 0013 sets `company` to the current source
name on the enabled single-employer sources; We Work Remotely lists many
employers and is configured by the RSS/HTML employer extraction instead.

In the source form, a single-employer type suggests the source name in
the **Company** field. The suggestion follows the name only while the
field is untouched; once you edit it, a type or name change never
overwrites the typed value. RSS and HTML sources show **Company
(optional)** with "leave empty for an aggregator", and the field stays
empty for them. Saving a non-manual source without a company is allowed,
but the form warns that offers without company evidence will be stored
incomplete. The source list shows the declared company, then the single
company its offers resolve to, and "unattributed" when there is neither;
it never presents the source name as a company.

Migration 0021 repairs existing sources at upgrade time. A source without
a company declaration gains `config.company` only when all its usable
offers already resolve to exactly one company; the value is that
company's display name. Sources with no offers or with offers from
several companies are left unchanged and keep relying on the form
warning. The backfill is idempotent and preserves every other config key.
Take `jobwatch backup jobwatch.db.<timestamp>.bkp` before applying the
migration; `serve` and every other command also write a validated
pre-migration backup automatically.

### Supported source types

| Type | What it reads |
|---|---|
| `greenhouse` | Public board API `boards-api.greenhouse.io/v1/boards/{token}/jobs?content=true` |
| `lever` | Public postings API `api.lever.co/v0/postings/{site}?mode=json` (`api.eu.lever.co` when `region` is `eu`) |
| `ashby` | Public posting API `api.ashbyhq.com/posting-api/job-board/{org}` |
| `personio` | XML feed at `{tenant}.jobs.personio.de/xml` (or `.com`) |
| `workable` | Keyless widget API `apply.workable.com/api/v1/widget/accounts/{account}?details=true` |
| `bamboohr` | Public JSON listing `{subdomain}.bamboohr.com/careers/list` |
| `rss` | An RSS 2.0 or Atom feed, with an optional field mapping |
| `html` | A server-rendered listing page, with CSS selectors |
| `wttj` | Welcome to the Jungle company careers page: the page bootstrap is read for the Algolia index and credentials, then the index is queried |
| `manual` | No source. Offers enter through manual import (`source_id` is NULL) |

### Recognized board URLs

`add-source` and `add-sources` detect these URL shapes automatically:

- Greenhouse: `boards.greenhouse.io/<token>`, `job-boards[.eu].greenhouse.io/<token>`
- Lever: `jobs.lever.co/<site>`, `jobs.eu.lever.co/<site>`
- Ashby: `jobs.ashbyhq.com/<org>`
- Personio: `<tenant>.jobs.personio.de`, `<tenant>.jobs.personio.com`
- Workable: `apply.workable.com/<account>`, `<account>.workable.com`
- BambooHR: `<subdomain>.bamboohr.com/careers` (the `/careers/list`
  JSON endpoint is read; the board carries no descriptions)
- Welcome to the Jungle: `www.welcometothejungle.com/<lang>/companies/<slug>/jobs`
  (any path containing `/companies/`; the marketplace pages such as
  `/en/jobs` or `/fr/jobs-matches` are not company pages)

Some public API URLs are recognized too, for example
`boards-api.greenhouse.io/v1/boards/<token>` and
`api.lever.co/v0/postings/<site>`. RSS/Atom and HTML sources need
`--type`; RSS has a default mapping and accepts `--config`, while HTML
requires `--config` with at least `item_selector` and `title_selector`.

### Welcome to the Jungle company pages

Paste a WTTJ company careers page as the source URL and give it the
company name; nothing has to be extracted from the browser:

```sh
./jobwatch add-source https://www.welcometothejungle.com/en/companies/fabriq/jobs --name Fabriq
```

Each scan reads the page bootstrap once to discover the Algolia index,
its filter groups and its secured credentials, then pages through the
index (50 hits per request). The credentials rotate server-side and are
re-read on every scan, so there is never a key to paste or refresh. Two
debug-only config keys, `algolia_app_id` and `algolia_api_key`, override
the discovered credentials; use them only to reproduce a failure.

A page can list jobs from several linked organizations (for example a
local brand and its parent). The scan queries every organization the page
declares and links each offer to the organization that owns it, so an
offer URL may name a different company slug than the source URL.

Organizations renamed on WTTJ keep working: when the first page's total does
not match the page's job count, the scan reads the canonical slug of every
organization it was given from the organization record and retries once
(the `swile` page finds the jobs indexed under `lunchr`, including on
multi-organization pages).

The flow, its rationale and its known gaps are documented in
[SOURCE-DECISIONS.md](SOURCE-DECISIONS.md#welcome-to-the-jungle-milestone-10a).

### Config keys

Optional `--config` keys:

```sh
./jobwatch add-source https://jobs.lever.co/acme \
  --config '{"company":"Acme SAS","rate_limit_ms":5000}'
```

| Key | Meaning |
|---|---|
| `company` | Company name for offers of a single-employer source; required when the adapter reports no company. Migration 0013 sets it on the enabled seeded single-employer sources |
| `rate_limit_ms` | Minimum delay between requests to the host (default 2000; HTML sources never go below 5000) |
| `note` | Explanation shown on the sources page (used by the seeded disabled rows) |
| `board_token` / `site` + `region` / `org` | Greenhouse / Lever (`region: "eu"`) / Ashby board name, if it can't be derived from the URL |
| `tenant` + `language` | Personio tenant (if not in the URL) and optional feed language |
| `account` | Workable account slug (if not in the URL) |
| `subdomain` | BambooHR tenant subdomain (if not in the URL) |
| `url` | Optional careers page override (WTTJ); defaults to the source URL |
| `algolia_app_id`, `algolia_api_key` | WTTJ debug-only overrides of the credentials discovered from the page bootstrap |
| `item`, `title_field`, `link_field`, `description_field`, `location_field`, `company_field`, `uid_field` | RSS/Atom mapping. Paths are child element local names joined with `/` (e.g. `locations/location/name`); `@name` reads an attribute and `#text` reads text. Defaults cover RSS `<item>` and Atom `<entry>` |
| `employer` | Declarative employer rule for RSS/HTML sources that list several employers. `{"separator":":"}` splits `Employer: Role`; `field` (RSS) or `selector` (HTML) reads the employer from a separate element and strips the repeated prefix from the title |
| `item_selector`, `title_selector`, `link_selector`, `link_attr`, `location_selector`, `description_selector`, `company_selector`, `uid_selector`, `uid_attr` | HTML listing page CSS selectors. `item_selector` and `title_selector` are required; the listing is fetched at most every 5 s. Selectors use cascadia's CSS support, including `:has()` and `:haschild()` for item containers |
| `detail_description_selector` | Optional HTML detail-page selector. When set, an item's link is fetched (through the same 5 s minimum and robots.txt) only if its description is missing or still equals the listing text; the selected element becomes the description. Offers with a stored different text make no request. A blocked response (robots disallow, 401/403/429) stops detail requests for the rest of the scan without failing the source. Requires a stable `uid_selector`/`uid_attr` to skip later scans |

### Examples

RSS/Atom and HTML sources need `--type`:

```sh
./jobwatch add-source https://weworkremotely.com/remote-jobs.rss \
  --type rss --name "We Work Remotely" \
  --config '{"location_field":"region","employer":{"separator":":"}}'

./jobwatch add-source https://careers.example.com/jobs \
  --type html --name "Example careers" \
  --config '{"item_selector":"li.job","title_selector":"h2 a",
             "location_selector":".location","description_selector":".summary"}'

# Teamtailor feeds nest the location under tt:locations/tt:location;
# paths use local names, so the namespace prefix is omitted.
./jobwatch add-source https://careers.example.com/jobs.rss \
  --type rss --name "Example" \
  --config '{"location_field":"locations/location/name"}'

# Item containers can be selected with :has()/:haschild() when the
# listing has no stable class on the row itself.
./jobwatch add-source https://careers.example.com/jobs \
  --type html --name "Example careers" \
  --config '{"item_selector":"li:haschild(a[href^=\"/jobs/\"])",
             "title_selector":"a[href^=\"/jobs/\"] h2",
             "link_selector":"a[href^=\"/jobs/\"]"}'

# Summary listings whose detail page holds the full text: a stable uid
# lets later scans reuse the stored description instead of re-fetching.
./jobwatch add-source https://careers.example.com/jobs \
  --type html --name "Example careers" \
  --config '{"item_selector":"li.job","title_selector":"h2 a",
             "description_selector":".summary","uid_attr":"data-id",
             "detail_description_selector":".job-description"}'
```

A fresh database also contains disabled rows for Datadog/Cisco
(Workday), SAP (SuccessFactors) and the WTTJ marketplace pages with an
explanatory `note`; they are never scanned unless you enable them and
configure selectors.

### Bulk source registration

`jobwatch add-sources <file>` reads one URL per line and runs every URL
through the same detection and validation as `add-source`:

```sh
./jobwatch add-sources docs/REMOTE-SOURCES.txt
```

- Blank lines and lines starting with `#` are ignored. A `#` preceded by
  whitespace starts an inline comment (`... # note`); a `#` inside the
  URL is kept as a fragment (`https://example.com/jobs#openings`).
- Duplicate URLs in the file are refused (the first occurrence wins)
  and the remaining lines are still processed.
- A URL that is already registered, a duplicate line, an invalid URL or
  a page without a known ATS adapter never aborts the run. The final
  report has three groups: **added**, **already registered** and **not
  detected**. The not-detected URLs are also printed as a plain list at
  the end.
- `--disabled` registers the new sources disabled, like `add-source`.
- Only URLs of supported ATS boards (Greenhouse, Lever, Ashby, Personio,
  Workable, BambooHR) are detected. Plain career pages need
  `add-source --type html` or `--type rss` plus selectors/mapping.

The command exits successfully as long as the file can be read and the
database does not fail; the report is the result, not an error.

### Source decisions

The 57 URLs that `add-sources` could not detect were investigated one
polite fetch at a time. The outcome is recorded per URL in
[SOURCE-DECISIONS.md](SOURCE-DECISIONS.md): 19 underlying ATS boards, 5
RSS feeds, 5 server-rendered HTML listings, and 28 disabled sources with
an explanatory `note` (JS-only SPAs, Notion, candidate logins,
Workday/SuccessFactors/iCIMS/Pinpoint/Zoho, WTTJ marketplace pages,
robots.txt disallows, aggregators). Disabled sources are never scanned; their offers enter
through manual import. The Workable public search is one of them: its
France+remote query URL is disallowed by robots.txt, and the allowed
category pages are incomplete, so the per-company Workable boards remain
the supported surface.

### Polite fetching and source status

JobWatch honors `robots.txt` and spaces its requests. A source that
refuses access is marked `blocked`; any other failure marks it `error`.
Neither stops the scan of the other sources. A successful scan sets
`last_scan_status = ok`. Sources without an adapter are reported as
`skipped` and keep their previous status.

## Web UI

Built with React + TypeScript (Vite). The pages are:

- **Dashboard** (`#/`) — the Applications section (offers whose
  application state is neither `none` nor `saved`, most recent timeline
  activity first) and the Saved section (offers in the `saved` application
  state, most recently saved first). Both sections show offers regardless
  of listing state. Applications has one default-off **Hide closed
  applications** toggle that hides `negative` offers while keeping
  `applied`, `interview`, `offer`, `accepted` and `turned_down`. The
  toggle reports the closed count over every application, for example
  "Hide closed applications (8 of 20)" or "(8 hidden of 20)" while
  hiding; the count comes from two count-only requests, so it is correct
  even when the visible table is truncated. The toggle lives in the
  dashboard hash query as `#/?closed=1` and survives a reload; the old
  `listing` and `application` parameters are ignored.
  Applications has a Refresh button that scans only the enabled
  sources behind the currently visible applications: hidden applications,
  sources with only `none` or `saved` offers, and manual imports
  (`source_id` NULL) contribute no source. The button fans out over the
  existing per-source scan endpoint sequentially and reports per-source
  failures plus an aggregate summary. Hidden offers stay visible here
  because the Applications and Saved sections request
  `include_hidden=true`; hiding only narrows the discovery list. The
  incomplete page and its nav count, the company offers panel and the
  merge-candidate picker also include hidden offers. The Saved "Show all"
  link opens the offers page filtered to `application_state=saved`, sorted
  by save time.
- **Offers** (`#/offers`) — the full table with filters (application/offer
  state, remote policy, remote acceptance, minimum title/location affinity,
  a searchable company combobox, visibility, and debounced search), a column
  picker, header-click sorting (including the affinity sorts), a per-page
  selector and pagination. Search matches the title by case-insensitive
  substring and requires every whitespace-separated term, in any order;
  title terms ignore case and accents, so `ingenieur` finds "Ingénieur".
  The **Include descriptions** checkbox widens it to the stored description
  by literal substring and is kept as `search_in=all` in the URL. The
  **Hidden** filter
  excludes hidden offers by default, can include them, or can show only
  them (`hidden_only=true` in the URL). Each row has a **Hide** action
  that removes it optimistically and puts an **Undo** button in the
  toast; the offer page has the same action and shows a hidden marker. The header **Add offer** button opens a modal
  import form (URL fetch-and-prefill or manual fields). A successful import closes
  the modal, shows the success toast, refreshes the data and opens the new
  or matched offer's detail page. Title and location affinity badges show
  0–100 from the current profile; hover one to see the matched terms,
  weights and buckets. The remote column shows the detected policy with a
  ✓/✗ for whether the profile accepts it. The Application column adds a
  **Warn** (amber) or **Stale** (red) badge when the current stage exceeds
  its configured age; hover it to see whether the age is time in state or
  time without activity. Healthy applications show no badge. An offer in
  the **Interview** state shows one monospace tally bar per interview event
  (`I`, `II`, `III`, …) beside the pill; hover the bars to see the
  interview dates, oldest first.
- **Incomplete** (`#/incomplete`) — items a source could not normalize,
  with the item count, the source-reported company/title/location, the
  reason and source link. **Repair** opens a form that assigns a company
  and title (and optionally a location) while keeping the provenance,
  snapshots and notes. The top navigation shows the incomplete count and
  refreshes after scans and repairs.
- **Documents** (`#/documents`) — every stored PDF once, with its intrinsic
  metadata, first upload time and the offers that reference it. The page
  only lists, downloads and links back to offers; it offers no upload,
  rename or delete action.
- **Sources** — enable/disable with a row-end toggle switch, scan status,
  filters (enabled/disabled/all, type, scan status, debounced name search),
  a column picker, client-side header sorting, and a per-page selector.
  Selecting rows on the left enables **Delete selected** (one shared
  confirmation listing the names; offers and provenance links are kept and
  their `source_id` is detached) and **Refresh selected** (sequential scans
  through the same batch helper as Refresh all). Per-row Refresh/Edit/Delete
  are icon buttons with accessible labels. A source name links to its
  company page when a company with the same normalized name exists.
  Add/edit uses a modal whose config fields depend on the source type
  (Personio tenant, Workable account, BambooHR subdomain, RSS field
  mapping, HTML CSS selectors). Disabled seeded rows for the known-hard
  Workday/SuccessFactors rows, the WTTJ marketplace rows and the
  not-trackable sources show their explanation; the seeded Fabriq WTTJ
  company page is enabled and scannable.
- **Offer detail** — a two-column header panel: identity (company, title,
  editable application/offer state and location, title/location affinity
  badges, remote policy badge with profile acceptance, a staleness badge
  for the current stage, description version count, Merge/Split actions,
  and a possible-duplicate-offers notice for other complete offers with
  the same company and normalized title) on the left and an
  always-visible compact provenance list (links, source names, external
  UID, first/last seen) on the right. The merge picker marks those
  candidates with their sources and preselects the first, but merging
  remains an explicit confirmed action.
  Below it: a vertical timeline with backdating, notes optionally pinned to
  an event, a second **State history** timeline with each from → to
  transition, its source (Manual, Event, Scan, Merge, Migration), effective
  date and the time spent in the previous stage, plus the current stage's
  age; and a single-version description browser (prev/next, version
  dropdown, Scan/Manual origin badge, diff against the previous version)
  whose Add/Edit action uses the shared Edit/View editor. Adding a
  `CV sent` event opens the application (`applied`); adding `Rejected`
  closes it (`negative`). When the state changes, the toast names the new
  state. While the type is `Message received`, a **This is a rejection**
  checkbox records a single `rejected` event instead of a message.
  A **Documents** section attaches a PDF (2 MiB, kind `cv`,
  `cover_letter` or `other`), lists the documents with size, pages and the
  PDF's own dates, downloads them byte-for-byte, and detaches them after
  confirmation. The PDF's dates are labelled apart from the JobWatch first
  upload time and the time the file was attached to this offer; the
  browser's file modification time is never stored.
- **Company detail** — one two-column header block: identity (name,
  website, offer count, created time, attested keys, Edit/Delete company)
  and the dismissible possible-duplicate banner on the left; company notes
  (list, add, delete) on the right. The columns stack at 900px. The offers
  panel below has its own debounced search, header-click sorting
  (server-side `company_id` query), per-page selector and pagination.
  Merging always asks which company row to keep; nothing is merged
  automatically.
- **Settings** (`#/settings`) — the target role and geography, split into
  **Profile**, **Title terms**, **Places**, **Remote**, **Tracking** and
  **Layout** tabs. Profile holds the name, labels and 3/5 bucket scale;
  Title terms holds bucket plus numeric weight rows; Places renders the
  shared place tree with one employment-fit value per place, inherited
  values shown muted with their ancestor, explicit values editable and
  clearable, and a non-blocking hint when a child is weaker than its
  parent; the `Add under` menu lists only places whose kind accepts a
  child. Remote holds the accepted policies; Tracking edits the
  application-age rules; Layout edits the Offer page template. Places also
  adds a place under a parent, renames it, edits aliases (saved
  immediately in the shared vocabulary), and deletes a leaf after
  confirmation; a place with children cannot be deleted until they are
  removed. A caret on globe, region and country rows collapses the
  subtree, and the collapsed state survives reopening Settings. Switching tabs preserves unsaved edits, one
  **Save profile** applies every profile tab, and the active tab is kept
  in the URL as `?tab=<id>`; the old `tab=location` and
  `tab=description` URLs open Places. Validation switches to the first
  offending tab and marks every invalid tab. Explanatory text states that
  a value measures how plausible an employer based there is, that a higher
  value is better, why deeper is stronger, that values inherit from the
  nearest ancestor, that they affect location affinity only and never the
  remote policy, that unmapped text scores nothing, and that the value
  does not verify work authorization or in-country-only hiring. Saving
  applies to the next offer read.
  **Tracking** edits one age rule per application state: a clock (**Time
  in state** or **Since last activity**), a warning threshold and a stale
  threshold in whole days, with its own **Save tracking rules** button.
  Seeded defaults are applied 14 warn / 30 stale in state, interview 7/14
  since last activity, and offer 5/10 in state; saved, none and terminal
  states are 0/0 (off). Zero disables a level, and a warning may not
  exceed a non-zero stale threshold. The same values drive the badges in
  the offers list, dashboard and offer header.
- **Interview prep** (`#/interview-prep`) — a personal FAQ of anticipated
  interview questions and prepared answers. Entries are grouped into one
  section per category, sorted alphabetically with "Uncategorized" last; a
  small amber "No answer" badge marks entries still waiting for a prepared
  answer. Drag an entry within its section to reorder it, or onto another
  section to change its category; the new order/category is saved through
  the API and survives a reload. Drag a section header to reorder the
  sections themselves — that order is only a browser preference stored in
  `localStorage` and restored on load, and "Reset to alphabetical" clears
  it. Questions form an accordion; expanding one renders its answer. Add
  and Edit share a modal with a question input, a category dropdown
  (existing names plus "Add new category…"), and one large markdown
  editor with an Edit/View toggle; Delete asks for confirmation. Duplicate
  questions are allowed. Answers are stored as markdown plaintext and
  rendered by a small built-in renderer (headings, bold, italic, inline
  code, fenced code blocks and lists) that never injects HTML, so raw HTML
  is displayed literally.

The table pages keep their view in the hash-route query string.
`#/offers`, `#/sources` and `#/companies/:id` restore active filters,
search, `sort`, `order`, `page` and `per_page` on load and rewrite the
URL as the user changes them. Unknown or invalid values fall back to the
defaults, and clearing filters removes their parameters. Examples:
`#/offers?q=sre&remote_policy=remote&application_state=saved&sort=saved&order=desc&page=2&per_page=20`
and `#/sources?enabled=disabled&status=error&q=board`. Search scope and
visibility round-trip as `search_in=all`, `include_hidden=true` or
`hidden_only=true`. The old `#/offers?saved=true` preset is gone; use
`application_state=saved`.
Page-size defaults are 50 for
the Offers page, 20 for the Sources page and 20 for the company-page
offers panel; the choice is also remembered in `localStorage`
(`offers.perPage`, `sources.perPage`, `companyOffers.perPage`). Column
pickers store the hidden column names in `offers.columns` and
`sources.columns`, so newly added columns stay visible for existing
users, and the last visible column cannot be hidden.

Saving is the `saved` application state, not a separate bookmark. Setting
an offer to `saved` records the save time in `saved_at`; moving it to any
other state clears that timestamp. A saved offer is not an application,
so it stays out of the Applications section and its refresh scope until
you move it to `applied` (or another real stage).

Success/error toasts, loading indicators and confirmation dialogs are
shared across the pages; every destructive action asks first. The header
theme button cycles **System → Light → Dark**; its tooltip names the
current mode and the next one. **System** is the default and follows the
operating system, while the other two pin the palette. The choice is
stored in `localStorage` (`jobwatch.theme`) and applied before the first
paint, so a reload does
not flash the other palette. The sidebar navigates; scan actions live on
the Sources page and in the Dashboard Applications section.

For the two-process development setup, see the Development section of the
[README](../README.md#development).

## Manual import

```sh
# A bare URL: title/company/location/description are extracted from
# JSON-LD, Open Graph/meta tags or the page title.
./jobwatch import https://www.linkedin.com/jobs/view/123

# URL plus explicit fields (no page fetch), or --no-fetch to force this
./jobwatch import https://www.linkedin.com/jobs/view/123 \
  --company "Qonto" --title "SRE (H/F)" --location "Paris"

# JSON object or array, inline, from a file, or from stdin
./jobwatch import '{"company":"Qonto","title":"SRE","url":"https://example.com/job"}'
./jobwatch import offers.json
cat offers.json | ./jobwatch import -
```

JSON fields are `company` and `title` (required for raw JSON), `location`,
`url` and `description`. If the URL already belongs to an offer, the
import attaches to that offer instead of creating a duplicate; a new URL
creates a new offer even when the company and title match another one.
When a page cannot be read, the API returns the extracted fields to the
UI's manual fallback; the CLI asks for `--company`/`--title` (or
`--no-fetch`).

Aggregator and candidate-only pages are deliberately not scraped:
FlexJobs, RemoteMore, the `my.greenhouse.io` dashboard, The Product
Crew, Welcome to the Jungle matches and Jobgether either require a
candidate account or render matches client-side. When you find an offer
there, copy its public URL and paste it into **Offers → Add offer**
(click **Fetch & import**), or run `jobwatch import <url>`; if the page
is login-gated or has no usable metadata, enter company and title
manually in the same form or with `--company`/`--title`. If the offer
also exists on a company ATS board,
register that board instead so future scans track it automatically. See
[SOURCE-DECISIONS.md](SOURCE-DECISIONS.md#aggregators-milestone-5c).

## Offer and application states

### Offer states

- `active`: seen in the latest scan.
- `disappeared`: no longer listed on any source. Scans never delete offers.

A description edit is not an offer state. Every distinct version is kept
as a snapshot with its scan/manual origin; the detail page browses the
versions and shows the added/removed lines against the previous one.

The full transition table, including reappearance and multi-source
behavior, is in [DATA-MODEL.md](DATA-MODEL.md#offer_state-written-by-scans-and-imports).

### Application states

`none` is the default. The other values are `saved`, `applied`,
`interview`, `offer`, `accepted`, `turned_down` and `negative`. Manual
transitions are free-form from the UI or `PATCH /api/offers/:id` and
create no timeline event. Creating a timeline event also applies its
transition: `cv_sent` sets `applied` from `none`, `saved` or `negative`;
`rejected` sets `negative` from any state; `ghosted` sets `negative` from
`applied` or `interview`; `interview` sets `interview` from `none`,
`saved`, `applied` or `negative`, and never downgrades `interview`,
`offer`, `accepted` or `turned_down`. A scheduled interview dated in the
future advances the stage immediately and takes effect at the recording
time; the timeline keeps the future date. A successful scan also ghosts
an `applied` or `interview` offer whose listing disappears: it records
one `ghosted` event and closes the application. Offers that disappeared
before this behavior existed are not backfilled, and existing offers are
not backfilled into `interview` either. A repeat scan does not recreate
the event. Editing or deleting an event never recomputes the state.
`state_changes` keeps an append-only history of every real transition
(manual, event, scan ghost, adopted merge state) with its effective and
recorded times; setting a state to its current value records nothing.
`state_changed_at` is the effective entry time of the current stage.
`saved` maintains `saved_at`; `none` and `saved` are not applications. See
[DATA-MODEL.md](DATA-MODEL.md#application_state) and
[DATA-MODEL.md](DATA-MODEL.md#state_changes).

## Classification and search profiles

Every scan and import stores offer facts only: title, location,
description and the `remote_policy` derived from the location and
description by a fixed detector. Title and location affinity are computed
when an offer is read, from the search profile:

- **Title affinity** adds the weights of the profile's title terms that
  match the title.
- **Location affinity** reads the location as top-level alternatives
  (`;`, `·`, `|`, `/`, parentheses; a comma or `" - "` binds a qualifier,
  so `Paris, France` and `Remote - Europe` stay whole). Each alternative
  resolves to at most one place through the shared vocabulary, most
  specific related match first. Every alternative uses that place's single
  employment-fit value; the detected remote policy is only an acceptance
  filter and never changes the score. Values are absolute and inherited
  from the nearest ancestor, never summed; the best alternative wins and
  the score is clamped to 0–100. Description
  geography is scored only when the location resolves no place, and
  unmapped text scores nothing. Description phrases still drive the fixed
  remote detector; description places never do.
- **Remote policy** is the detected fact; the profile accepts or rejects
  each policy with a checkbox.

Edit the profile on the Settings page (`#/settings`) or through
`PUT /api/search-profiles/:id`; `GET /api/places` returns the shared
hierarchy. A profile change applies to the next read; there is no
reclassification command and no stored score. Offers scanned before the
remote-policy change can be refreshed with `./jobwatch rederive-policy`
(dry run) and `--apply`. Offer lists can be filtered by minimum
title/location affinity and by remote acceptance. The three signals and
the reasons are described in
[ARCHITECTURE.md](ARCHITECTURE.md#classification-internalclassify).

## Re-attribution

Scans never rewrite the company or title of an existing offer, so an
adapter that starts extracting an employer or a canonical title does not
change offers recorded before the fix. `reattribute` corrects them
explicitly:

```sh
./jobwatch reattribute --source 36   # one source by ID
./jobwatch reattribute --all         # every enabled source (the default)
```

It re-fetches the source, matches stored offers by `(source, uid)` and
writes the adapter's current company and title. Events, notes, snapshots,
application/listing states and `last_seen_at` are preserved; the
classifier is re-run for the new title. The command is idempotent, skips
user-repaired offers and offers with no current uid match, and reports
per source how many offers moved, stayed unchanged or were skipped, plus
any company left without offers. An emptied company stays in the
database for you to delete.

## Remote-policy re-derivation

```sh
./jobwatch rederive-policy           # dry run: prints the transition counts
./jobwatch rederive-policy --apply   # writes the differing stored policies
```

The fixed detector is run again over every offer's location and
description. The dry run reads only and writes nothing; it reports counts
such as `hybrid -> remote: 125`. Run `--apply` to store the changed
policies in one transaction; `updated_at` is not bumped. The command is
idempotent: a second `--apply` reports `0` changes. Take a backup first,
and run it after the place-vocabulary migration so offers scanned before
the change do not keep a stale policy until their next sighting.

## Backups

```sh
./jobwatch backup ~/backups/jobwatch-$(date +%F).db
```

This is safe while `serve` is running. The copy is reopened read-only and
checked (`PRAGMA integrity_check`, `foreign_key_check`, applied
migrations); a failed copy is removed and the command exits non-zero. The
backup is a normal SQLite file; point `--db` at it to use it. Attached PDF
documents are stored in the same database, so one copy carries them too.

Every CLI command also makes an automatic pre-migration backup. When the
database already has applied migrations and this binary ships a newer one,
a validated copy named `<db>.<UTC timestamp>.pre-<version>.bkp` (for
example `jobwatch.db.20261128T101500.123456789Z.pre-0019.bkp`) is written
next to the database before the migration runs. A retried failed migration
gets a new name instead of overwriting the first copy. A fresh database and
a database that is already current are not backed up, and if the backup
cannot be written or validated the command aborts without migrating.

## Vacuum

```sh
./jobwatch vacuum
```

`VACUUM` rewrites the database file and reclaims the pages freed by
dropped tables (migration 0023 drops the former full-text index). It
needs exclusive access, so stop `serve` first and take a backup. The
command prints the file size before and after and refuses with a clear
message when another process holds the database. The data and schema are
unchanged; only the file layout is rewritten.

## Command reference

| Command | Description |
|---|---|
| `serve [--port 8080] [--addr 127.0.0.1] [--unsafe-bind] [--allow-host H]` | Start the local server: REST API under `/api` and the SPA at `/` |
| `scan [all\|<source-id>]` | Scan all enabled sources (default) or one source by ID. Exits non-zero if a source failed |
| `add-source <url> [--name N] [--type T] [--config JSON] [--disabled]` | Register a source |
| `add-sources <file> [--disabled]` | Register every recognized URL in a file; reports added / already registered / not detected |
| `list [--offer-state S] [--app-state S] [--limit N] [--sources]` | List offers (most recently seen first) or sources |
| `import <url \| json \| file.json \| ->` | Add an offer seen elsewhere. A bare URL is fetched for JSON-LD/Open Graph/title metadata (`--no-fetch` disables); JSON fields can be supplied manually |
| `reattribute [--all \| --source <id>]` | Re-fetch a source and move offers matched by `(source, uid)` to the company and title the adapter now reports, preserving history; `--source` accepts a disabled source |
| `rederive-policy [--apply]` | Re-derive every offer's stored `remote_policy`; without `--apply` it is a dry run that writes nothing |
| `backup <dest>` | Write and validate a consistent copy of the database (must not exist) |
| `vacuum` | Rewrite the database file to reclaim free pages; stop `serve` first |

All commands accept the global `--db <path>` flag (default
`./jobwatch.db`). Run `./jobwatch <command> --help` for the exact flags.

### Command examples

```sh
# A fresh database already seeds the 71 sources decided in Milestones
# 5a/5b/6a/10a (39 enabled ATS/RSS/HTML/WTTJ, 32 disabled with a note).
# Add extras:
./jobwatch add-source https://boards.greenhouse.io/gitlab --name GitLab
./jobwatch add-source https://jobs.lever.co/spotify --name Spotify
./jobwatch add-source https://jobs.ashbyhq.com/linear --name Linear
./jobwatch add-source https://acme.jobs.personio.de --name Acme
./jobwatch add-source https://apply.workable.com/acme --name Acme
./jobwatch add-source https://acme.bamboohr.com/careers --name Acme
./jobwatch add-source https://www.welcometothejungle.com/en/companies/fabriq/jobs --name Fabriq

# or register every recognized URL from another bookmark list
./jobwatch add-sources docs/REMOTE-SOURCES.txt

# Start the web UI (or scan headlessly with ./jobwatch scan)
./jobwatch serve
# → http://127.0.0.1:8080

# Bind a non-loopback address only deliberately; the API has no auth.
./jobwatch serve --addr 192.168.1.20 --unsafe-bind

# Wildcard bind: the UI works at the machine's own interface addresses and
# hostname. Allow a proxy or tunnel domain explicitly (repeatable).
./jobwatch serve --addr 0.0.0.0 --unsafe-bind --allow-host internal.example

# Headless usage still works
./jobwatch scan
./jobwatch list                  # ID, company, title, location, remote, accepted, title/location affinity, states
./jobwatch list --offer-state disappeared
./jobwatch list --sources        # includes notes on disabled seeded sources
./jobwatch reattribute --source 36   # move old We Work Remotely offers to their employers
./jobwatch reattribute --all         # reattribute every enabled source
./jobwatch rederive-policy           # dry run of stored remote policies
./jobwatch rederive-policy --apply   # write the changed policies
./jobwatch backup ~/jobwatch-$(date +%F).db   # validated copy
```

### Command flags

| Command | Flags |
|---|---|
| `serve` | `--port` (default 8080), `--addr` (default `127.0.0.1`), `--unsafe-bind`, `--allow-host` (repeatable) |
| `scan` | none; argument `all` or a numeric source ID |
| `add-source` | `--name`, `--type`, `--config` (JSON object), `--disabled` |
| `add-sources` | `--disabled` |
| `list` | `--offer-state`, `--app-state`, `--limit` (default 100; `0` = no limit), `--sources` |
| `import` | `--company`, `--title`, `--location`, `--description`, `--no-fetch` |
| `reattribute` | `--all` or `--source <id>`; no argument |
| `rederive-policy` | `--apply`; no argument |
| `backup` | none; destination must not exist |

Field flags cannot be combined with a JSON array. `scan` exits non-zero
when at least one source failed. `add-sources` exits zero when some URLs
were not detected; file and database errors still fail.

`serve` binds `127.0.0.1` by default. `--addr` accepts `localhost`,
`127.0.0.0/8` and `::1`; any other address (including `0.0.0.0`) is
refused unless `--unsafe-bind` is passed, and that flag prints a warning
on stderr. The REST API accepts `Host` values of `localhost`, any name
ending in `.localhost`, loopback addresses, the bound address and every
`--allow-host` entry; a wildcard bind also accepts the machine's interface
addresses and hostname. Any other `Host` is rejected
(`403 forbidden_host`), as is a foreign `Origin` on writes
(`403 forbidden_origin`) and a non-JSON body (`415 unsupported_media_type`).
`--allow-host` takes a host name or IP address with an optional port, can
be repeated, and is validated before the database is opened; use it for a
reverse proxy or tunnel domain, for example
`--allow-host jobwatch.devtunnels.ms`.

## Using the agent skill

Every `v*` release attaches a stable
[`jobwatch.skill`](https://github.com/stepbeta/jobwatch/releases/latest/download/jobwatch.skill)
archive: an Agent Skills package with a top-level `jobwatch/` folder
containing `SKILL.md`, `references/`, `scripts/` and `LICENSE`.

1. Download `jobwatch.skill` from the latest release.
2. Add it to your agent host's skills location as that host documents:
   upload the archive when the host accepts a `.skill` file, or extract
   the `jobwatch/` folder into its skills directory.
3. Start a new session and ask the agent about JobWatch. The skill's
   bootstrap locates or installs the binary, starts `serve` with an
   explicit `--db` path, and reports the UI URL.

The frontmatter declares the compatibility requirements: Python 3
(standard library only) for `scripts/jobwatch_ctl.py`, network access to
GitHub releases to download the binary, and a host that can run the
JobWatch binary on Linux, macOS or Windows. The helper is the default
path; its `locate`, `status` and `check-update` calls are read-only.

If no Python 3 interpreter is available, follow
[`skill/jobwatch/references/manual-install.md`](../skill/jobwatch/references/manual-install.md):
it pins an explicit release tag, verifies the SHA-256 against
`sha256sums.txt`, sets the executable bit on Unix and starts the server
with `--db <path>`. That fallback is not the default path.

Everything stays local: the skill reads and writes through the REST API
or the CLI and never sends application data, contacts or documents to an
external service; its only outbound requests are the GitHub release
lookups and downloads. The API has no authentication, so do not enable
`--unsafe-bind` or bind to a non-loopback address.

## Smoke test

`go test ./internal/api -run TestSmokeFlows -v` runs the documented flow
(add source → scan a recorded Workable fixture through the real adapter →
classify → set application state → add a backdated timeline event). The
manual UI steps for a live source are in
[SMOKE-TEST.md](SMOKE-TEST.md).

## See also

- [README](../README.md): what JobWatch is, requirements, build and quick start
- [SPEC.md](SPEC.md): product specification and revisions
- [ARCHITECTURE.md](ARCHITECTURE.md): components, adapters, scan pipeline, classifier internals
- [DATA-MODEL.md](DATA-MODEL.md): tables, fingerprints, state machines
- [API.md](API.md): REST endpoints, parameters and errors
- [MILESTONES.md](MILESTONES.md): progress, deviations and known gaps
- [SMOKE-TEST.md](SMOKE-TEST.md): automated and manual smoke-test steps
- [SOURCE-DECISIONS.md](SOURCE-DECISIONS.md): per-URL source decisions
