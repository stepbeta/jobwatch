<p align="center">
  <img src="web/public/favicon.svg" alt="JobWatch logo" width="96" height="96">
</p>

# JobWatch

JobWatch is a local, single-user web application for tracking a job search.
It scans the sources you configure, records new, updated and disappeared
offers, and keeps the whole application process in one place.

Everything runs on your machine:

- No account, no telemetry, no external services — the server binds to
  localhost.
- Deterministic, rule-based classification with no LLM in the scan loop.
- Editable search profiles for role, geography and remote policy.
- One Go binary with the React UI embedded and one SQLite database.

## Features

- **Sources** — ATS boards (Greenhouse, Lever, Ashby, Personio, Workable,
  BambooHR), Welcome to the Jungle, RSS/Atom and HTML career pages.
- **Scans** — detect new, changed and disappeared offers; a failing source
  never stops the scan.
- **Search profiles** — editable role, location, description and
  remote-policy terms; affinity is computed whenever an offer is read.
- **Applications** — offer and application states, timeline, notes, state
  history and staleness badges.
- **Your journey** — a story of every application: how many entered, reached
  each round, were rejected, ghosted or accepted, and what still waits,
  filtered by date and replayed day by day.
- **Documents** — attach the CV, cover letter or other PDF to an offer.
- **Interview prep** — a personal FAQ with markdown answers.
- **Single file** — embedded UI, one SQLite database, no Docker and no
  required config file.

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

See [Releases](https://github.com/stepbeta/jobwatch/releases) for more information.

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
| `rederive-policy [--apply]` | Re-derive every offer's stored `remote_policy`; the first run is a dry run, `--apply` writes the changes |
| `backup <dest>` | Write and validate a consistent copy of the database |
| `vacuum` | Rewrite the database file to reclaim free pages; stop `serve` first |

After the place-vocabulary upgrade, review the stored policies before the
first scan:

```sh
./jobwatch backup jobwatch.db.$(date +%F).bkp
./jobwatch rederive-policy           # dry run: prints hybrid -> remote, etc.
./jobwatch rederive-policy --apply   # second run writes the changes
```

A second `--apply` reports no transitions. The command re-derives policy
from the offer text only; location affinity is always computed from the
current profile at read time.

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
make skill    # build dist/jobwatch.skill (requires zip and unzip)
```

Install the committed hooks once per clone. The `pre-commit` hook scans
staged changes with gitleaks when the binary is available:

```sh
make tools    # go install gitleaks into the gitignored ./bin
make hooks    # point git at .githooks
```

A `gitleaks` already on `PATH` is used as a fallback.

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

## Security

JobWatch has no authentication and is meant to stay on localhost. Report
a vulnerability through
[private vulnerability reporting](https://github.com/stepbeta/jobwatch/security/advisories/new)
instead of a public issue; see [SECURITY.md](SECURITY.md).

## Agent skill

Every `v*` release also publishes
[`jobwatch.skill`](https://github.com/stepbeta/jobwatch/releases/latest/download/jobwatch.skill),
an Agent Skills package that lets an agent install JobWatch, start the
local server with an explicit database path, and drive the REST API to
track applications, contacts, documents, interview preparation, sources
and search settings.

Download the file and add it to your agent host's skill location as that
host documents (upload the archive, or extract its top-level `jobwatch/`
folder). The archive contains `SKILL.md`, `references/`, `scripts/` and
`LICENSE`. The helper script needs Python 3 (standard library only),
network access to GitHub releases and the ability to run the JobWatch
binary on Linux, macOS or Windows.

Hosts without Python 3 can follow the
[manual install reference](skill/jobwatch/references/manual-install.md)
for the download, SHA-256 verification and server start. The skill talks
only to the local API and to GitHub for releases; it does not send
application data anywhere.

## Documentation

See [`docs/`](docs/) for usage, API, architecture, data model, milestones
and smoke-test notes.

## License

JobWatch is released under the
[Apache License, Version 2.0](LICENSE). The full license text is in
[`LICENSE`](LICENSE) and applies to the Go source, the web source, the
migrations, the documentation and the agent skill.
