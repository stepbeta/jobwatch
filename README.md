# JobWatch

JobWatch is a local, single-user web application that tracks job offers
during one job search. It is aimed at a full-remote Platform Engineer /
SRE search in France. It scans ATS boards (Greenhouse, Lever, Ashby,
Personio, Workable, BambooHR), Welcome to the Jungle company pages,
RSS/Atom feeds and CSS-selector career pages, and records new, updated
and disappeared offers. Classification is
deterministic and rule-based — there is no LLM in the scan loop — and
offers, states, timeline events, notes and description versions all live
in one SQLite file. The server binds to localhost, honors `robots.txt`,
rate-limits each host, and ships as a single Go binary with the React UI
embedded. The exact CV, cover letter and other PDFs sent with an
application can be attached to the offer (2 MiB per file) and stay inside
the same database.

## Requirements

- Go 1.27 or newer. SQLite is a pure-Go driver compiled into the binary,
  so there is no C dependency and no separate database server.
- Node.js 20+ with npm, only to build the web UI.
- Linux (developed on WSL2 / Ubuntu 24.04); other platforms should work.
- No Docker, external services or config file are required.

## Prebuilt binaries

Every `v*` tag runs `.github/workflows/release.yml` and publishes GitHub
Release assets for Linux, macOS and Windows. Download the raw binary for
your platform from the latest stable release:

```sh
curl -fLo jobwatch https://github.com/stepbeta/jobwatch/releases/latest/download/jobwatch-linux-amd64
chmod +x jobwatch
./jobwatch --version
```

Replace the asset name with `jobwatch-linux-arm64`,
`jobwatch-darwin-amd64`, `jobwatch-darwin-arm64` or
`jobwatch-windows-amd64.exe` as needed. Prebuilt binaries include the
embedded web UI; no Go or Node.js install is required to run them.

Each target is also published as an archive containing the binary and
this README: `jobwatch_<version>_<os>_<arch>.tar.gz` (`.zip` on
Windows), for example `jobwatch_0.3.0_linux_amd64.tar.gz`. Archives
preserve the executable bit, which a raw HTTP download does not.

Verify the download against `sha256sums.txt`, which covers both the raw
binaries and the archives:

```sh
curl -fLo sha256sums.txt https://github.com/stepbeta/jobwatch/releases/latest/download/sha256sums.txt
grep ' jobwatch-linux-amd64$' sha256sums.txt | sha256sum -c -
```

On macOS, use `shasum -a 256 -c -` instead of `sha256sum -c -`. The
binaries are unsigned. A `curl`/`wget` download does not set the macOS
quarantine attribute; one made through a browser may, in which case use
right-click → Open the first time, or clear it with
`xattr -d com.apple.quarantine jobwatch`. There is no notarization,
code signing, Homebrew formula or package-manager publishing.

### Publishing a release

The workflow is tag-triggered and publishes only after the frontend
build and `go test -count=1 ./...` succeed:

```sh
git tag v0.3.0
git push origin v0.3.0
```

The version embedded in the binary is the tag without the leading `v`.
A tag containing a hyphen (for example `v0.3.0-rc.1` or `v0.0.0-test`)
is published as a prerelease, so it never becomes the target of
`releases/latest`. Re-running the workflow for an existing tag uploads
the assets again with `gh release upload --clobber`.

## Quick start

```sh
git clone https://github.com/stepbeta/jobwatch.git
cd jobwatch

# Build the React UI and embed it in the binary.
cd web
npm ci
npm run build
cd ..
go build -tags ui -o jobwatch ./cmd/jobwatch

# Start the server. The SQLite database is created on first use.
./jobwatch serve
# → http://127.0.0.1:8080
```

`web/dist` is a build artifact (gitignored). Plain `go build ./...` works
without it and serves a placeholder page; `-tags ui` requires
`npm run build` first. For API-only work:

```sh
go build -o jobwatch ./cmd/jobwatch
```

To embed a version string:

```sh
go build -tags ui -ldflags "-X main.version=0.2.0" -o jobwatch ./cmd/jobwatch
```

### Add sources and scan

A fresh database already contains the 71 sources decided in Milestones
5a/5b/6a/10a: 39 enabled ATS/RSS/HTML/WTTJ sources and 32 disabled rows
with a note. Add your own, then scan headlessly (or use the UI):

```sh
./jobwatch add-source https://boards.greenhouse.io/gitlab --name GitLab
./jobwatch add-source https://www.welcometothejungle.com/en/companies/fabriq/jobs --name Fabriq

./jobwatch scan          # headless scan of all enabled sources
./jobwatch list          # ID, company, title, location, remote, acceptance, affinity, states
```

To register a whole file of bookmarks, use
`./jobwatch add-sources <file>` (see
[docs/USAGE.md](docs/USAGE.md#bulk-source-registration)). Or open
`http://127.0.0.1:8080`, go to **Sources** and click **Refresh all**. The
database defaults to `./jobwatch.db`; use the global `--db <path>` flag to
choose another file.

## Core workflow

1. **Configure sources.** Use the seeded rows, add an ATS board with
   `add-source`, register a bookmark list with `add-sources`, or define
   an RSS/HTML source with its mapping or selectors.
2. **Scan.** Scans are manual: **Sources → Refresh all**, the
   Applications Refresh on the dashboard, or `jobwatch scan`. Each source
   is fetched politely, parsed by its adapter, and written in one
   transaction. A failing source is marked `error` or `blocked` without
   stopping the others. An item missing a company or title is kept as an
   incomplete offer (reported in the scan summary) and hidden from the
   lists until it is repaired.
3. **Classify and review.** A sighting stores offer facts and a derived
   remote policy. Title and location affinity are computed when an offer
   is read, from the editable **Settings** page, so a profile change
   applies immediately. Offers are identified by their source link
   (external uid, then URL); a description edit keeps a new snapshot, and
   offers that disappear are marked `disappeared`, never deleted. The
   **Offers** page filters and sorts by state, remote policy, remote
   acceptance and both affinities.
4. **Save and apply.** Set the offer's application state to `saved` to
   shortlist it, then move it to `applied` and keep its timeline events
   and notes on the offer detail page. Attach the exact CV, cover letter
   or other PDF (up to 2 MiB) so the version sent stays next to the
   offer; downloads are byte-identical, and one `jobwatch backup` copy
   carries every attached file.

```mermaid
flowchart TD
    A["Sources: seeded ATS, RSS and HTML rows, plus add-source / add-sources"] --> B["Scan: Sources Refresh, Dashboard Refresh, or jobwatch scan"]
    B --> C{"Polite fetch: robots.txt and per-host rate limit"}
    C -->|ok| D["Parse offers with the source adapter"]
    C -->|blocked or error| S["Mark the source blocked or error; other sources continue"]
    D --> E["Resolve the company and identify the offer by source link"]
    E --> F["Store offer facts and the derived remote policy"]
    F --> G["New offers become active; description edits keep a snapshot; missing offers become disappeared"]
    G --> H["Review in Offers: read-time affinity from the search profile"]
    H --> I["Save in Saved"]
    H --> J["Set application state"]
    J --> K["Timeline events and notes"]
    M["Manual import: URL metadata or JSON"] --> E
```

## Commands

| Command | Description |
|---|---|
| `serve [--port 8080] [--addr 127.0.0.1] [--unsafe-bind] [--allow-host H]` | Start the local server: REST API under `/api` and the SPA at `/` |
| `scan [all\|<source-id>]` | Scan all enabled sources (default) or one source by ID |
| `add-source <url>` | Register a source; ATS board URLs are detected automatically |
| `add-sources <file>` | Register every recognized URL in a file |
| `list` | Print offers, remote acceptance and affinity; `--sources` lists sources instead |
| `import <url \| json \| file.json \| ->` | Add an offer seen elsewhere |
| `reattribute [--all \| --source <id>]` | Re-fetch a source and move offers matched by `(source, uid)` to the company and title the adapter now reports, preserving history |
| `backup <dest>` | Write and validate a consistent copy of the database |
| `vacuum` | Rewrite the database file to reclaim free pages; stop `serve` first |

All commands accept `--db <path>` (default `./jobwatch.db`). Run
`./jobwatch <command> --help` for the exact flags; the full command
reference is in [docs/USAGE.md](docs/USAGE.md#command-reference).

`serve` binds `127.0.0.1` by default. A non-loopback `--addr` is refused
unless `--unsafe-bind` is passed; that flag prints a warning because the
API has no authentication. With a wildcard bind (`0.0.0.0` or `::`) the
API accepts the machine's own interface addresses and hostname, so the UI
works at, for example, `http://192.168.1.73:8080`. A reverse proxy or
tunnel domain must be allowed explicitly with `--allow-host <name>`
(repeatable). The API rejects any other `Host`, plus cross-origin writes
(see [docs/API.md](docs/API.md#conventions)).

## Web UI

- **Dashboard** (`#/`) — Applications (offers with an application state
  other than `none` or `saved`, most recent timeline activity first) and
  Saved (offers in the `saved` state). A default-off **Hide closed
  applications** toggle (`#/?closed=1`) hides `negative` applications and
  reports the closed count over the full total ("8 of 20", or "8 hidden of
  20" while hiding).
- **Offers** (`#/offers`) — the full filterable, sortable table with title
  and location affinity badges, a remote policy badge, warn/stale badges
  for application age, a searchable company filter, persisted column
  picker, per-page selector, URL-restored filters (including minimum
  affinity and remote acceptance), and the **Add offer** import dialog.
- **Incomplete** (`#/incomplete`) — items a source could not normalize,
  with the item count, the reported values and a repair form that assigns
  a company and title while keeping the source link and history.
- **Documents** (`#/documents`) — every stored PDF once, with its own
  metadata, first upload time and the offers that reference it. The page
  is read-only: upload and detach live on the offer page.
- **Sources** — enable/disable switch, filters, scan status, selectable
  rows with bulk refresh/delete, icon row actions, Refresh all, and
  add/edit in a modal with type-dependent config fields.
- **Offer detail** — two-column identity/provenance header with title and
  location affinity badges, the remote policy and staleness badges,
  timeline, a second application-state history timeline with stage
  durations, notes, a single-version description browser with Scan/Manual
  origin and diffs, and a documents section: PDF upload
  (2 MiB limit) with a `cv` / `cover_letter` / `other` kind, download,
  detach after confirmation, and the PDF's own dates shown separately
  from the JobWatch upload and attach times.
- **Company detail** — identity and company notes in one two-column
  header, a searchable/sortable/paginated offers panel below, and an
  explicit possible-duplicate merge prompt.
- **Interview prep** (`#/interview-prep`) — a personal FAQ of anticipated
  interview questions grouped into draggable category sections, with
  markdown answers and an Edit/View editor.
- **Settings** (`#/settings`) — the target role, geography and accepted
  remote policies in five profile tabs (Profile, Title terms, Location
  terms, Description, Remote), plus a Tracking tab for per-state warning
  and stale ages. Term weights use a 3/5 bucket scale; description terms
  are location-only; one Save applies the whole profile, while Tracking
  saves its own rules. Affinity and staleness are recomputed on every
  read; no reclassification command exists.

The header theme button cycles **System → Light → Dark**, with a tooltip
that names the next mode. **System** is the default and follows the
operating system; the choice is remembered across reloads and applied
before the first paint.

Page-by-page behavior and the saved-state semantics are in
[docs/USAGE.md](docs/USAGE.md#web-ui).

## Reference

- **Sources and configuration** — supported source types, recognized
  board URLs, every `--config` key, bulk registration and the per-URL
  source decisions: [docs/USAGE.md](docs/USAGE.md#sources).
- **Manual import** — URL metadata extraction, JSON input and the
  aggregator workflow: [docs/USAGE.md](docs/USAGE.md#manual-import).
- **States, classification and search profiles** — offer and application
  states, the facts/preferences/read-time-score model and the profile
  editor: [docs/USAGE.md](docs/USAGE.md#offer-and-application-states) and
  [docs/USAGE.md](docs/USAGE.md#classification-and-search-profiles).
- **REST API** — endpoints, parameters, response shapes and error codes:
  [docs/API.md](docs/API.md). Errors use
  `{"error":{"code":"...","message":"..."}}`; `GET /api/health` is the
  liveness check.
- **Backups** — a validated copy that is safe while `serve` runs and
  includes every attached PDF: [docs/USAGE.md](docs/USAGE.md#backups).
- **Architecture and data model** — components, adapters, scan pipeline
  and tables: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) and
  [docs/DATA-MODEL.md](docs/DATA-MODEL.md).

## Development

```sh
go build ./... && go vet ./... && go test ./...
cd web && npm run build        # type-check + production bundle
cd web && npm test             # component tests (Vitest + jsdom)
```

A root `Makefile` wraps the full UI-embedded build:

```sh
make ui       # cd web && npm ci && npm run build
make build    # make ui, then go build -tags ui -o jobwatch ./cmd/jobwatch
make serve    # make build, then ./jobwatch serve
```

The local test contract mirrors CI:

```sh
make test-go  # go vet ./... && go test -count=1 ./...
make test     # make test-go, then the frontend suite (cd web && npm test)
```

### Git hooks (opt-in)

The repository ships its hooks in `.githooks/`. Enable them once per
clone:

```sh
make hooks    # git config core.hooksPath .githooks; chmod +x the scripts
```

- **pre-commit** — runs `gofmt` on staged Go files and `go vet ./...`;
  runs `tsc --noEmit` when `web/node_modules` exists; runs
  `gitleaks protect --staged` when `gitleaks` is installed.
- **pre-push** — runs `go vet ./...`, `go test -count=1 ./...` and the
  frontend `npm test`.

Optional tools are skipped with a message rather than blocking the
commit: install `gitleaks` for the local secret scan, and run
`cd web && npm ci` at least once so `tsc` and the frontend tests can
run. A clone that follows the Quick start (`npm ci`) has everything
except the optional `gitleaks`. Hooks are bypassable with
`--no-verify`; CI is the actual gate and runs on every push and pull
request.

### Continuous integration

`.github/workflows/ci.yml` runs on every pull request and on every push
to `main`, in three parallel jobs:

- **Go** — `go build ./...`, `go vet ./...`, `go test -count=1 ./...`.
- **Web** — `npm ci`, `npm test`, `npm run build` in `web/`, then
  `go build -tags ui -o /tmp/jobwatch ./cmd/jobwatch` so the embedded
  assets are compiled too. `-tags ui` needs the `dist/` that
  `npm run build` just produced.
- **Security** — `govulncheck ./...` and a `gitleaks` scan of the full
  history (`fetch-depth: 0`).

The workflow uses public actions and no configured secret.
`gitleaks-action` is free for personal repositories; the automatic
`GITHUB_TOKEN` is the only credential it reads. Running the same
commands locally reproduces the CI result.

Two processes for UI work:

```sh
./jobwatch serve                 # API on 127.0.0.1:8080
cd web && npm install && npm run dev
# open http://127.0.0.1:5173 — Vite proxies /api to the Go server
```

Tests use recorded fixtures (`internal/sources/testdata`) and never hit
the network. The API integration tests use a temporary SQLite file per
handler group. The documented smoke flow runs with
`go test ./internal/api -run TestSmokeFlows -v`; manual UI steps are in
[docs/SMOKE-TEST.md](docs/SMOKE-TEST.md).

## Documentation

- [docs/USAGE.md](docs/USAGE.md): sources, config, web UI, import, states, CLI, backups
- [docs/SPEC.md](docs/SPEC.md): product specification (source of truth)
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md): components and data flow
- [docs/DATA-MODEL.md](docs/DATA-MODEL.md): tables, fingerprints, state machines
- [docs/API.md](docs/API.md): REST endpoints
- [docs/MILESTONES.md](docs/MILESTONES.md): progress, deviations, known gaps
- [docs/SMOKE-TEST.md](docs/SMOKE-TEST.md): automated and manual smoke-test steps
- [docs/SOURCE-DECISIONS.md](docs/SOURCE-DECISIONS.md): per-URL source decisions
- [CHANGELOG.md](CHANGELOG.md): session-by-session changes

## Status

Milestones 1–11 are complete, including the Milestone 8 documentation pass
that restructured this README and added `docs/USAGE.md`. The binary
scans, classifies and serves the UI and API end to end; Milestone 9 adds
the personal interview-prep FAQ, Milestone 10 its categories,
drag-and-drop ordering and Edit/View answer dialog, and Milestone 11 the
shared table controls, sources bulk actions and two-column offer header.
Known gaps and deliberate limitations are listed in
[docs/MILESTONES.md](docs/MILESTONES.md#known-gaps-current).
