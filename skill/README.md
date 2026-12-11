# Agent skill source

`skill/jobwatch/` is the maintained source of the JobWatch Agent Skill.
The skill teaches an agent to install the binary, start the local server
with an explicit database path, and drive the REST API to track
applications, contacts, documents, interview preparation, sources and
search settings. It is packaged as `jobwatch.skill` and attached to every
`v*` release.

## Layout

```
skill/jobwatch/
  SKILL.md              Agent Skills entry point: frontmatter + instructions
  references/           Endpoint cheat sheet, interview prep, sources/settings,
                        manual install fallback
  scripts/              jobwatch_ctl.py, Python 3 standard-library helper
  evals/                Maintainer-only evaluation cases and fixtures
```

The directory name matches the `name` field in `SKILL.md` and the
top-level folder of the shipped archive.

## Evaluation suite (maintainer-only)

`evals/` holds the model-based evaluation cases: a `prompt.md`, a
`case.yaml`, graders and, where needed, fixture databases under
`files/`. Run them manually while reviewing skill changes; they need a
model and, for install cases, network access, so CI does not run them.
The `files/*.db` fixtures are committed through a `.gitignore` exception
scoped to this directory; no other `*.db` file is tracked.

## Shipped package

`jobwatch.skill` is deliberately lean. It contains `SKILL.md`,
`references/`, `scripts/` and the root `LICENSE`, with a top-level
`jobwatch/` folder. It does **not** ship `evals/` or any other
repository-only material. Build it with `make skill` or
`scripts/package-skill.sh` (both need `zip` and `unzip`); the release
workflow uses the same script, so local and released archives match.

## Hosts without Python

`jobwatch_ctl.py` needs Python 3 (standard library only, no third-party
packages). When no Python 3 interpreter is available, `SKILL.md` points
to `references/manual-install.md`, which downloads a pinned release,
verifies its SHA-256 against `sha256sums.txt`, sets the executable bit on
Unix and starts the server with `--db <path>`.
