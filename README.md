# JobWatch

JobWatch is a local, single-user web application that tracks job offers
during a job search. The target role, geography and accepted remote
policies are editable search profiles, so it is not tied to a particular
position or country. It scans ATS boards (Greenhouse, Lever, Ashby,
Personio, Workable, BambooHR), Welcome to the Jungle company pages,
RSS/Atom feeds and CSS-selector career pages, and records new, updated
and disappeared offers. Classification is deterministic and rule-based —
there is no LLM in the scan loop — and offers, states, timeline events,
notes, description versions and attached PDFs all live in one SQLite
file. The server binds to localhost, honors `robots.txt`, rate-limits
each host, and ships as a single Go binary with the React UI embedded.

## Features

- **Sources** — seeded ATS boards plus RSS/Atom, HTML and Welcome to the
  Jungle pages; per-source configuration, status and polite fetching.
- **Scans** — manual scans detect new, changed and disappeared offers in
  one transaction per source; a failing source is marked without stopping
  the others.
- **Search profiles** — editable title, location and description terms
  plus accepted remote policies; title and location affinity are computed
  when an offer is read.
- **Offers and applications** — a filterable offer table, offer and
  application states, timeline events, notes, state-history durations and
  staleness badges.
- **Documents** — attach the CV, cover letter or other PDF (2 MiB each)
  to an offer; downloads are byte-identical and backups include them.
- **Interview prep** — a personal FAQ of anticipated questions with
  markdown answers.
- **Single file** — embedded UI, one SQLite database, no external service,
  no Docker and no required config file.

## Install

### Prebuilt binary

Every `v*` tag publishes Linux, macOS and Windows binaries on the GitHub
releases page. Prebuilt binaries include the embedded web UI, so no Go or
Node.js install is required:

```sh
curl -fLo jobwatch https://github.com/stepbeta/jobwatch/releases/latest/download/jobwatch-linux-amd64
chmod +x jobwatch
./jobwatch --version
```

Replace the asset name with `jobwatch-linux-arm64`,
`jobwatch-darwin-amd64`, `jobwatch-darwin-arm64` or
`jobwatch-windows-amd64.exe` as needed. Each target is also published as
an archive that preserves the executable bit, for example
`jobwatch_0.3.0_linux_amd64.tar.gz`, and `sha256sums.txt` covers both the
raw binaries and the archives.

### Build from source

Requirements: Go 1.27 or newer and Node.js 20+ with npm (only to build
the web UI). SQLite is a pure-Go driver compiled into the binary, so there
is no C dependency and no separate database server.

```sh
git clone https://github.com/stepbeta/jobwatch.git
cd jobwatch

cd web
npm ci
npm run build
cd ..

go build -tags ui -o jobwatch ./cmd/jobwatch
```

`web/dist` is a gitignored build artifact. Plain `go build ./...` works
without it and serves a placeholder page; `-tags ui` requires
`npm run build` first. To embed a version string:

```sh
go build -tags ui -ldflags "-X main.version=0.2.0" -o jobwatch ./cmd/jobwatch
```

## Quick start

```sh
./jobwatch serve
# → http://127.0.0.1:8080
```

The SQLite database is created on first use at `./jobwatch.db`; use the
global `--db <path>` flag to choose another file. A fresh database
contains the seeded sources. Add your own and scan headlessly:

```sh
./jobwatch add-source https://boards.greenhouse.io/gitlab --name GitLab
./jobwatch add-source https://www.welcometothejungle.com/en/companies/fabriq/jobs --name Fabriq

./jobwatch scan          # scan all enabled sources
./jobwatch list          # offers with state, remote and affinity
```

To register a whole bookmark file, use `./jobwatch add-sources <file>`
(see [docs/USAGE.md](docs/USAGE.md#bulk-source-registration)). In the UI,
use **Sources → Refresh all** to scan and **Settings** to edit the search
profile. Each source is fetched politely. A failing source is marked
`error` or `blocked` without stopping the others; an item missing a
company or title is kept as an incomplete offer and hidden from the lists
until it is repaired.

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
unless `--unsafe-bind` is passed, because the API has no authentication.
With a wildcard bind, the API accepts the machine's own interface
addresses and hostname; allow a reverse proxy or tunnel domain explicitly
with `--allow-host <name>` (repeatable). See
[docs/API.md](docs/API.md#conventions).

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

`make test` mirrors the CI gate: `go vet`, `go test -count=1 ./...` and
the frontend suite. CI and release behavior live in the workflow files
under [`.github/workflows/`](.github/workflows/). Two processes for UI
work:

```sh
./jobwatch serve                 # API on 127.0.0.1:8080
cd web && npm install && npm run dev
# open http://127.0.0.1:5173 — Vite proxies /api to the Go server
```

Tests use recorded fixtures (`internal/sources/testdata`) and never hit
the network. The documented smoke flow runs with
`go test ./internal/api -run TestSmokeFlows -v`; manual UI steps are in
[docs/SMOKE-TEST.md](docs/SMOKE-TEST.md).

## Documentation

- [docs/USAGE.md](docs/USAGE.md): sources, web UI, import, states, CLI, backups
- [docs/SPEC.md](docs/SPEC.md): product specification
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md): components and data flow
- [docs/DATA-MODEL.md](docs/DATA-MODEL.md): tables, fingerprints, state machines
- [docs/API.md](docs/API.md): REST endpoints
- [docs/MILESTONES.md](docs/MILESTONES.md): progress, deviations, known gaps
- [docs/SMOKE-TEST.md](docs/SMOKE-TEST.md): automated and manual smoke-test steps
- [docs/SOURCE-DECISIONS.md](docs/SOURCE-DECISIONS.md): per-URL source decisions
- [CHANGELOG.md](CHANGELOG.md): session-by-session changes
