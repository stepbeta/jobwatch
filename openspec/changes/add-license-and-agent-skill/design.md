# Design

## Context

See `proposal.md` for motivation. The repository currently has no
`LICENSE`, and `.github/workflows/release.yml` already runs on `v*` tags,
builds five binaries, packages versioned archives, writes
`sha256sums.txt`, and uploads everything in `dist/` with `gh release`.
The provided skill zip is Agent Skills-compatible (`jobwatch/SKILL.md`
with `name: jobwatch` and a valid description) and carries 13 evaluation
cases, including four identical 282 KB `jobwatch.db` fixtures. Its helper
script is Python 3 standard-library-only and already handles Linux, macOS
and Windows process control.

Two existing constraints shape the work:

- `*.db` is ignored by `.gitignore`, so the eval fixtures would not be
  committed without a targeted exception.
- Release assets are attached in one final step; adding the skill there
  keeps the release atomic and avoids a second tag-triggered workflow.

## Goals / Non-Goals

**Goals:**

- License the repository and every distributed artifact under
  Apache-2.0.
- Maintain the skill source in the repository and ship a lean, stable
  `jobwatch.skill` archive from every `v*` release.
- Make packaging deterministic and shared by local builds, CI and the
  release workflow.
- Make the helper's Python 3 dependency explicit and non-fatal for hosts
  without a usable interpreter.
- Keep the documentation and milestone records in step with the code.

**Non-Goals:**

- Publishing or listing the skill on Agensi, Claude or any marketplace.
- Shipping a versioned skill asset; only the stable `jobwatch.skill` name
  is published, matching the raw binary naming pattern.
- Adding a `NOTICE` file or per-file license headers; the standard
  Apache-2.0 text is sufficient for this project.
- Embedding the skill in the Go binary or adding new API endpoints.
- Replacing the Python helper with Node, shell or a Go binary; those
  trade one runtime dependency for another or add an executable to the
  package.
- Running the LLM-based evaluation suite in CI; CI validates the package
  structure only.
- Deduplicating or rewriting the provided eval fixtures.

## Decisions

### Apache-2.0 at the root, no NOTICE

`LICENSE` contains the unmodified Apache License 2.0 text. The license is
declared in the README, `web/package.json` and the skill frontmatter. A
`NOTICE` file is unnecessary for this project and would add a file to
every distribution for no legal benefit.

**Alternative considered:** MIT, which is shorter and equally compatible
with the dependencies. Rejected because Apache-2.0 was explicitly chosen
and adds an explicit patent grant.

### One license file, copied into artifacts

The repository keeps one `LICENSE` at the root. The packaging script adds
it to the skill archive, and the release workflow adds it to every binary
archive. It is not duplicated under `skill/jobwatch/`.

**Alternative considered:** committing a second copy inside the skill
directory. Rejected because it can drift from the root license.

### Skill source under `skill/jobwatch/`

The provided zip is extracted to `skill/jobwatch/` with its `SKILL.md`,
`references/`, `scripts/` and `evals/`. The directory name matches the
Agent Skills `name` field. `skill/README.md` explains the layout and the
maintainer-only evaluation suite.

**Alternative considered:** a top-level `jobwatch/` directory or
`skills/jobwatch/`. Rejected because `jobwatch/` would collide with the
built binary and the project has one skill, so the singular `skill/`
container is clearer.

### Keep Python, declare it, and provide a fallback

The helper stays a Python 3 standard-library script. It is the smallest
single file that covers HTTP download, SHA-256 verification, JSON state,
process discovery and detached server startup on Linux, macOS and
Windows. Node and a POSIX-shell/PowerShell pair would each add or move a
dependency; a Go helper would require Go or an executable in the ZIP,
which the marketplace rejects. The dependency is made non-fatal instead:

- `SKILL.md` gains `compatibility` declaring Python 3 (standard library
  only), GitHub release network access and the need to run the JobWatch
  binary, within the Agent Skills 500-character limit.
- The bootstrap tries `python3`, then `python`, then `py -3`, and accepts
  a candidate only when it reports Python 3. It never assumes `python3`
  exists.
- `references/manual-install.md` covers hosts with no Python: Linux and
  macOS commands plus Windows PowerShell, an explicit pinned release
  tag, SHA-256 verification against `sha256sums.txt`, the Unix executable
  bit and `serve --db <path>`. The helper remains the preferred path.

**Alternative considered:** removing the helper and putting install,
checksum and process commands directly in the prompt. Rejected because
it is more error-prone, expands every bootstrap, and loses the shared
state for the database path and update check.

### Evals are committed but not shipped

All 13 evaluation cases and their fixtures stay in the repository so the
skill can be tested. `scripts/package-skill.sh` copies only `SKILL.md`,
`references/`, `scripts/` and `LICENSE` into the archive. The `.gitignore`
exception is scoped to `skill/jobwatch/evals/**/files/*.db`; no other
`*.db` path becomes tracked.

**Alternative considered:** shipping the whole zip. Rejected because the
evaluation suite adds binary fixtures and repository-only material that
buyers cannot use, and marketplace scanners screen file types.

### Stable `jobwatch.skill`, no versioned twin

The release attaches one asset named `jobwatch.skill`. This mirrors the
stable raw binary names and gives a predictable
`releases/latest/download/jobwatch.skill` URL. The release tag still
identifies the version. The existing checksum command uses
`jobwatch-*`/`jobwatch_*` globs, which do not match `jobwatch.skill`, so
the checksum step must include the name explicitly.

**Alternative considered:** a versioned `jobwatch-<version>.skill` plus a
stable alias. Rejected because the user wants a single stable artifact
and the tag already records the version.

### Extend the existing release workflow

`release.yml` builds the skill before the checksum step, so the final
`gh release create dist/*` and the re-run `gh release upload --clobber`
path both include it. No second tag-triggered workflow is added.

**Alternative considered:** a separate `skill-release.yml`. Rejected
because two workflows reacting to the same tag can race, and the existing
job already owns the release.

### One packaging script for local, CI and release

`scripts/package-skill.sh` stages a temporary copy, adds the root
`LICENSE`, excludes `evals/`, validates the frontmatter, creates a ZIP
with a top-level `jobwatch/` folder, and verifies the resulting manifest.
`make skill` and CI call the same script; the release workflow calls it
with the tag version. The script uses `zip`/`unzip`, which are present on
the Ubuntu runner and common Linux/macOS hosts, and fails with a clear
message when they are missing.

**Alternative considered:** duplicating the archive steps in the
workflow. Rejected because the release and CI packages would drift.

### CI validates structure, not model behavior

A dedicated CI job runs the packaging script and checks that `SKILL.md`
has valid frontmatter, `LICENSE` is present, the archive has the expected
top-level folder, and no `evals/` path is present. The 13 LLM evaluation
cases remain a manual maintainer activity because they need a model and
network access that CI does not have.

### Package metadata and documentation

`web/package.json` declares `"license": "Apache-2.0"`, and `SKILL.md`
gains `license: Apache-2.0` and a `compatibility` string in its
frontmatter. The README gets a license section and a short agent-skill
section naming the Python requirement and the manual fallback;
`docs/USAGE.md` explains where to get the skill, how to upload it and when
to use the manual path; `docs/ARCHITECTURE.md` records the packaging path;
`docs/MILESTONES.md` removes the "no LICENSE" deviation and adds the new
work to the current state; `AGENTS.md` adds `skill/` and `scripts/` to the
repository layout. `docs/SPEC.md` gains a short "Distribution and
licensing" pointer to the two new capability specs, because the repository
has no existing SPEC section for this behavior.

## Risks / Trade-offs

- **Marketplace scanners may flag the helper script's network access and
  binary download** -> The skill contains no executables, the script is
  small and standard-library-only, and `SKILL.md` plus
  `references/manual-install.md` explain that it talks to GitHub releases
  and the local JobWatch API. The `compatibility` field declares the
  Python and network requirements.
- **Python 3 may be absent or named differently on some agent hosts** ->
  The `compatibility` field declares the dependency, the bootstrap tries
  `python3`, `python` and `py -3`, and the manual install reference covers
  hosts without Python.
- **The stable asset can be overwritten by a re-run** -> The existing
  `gh release upload --clobber` path is kept and `sha256sums.txt` is
  regenerated in the same run.
- **The `.gitignore` exception could track unintended databases** -> The
  negation is limited to `skill/jobwatch/evals/**/files/*.db`, and the
  spec includes a scenario for runtime databases staying ignored.
- **The eval suite can drift from the skill or the API** -> The skill
  source is maintained in the repository and `skill/README.md` documents
  the manual evaluation flow; future API changes should review the
  `references/` files. CI cannot run the model-based cases.
- **Eval fixtures add about 1.1 MB to the repository** -> They are
  required to run the cases; deduplication can be a later cleanup without
  changing the shipped package.
- **The skill references a specific verified app version** -> The
  references carry a "verified against" note that is updated when the API
  changes; the package itself is built from the tagged source and does
  not claim a generated version.

## Migration Plan

No database, API or runtime migration is needed. The release process is
additive: a new packaging step and one new asset. Rolling back means
reverting the change and, if a release was already cut, deleting the
`jobwatch.skill` asset; existing databases and binaries are unaffected.
