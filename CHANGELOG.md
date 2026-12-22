# Changelog

## Unreleased

### Application journey story (OpenSpec change `application-journey-story`)

#### Added
- The journey page now draws one **story** view: a node-and-link Sankey that
  starts from the cohort (`Applications`), then a stage node per column
  (`Interview 1..N` up to the range's highest round, `Offer`) with the outcome
  nodes that stopped at the previous stage below it; one contiguous ribbon
  bundle per move, and the cohort's `Accepted`, `Turned down`, `Waiting`,
  `Rejected` and `Ghosted` totals in the right gutter. Every node and total
  prints its count, so the picture reads without hovering, and the zero tail
  (`Offer`, `Accepted`, `Turned down`) stays as a short greyed lane labelled
  0.
- One ribbon per application, stroked in the colour of the stage it enters
  (interview rounds share the interview colour) and with a distinct dash
  texture for Ghosted. A contact-first application enters through the cohort
  like every other application, with no separate inbound band.
- Hover or keyboard focus highlights one ribbon, dims the rest and fills a
  polite detail panel with the company, title, applied (or inbound) date,
  each round date and the outcome date or silent days; activating the ribbon
  opens the offer. The figure also carries a visually hidden summary of the
  cohort and every band's count.
- The day clock now discloses the fixed picture instead of redrawing it: each
  ribbon is drawn up to the milestone dated on or before the cursor, the
  waiting tail with its last stop, band counts never change, a day without
  milestones changes nothing, and the finished picture is the static one.
  Before the range end a polite progress line reports how many applications
  are drawn.

#### Changed
- A journey's terminal outcome is read from its last milestone: `accepted`
  and `turned_down` close the story, a `negative` row is Ghosted when its
  recorded `cause` is `ghosted` and Rejected otherwise, and an application
  with no terminal milestone waits with its silent days measured against the
  range end. A round scheduled after the range end no longer pulls the
  interview stage entry out of the range, so an application waiting in the
  interview stage at the cutoff stays there.
- A node's links are stacked by the node they enter and leave, so the
  applications that make the same move stay together in one bundle. A link is
  stroked with the stage it leaves (a death takes its sink's colour), so only
  the applied colour starts at the Applied column.
- The chart keeps its intrinsic size, so one ribbon is always one unit thick
  and a larger cohort scrolls instead of shrinking.
- The page chrome is compact: the range control sits in the page header and
  the day clock sits under the chart, and the detail below the figure prints
  the dates under labelled captions with the outcome as a state-coloured chip.

#### Removed
- The Flow map, the current-stage bars, their projections and tests, the
  Flow/Counts tablist and the `view` URL parameter. A stale
  `view=flow|counts` link now simply opens the story.

### Application journey insights (OpenSpec change `application-journey-insights`)

#### Added
- `GET /api/stats/journey` returns the application cohort and, per offer,
  its derived milestone journey (`kind`, effective time, interview round,
  negative cause). `from`/`to` are `YYYY-MM-DD` calendar days in the
  server's local zone: `from` selects the cohort and `to` caps the drawn
  milestones; a malformed date or an inverted range is
  `400 validation_failed`.
- Journeys are reconstructed on every read from `state_changes` (stage
  entries) and `events` (interview rounds and application evidence). A
  contact-first offer with no `applied` stage and a preceding
  `message_received` event enters at `inbound`; a hand-moved saved offer
  keeps its `saved` entrance. Nothing is migrated, cached or written.
- A new **Your journey** page (`#/journey`) sits between Interview prep and
  Settings. Its date range selects the cohort (`from`) and caps the drawing
  (`to`), with an explicit All option; Flow/Counts tabs and the range
  persist in the URL, and a range with no applications shows an
  explanatory empty state. *Superseded by the story view; the page now
  persists only the range.*
- The Flow view draws the cohort as a fixed SVG map: every state node is
  present, interview rounds stack upward (`Interview 1..N` from the range's
  highest round), and the smaller dashed `Inbound` node appears only for
  contact-first applications. Hops are aggregated across offers, edge width
  grows with the number of hops, bypasses such as `None → Applied` are
  drawn, and unreached nodes are greyed. Each node carries its label and
  reaching count, and a textual summary lists reached and unreached nodes.
  *Superseded by the story view.*
- The Counts view shows one bar per state and interview round (no `None`
  bar), all on one shared scale. Each bar holds the number of offers at
  that stage at the cursor, stays greyed until the stage first holds an
  offer, and the caption reports how many of the cohort's applications have
  started. *Superseded by the story view.*
- Both views share one day-stepped clock. Play from the finished picture
  restarts at the range's first day, 1×/2×/4× speeds change the tick, and
  pause, replay and a scrubber work in either view. The cursor stops at
  `to`, switching views keeps the day but stops playback, changing the
  range resets to the new finished picture, and nothing autoplays.
  *Superseded: the clock now discloses the story instead of redrawing two
  views.*
- Every sidebar entry now shows a decorative inline icon beside its label
  (`currentColor`, hidden from assistive technology), so each link's
  accessible name stays its label; the pending Incomplete count is exposed
  as a description. The collapsed horizontal sidebar keeps the icons and
  labels on one line.

#### Fixed
- The journey map keeps its `Inbound` entrance in the range's node set and
  greys it until the playback cursor reaches it instead of adding the node
  mid-playback. The Flow/Counts tabs and their panel are ARIA-associated,
  the tabs are hidden together with the panel while loading or when the
  cohort is empty (so `aria-controls` always resolves), and the URL always
  records the selected view, including the default `view=flow`.
  *Superseded by the story view.*
- Journeys now follow their recorded state chain instead of trusting
  effective time alone: the entrance is the origin state of the earliest
  transition (any of the eight states, `None` when there is no history) and
  a transition is accepted only when it starts at the stage the journey
  currently holds. A `cv_sent` backdated before the save that recorded it
  therefore ends the journey on `Applied`, not `Saved`.
- Every application state has its own colour, defined once per theme as a
  CSS custom property and consumed by graph nodes, edge strokes and bar
  fills. Interview rounds share the interview colour and `Inbound` keeps
  the muted dashed style. *Superseded by the story view, which reuses the
  same properties on its ribbons and band counts.*
- Counts bars are scaled against the cohort size of the range instead of
  the largest bar at the cursor, so a bar's length is the share of
  applications it holds and playback does not rescale every bar when the
  largest stage changes. *Superseded by the story view.*

### Apache-2.0 license and agent skill (OpenSpec change `add-license-and-agent-skill`)

#### Added
- JobWatch is now licensed under Apache-2.0. The unmodified license text
  ships in `LICENSE`, the README has a license section, and
  `web/package.json` declares `Apache-2.0`.
- The Agent Skill is maintained in the repository at `skill/jobwatch/`
  (`SKILL.md`, `references/`, `scripts/`, `evals/`). The helper stays a
  Python 3 standard-library script, the frontmatter declares the license
  and runtime requirements, the bootstrap tries `python3`, `python` and
  `py -3`, and `references/manual-install.md` covers hosts without Python.
  Evaluation fixtures are committed through a `.gitignore` exception
  scoped to `skill/jobwatch/evals/**/files/*.db`.
- `scripts/package-skill.sh` and `make skill` build the lean
  `dist/jobwatch.skill` archive from the skill source: `SKILL.md`,
  `references/`, `scripts/` and the root `LICENSE`, with no `evals/`.
  The CI `Skill` job runs the same script and asserts the archive
  manifest.
- Every `v*` release builds `jobwatch.skill` before the checksum step,
  copies `LICENSE` into every binary archive, and includes the skill in
  `sha256sums.txt`. The README and `docs/USAGE.md` explain the stable
  download link, the Python 3 requirement and the manual fallback;
  `docs/ARCHITECTURE.md` and `docs/MILESTONES.md` record the new assets.

#### Changed
- The skill packaging script validates the `SKILL.md` frontmatter as
  strict plain scalars: leading YAML indicators (including `- `, `? `,
  `]`, `}`, `,`), `: ` inside a value, comment markers, tabs, duplicate
  fields and trailing whitespace are rejected, and CI runs negative
  fixtures that must fail. `zip` and `unzip` are documented build
  prerequisites, and the one-off `jobwatch-skill.zip` at the repository
  root is gitignored.

### Interview stage tracking (OpenSpec change `interview-stage-tracking`)

#### Added
- Creating an `interview` event now moves an offer from `none`, `saved`,
  `applied` or `negative` to `interview`; `interview`, `offer`, `accepted`
  and `turned_down` are left unchanged. Leaving `saved` clears `saved_at`,
  and a backdated interview reopens a rejection like `cv_sent` already did.
- `GET /api/offers` and the company offer list carry `interview_count` and
  `interview_dates` for the offer's `interview` events, including
  future-dated ones. The dates are sorted oldest first, and the detail
  payload omits both listing-only fields.
- The offers table, the company offers table and the dashboard Applications
  table show the count as one tally bar per interview (`I`, `II`, `III`, …)
  next to the Interview pill only while the state is `interview`. The badge
  tooltip lists the event dates; the badge is hidden in every other state
  and at zero.

#### Changed
- Event-driven state transitions never take effect in the future. The
  effective time is the event's `occurred_at`, or the recording time when
  the event is dated ahead, so a scheduled interview advances the stage
  immediately while the timeline keeps its future date. `state_changed_at`
  and `state_changes.occurred_at` can no longer be future-dated.
- Existing offers are not backfilled: an offer with interview events but a
  different stored state keeps that state until the user changes it.

#### Docs
- `docs/DATA-MODEL.md`, `docs/ARCHITECTURE.md`, `docs/USAGE.md` and
  `docs/API.md` describe the new transition, the effective-time clamp,
  `interview_count`, `interview_dates` and the tally-bar badge.

### Location place hierarchy (OpenSpec change `location-place-hierarchy`)

#### Added
- Migration `0024_place_hierarchy.sql` adds the shared place vocabulary:
  `places` (single-parent tree of globe, regions, countries, cities and
  timezones), `place_aliases` (unique normalized alias) and the first
  per-profile place-value table. It seeds 71 places and 83 aliases from
  the 0015 location and description terms.
- Migration `0025_single_fit_value.sql` replaces that table with one
  employment-fit value per profile and place
  (`profile_id`, `place_id`, `value`), moves the timezone nodes under
  Europe, and reseeds the default profile with the 13-value ladder:
  France 50, Europe/EMEA 35, UK/Switzerland 25, globe 20, and
  APAC/LATAM/North America/Asia/Oceania/US/Canada 0. Cities, timezones
  and most countries inherit.
- `internal/places` loads and validates the shared vocabulary (one globe
  root, one parent per place, no cycle, one alias owner per normalized
  alias, at least one alias per place). `Resolve` matches whole tokens,
  prefers the deepest related place and otherwise the longest span;
  `Value` returns the nearest ancestor-or-self fit value without adding.
- `model.SplitLocation` splits the full location grammar and backs
  `LocationBucket`; `model.SplitAlternatives` keeps a comma and `" - "`
  inside an alternative. A golden fingerprint list pins offer identity
  across the refactor.
- `classify.Score` takes the shared vocabulary and scores each top-level
  location alternative with its place's single fit value, takes the
  highest and clamps to 0–100. The detected remote policy is only an
  acceptance filter, so remote and onsite offers in the same place score
  identically. Description places are a fallback only; description phrases
  still drive policy.
- Tests cover alternative aggregation, policy independence, description
  fallback, the 4628/4620/anywhere fixtures, read-time profile changes,
  per-profile isolation and legacy term rows being ignored.
- Profile loading returns title terms and place values; legacy location
  and description rows stay in the database but are never loaded, written
  or scored.
- `jobwatch rederive-policy` re-derives stored remote policies with a dry
  run, `--apply` and an idempotent second pass.
- `GET /api/places` returns the nested hierarchy. The place vocabulary is
  editable: create, rename/move/kind change, alias add/remove and guarded
  leaf delete, with parent-kind, child-kind, cycle and alias-uniqueness
  checks. Deleting a leaf removes its aliases and profile values in one
  transaction, refuses while children remain, and never touches offers.
- Search-profile payloads read and write `places` as `place_id`/`value`;
  omitting the field keeps stored values and unknown places or values
  outside −100..100 are rejected without touching the profile.
- `match_reasons.location` carries the winner, the resolved alternatives,
  the unmapped alternatives and `source`, instead of a flat term list.
- The Settings editor replaces the Location terms and Description tabs
  with a Places tree: one editable `fit` column, inherited values shown
  muted with their ancestor, a weaker-than-parent hint, add/rename/delete
  and alias controls, and the explanation of employment fit, inheritance,
  deeper-is-stronger, the affinity-only effect, unmapped text and the
  work-authorization/in-country-only caveat.
- The offer location tooltip groups reasons by alternative, marks the
  winner with its value and policy, lists unmapped text and names the
  description fallback.
- Corpus run on a copy of the 4,989-offer database: average affinity 23.8,
  zero bucket 1,581, 35–69 bucket 2,148; no offer, company or provenance
  row changed and stored policy mismatches were 0.
- The place vocabulary is editable through the API and the Places tab:
  create under an allowed parent, rename/move/change kind with parent,
  child-kind and cycle checks, add/remove aliases immediately, and delete
  a leaf after confirmation. A delete with children is refused and lists
  them; a leaf delete removes the place, aliases and profile values in one
  transaction and never touches offers.
- Place actions are icon-only buttons (rename, aliases, delete, clear)
  with accessible names naming the action and place. Globe, region and
  country rows get a caret that collapses the subtree, the collapsed ids
  persist in `localStorage`, and the `Add under` menu lists only parents
  whose kind accepts a child.
- Migration 0026 sorts Europe's timezone rows after its countries, so the
  tree no longer interleaves them. The caret slot is reserved on every
  row, keeping sibling names aligned and cities visibly deeper than their
  country.
- Migration 0027 moves Europe under EMEA (the broader region) and orders
  the globe's children as EMEA, APAC, LATAM, North America. EMEA and Europe
  both carry 35, so inherited values do not change.
- The `Add under` menu restores dash indentation and follows the table's
  tree order.

#### Changed
- `docs/DATA-MODEL.md`, `docs/ARCHITECTURE.md`, `docs/API.md`,
  `docs/USAGE.md` and the `docs/SPEC.md` §6 pointer describe one fit value,
  inheritance, the ladder and the editable vocabulary.
- `docs/ARCHITECTURE.md` and `AGENTS.md` name `internal/places` and its
  responsibilities.
- `model.LocationBucket` uses `model.SplitLocation` but keeps its
  historical first-segment output, including the middle dot staying
  inside a bucket segment, so existing offer fingerprints do not change.
- `internal/places` resolves a city over its multi-token country name
  (`London, United Kingdom` → London) while still preferring the longest
  unrelated alias.

#### Fixed
- The place-matching requirement and design decision now say the most
  specific ancestor-related place wins first; otherwise the longest token
  span wins. Matching tests, the city-over-country scenario and the code
  agree.
- Added scenario tests for read-time profile changes, per-profile value
  isolation, place edits surviving a tab switch, a place validation error
  opening the Places tab, alias-on-next-read, adding a timezone under a
  region, moving a leaf city to a new parent (inheritance follows it) and an
  explicit place value surviving a rename.

### Repository security hardening

#### Added
- `SECURITY.md` documents private vulnerability reporting, and the
  repository now accepts reports through GitHub security advisories.
- `.github/CODEOWNERS` assigns every path to the maintainer, and
  `.github/dependabot.yml` opens weekly grouped updates for Go modules,
  the web frontend and GitHub Actions.
- `make tools` installs gitleaks into the gitignored `bin/`, and the
  `pre-commit` hook scans staged changes with it (falling back to a
  `gitleaks` on `PATH`). The hook's skip message now names `make tools`.
- The `main` ruleset requires the `Go`, `Web` and `Security` checks, one
  approving review, code-owner review and a review of the last push.
  Force-pushes and branch deletion stay blocked. A `release-tags` ruleset
  blocks updating or deleting `v*` tags.
- Secret scanning, push protection, Dependabot alerts, Dependabot
  security updates and private vulnerability reporting are enabled on
  the GitHub repository.

#### Changed
- Every GitHub Action used by CI and release is pinned to a full-length
  commit SHA, and checkouts no longer persist git credentials, so a
  moved tag cannot change what CI runs.

### README refresh and repository link (OpenSpec change `readme-refresh-and-repo-link`)

#### Changed
- README rewritten as a short, generic overview: features, install (prebuilt
  binary and source build), quick start, commands (including `vacuum`),
  development and documentation links. It describes editable search profiles
  instead of a fixed role and geography.
- The Status section and the release-publishing, CI-job and git-hook detail
  are removed; release and CI behavior remains in `.github/workflows/`.

#### Added
- The header has a GitHub icon link next to the theme control. It opens the
  source repository in a new tab and carries the accessible label
  "View source on GitHub".

### Offers substring search (OpenSpec change `offers-substring-search`)

#### Changed
- Offer search is plain-text substring matching instead of FTS5 token
  matching. `q` is split on whitespace and every term must match, in any
  order. Title terms ignore case and accents (`ingenieur` finds
  "Ingénieur"), so `eng` now finds every "Engineer" and `ale` finds "Sales".
  Punctuation-bearing terms such as `C++` match literally.
- `search_in=all` matches the stored description by literal case-insensitive
  substring; descriptions do not fold accents.
- The `400 invalid_query` response is gone: the query is plain text and has
  no syntax to get wrong. `docs/API.md`, `docs/ARCHITECTURE.md` and
  `docs/USAGE.md` describe the new behavior.
- The offers filter bar is rebuilt as one compact toolbar: a search input
  with a leading icon and an inline clear button, an inline "Include
  descriptions" checkbox, a compact company combobox, a `Filters (N)` toggle,
  a text `Reset filters` action and the columns icon at the far right, with a
  collapsed Status/Remote/Affinity panel and removable active-filter chips.
  The result count uses locale grouping (`1,274 matches`).
- The redundant Sort select is removed; the column headers are the only sort
  control. `Reset filters` clears the search and filters but keeps the sort.
- The column picker trigger is an icon button labelled `Choose columns`, and
  its checkbox rows are left-aligned on one line instead of stacking the
  checkbox above the label.

#### Removed
- Migration 0023 drops the `job_offers_fts` and `notes_fts` FTS5 tables and
  their six triggers. The base tables keep every row; `notes_fts` was never
  queried by the application.

#### Added
- `jobwatch vacuum` runs SQLite `VACUUM`, prints the database file size
  before and after, and refuses with a clear message when another process
  holds the database. It reclaims the pages freed by migration 0023; stop
  `serve` and take a backup first. Documented in `docs/USAGE.md` and the
  README command table.

### Offer page templates (OpenSpec change `offer-page-templates`)

#### Added
- Settings has a Layout tab with an Offer page template editor. It lists every
  registered section and lets the user reorder it by dragging or with
  `Move up` / `Move down`, choose a width (`1/3`, `1/2`, `2/3`, Full), mark it
  collapsed or hide it. Every change is saved immediately in `localStorage`
  under `jobwatch.offerPage.template`.
- `Reset to default` restores the default section order, widths, collapse and
  visibility after a confirmation.

#### Changed
- Section summaries now keep the quantity next to the title with one uniform
  `(s)` suffix: `1 link(s)`, `3 event(s)`, `0 change(s)`, `3 note(s)`,
  `2 contact(s)` and `1 file(s)` all sit beside their section title.
- The offer detail sections now render from the saved Offer page template: the
  fixed identity header stays first, and Description, Links & duplicates,
  Timeline, State history, Notes, Contacts and Documents follow the configured
  order, width span, collapse and visibility. Without a saved template the
  previous density layout is the default. At 900px or narrower every section
  stacks in template order while collapse and visibility still apply.

### Offer page density (OpenSpec change `offer-page-density`)

#### Added
- Possible-duplicate suggestions on the offer page can be dismissed one by one
  or all at once. The dismissal is browser-local (`localStorage` key
  `jobwatch.dismissed-offer-duplicates:<offer id>`), survives a reload, only
  affects that offer and changes neither offer's data.

#### Changed
- The offer detail header is a full-width panel: the title and its score,
  remote and staleness badges share one row that wraps on narrow screens, and
  location, remote policy, first-seen time and description version count moved
  to a secondary metadata line. The Application/Offer/Location/Save controls
  stay textual.
- The description now sits directly below the header as a collapsed panel whose
  summary reports the version count, the last update time and a one-line
  preview of the newest version. Expanding keeps the version navigation, the
  diff against the previous version and the Edit/Add controls.
- Provenance and the possible-duplicate prompt are now one collapsed
  `Links & duplicates` panel. The summary always shows the link count and, while
  suggestions remain, the duplicate count; provenance cards, duplicate rows with
  their sources, split controls and the open/merge actions live inside.
- Documents is now a collapsed panel whose summary shows the file count; the
  list, kind filter, add-another action and upload form live inside.
- The offer detail sections sit on a 12-column grid: description, links and
  documents span the full width, Timeline and State history share a row, Notes
  and Contacts share a row, and every section stacks in one column at 900px or
  narrower. Sections keep their natural height and align at the top of the row.
- Secondary offer actions are icon buttons with an accessible name and a
  tooltip: note edit/delete, contact edit/delete, document download/detach/add,
  duplicate open/merge/dismiss-all, and the header hide/unhide, merge and split
  actions. Primary and save actions keep their text labels.
- Long notes are clamped to a four-line preview with `Show more` / `Show less`;
  a note that fits shows no toggle, and the edit/delete actions stay available
  in both states.

#### Fixed
- An offer with no captured description could not open the description editor:
  the Add description button now opens the editor inside the empty panel.
- State history no longer carries the 16px top margin left over from its old
  full-width placement, so the Timeline/State history pair starts on the same
  line.

### Dashboard application pagination (OpenSpec change `dashboard-application-pagination`)

#### Added
- The dashboard Applications section is paged at 20 rows with Previous/Next
  controls and a visible `start–end of total` range (for example `21–40 of 57`).
  The pager is hidden when the filter matches 20 or fewer applications.
- Pages above 1 are stored in the dashboard URL as `page=N` (page 1 is the
  bare dashboard URL), next to the existing `closed=1` filter. Opening or
  reloading the URL restores the page, changing the hide-closed toggle returns
  to page 1, and a page past the end is clamped to the last page.

#### Changed
- Refresh keeps its scope: it scans every source behind the filtered
  applications, including rows on other pages, not only the visible page.

#### Notes
- Frontend-only: no API, schema, migration or dependency change.

### Offers focus (OpenSpec change `offers-focus`)

#### Added
- Offers carry an optional `hidden_at` timestamp, independent of listing and
  application state. `PATCH /api/offers/:id` accepts `hidden` to hide or undo,
  writes no event or history row, and offer payloads expose `hidden_at`.
  Scans never change it.
- The offers list excludes hidden offers by default and accepts
  `include_hidden=true` or `hidden_only=true`; the response total follows the
  filter. Other views keep their own visibility.
- The offers table and the offer header have a Hide action. A row disappears
  optimistically, the toast offers Undo, and a failed request restores the row.
  The detail page marks a hidden offer and offers Unhide.
- The offers filter bar exposes **Hidden** (exclude/include/only) and
  **Include descriptions**, both round-tripped in the URL.

#### Changed
- `q` searches the FTS title column by default. Descriptions are matched only
  with `search_in=all`, which the new checkbox sets.
- Non-discovery views keep hidden offers: the dashboard Applications/Saved
  sections, company offers panel, incomplete page and nav count, and the
  merge-candidate picker all request `include_hidden=true`.
- A merge keeps the result hidden only when both offers were hidden (earlier
  time); a split copies the original hidden time to the new offer.
- Migration 0022 adds the nullable `job_offers.hidden_at` column; existing
  offers stay visible.
- `docs/API.md`, `docs/ARCHITECTURE.md`, `docs/DATA-MODEL.md`,
  `docs/USAGE.md` and `docs/MILESTONES.md` document the visibility flag, the
  list filters, merge/split rules and the title-first search.

### Source company attribution (OpenSpec change `source-company-attribution`)

#### Added
- Source payloads now carry `resolved_company`: the display name of the
  one company all the source's usable offers resolve to, or an empty
  string when it has none or several. The list computes it in one
  aggregate query over provenance, offers and companies; single-source
  responses resolve it on demand.
- The source row shows the declared `config.company`, then
  `resolved_company`, then a muted "unattributed"; the source name is no
  longer presented or linked as its company. A company name still links
  to the matching company page.
- The add/edit source form suggests the source name in **Company** for
  single-employer types while the field is pristine, never overwrites a
  typed value, labels RSS/HTML **Company (optional)** with "leave empty
  for an aggregator", and warns without blocking when a non-manual source
  is saved without a company.

#### Changed
- Migration 0021 backfills `config.company` for existing sources without
  a declaration whose usable offers all resolve to exactly one company.
  It copies that company's display name, preserves every other config
  key and is idempotent; sources with no offers or offers from several
  companies are unchanged.
- `docs/API.md`, `docs/ARCHITECTURE.md`, `docs/USAGE.md`,
  `docs/DATA-MODEL.md` and `docs/MILESTONES.md` document the field, the
  display rule, the form behavior and the backfill.

#### Fixed
- A single-employer page with an existing one-company offer history no
  longer keeps creating `incomplete_missing_company` offers after the
  upgrade: the backfilled declaration is the last company evidence for
  new items that report none, while an aggregator with no declaration
  still stores its company-less items incomplete.

### Offer duplicates (OpenSpec change `offer-duplicates`)

#### Added
- A scan that misses its normal provenance identity now adopts an exact URL
  already linked by a source-less manual import, including an item whose
  company or title is unusable. The offer keeps its company and application
  state, and the same provenance row records the scanning source and UID
  instead of a second offer or incomplete row being created.
- Offer detail returns `possible_duplicates`: other complete offers in the same
  company with the same normalized title, newest seen first, each with its
  distinct source names (`Manual import` for a source-less row). The list is
  advisory and read-only.
- The offer page shows a possible-duplicate notice and marks those candidates
  with their sources in the existing merge picker, preselecting the first
  suggestion. The merge still requires the existing confirmation.

#### Fixed
- An explicit offer merge no longer fails with `UNIQUE constraint failed:
  job_offer_provenance.source_id, job_offer_provenance.external_uid` when both
  offers have the same URL. The absorbed duplicate provenance row is deleted
  before the kept row is rewritten, in either merge direction; first/last-seen
  are still combined and the kept row's source/UID wins when both exist.

#### Tests
- Scan adoption covers manual-then-scan, scan-then-manual, a repaired
  source-less offer, an incomplete sighting adopting the same URL, and a
  different URL that still creates an offer. Merge
  tests cover both live duplicate directions (3361→3365 and 3365→3361) and a
  failed transaction leaving both offers and every child row unchanged. API and
  component tests cover the suggestion pair, different title, different company,
  no candidates, preselect and confirmed merge.
- The live database was backed up with `jobwatch backup
  jobwatch.db.20261128T215201Z.bkp` before the duplicate pair was inspected;
  automated tests use temporary databases. No migration and no new dependency.

#### Archived
- The change is archived as
  `openspec/changes/archive/2026-11-28-offer-duplicates`. Its delta is synced
  into `openspec/specs/offer-lifecycle/spec.md`, and the manual-merge paragraph
  in `docs/SPEC.md` is now a pointer to that capability.

### Application timeline (OpenSpec change `application-timeline`)

#### Added
- Every real application-state transition is now kept in an append-only
  `state_changes` history with its previous/new state, effective and
  recorded time, source (`manual`, `event`, `scan`, `merge`, `migration`)
  and the causing event when there is one. A write that sets the same
  state records nothing, and editing or deleting an event never changes
  the recorded transition (deleting it clears only the optional event
  link). The offer row gains `state_changed_at`, the effective entry
  time of its current stage, written in the same transaction.
- The offer page has a second **State history** timeline showing each
  from → to transition, its source, effective date, the time spent in the
  previous stage and the current stage's age. The detail payload and
  `GET /api/offers/{id}/state-changes` expose the same ordered history
  with `duration_seconds` since the previous entry.
- Per-state age rules in `application_age_rules`, editable in a new
  Settings → Tracking tab and through `GET/PUT /api/settings/application-age`.
  Defaults: applied 14/30 days in state, interview 7/14 days since last
  activity, offer 5/10 days in state; saved, none and terminal states are
  off. Zero disables a level and warning may not exceed a non-zero stale
  threshold.
- Offer JSON now carries `staleness` (`level`, `days`, `clock`). Amber
  Warn and red Stale badges with clock-aware tooltips appear beside the
  application state in the offers table, the dashboard Applications table
  and the offer header; healthy offers show nothing.
- The dashboard's hide-closed toggle reports the closed count over every
  application, for example "Hide closed applications (8 of 20)" or
  "(8 hidden of 20)" while hiding, using count-only requests so a
  truncated visible list does not change the number.

#### Changed
- Migration 0020 adds the history and age-rule tables and the offer
  column, and seeds the eight rules. On the first open after the
  migration a one-time Go backfill replays `cv_sent`, `rejected` and
  `ghosted` into history; when the events cannot explain the stored
  state it appends one honest `migration` row at the offer's last update
  time. The backfill is one transaction, runs only when the history is
  empty and never invents a transition time.
- An explicit offer merge moves the absorbed offer's state history to the
  kept offer and adopts its entry time when it adopts its state, without
  adding a synthetic merge row. A split starts the new offer with no
  history.
- Non-integer age thresholds are rejected as `400 validation_failed`, like
  negative values and warning greater than stale, instead of surfacing as a
  generic JSON decoding error.
- `docs/DATA-MODEL.md`, `docs/API.md`, `docs/ARCHITECTURE.md`,
  `docs/USAGE.md`, `README.md` and the `application-lifecycle` pointer in
  `docs/SPEC.md` describe the history, rules, badges and counts.

### Offer contacts (OpenSpec change `offer-contacts`)

#### Added
- Every offer now has a contact list: a required name plus an optional
  role and link, shown in creation order in the offer detail payload and
  in a new Contacts panel on the offer page. Add, edit inline and delete
  without leaving the page.
- Nested REST routes `GET/POST /api/offers/{id}/contacts` and
  `PATCH/DELETE /api/offers/{id}/contacts/{contactID}`. Links must be
  absolute `http`, `https`, `mailto` or `tel` URIs; `javascript:`,
  `data:`, relative and malformed values are rejected with
  `400 validation_failed`, and the server never fetches a stored link.
- An offer merge moves contacts to the kept offer in the same
  transaction, without de-duplicating them; a split leaves them on the
  original. The merge response reports `moved_contacts`.

#### Changed
- Migration 0019 adds the `offer_contacts` table with an `offer_id`
  index and `ON DELETE CASCADE`. It is additive: existing offers simply
  start with an empty contact list.

### Offer contacts (OpenSpec change, archive)

#### Changed
- The change is archived. Its `offer-contacts` capability was synced to
  `openspec/specs/offer-contacts/spec.md`. No `docs/SPEC.md` section
  described the per-offer contact list, so none became a pointer, and
  the endpoint, table and component references stay in `docs/API.md`,
  `docs/DATA-MODEL.md` and `docs/ARCHITECTURE.md`. `docs/MILESTONES.md`
  records the archive as done.

### Local access resilience (OpenSpec change `local-access-resilience`)

#### Added
- `serve --allow-host <host>` (repeatable) lets a reverse proxy or tunnel
  domain reach the API. A value must be a host name or IP address with an
  optional numeric port; an empty value, a URL or a path aborts before the
  database is opened, with an error that names the flag.
- The shell checks `GET /api/health` on start, on `pageshow` and when the
  tab becomes visible again, and shows one banner when the check fails: a
  refused host shows the address to open and the `--allow-host` flag for
  the current host, any other failure says the API is not responding. The
  banner disappears after a successful check; per-page errors are
  unchanged.

#### Changed
- The API allowlist is derived from what the server actually serves:
  `localhost`, any name ending in `.localhost`, loopback addresses, the
  bound address, and, for a wildcard bind (`0.0.0.0`, `::`), every local
  interface address plus the machine hostname. `Host` and write `Origin`
  use the same list. Entries compare by host, case-insensitively, ignoring
  the port.
- `403 forbidden_host` now names the rejected host and the `--allow-host`
  value that would allow it.
- `useRoute` re-reads the address bar when it subscribes and on
  `pageshow`, so a route change that lands during startup or a
  back/forward-cache restore is applied without another click. A
  query-only rewrite still does not remount the page.

#### Fixed
- `serve --addr 0.0.0.0 --unsafe-bind` no longer breaks the UI: browsing
  the machine's LAN address or hostname previously reached the SPA but
  every API call returned `403 forbidden_host`, because the allowlist
  compared `Host` with the literal `0.0.0.0`.
- A hash change that lands between the first paint and the router's
  listener is no longer dropped with the address bar moved and the view
  stale.

### Scan and API hardening (OpenSpec change `scan-and-api-hardening`)

#### Added
- The local REST API now rejects requests aimed at another host:
  only `localhost`, a loopback IP or the server's `--addr` is accepted
  (`403 forbidden_host`), which blocks DNS-rebinding reads. Writes with a
  foreign non-empty `Origin` are rejected (`403 forbidden_origin`);
  requests without an `Origin` keep working.
- JSON bodies must declare `Content-Type: application/json` or the API
  answers `415 unsupported_media_type` before decoding. The multipart
  attachment upload and bodyless writes are unaffected.
- `serve --addr` refuses a non-loopback address unless the new
  `--unsafe-bind` flag is passed. With the flag the server warns on stderr
  that the API has no authentication, and adds the bound address to the
  API's host allowlist.
- Every CLI command now writes a validated
  `<db>.<UTC timestamp>.pre-<version>.bkp` copy next to the database
  before the first pending migration runs. Fresh and already-current
  databases are skipped, a failed migration retried later gets a new
  backup name, and a backup failure aborts before migrating.

#### Fixed
- HTTP redirects are now followed manually by the shared client: at most
  five GET hops, each re-checked against `robots.txt` and the per-host
  interval. A non-HTTP scheme, a repeated URL or a sixth hop fails with an
  error naming the original URL, and a redirect on POST fails as an HTTP
  error instead of being replayed. Redirected `robots.txt` files are
  followed too, with the same hop limit and interval, so HTTP→HTTPS and
  canonical-host redirects keep working.
- A timeline event entered with a date and no time is now sent as local
  midnight, so it renders as the date the user typed instead of possibly
  the previous day in negative-offset zones. Events with a time keep the
  entered local instant. The API still accepts bare dates as UTC.
- A scan that returns no usable items while the source still has active
  offers is now rejected: the source is marked `error`, every listing and
  application state is left unchanged, and nothing is ghosted. A scan of a
  source with four or more known offers is also rejected when it returns
  fewer than half of them. Tiny sources and first scans are unaffected.
- The automatic `ghosted` timeline event is dated at the offer's last-seen
  time instead of the scan instant, so a closed application records when
  the posting was last seen. The offer's `updated_at` still records the
  scan that closed it.

### CI and hooks (OpenSpec change `ci-and-hooks`)

#### Added
- GitHub Actions workflow (`.github/workflows/ci.yml`) runs on pull
  requests and pushes to `main` in three parallel jobs: **Go** (build,
  vet, `go test -count=1`), **Web** (`npm ci`, `npm test`,
  `npm run build`, then `go build -tags ui`) and **Security**
  (`govulncheck` and a `gitleaks` scan of the pushed/PR commits). Public actions
  only, no configured secret.
- The README documents the CI checks and the `-tags ui` build that
  compiles the embedded frontend.
- `make test-go` runs `go vet` and `go test -count=1`; `make test` adds
  the frontend `npm test` suite, so the local contract matches CI.
- Opt-in git hooks: `.githooks/pre-commit` checks staged Go files with
  `gofmt`, runs `go vet`, `tsc --noEmit` when `web/node_modules` exists
  and `gitleaks protect --staged` when gitleaks is installed;
  `.githooks/pre-push` runs the full Go suite and `npm test`. Missing
  optional tools are reported and skipped.
- `make hooks` installs the committed hooks (`core.hooksPath=.githooks`)
  and sets their executable bits. Hooks remain bypassable; CI is the
  gate.
- `docs/ARCHITECTURE.md` gains a verification section and the README
  documents hook installation and the optional `gitleaks` dependency.
- GitHub Actions release workflow (`.github/workflows/release.yml`) runs
  on `v*` tags and publishes Linux (amd64, arm64), macOS (amd64, arm64)
  and Windows (amd64) binaries built with `-tags ui -trimpath`, stripped
  with `-s -w`, and stamped with the tag without its leading `v`. It
  gates on `go test -count=1 ./...` and publishes only at the end, so a
  failed step leaves no release.
- Each release carries raw, stably named binaries (for example
  `jobwatch-linux-amd64` and `jobwatch-windows-amd64.exe`), versioned
  archives with the binary and README (`jobwatch_<version>_<os>_<arch>.tar.gz`,
  `.zip` on Windows) and a `sha256sums.txt` covering both forms. Raw
  names keep the `releases/latest/download/...` URLs stable; archives
  preserve the executable bit.
- Hyphenated tags such as `v0.0.0-test` are published with
  `--prerelease`, so they never become `releases/latest`. Re-running the
  workflow uploads assets with `gh release upload --clobber`.
- The README documents prebuilt downloads, checksum verification, the
  macOS quarantine caveat, the unsigned binaries and the `git tag` +
  `git push` release procedure.

#### Changed
- GitHub Actions use their Node 24 runtimes: `actions/checkout@v5`,
  `actions/setup-go@v6`, `actions/setup-node@v5` and
  `gitleaks/gitleaks-action@v3`, so the workflows keep working after
  GitHub's Node 20 removal. The pre-push hook now names the missing
  `web/node_modules` and the `cd web && npm ci` fix instead of failing
  with a raw npm error.
- CI documentation says `gitleaks` scans the pushed/PR commit range,
  not the full history; `fetch-depth: 0` only makes that range
  available. Older commits are not rescanned.

### Offer documents (OpenSpec change `offer-documents`)

#### Added
- Attach a PDF to an offer from the offer detail page: choose the kind
  (`cv`, `cover_letter` or `other`), upload a file up to 2 MiB, download
  it byte-for-byte, or detach it after confirmation. The offer detail API
  embeds the document list.
- Files are stored inside the SQLite database as content-addressed blobs:
  identical bytes are stored once, the first upload time is kept when the
  same file is attached to another offer, and a blob is deleted only when
  no offer references it anymore. `jobwatch backup` therefore carries every
  attached PDF.
- Best-effort PDF metadata (title, author, producer, creation and
  modification date, page count, PDF version) is read with a new
  standard-library-only `internal/pdfmeta` package. Unknown values are
  stored as NULL and never fail an upload.
- A read-only **Documents** page (`#/documents`) lists each stored file
  once with its metadata, its first upload time and the offers that
  reference it, and links back to those offers. The sidebar links to it.
- The offer page labels the PDF's own dates separately from the JobWatch
  "first uploaded" and "attached to this offer" times. The browser's file
  modification time is never stored or displayed.

#### Changed
- The offer page's upload control is a single compact row: kind selector,
  a styled `Choose PDF…` picker that turns into a chip naming the chosen
  file (with a remove control), and an `Upload` action that stays disabled
  until a file is chosen. With documents already attached, the row is
  revealed by `+ Add another`.
- Documents are grouped by kind: the offer page and the Documents page
  show filter chips with counts when more than one kind is present. On the
  Documents page a chip counts distinct files whose references carry that
  kind, so a file used with two kinds is reachable from both.
- The Documents page shows the PDF author alongside its other intrinsic
  metadata (title, producer, dates, page count and version).
- Offer merge moves the absorbed offer's documents to the kept offer and
  collapses a file both offers already referenced; its response reports
  `moved_attachments`.
- The REST API adds `POST /api/offers/{id}/attachments`, the attachment
  download/delete routes, `GET /api/documents` and
  `GET /api/documents/{sha256}/file`, with `unsupported_file_type`,
  `file_too_large` and `already_attached` errors.
- Migration `0018_offer_documents.sql` adds `attachment_blobs` and
  `offer_attachments`; it is additive and changes no existing row.

### UI shell follow-ups (OpenSpec change `ui-shell-followups`)

#### Changed
- The sidebar column now paints the full page height while its navigation
  stays sticky below the header.
- The theme select is now a single icon button that cycles
  System → Light → Dark; its tooltip and accessible label name the next
  mode.
- The brand mark is a radar sweep with rings and a blip instead of a
  stopwatch, in both the header and the static favicon.

#### Fixed
- The dashboard **Hide closed applications** control now uses the shared
  toggle switch, is left-aligned, and no longer inherits the wide input
  minimum.

### Refreshed application shell (OpenSpec change `ui-shell-refresh`)

#### Added
- A persistent full-width header with the JobWatch brand mark and a left
  sidebar for Dashboard, Offers, Incomplete (with the pending count),
  Sources, Interview prep and Settings. The current section is marked,
  offer/company detail pages highlight Offers, and the sidebar collapses
  to a horizontal scrollable row at 900px.
- A **Theme** control with **System**, **Light** and **Dark**. System is
  the default and follows the operating system; the choice is stored in
  `localStorage` and applied before the first paint, so reloads do not
  flash the other palette.
- Per-page browser titles: list pages use `<page> — JobWatch`, offer
  detail uses `<offer> — <company> · JobWatch`, and company detail uses
  `<company> — JobWatch`. The application state never appears in the
  title.
- A runtime favicon badge for the open offer's application state
  (saved, applied, interview, offer, accepted, turned_down, negative);
  leaving the offer restores the default brand mark.
- A tabbed Settings editor with **Profile**, **Title terms**,
  **Location terms**, **Description** and **Remote** tabs. One form state
  and one Save span every tab, the active tab is kept as `?tab=<id>`,
  and validation opens the first offending tab and marks every invalid
  tab.

#### Changed
- The search profile page is now **Settings** at `#/settings`; its
  heading, sidebar label and document title use the new name.
- Description terms moved from an advanced disclosure into their own
  Settings tab.
- The dashboard has one default-off **Hide closed applications** toggle
  (`?closed=1`) on Applications. Both sections now show offers regardless
  of listing state; the toggle hides `negative` applications while
  keeping `accepted` and `turned_down`. Refresh follows the visible
  applications.
- The header theme control replaces the old implicit
  `prefers-color-scheme`-only palette switch; light remains the default
  when the OS has no dark preference.

#### Removed
- The `#/search-profile` route and the old **Search profile** label.
- The dashboard listing filter and application filter. The `listing` and
  `application` query parameters are ignored and removed from the URL;
  use `closed=1` for the hide-closed toggle.

### Simplified application lifecycle (OpenSpec change `simplify-application-lifecycle`)

#### Added
- `saved` application state: saving an offer now sets `application_state =
  saved` and records the server time in `saved_at`. `saved_at` is set
  exactly when the state is `saved` and cleared for every other state.
- `accepted` and `turned_down` application states.
- Event-driven application transitions: creating a `cv_sent` event sets
  `applied` from `none`, `saved` or `negative`; `rejected` sets `negative`
  from any state; `ghosted` sets `negative` from `applied` or `interview`.
  The transition is applied atomically with the event insert and depends
  on the state at creation time, not on `occurred_at`.
- "This is a rejection" shortcut on the inbound-message form: it records
  one `rejected` event with the same description and time instead of a
  `message_received`, and the toast names the resulting state.
- Automatic ghosting: a successful scan that transitions an `applied` or
  `interview` offer to `disappeared` records one `ghosted` event and sets
  `negative` in the same transaction. Other states and
  already-disappeared offers are untouched, and no history is backfilled.
- A `ghosted` count in the scan result, the scan summary API, the CLI
  `scan` table and the dashboard refresh summary. It is always a subset
  of the disappeared count.
- Dashboard filters: a listing filter (`all` / `active only`) on both
  sections and an application filter (`all` / `hide negative`) on
  Applications. They persist in the hash query (`listing=active`,
  `application=hide_negative`) and survive a reload. The dashboard
  Refresh now pages through the same filtered query, so hidden
  applications and their sources are not scanned, and the empty state and
  notice name the active filter. The Saved "Show all" link keeps the
  active listing filter so its count matches the link target.
- Migration `0017_application_lifecycle.sql`: rebuilds `job_offers` with
  `application_state DEFAULT 'none'`, maps `todo`/`maybe` to `none`,
  `responded` to `applied` and `positive` to `accepted`, turns bookmarked
  `todo`/`maybe` rows into `saved`, clears stale bookmarks on later-stage
  rows, recreates the indexes and FTS triggers and rebuilds the FTS index.
  Every offer ID and child row is preserved.

#### Changed
- The application vocabulary is now `none`, `saved`, `applied`,
  `interview`, `offer`, `accepted`, `turned_down`, `negative`. `none` is
  the default for new offers; `todo`, `responded`, `maybe` and `positive`
  are rejected.
- `has_application` excludes both `none` and `saved`, so a saved offer is
  not an application.
- `POST /api/offers/:id/events` now returns `application_state` and
  `state_changed` alongside the event. Editing or deleting an event never
  recomputes the state.
- The dashboard Saved section queries `application_state=saved` with the
  existing `sort=saved` (`saved_at DESC`).
- Offer merge uses `none` for an unset target, promotes a `saved` target
  to a real application carried by the absorbed offer, and keeps
  `saved_at` consistent with the resulting state. Split creates the new
  offer in `none`.

#### Removed
- The independent star/bookmark control from the offer table, offer detail
  and dashboard. Saving is the `saved` state.
- The `saved` field on `PATCH /api/offers/:id` (now rejected as unknown
  JSON) and the `saved=true|false` list filter. The `#/offers?saved=true`
  preset is gone; use `application_state=saved`.

### HTML detail descriptions (OpenSpec change `html-detail-descriptions`)

#### Added
- Optional HTML config key `detail_description_selector`: the adapter
  fetches an offer's detail page through the shared polite client,
  extracts the selected element as plain text, and stores it as the
  offer description. Without the key the adapter still makes one listing
  request and no per-offer requests.
- Wazuh source `https://wazuh.com/careers/` (local row, `html`), tracking
  only the `#careers-open` cards with `uid_attr: data-id` and reading the
  full posting from `.job-content-description`; the "Upcoming positions"
  table is excluded.
- Migration `0016_murena_detail_description.sql`: data-only, idempotent
  `json_set` that adds `detail_description_selector:
  "section.entry-content"` to the seeded Murena config without touching
  other keys or a user edit.

#### Changed
- An HTML detail page is fetched only when the offer has no stored
  description or its stored text still equals the listing description
  after whitespace normalization. Otherwise the adapter emits the stored
  text and makes no request, so routine scans stay at one listing
  request; sources without a uid cannot skip and fetch every scan.
- A blocked detail response (robots disallow, 401/403/429) stops the
  detail phase for the rest of the scan while the listing offers are
  still returned and the source stays `ok`. A per-item 5xx, selector
  miss or empty text falls back to the listing or stored text without
  failing the source.
- Murena's five offers were upgraded once from their listing summaries to
  4433–5459 character full postings, with a description snapshot per
  offer; later scans reuse the full text.

#### Fixed
- Murena no longer stores the listing summary plus "Read full job
  description." as the offer description.

### WTTJ description fallback and Joko → Ashby (OpenSpec change `wttj-description-fallback`)

#### Added
- The WTTJ adapter fills a hit whose `profile` and `summary` are both
  blank from the public offer page's JSON-LD `JobPosting.description`,
  converted to plain text, through the shared polite client. A failed or
  WAF-challenged page leaves that offer's description empty and does not
  fail the source.
- `sources.FindJobPosting`, a shared JSON-LD `JobPosting` finder used by
  both manual import and the WTTJ adapter, so the two paths no longer
  maintain separate parsers.
- Ashby source `https://jobs.ashbyhq.com/joko` (name `Joko`) with the 46
  Joko roles and their full descriptions, linked to the existing Joko
  company (id 115) instead of creating a duplicate.

#### Changed
- WTTJ detail-page requests use the single browser User-Agent the adapter
  already sends to WTTJ's API endpoints, because the site's WAF answers
  the identifying JobWatch UA on HTML pages with a 202 challenge. There
  is no per-request UA rotation; robots.txt and the per-source interval
  still apply. Partoo's `rate_limit_ms` is 90 s to stay under the WAF's
  burst threshold.
- A scan skips the detail request for a WTTJ offer whose description is
  already stored, so the WAF allowance is spent only on missing text and
  a later text-less sighting never erases the stored description.
- The Joko bookmark from the retired WTTJ offer was restored on its Ashby
  homologue (`b83d7f0f-a0d0-4dc6-b305-7d9336e4d389`,
  `saved_at = 2026-11-22T17:09:35Z`).

#### Fixed
- Partoo's 15 offers now carry descriptions, backfilled from their public
  pages after the WTTJ index returned empty `profile`/`summary` fields.

#### Removed
- WTTJ source 87 (Joko) and its 46 description-less offers, after a
  verified database backup. This was an explicit, user-confirmed one-off
  data migration; scans still never delete offers.

### Classification profiles (OpenSpec change `classification-profiles`)

#### Added
- Migration 0015 adds `search_profiles`, `search_profile_terms` and
  `search_profile_remote` and seeds one default profile from the former
  hardcoded classifier tables: 35 title, 79 location and 15 description
  terms with their exact weights, a five-bucket scale, and `remote` plus
  `unknown` accepted. Additive: no offer row or legacy column is
  rewritten.
- `GET /api/search-profiles`, `GET /api/search-profiles/:id` and
  `PUT /api/search-profiles/:id`, with validation that rejects empty or
  duplicate terms, buckets outside the scale and neutral/weight
  mismatches without changing the stored profile.
- A **Search profile** page (`#/search-profile`): name and labels, 3/5
  bucket scale, title/location term rows with numeric weights, an
  advanced description-terms section and remote policy checkboxes, with
  explanatory text for each signal.
- Read-time title and location affinity on every offer response, with
  structured `match_reasons` (term, weight, bucket) and
  `remote_policy_accepted`. Offers can be filtered by
  `min_title_affinity`, `min_location_affinity`, `remote_accepted` and
  `profile_id`, and sorted by `title_affinity`/`location_affinity`.
- `jobwatch list` now shows remote acceptance and title/location
  affinity computed from the default profile.

#### Changed
- Classification is facts plus preferences plus read-time scores. The
  scan stores title, location, description and the derived
  `remote_policy` only; remote is a fixed-detector fact plus a profile
  membership check, not a weighted score.
- A profile edit applies to the next read; a manual location or
  description edit re-derives the remote policy in the same transaction.
- **Breaking API/CLI:** offer responses no longer expose
  `title_confidence`, `location_confidence` or the old `match_reasons`
  shape; score filters and sorts are renamed to the affinity names.

#### Fixed
- Title and location scores no longer go stale after a manual edit or a
  profile change: they are computed from the current profile on every
  read.

#### Removed
- The `reclassify` command, `scan.Reclassify` and the classifier's
  hardcoded title/location/description term tables. The legacy score
  columns remain in `job_offers`, unused and deprecated.

### Offer identity from source uid (OpenSpec change, task group 1)

#### Added
- Migration 0012 (`company_keys`, `company_aliases`): companies gain
  attested identifiers (namespaced ATS board/site/org/tenant/account/
  subdomain tokens) and per-source or global name aliases. Existing
  companies get one confirmed alias each, and typed single-employer
  sources get a key backfilled from their config token.
- `job_offers.incomplete_reason` and `job_offers.incomplete_raw`, and a
  nullable `job_offers.company_id`, so an item a source cannot normalize
  can be stored instead of dropped.
- A partial unique index on `job_offer_provenance(source_id,
  external_uid)` for non-empty uids: a posting seen again on the same
  source can no longer point at two offers.
- Table-driven migration test covering the rebuild, the provenance
  squash, key/alias backfill, the `changed` conversion, nullable
  companies, duplicate fingerprints, FTS triggers, foreign keys and a
  second no-op run.

#### Changed
- `offer_state` is now `active | disappeared`. Existing `changed` rows are
  migrated to `active`; a description edit records a snapshot and keeps
  the offer active. `changed` is removed from the Go enum, the API filter
  and the UI state filter.
- The migration runner runs each migration on a pinned connection with
  foreign keys disabled (required for the `job_offers` rebuild) and
  verifies `PRAGMA foreign_key_check` before committing.
- `job_offers.fingerprint` is no longer UNIQUE. The current scan code
  still writes and resolves by it until the offer-identity task group
  lands.

#### Fixed
- 80 duplicate `(source, external_uid)` pairs (81 extra provenance rows)
  from the old fingerprint identity are squashed onto the surviving
  offer. No offer, event, note or snapshot is deleted; the old duplicate
  offers remain, but without a source link. The live database went from
  2465 to 2384 provenance rows.

### Offer identity from source uid (OpenSpec change, task group 2)

#### Added
- Scans resolve a sighting through provenance: `(source, external_uid)`
  first, then `(source, url)`. A company is resolved and an offer created
  only on a miss, so the same posting keeps one offer through title,
  location, company-name and description changes.
- Title and a reported location follow the source on later sightings; the
  offer's company and canonical URL are not rewritten by a sighting.
- Manual imports use the URL as identity: a URL already linked to an offer
  attaches to it, while a new URL creates a new offer even when the
  company and title match another one.

#### Changed
- The scan summary no longer reports `changed`: a description edit keeps
  the offer `active` and only records a snapshot. `Result.Changed`,
  `OutcomeChanged`, the API `changed` field and the CLI/UI scan summaries
  are gone.
- Same-title siblings with different uids are separate offers; they are no
  longer collapsed by the fingerprint. A source reporting a new company
  name for the same uid no longer duplicates or moves the offer.
- `UpsertProvenance` updates the row by `(source, uid)` before
  `(offer, url)`, so a new URL under a known uid cannot create a second
  provenance row. The link keeps the first-seen URL.

#### Fixed
- The `TestScanDedup` and Lever fixture expectations now assert distinct
  uids and offers instead of distinct fingerprints.

### Offer identity from source uid (OpenSpec change, task group 3)

#### Added
- Migration 0013: `companies.name_normalized` is no longer UNIQUE (display
  names are attributes, not identity), with a non-unique lookup index.
  Enabled single-employer sources get `config.company` set to their
  current display name so the scan pipeline can stop using the source
  name as a company fallback. We Work Remotely is left for the RSS/HTML
  employer extraction task.
- Company resolution is key → source alias → confirmed global alias →
  create. A name-only claim is recorded for its source; a new company gets
  a source alias (or a global alias for a manual import). A key that
  resolves an existing company is linked to it.
- Company merge moves offers, notes, keys and aliases to the target and
  records the absorbed display name as a confirmed global alias. A rename
  records both the old and the new name as aliases. Neither rewrites offer
  fingerprints.

#### Changed
- The scan pipeline no longer uses `sources.name` as a company fallback.
  An item with no adapter company evidence and no `config.company` is
  skipped (and counted in `skipped`) until the incomplete-listing task
  stores it with its raw values.
- `POST /api/companies` and `PATCH /api/companies/:id` allow duplicate
  normalized names; `409 duplicate_company` is gone. Company rename and
  merge no longer return `409 merge_conflict`, and offer split no longer
  returns `409 offer_conflict`; same-title offers are legitimate because
  identity is provenance.
- Offer split computes a base fingerprint and does not check collisions.

#### Fixed
- Merging two companies with same-title offers now succeeds instead of
  reporting a fingerprint conflict, and a later scan cannot recreate the
  absorbed company because its keys and names resolve to the target.

### Offer identity from source uid (OpenSpec change, task group 4)

#### Added
- `RawOffer` carries `CompanyKey` (the namespaced identifier the adapter
  already holds) and `IncompleteReason` (`missing_company`,
  `missing_title`, `missing_company_title`). Every typed adapter emits its
  token: `greenhouse:<board_token>`, `lever:<site>`, `ashby:<org>`,
  `personio:<tenant>`, `workable:<account>`, `bamboohr:<subdomain>`,
  `wttj:<org slug>`.
- A declarative `employer` rule for RSS and HTML sources. With
  `{"separator":":"}` it splits `Employer: Role` and rewrites both the
  company and the title; `field` (RSS) or `selector` (HTML) reads the
  employer from a separate element and strips the repeated prefix.
- Migration 0014 configures the rule for We Work Remotely. A recorded
  169-employer fixture (`wwr_feed.xml`) scans twice and asserts 169
  distinct employers and stable uids.
- Fixture tests fetch every adapter twice and compare the external uids:
  Greenhouse, Lever, Ashby, Personio, Workable, BambooHR, WTTJ, RSS and
  HTML.

#### Changed
- Adapters no longer silently drop an item with an empty title or no
  company: they return it with an `IncompleteReason`. The scan pipeline
  still counts such items as `skipped` until the incomplete-listing group
  stores them.
- RSS/HTML titles are rewritten by the employer rule, so a multi-employer
  feed no longer attributes its offers to the feed itself.

#### Fixed
- We Work Remotely titles such as `Hometap: Underwriter` now yield
  company `Hometap` and title `Underwriter` instead of a verbatim title
  and an empty company. Offers recorded before the rule keep their old
  company until explicitly reattributed.

### Offer identity from source uid (OpenSpec change, task group 5)

#### Added
- Items a source cannot normalize are stored as incomplete offers
  instead of dropped. A missing company leaves `company_id` NULL; a
  missing title leaves `title` empty. The values the source reported are
  kept as JSON in `incomplete_raw`, and `incomplete_reason` records
  `missing_company`, `missing_title` or `missing_company_title`. The
  offer keeps its provenance, snapshots and notes, and a rescan of the
  same identity only refreshes `last_seen_at`.
- `POST /api/offers/:id/repair` assigns a company and title to an
  incomplete offer, optionally sets the location, clears
  `incomplete_reason` and re-runs the classifier.
- The scan result and the CLI/UI summaries report an `incomplete` count
  per source.

#### Changed
- The offers list, dashboard, search and CLI `list` exclude incomplete
  offers by default; `OfferQuery.IncompleteOnly` (used by the repair
  view) lists them. Incomplete offers with no company come back with an
  empty company name and `company_id: null`.
- A repaired offer keeps `incomplete_raw` after `incomplete_reason` is
  cleared. Later scans use that marker to preserve the user's company,
  title and location, even when the source later reports a usable item.
- The scan pipeline recomputes incompleteness from the item fields; the
  adapter's `IncompleteReason` is only a hint. An item without a URL is
  still skipped because it has no provenance identity.

#### Fixed
- The company-name fallback test now asserts an incomplete offer instead
  of a skipped item, and the dedup test keeps a URL-less item skipped
  while a title-less item is stored incomplete.

### Offer identity from source uid (OpenSpec change, task group 6)

#### Added
- `jobwatch reattribute [--all | --source <id>]` re-fetches a source and
  moves the offers linked by `(source, uid)` to the company and title the
  adapter now reports. Events, notes, snapshots, application state and
  listing state are preserved, and the classifier is re-run for the new
  title. The target company uses the scan resolution order (key, source
  alias, confirmed global alias, create).
- Per-source output reports fetched, re-attributed, unchanged, skipped
  offers and the companies the pass emptied. An emptied company stays in
  the database for the user to delete.
- The pass is idempotent and skips offers without a current `(source,
  uid)` sighting, offers with no uid link, and user-repaired offers.

#### Changed
- Live remediation of We Work Remotely moved 33 of its 289 offers from
  the feed company to 26 extracted employers; the total offer count was
  unchanged and a second run moved nothing. The other 256 offers predate
  the current 98-item feed and have no uid match, so they remain under
  the feed as history (task 6.6).

### Offer identity from source uid (OpenSpec change, task group 7)

#### Added
- `GET /api/offers?incomplete=true` lists incomplete offers; the
  default list still excludes them. The `incomplete` value is validated
  like `saved`.
- An **Incomplete** page (`#/incomplete`) with the item count, the
  values each source reported, the reason, and a repair form. The form
  reuses the manual import layout and company combobox; saving calls
  `POST /api/offers/:id/repair` and the item leaves the view.
- The app navigation shows the incomplete count, refreshed after scans
  and repairs.
- `GET /api/companies/:id` returns the company's attested keys, and the
  company page shows them so same-named companies are distinguishable.

#### Changed
- `changed` is gone from the offer-state type, filter and badge. The
  offer page shows the description version count in the header and in
  the snapshot summary, and no longer opens a changed-description
  banner.
- Offer rows with no company render a dash instead of a broken company
  link; the offer detail page handles a null company.

### Offer identity from source uid (OpenSpec change, task group 8)

#### Changed
- Documentation synchronized with the implemented change:
  `DATA-MODEL.md` covers company keys/aliases, provenance identity, the
  incomplete marker and the two-state offer machine;
  `ARCHITECTURE.md` documents the adapter contract, company resolution,
  the incomplete scan path and the re-attribution command; `API.md`
  documents the `incomplete` filter, the repair endpoint, the offer
  state/reason enums and the company `keys` response; `README.md` and
  `USAGE.md` add the `reattribute` command and the Incomplete page;
  `SPEC.md` records groups 1–8; and `MILESTONES.md` closes the
  fingerprint-identity, RSS title-splitting and We Work Remotely gaps.

### Offer identity from source uid (OpenSpec change, archive)

#### Changed
- The change is archived. Its four capabilities were synced to
  `openspec/specs/` (offer-lifecycle, company-resolution,
  source-normalization, incomplete-listings), and the matching
  `docs/SPEC.md` sections now point there instead of restating the
  behavior. `docs/MILESTONES.md` records the archive as done.

### WTTJ discovery and query hardening (OpenSpec change `harden-wttj-discovery-and-query`)

#### Fixed
- Discovery finds the Algolia credentials by walking the whole bootstrap
  page tree for the first `properties` object carrying `algolia_app_id`,
  including nested `contents[]` blocks, instead of requiring a
  `kind: "jobs-search"` block. Pages whose outer `jobs-search` block is a
  layout container with no credentials (Partoo) now resolve; block `kind`
  no longer decides anything.
- The Algolia query sends the page's filters as URL-encoded
  `facetFilters`, one group per attribute with several values OR-ed,
  instead of a space-joined `filters=`. The secured key only embeds
  `website.reference:wttj_fr`, so an unscoped query returned the whole
  site (~60k hits). The embedded filter is not repeated in `params`, and
  the key is never decoded.
- Offer URLs and company keys follow the hit's own `organization.slug`,
  not the source page's slug; the page slug is only a fallback when a hit
  omits its organization. Pages that list linked organizations therefore
  link each offer to its owner.
- A count mismatch on a renamed organization no longer reports a partial
  list: when page 0's `nbHits` differs from the page's `items_count`, the
  adapter reads the canonical slug of every `organization.slug` value from
  `/api/v1/organizations/{slug}`, deduplicates them and retries page 0 once
  if any value changed. This fixes Swile (`swile` filter, `lunchr` index,
  15 offers) and a renamed brand on a multi-organization page. A page
  reporting no jobs skips the lookup, and a lookup failure is retryable.

#### Added
- Partoo fixtures under `internal/sources/testdata`: the nested bootstrap
  block (layout-only outer block, three `organization.slug` values) and
  one hit, trimmed and documented in the fixtures README.
- httptest-only tests for nested-block discovery, multi-organization
  `facetFilters` construction (including key-filter exclusion), and
  org-slug-based hit mapping.

#### Changed
- The WTTJ filter model is now ordered groups rather than flat
  attribute/value pairs; `website.reference` is omitted from the query
  params.
- Live verification 2026-11-21: Fabriq re-scan fetched 7 offers (0 new,
  7 seen); the pre-existing Partoo `wttj` source (id 82,
  `/fr/companies/partoo/jobs`) recovered from its previous error and
  fetched 15 offers (15 new, 0 incomplete), all under company Partoo; the
  Swile source (id 85, `/swile/jobs`) fetched 15 offers after the
  canonical-slug retry (`swile` → `lunchr`); one constructed URL answered
  HTTP 200.

### WTTJ discovery and query hardening (OpenSpec change, archive)

#### Changed
- The change is archived. Its `wttj-source` capability was synced to
  `openspec/specs/wttj-source/spec.md`, and the WTTJ note in
  `docs/SPEC.md` section 7 now points there. `docs/MILESTONES.md` records
  the archive as done.

### Added
- Go module, project layout, `.gitignore`, placeholders for `web/` and
  `internal/classify`.
- SQLite storage (pure-Go driver, WAL mode) with an embedded, ordered
  migration runner. Migration 0001 creates companies, sources,
  job_offers, job_offer_provenance, events, notes, snapshots, and
  full-text search over offer titles/descriptions and notes.
- Normalization helpers for company names (legal suffixes such as
  GmbH/Inc/SAS/Ltd/SpA/LLC removed), job titles (H/F-style markers
  removed), location buckets, fingerprints and description hashes.
- Source adapters for Greenhouse, Lever and Ashby job boards, with a
  shared client that honors robots.txt, spaces requests (2 s default,
  configurable per source), and identifies itself with a JobWatch
  User-Agent. Board URLs are recognized automatically.
- Scan pipeline: new offers are created with a description snapshot;
  offers seen again are refreshed; changed descriptions mark the offer
  `changed` with a new snapshot; offers no longer listed become
  `disappeared` (never deleted). Each source is written in one
  transaction, and a failing source is marked `error`/`blocked` without
  stopping the others.
- Manual import of offers seen elsewhere, by URL or JSON, matched to
  existing offers when the company and title are the same.
- CLI commands: `serve` (local server with `GET /api/health`), `scan`,
  `add-source`, `list`, `import`, `backup`.
- Documentation: ARCHITECTURE, DATA-MODEL, API, MILESTONES.
- README with build, quick-start and command reference.

### Milestone 2 — REST API and web UI

#### Added
- REST API under `/api`: sources CRUD with a synchronous per-source
  scan endpoint, offers list with enum/score/company/FTS5 filters,
  sorting and pagination, offer detail (provenance, timeline, notes,
  latest snapshot), offer state/location updates, nested event CRUD
  with backdating, polymorphic note CRUD with optional event pinning,
  companies CRUD with detail and an explicit merge endpoint, and manual
  offer import. All errors use `{"error":{"code","message"}}`.
- Conservative possible-duplicate company detection (token containment
  or small edit distance) shown as a merge prompt in the UI. Merging is
  always an explicit user action; it moves offers and notes, rewrites
  offer fingerprints and refuses on collisions.
- React + TypeScript SPA (Vite): dashboard with an Applications section
  sorted by recent activity, filtered/paginated offers table with score
  badge placeholders, sources page with type-dependent add/edit forms
  and scan indicators, offer detail with editable states, provenance
  cards, backdatable timeline and pinned notes, and company detail with
  offers, notes and the merge prompt. English, dense layout, no i18n.
- Integration tests for every API handler group over a temporary
  SQLite database with `httptest`, plus DB tests for offer filtering,
  FTS search, event/note lifecycle, company rename/merge conflicts and
  source deletion.
- The SPA is embedded with `go:embed` when built with `-tags ui`; a
  placeholder page explains the build otherwise. Vite proxies `/api` to
  the Go server in development.

#### Changed
- `serve` now serves the SPA at `/` (embedded or placeholder) instead
  of a plain-text message.
- The API and UI require no schema change; migration 0001 is unchanged.
- Clearing an offer's location stores SQL `NULL`, not an empty string.
- README documents building the UI, the `ui` build tag, the API and the
  development workflow.

#### Fixed
- Deleting a non-existent company now returns `404` instead of `204`.

### Milestone 3 — Classification, dedup UX, changed-offer diff

#### Added
- Deterministic classifier (`internal/classify`): weighted title keyword
  tables (strong/weak positives, strong negatives, management penalty),
  location and description scoring, derived `remote_policy`, and
  `match_reasons_json` with a human-readable rationale list per score.
  Includes French internship terms and whole-token matching so "Marketing
  Platform Lead" cannot outrank "Platform Engineer".
- `jobwatch reclassify [--all]` backfills scores and remote policies for
  offers created before the classifier; `--all` recomputes every offer
  after keyword changes.
- Classifier wired into every scan and manual import; scores and remote
  policy are refreshed on every sighting.
- Offer merge endpoint and detail-page dialog: all provenance rows,
  events, notes and snapshots move to the kept offer, duplicate links are
  collapsed, and the absorbed offer row is removed only afterwards.
- Offer split endpoint and detail-page workflow: select provenance rows,
  adjust the new title/location, and create a second offer in the same
  company. Events/notes/snapshots stay with the tracked original.
- Line diff between the two latest snapshots (`internal/diff`,
  `snapshot_diff` in offer detail) with added/removed lines highlighted
  on `changed` offers.
- Dismissible possible-duplicate-company banner (dismissal remembered in
  localStorage per company) and an explicit keep-which-company merge
  dialog.
- Tests: table-driven classifier cases (including tricky titles and
  remote policies), line-diff cases, DB merge/split and reclassification
  tests, and API tests for offer merge/split and snapshot diff.

#### Changed
- Score badges now show the classifier's matching terms as tooltips;
  title/location confidence filters operate on the new scores.
- `remote_policy` is no longer always `unknown`; it is derived from
  location and description (remote/hybrid/onsite).
- Milestone 3 needs no schema migration; migration 0001 already has the
  confidence columns.
- The data-safety rule now records the single explicit exception: an
  explicit user-confirmed offer merge deletes the absorbed row after all
  child rows have moved; scans still never delete offers.

### Milestone 4 — More sources, import ergonomics, polish

#### Added
- Personio adapter for the public XML feed
  (`https://{tenant}.jobs.personio.de/xml`): office as location, job id
  as external UID, titled description blocks converted to text.
- Workable adapter for the keyless widget API
  (`apply.workable.com/api/v1/widget/accounts/{account}?details=true`):
  multi-location entries are grouped by shortcode, locations joined,
  `telecommuting` marked, and the company name taken from the board.
- Generic RSS 2.0 / Atom adapter with configurable item and field mapping
  (`item`, `title_field`, `link_field`, `description_field`,
  `location_field`, `company_field`, `uid_field`), including Atom
  alternate links and HTML descriptions.
- Last-resort HTML adapter using per-source CSS selectors
  (`item_selector`, `title_selector`, `link_selector`, …); it fetches only
  the listing page and never polls a host faster than every 5 seconds.
- URL detection for Personio (`{tenant}.jobs.personio.de/.com`) and
  Workable (`apply.workable.com/{account}`, `{account}.workable.com`).
- Data-only migration 0002 seeding four disabled sources: Datadog/Cisco
  (Workday), SAP (SuccessFactors) and Welcome to the Jungle, each with an
  explanatory `note` shown in the UI. Workday/SuccessFactors/WTTJ adapters
  are intentionally not implemented.
- `POST /api/offers/import` and `jobwatch import` accept a URL alone and
  extract title/company/location/description from JSON-LD JobPosting,
  Open Graph/meta tags or the page title through the polite client.
  Incomplete pages return `422 metadata_incomplete` /
  `metadata_unavailable` with a `metadata` object so the UI can prefill
  its manual form; `--no-fetch` keeps the old explicit-field behaviour.
- `jobwatch list` now shows remote policy, both confidence scores and the
  offer/application states in a compact table; `list --sources` shows the
  disabled-source note.
- `jobwatch backup` reopens the copy read-only and validates it with
  `PRAGMA integrity_check`, `foreign_key_check` and an applied-migrations
  check; a failed copy is deleted.
- Shared confirmation dialog for every destructive UI action (source,
  event, note, company), auto-dismissing success/error toasts, loading
  indications and empty states.
- Source forms for Personio (tenant/language), Workable (account),
  RSS/Atom field mapping and HTML selectors, with the seeded note shown.
- End-to-end smoke test over the real Workable adapter and fixture
  (add source → scan → classify → application state → timeline event) and
  `docs/SMOKE-TEST.md` with manual UI steps.

#### Changed
- Header/empty-source text and README now describe all supported source
  types and the disabled known-hard rows.
- The polite client applies a per-type interval: HTML sources have a 5 s
  floor; a larger `rate_limit_ms` always wins.
- Manual import and URL metadata extraction share the same polite client
  through the API server, preserving the robots cache and rate limiter.
- `source_type` validation for `add-source` no longer advertises `wttj`.
- Two module dependencies were added: `golang.org/x/net/html` (HTML
  parsing) and `github.com/andybalholm/cascadia` (CSS selectors), because
  the standard library has neither.

#### Fixed
- Backup command now fails (and removes the partial copy) when the copy
  is not a valid JobWatch database.
- API server no longer creates two independent polite clients when both
  scanning and import metadata are used.

### Milestone 5a — Bulk source registration

#### Added
- `jobwatch add-sources <file>`: registers every recognized ATS board
  URL in a file of bookmarks, one per line. Blank lines and `#` comments
  are ignored; an inline `# comment` (after whitespace) is stripped and
  URL fragments are kept. Each URL uses the same detection, validation
  and name derivation as `add-source` (shared `sourceFromURL`).
- The command never stops on a bad line: in-file duplicates are refused,
  unknown or invalid URLs are skipped, and the final report lists the
  added sources, the already registered ones (with the source ID and a
  reason) and the not-detected URLs, which are also printed as a plain
  list for follow-up. `--disabled` stages the batch without scanning it.
- Table-driven tests over fixture files cover comments, inline comments,
  fragments, line numbers, duplicates, already-registered URLs,
  undetected URLs and the `--disabled` flag.
- `docs/REMOTE-SOURCES.txt` (65 bookmark URLs) is committed; running the
  command on it registered 8 ATS boards (Grafana Labs, Malt, Mural,
  Overstory, Cycloid, Everbridge, 360Learning, n8n), all scanned `ok`
  for 315 offers.

#### Changed
- Greenhouse URL detection rejects `www.greenhouse.io` and
  `my.greenhouse.io` (corporate site / candidate dashboard): they are
  not job boards and previously produced a bogus board token from
  `/dashboard`.
- README documents the bulk file format, duplicate handling and the
  three-group report; ARCHITECTURE describes the shared registration
  path and the parser rules.

#### Fixed
- `add-source` and `add-sources` now share one validation path, so their
  accepted URLs and derived names cannot drift apart.

### Milestone 5b — Undetected source decisions

#### Added
- `docs/SOURCE-DECISIONS.md`: one row per undetected URL from
  `docs/REMOTE-SOURCES.txt` with the company, the single action taken
  and the reason. Totals: 19 underlying ATS boards, 5 RSS feeds, 5 HTML
  listings and 28 disabled not-trackable sources.
- 19 underlying boards registered and scanned: Nearform, GitLab,
  Wikimedia Foundation, Zapier, Percona, Automattic, Algolia, Camunda,
  GitBook, BlaBlaCar, Linear, ESL FACEIT Group, Docker, CircleCI,
  Canonical, Pulumi, Knack, Ashby and Supabase.
- 5 RSS sources registered and scanned: Ghost (Homerun Atom), Epi
  Company, Tiime and Sekoia (Teamtailor), and We Work Remotely.
- 5 server-rendered HTML sources registered and verified with a real
  scan: Buffer, Tiger Data, Shopify, ElevenLabs and Murena.
- 28 disabled sources with an explanatory `note` for JS-only SPAs,
  Notion, candidate logins, Workday/SuccessFactors/iCIMS/Pinpoint/Zoho,
  WTTJ, robots.txt disallows and aggregators.
- Fixture tests for the Teamtailor nested-location mapping
  (`locations/location/name`) and the Homerun Atom `<description>`
  shape, with trimmed feeds under `internal/sources/testdata/`.

#### Changed
- README documents nested RSS paths, `:has()`/`:haschild()` HTML
  selectors, the new source examples and the per-URL decision table.
- ARCHITECTURE notes the nested RSS path and selector support.
- MILESTONES records the 5b criteria and updates the known-gaps table.
- HTML sources can use `:haschild()` to match the immediate row
  container without matching every ancestor; the Murena source uses it
  to skip the separate "Other positions" table.

### Seed remote sources with the binary

#### Added
- Data-only migration 0003 seeds the 65 sources decided in Milestones
  5a/5b: 37 enabled sources (11 Greenhouse, 11 Ashby, 4 Lever, 1
  Personio, 5 RSS and 5 HTML listings) and the 28 disabled
  not-trackable rows, each with its exact `config_json` (board tokens,
  feed mappings, HTML selectors and explanatory notes). The four
  disabled known-hard rows from 0002 are not repeated.
- Tests cover the seeded count, types, enabled flags, representative
  configs, URL uniqueness, re-application without duplicates, restoration
  of a deleted seed row and preservation of user edits.

#### Changed
- A fresh database, or a deleted `jobwatch.db`, now contains every remote
  source without re-running `add-sources` or repeating the 5b
  investigation. Existing rows are never updated, so user edits survive
  upgrades.
- README, API, DATA-MODEL and SMOKE-TEST document the seeded source set
  and migration 0003.

### Milestone 5c — Aggregator follow-ups

#### Added
- Fixture test for the We Work Remotely RSS shape
  (`internal/sources/testdata/rss_feed.xml`): the `region` element maps
  to the location, `Company: Role` titles are kept verbatim and the
  company stays empty. A real scan of the live feed returned
  100 items → 99 offers, all already tracked.
- A documented manual-import route for aggregator and candidate-only
  pages (FlexJobs, RemoteMore, `my.greenhouse.io` dashboard, The Product
  Crew, Welcome to the Jungle matches, Jobgether): paste the public offer
  URL into the UI import form or run `jobwatch import`.

#### Changed
- `docs/SOURCE-DECISIONS.md` now records the Milestone 5c Aggregators
  review: the WWR feed mapping, why the Workable public search is not
  worth an adapter or HTML source (robots-disallowed query URL,
  incomplete category pages, undocumented search API), and the
  manual-import workflow for account/JS-only aggregators.
- README describes that workflow and the Workable decision; the status
  line and MILESTONES known-gaps table are up to date.
- No schema migration, adapter or API change; the Workable and
  aggregator rows stay disabled with their explanatory notes.

### Seed 5c source decisions (migration 0004)

#### Added
- `0004_seed_5c_sources.sql`, an audit-only data migration recorded in
  `schema_migrations`. It documents the 5c source decisions but contains
  no INSERT: We Work Remotely, the Workable search row and all
  account-required/JS-only aggregator rows were already seeded by 0003.
  Re-declaring them would duplicate source URLs across seed migrations.
- `TestSeed5cAudit` checks the exact 5c row set (WWR `rss` mapping,
  Workable and aggregator disabled notes) and verifies that re-applying
  0004 changes nothing, does not overwrite a user edit and does not
  restore a deliberately deleted source.

#### Changed
- `docs/DATA-MODEL.md` migration table and `docs/ARCHITECTURE.md` record
  0004; MILESTONES notes the audit and the unchanged seeded total of 69.
- Verified on a fresh database: all four migrations apply in order,
  `jobwatch list --sources` matches the live 69-row set field for field,
  running the migrations twice changes nothing, and a real scan of the
  We Work Remotely source returns `ok` (100 items, 99 offers).

### Milestone 6a — BambooHR adapter

#### Added
- `bamboohr` source type and adapter for the public JSON listing
  `https://{subdomain}.bamboohr.com/careers/list`: posting id becomes the
  external UID and `https://{subdomain}.bamboohr.com/careers/{id}` the
  detail link, `jobOpeningName` is the title, and the populated
  `location`/`atsLocation` fields are joined (repeated city/state parts
  dropped, `isRemote` adds a remote marker). The XML feed variant
  `careers/jobs_feed.xml` returns 404, so the JSON listing is the
  implemented surface. The listing has no description, so scans make one
  request per source and leave descriptions empty.
- URL detection for `{subdomain}.bamboohr.com/careers` (also `/list` and
  `/{id}`), a `subdomain` config key, the `add-source` type help and
  example, and the sources-page form field.
- Recorded fixture `internal/sources/testdata/bamboohr_careers.json`
  (Semble board, 9 postings) and table-driven tests for the happy path,
  empty/null listings, missing id/title/location/department, the remote
  flag and malformed JSON.
- Data-only migration `0005_seed_bamboohr_sources.sql` seeds the Semble
  source (`bamboohr`, `{"subdomain":"semble"}`, enabled) with an
  idempotent `INSERT … WHERE NOT EXISTS` by URL. `TestSeedBambooHRSource`
  covers the row, double application, user edits and restoration of a
  deleted row.

#### Changed
- The seeded source total is now 70 (38 enabled, 32 disabled); README,
  ARCHITECTURE, DATA-MODEL, API, SMOKE-TEST and MILESTONES are updated.
- SPEC records `bamboohr` in the source types and the 6a endpoint choice;
  no schema or table change.

### Changed
- SPEC updated to match decisions made in Milestone 1: Ashby is fetched
  with GET, a few schema columns are NOT NULL with defaults, enum values
  are checked by the application, and the fingerprint collision rule and
  missing offer-state transitions are spelled out. Revisions are listed
  in SPEC §11.
- MILESTONES now separates permanent deviations from open known gaps.
- AGENTS.md layout lists `internal/scan` and the migrations embed file;
  its documentation duty now also covers README, SPEC revisions and the
  AGENTS.md layout itself.

### Milestone 7b — Event vocabulary, manual description editing, collapsible provenance

#### Added
- `message_sent` timeline event type for user-initiated pings and
  follow-ups. `message_received` now covers both a recruiter's inbound
  first contact and a reply to an application, replacing the narrower
  `reply_received` label. The offer-page dropdown shows "Message
  received" and "Message sent".
- Manual description editing on the offer detail page: an Add/Edit
  action opens a textarea with Save/Cancel, works for empty and non-empty
  descriptions, and shows a success toast. Saving calls
  `PATCH /api/offers/:id` with a `description` string.
- `PATCH /api/offers/:id` accepts `description`: it replaces `raw_text`,
  recomputes `text_hash` and appends a snapshot in the same transaction,
  so manually pasted text is versioned exactly like scan-captured text.
  `null` is rejected with `400 validation_failed`.
- The Provenance block is now a disclosure after the header, collapsed by
  default as "Provenance (N links)". Its expanded state persists per
  offer in `localStorage`; the explicit merge and split actions live
  inside the expanded content.

#### Changed
- Data-only migration `0006_event_message_types.sql` renames existing
  `reply_received` rows to `message_received` in place. It has no INSERT
  and no schema change, and its `WHERE` clause makes re-application
  harmless. The old event value is no longer accepted by the API.
- A later source sighting with a differing description still marks the
  offer `changed` and appends a snapshot, even when the stored text came
  from a manual edit; a sighting without a description still never clears
  the text. Documented in DATA-MODEL and API.
- Tests cover the upgrade migration (old event renamed, other columns and
  occurred_at preserved, idempotent re-apply), PATCH description
  snapshot/hash/updated_at behavior, null rejection, both message event
  types, ordering and rejection of the old value. A scan test proves that
  a no-description sighting keeps manual text and a differing source
  description marks the offer `changed` with another snapshot.
- ARCHITECTURE, API, DATA-MODEL, SPEC, MILESTONES and this changelog are
  updated; no command, adapter, classifier or application-state change.

### Milestone 7c — Snapshot origins and version browsing

#### Added
- Additive migration `0007_snapshot_origin.sql` adds
  `snapshots.origin` (`scan` or `manual`, default `scan`). Scan and manual
  URL import snapshots are written as `scan`; description saves through
  `PATCH /api/offers/:id` are written as `manual`.
- `GET /api/offers/:id` now returns a `snapshots` version history (oldest
  → newest) with id, origin, captured time and text length. The full text
  of one version is included only with `?snapshot_id=N`, so the common
  detail payload stays small.
- `GET /api/offers/:id/snapshot-diff?from=N&to=M` returns the line diff
  between any two versions of the offer. Both must belong to the offer;
  the server orders the pair older → newer regardless of argument order.
- The offer detail Description block is now a single-version browser:
  prev/next arrows, a version dropdown, "Version X of N", captured time,
  a Scan/Manual origin badge, and an on-demand removed/added diff against
  the previous version. The oldest version shows a "first captured
  version" hint instead of a diff. Saving a manual description selects
  the new latest version.

#### Changed
- Historical snapshots are all backfilled as `scan`: the pre-0007 schema
  has no reliable marker that distinguishes older manual edits from scans.
  Origins are exact for snapshots written from this migration onward.
  This is recorded in DATA-MODEL and MILESTONES.
- The fixed "diff of the two latest snapshots" in the UI is replaced by
  the selected version's diff. The API keeps `snapshot_diff` and
  `latest_snapshot` for compatibility; `latest_snapshot` now includes its
  origin.
- Tests cover the pre-0007 upgrade with no data loss, snapshot history and
  conditional text payload, arbitrary/reversed/foreign diffs, and origins
  recorded through a real scan and through PATCH. Existing snapshot tests
  keep passing through the default `scan` origin.
- API, DATA-MODEL, ARCHITECTURE, SPEC, MILESTONES, README and this
  changelog are updated; no classifier, adapter, event-type or note change.

### Milestone 7d — Editable events and note↔event linking

#### Added
- Every timeline event has inline Edit and Delete icon actions. Edit
  opens a form with the same fields as creation (type, description,
  required date plus optional time) and calls
  `PATCH /api/offers/:id/events/:eventID` with all three fields; Cancel
  discards the draft without a request. Backdating accepts a date alone,
  exactly like the create form.
- The create form now uses the same required date + optional time inputs,
  so date-only backdating works there too.
- Bidirectional note↔event cues, both derived from the offer detail
  payload: a pinned note card shows a coloured left border and a badge
  with the event's type icon and date; clicking it scrolls to and briefly
  highlights the event row. An event with pinned notes shows a note icon
  with the count; clicking it expands the pinned notes inline under the
  event row.
- Deleting a pinned event refreshes the notes, so the pin badge
  disappears while the note text stays (the API clears
  `pinned_event_id`).
- Dependency-free inline SVG icons for event types and the edit, delete
  and note actions.

#### Changed
- The frontend now has component tests: Vitest + jsdom +
  Testing Library run against a mocked API. They cover saving a
  backdated event, cancelling without a request, the pinned-note cue,
  the event note-count marker and the pin clearing after event deletion.
  `npm test` runs them.
- No backend, schema, classifier, adapter, event-enum or note-contract
  change was needed; the existing PATCH/DELETE endpoints already support
  the flow.
- ARCHITECTURE, MILESTONES, SMOKE-TEST, README and this changelog are
  updated.

### Milestone 7e — Dashboard/layout restructuring and saved offers

#### Added
- Persistent per-offer bookmark: migration 0008 adds nullable
  `job_offers.saved_at` (NULL = not saved). `PATCH /api/offers/:id`
  accepts `saved: true|false`, setting the current UTC time or clearing
  it, and the offer payload returns `saved_at`. `GET /api/offers` accepts
  `saved=true|false` and the `saved` sort (`saved_at DESC`).
- Star bookmark toggles on every offers-table row and in the offer detail
  header. Saved rows get a subtle highlight and a filled star.
- Dashboard Saved section: every bookmarked offer regardless of
  application state, most recently saved first, with an un-bookmark
  toggle and a "Show all" link to `#/offers?saved=true`.
- Dedicated Offers page (`#/offers`) holding the full filters, sorting,
  pagination and manual import form. The dashboard (`#/`) now contains
  only Applications and Saved.
- Dashboard Applications Refresh: collects offers with
  `application_state != todo`, resolves their provenance sources, and
  scans the enabled ones sequentially through the existing per-source
  endpoint. Partial failures are reported per source; manual links are
  counted in the summary.
- Sources header owns Refresh all; per-source Refresh is unchanged.

#### Changed
- The add/edit source form is now a modal dialog (shared `Modal` shell)
  instead of an inline panel. All type-dependent fields, validation and
  submit behavior are unchanged; the list state stays mounted.
- Company notes render above the offers list; add/delete, rename/website
  edit and the possible-duplicate banner are unchanged.
- The top bar is navigation only. The global Refresh-all loop moved from
  `App.tsx`'s top bar into a shared sequential batch helper used by the
  Sources header and the Dashboard Applications section.
- Component tests cover the add-source modal, Dashboard
  Applications+Saved, un-bookmarking, the applications refresh fan-out
  and the new hash routes. Backend tests cover the pre-0008 upgrade,
  `saved` PATCH and the `saved` list filter.
- ARCHITECTURE, DATA-MODEL, API, MILESTONES, README and this changelog
  are updated. No classifier, adapter, scan-pipeline, notes-pinning or
  event-type change.

### Milestone 7f — Company two-column header and modal manual import

#### Added
- The Offers page header has an **Add offer** button that opens the manual
  import form in the shared modal shell. The URL fetch-and-prefill flow,
  the manual company/title/location/URL/description fields, validation,
  inline errors and the `422 metadata_incomplete`/`metadata_unavailable`
  prefill fallback are unchanged.
- A successful import closes the modal, shows the existing success toast,
  refreshes the app data and opens the new or matched offer's
  `#/offers/:id` detail page, so the returned offer id is always
  reachable.
- Company detail now renders identity and notes as one two-column header
  panel: name, website, offer count, created time, Edit/Delete company and
  the possible-duplicate banner on the left; the company-note list and
  new-note form on the right. The offers list stays below as its own
  panel. The grid collapses to a vertical stack at `max-width: 900px`,
  the breakpoint already used by the offer detail columns.

#### Changed
- The inline import panel at the bottom of `#/offers` is gone; the import
  form is modal-only. The Dashboard is unchanged (it still has no import
  UI, per 7e). `jobwatch import` is untouched.
- The possible-duplicate banner and its merge dialog behavior are
  unchanged; the banner moved into the company header's identity column.
- Component tests cover the Offers import modal (open, URL submit,
  422-prefill fallback, close/navigate) and the Company two-column
  structure plus its 900px breakpoint contract. `vitest.config.ts`
  processes CSS so the layout test can read `styles.css?raw`.
- ARCHITECTURE, MILESTONES, README and this changelog are updated. No
  schema, API, classifier, adapter, scan-pipeline, notes or event change.

### Milestone 8 — Documentation overhaul

#### Added
- `docs/USAGE.md`: the practical reference that used to sit in the README.
  It covers supported source types and recognized board URLs, every
  `--config` key, RSS/HTML examples, bulk source registration, the per-URL
  source decisions, polite fetching and scan status, web UI page behavior,
  manual import, offer and application states, classification, backups,
  the full command and flag reference, and the smoke test.
- A Mermaid flowchart in the README showing the real workflow: sources →
  polite scan → adapter parse → company/fingerprint dedup → deterministic
  classification → offer states → review/bookmark/apply → timeline and
  notes, with manual import entering the same dedup path.
- A "Current state" summary at the top of `docs/MILESTONES.md` and a
  Milestone 8 entry recording this documentation-only pass.

#### Changed
- `README.md` is now visitor-first: factual intro, Requirements and Quick
  start at the top, Core workflow next, then a trimmed command table, five
  one-line UI summaries, reference teasers with links, development notes
  and a bottom Status section. The milestone-status paragraph no longer
  appears near the top.
- Source configuration tables, bulk-registration rules, source decisions,
  manual-import details, state definitions, classification notes, backup
  validation and the long CLI examples moved to `docs/USAGE.md`; the
  README keeps one-sentence summaries and relative links.
- Cross-links were refreshed between README, USAGE, API, SPEC,
  ARCHITECTURE, DATA-MODEL, MILESTONES, SMOKE-TEST and SOURCE-DECISIONS.
  `docs/API.md` and `docs/SPEC.md` now point to USAGE for source and CLI
  configuration.

#### Fixed
- README no longer reads as an internal reference dump, and the command
  examples, flags and build steps were re-checked against the CLI
  implementation and the build.

No code, schema, API or behavior changed.

### Milestone 9 — Interview prep FAQ

#### Added
- Additive migration 0009 creates the standalone `interview_entries`
  table: question, markdown answer, enum-like `answer_format`, optional
  `display_order` and created/updated timestamps. Existing tables and rows
  are untouched.
- Interview-prep CRUD under `/api/interview-entries` (`GET` list, `POST`,
  `GET` one, `PATCH`, `DELETE`) with the usual validation, error shape and
  partial-update semantics. Duplicate questions are allowed. Answers are
  stored as markdown plaintext, never HTML.
- A dedicated **Interview prep** page at `#/interview-prep` with a top-bar
  entry: an accordion of questions where expanding shows the rendered
  answer, Edit/Delete actions on each header row, and an Add button that
  opens a modal with a question input, a markdown textarea and a live
  preview pane. Edit reuses the same modal. Delete uses the shared
  confirmation dialog.
- A small in-house markdown renderer (`components/Markdown.tsx`) for
  answers: headings, bold, italic, inline code, fenced code blocks and
  lists. It emits React text nodes and never uses
  `dangerouslySetInnerHTML`, so raw HTML in an answer is shown literally
  and cannot execute. No markdown dependency was added.
- API integration tests for interview-entry CRUD, ordering, duplicate
  questions and validation errors; a migration-upgrade test; and component
  tests for expand/collapse, the add modal, escaped markdown, edit and
  delete flows.

#### Changed
- `docs/API.md`, `docs/DATA-MODEL.md`, `docs/ARCHITECTURE.md`,
  `docs/USAGE.md`, `README.md`, `docs/MILESTONES.md` and this changelog
  document the new API, table, route and page.

No offer, event, note, company, classifier, adapter or scan-pipeline
behavior changed.

### Milestone 10 — Interview prep categories, reordering and dialog UX

#### Added
- Additive migration 0010 adds a nullable `interview_entries.category`.
  There is no categories table: the category set is derived from the rows,
  and `NULL` means "Uncategorized". Existing entries keep every value and
  read as uncategorized.
- `category` in the interview-prep API: returned by list/single responses;
  accepted by POST (trimmed, non-blank; omitted/`null` stores `NULL`) and
  PATCH (string replaces, `null` clears, `""` rejected). Listing now sorts
  categories alphabetically (case-insensitive) with uncategorized last,
  applying the existing `display_order`-then-id rule inside each section.
- Category sections on the interview-prep page, an amber "No answer"
  badge for entries with an empty answer, and native HTML5 drag-and-drop:
  entries reorder within a section or move to another section (persisting
  fresh `display_order` values and a category change through PATCH), while
  section headers reorder the presentation-only section list.
- The section order is saved as a JSON category array in `localStorage`,
  restored on load, ignores stale names, appends new categories
  alphabetically and always keeps "Uncategorized" last. A "Reset to
  alphabetical" control clears the preference.
- The Add/Edit dialog now has a question input, a category dropdown with
  an inline "Add new category…" option, and one large markdown area with
  an Edit/View toggle instead of the cramped side-by-side textarea and
  preview.
- The application base font size is raised from 14px to 15px (inherited
  by form controls), keeping tables, badges and dialogs dense.
- Tests: a 0010 migration-upgrade test (old rows survive, category NULL,
  re-apply is a no-op), API tests for category trimming/blank/null and
  per-section ordering, and component tests for section grouping, the
  empty-answer cue, both drag-and-drop PATCH payloads, the Edit/View
  toggle and new-category creation.

#### Changed
- `docs/API.md`, `docs/DATA-MODEL.md`, `docs/ARCHITECTURE.md`,
  `docs/USAGE.md`, `docs/MILESTONES.md`, `docs/SPEC.md` and this
  changelog document the category column, ordering rules, page behavior
  and dialog change. The Milestone 9 "no reordering controls" gap is
  closed.

No offer, event, note, company, classifier, adapter, scan-pipeline or
migration 0001–0009 behavior changed.

### Milestone 10a — Welcome to the Jungle (WTTJ) source adapter

#### Added
- `wttj` source adapter for Welcome to the Jungle company careers pages.
  Each scan calls the page bootstrap once to discover the Algolia index,
  its filters, the page language and the secured credentials, then pages
  through `https://{app_id}-dsn.algolia.net/1/indexes/*/queries` (50 hits
  per request) until `nbPages` is reached. Both calls use the shared
  polite client, so robots.txt and the per-host rate limit apply to
  `api.welcometothejungle.com` and `*.algolia.net` as well.
- The Algolia request reproduces the verified quirks: a mandatory
  `Referer`, the form content type with a JSON body, and a `params`
  string built from the discovered filters as
  `filters=organization.slug:fabriq&hitsPerPage=50&page=N`. The secured
  key is sent verbatim; it is never decoded and its embedded restrictions
  are never repeated in the filters.
- Hit mapping tolerates the two index shapes seen in the wild:
  `reference` (falling back to `objectID` as a string) as the external
  UID, `name` as the title, `organization.name` as the company,
  `offices[]` (falling back to `office`) as the location, and `profile`
  markdown stored verbatim (falling back to `summary`). Offer URLs are
  built from the discovered language, company slug and `hit.slug`.
  Salary, remote and contract type have no offer column and are ignored.
- A missing `jobs-search` block reports the permanent error
  "URL is not a WTTJ careers page"; network, HTTP and JSON decoding
  failures stay retryable errors, and an Algolia 403 marks the source
  `blocked`.
- URL detection for `www.welcometothejungle.com/<lang>/companies/<slug>/jobs`
  (the marketplace paths are not company pages), the `www`-less host, the
  `add-source` help/example, the source name defaulting to the company
  slug, and a form hint on the sources page. `wttj` sources can now be
  scanned from the UI.
- Data-only migration `0011_seed_wttj_sources.sql` seeds the Fabriq
  careers page (`wttj`, empty config, enabled). The disabled 0002 WTTJ
  marketplace row is untouched; the URLs do not collide.
- Fixtures `wttj_page_fabriq.json`, `wttj_hits_page0.json` and
  `wttj_hits_page1.json`, and tests for mapping, bootstrap parsing,
  params/body builders, the full fetch (headers, content type, pagination
  stop), credential overrides, URL detection and the seed migration. No
  test hits the network.

#### Changed
- The shared client can now issue polite POST requests with explicit
  headers and a per-request User-Agent; GET behavior is unchanged.
- `docs/SOURCE-DECISIONS.md` documents the two-call flow (with a Mermaid
  sequence diagram), why credentials are discovered at runtime, the
  debug-only credential overrides and the three known gaps. `docs/USAGE.md`,
  `docs/ARCHITECTURE.md`, `docs/DATA-MODEL.md`, `docs/API.md`,
  `docs/MILESTONES.md`, `docs/SPEC.md` and `README.md` follow.

Live check: source 76 (Fabriq) returned `nbHits` 7, created 7 offers
(`ok`, 7 new), the constructed job URL answers HTTP 200, and a second
scan reported 0 new, 7 seen, 0 changed, 0 disappeared.

No schema change. No offer, event, note, company, classifier or
scan-pipeline behavior changed.

### Milestone 11 — table controls, sources upgrade, detail layout, Makefile

#### Added
- Shared table controls for the Offers list and Sources list: a column
  picker persisted per page in `localStorage` (hidden-column storage, so
  new columns stay visible for existing users and the last visible column
  cannot be hidden), header-click sorting with a directional indicator, a
  10/20/50 per-page selector, and URL query-string state for filters,
  sort, order, page and page size. The Offers page uses server-side
  sorting through the new `location`, `title_confidence` and
  `location_confidence` sort values plus an `order=asc|desc` parameter;
  the Sources list sorts client-side.
- Sources list filters (enabled/disabled/all, type, scan status, debounced
  name search), a right-aligned enable switch, left-edge row selection
  with a select-all-visible checkbox, and bulk **Delete selected** /
  **Refresh selected** actions. Bulk refresh reuses the existing
  sequential batch helper and aggregate toast; bulk delete uses one
  confirmation that lists the names and explains that offers and
  provenance rows are kept with `source_id` detached.
- Source row actions are now icon-only (refresh/edit/delete) with
  `aria-label` and `title`, and the source name links to the company page
  when a company with the same normalized name exists.
- A searchable company combobox on the Offers page and a searchable,
  sortable, paginated offers panel on the company page.
- The offer detail header is now two-column: identity and merge/split
  actions on the left, an always-visible compact provenance list on the
  right. It stacks at the same 900px breakpoint as the company header.
- A shared `EditViewEditor` component, extracted from the interview-prep
  modal, now also backs the offer description Add/Edit flow.
- A root `Makefile` with `ui`, `build` and `serve` targets, documented in
  the README development section.

#### Changed
- Offers full-text search is now search-as-you-type with a 300 ms
  debounce; no Enter or Search button is required. The offers table splits
  the combined score column into separate sortable Title score and
  Location score columns.
- The offer provenance block no longer uses a per-offer collapsed
  disclosure; `localStorage` provenance-open keys are no longer read or
  written.
- `GET /api/offers` accepts `order=asc|desc` and the three new sort
  values; existing sorts and their historical default directions are
  unchanged when `order` is absent. No schema change.

#### Fixed
- Source name/company links no longer depend on the offers payload; the
  lookup failure leaves the name as plain text instead of breaking the
  list.

#### Tests
- Backend: table-driven DB tests for the new sort values, explicit
  directions, defaults and NULL/empty values; API tests for `order`
  validation and descending title ordering.
- Frontend (Vitest + jsdom): column-picker persistence and the
  last-column guard, header-click sort requests, URL parameter round-trip
  and invalid-value fallbacks, debounced search, page-size persistence,
  searchable company selection, source filters, client sorting, switch
  PATCH, icon actions, company links, bulk delete payloads and bulk
  refresh, company-page table controls, offer header/provenance layout,
  and the shared description Edit/View save payload.
