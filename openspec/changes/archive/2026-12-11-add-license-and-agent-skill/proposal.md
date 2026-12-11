# Proposal

## Why

JobWatch is public and publishes binaries, but it has no license, so the
terms under which anyone may use, modify or redistribute it are unclear.
At the same time, a complete Agent Skill for driving JobWatch already
exists as a one-off zip; without a maintained source and a release
artifact, users cannot get it from the project and it will drift from the
app.

## What Changes

- Add the Apache License 2.0 at the repository root and reference it in
  the README, the web package metadata and the skill frontmatter.
- Include `LICENSE` in every distributed artifact: the release archives
  and the packaged Agent Skill.
- Add the provided skill to the repository at `skill/jobwatch/` with its
  `SKILL.md`, references, helper script and evaluation suite.
- Declare the skill's Python 3 and GitHub network requirements in its
  `compatibility` frontmatter, make the bootstrap try `python3`, `python`
  or `py -3`, and document a manual install path for hosts without Python.
- Commit the evaluation fixtures, but only through a `.gitignore`
  negation scoped to the skill's `evals` paths; no other `*.db` file in
  the project becomes tracked.
- Add one packaging script and a `make skill` target that build a stable
  `jobwatch.skill` archive containing the lean skill (SKILL.md,
  references, scripts and LICENSE; no evaluation suite).
- Extend the tag-triggered release workflow to build and attach
  `jobwatch.skill`, and include it in `sha256sums.txt`.
- Validate the skill package in CI so a malformed `SKILL.md`, a missing
  license or an accidentally shipped evaluation file fails before a tag.
- Update the repository documentation and milestone records; no API,
  schema, database or runtime behavior changes.

No breaking changes.

## Capabilities

### New Capabilities

- `licensing`: Apache-2.0 licensing of the repository and of every
  artifact the project distributes, including release archives and the
  agent skill.
- `agent-skill`: the maintained Agent Skill source and the stable
  `jobwatch.skill` release artifact, including its package contents and
  validation.

### Modified Capabilities

None.

## Impact

- Repository root: `LICENSE`, `.gitignore`, `Makefile`, `README.md`,
  `AGENTS.md`, `CHANGELOG.md`, `docs/USAGE.md`,
  `docs/ARCHITECTURE.md`, `docs/MILESTONES.md`, `docs/SPEC.md`.
- New maintainer tooling: `scripts/package-skill.sh` and
  `skill/README.md`.
- New skill source: `skill/jobwatch/` (`SKILL.md`, `references/`,
  `scripts/`, `evals/`), including a new
  `references/manual-install.md` fallback.
- CI and release: `.github/workflows/ci.yml` and
  `.github/workflows/release.yml`.
- Frontend metadata: `web/package.json`.
- No Go packages, REST endpoints, SQLite migrations or UI behavior
  change. The single-static-binary and localhost-only constraints are
  unaffected; the skill runs on the user's agent host and talks to the
  existing local API.
