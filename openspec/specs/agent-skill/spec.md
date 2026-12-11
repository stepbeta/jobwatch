# agent-skill Specification

## Purpose

Provides a maintained Agent Skills-compatible skill that lets an agent
set up, run and use JobWatch through its local REST API, and publishes it
as a stable `jobwatch.skill` release artifact. The skill declares its
runtime requirements and remains installable without Python.

## Requirements

### Requirement: Skill source is maintained in the repository

The repository SHALL contain the skill at `skill/jobwatch/` with a
`SKILL.md` whose `name` is `jobwatch` and whose `description` is
non-empty and within the Agent Skills 1,024-character limit.

#### Scenario: Valid skill metadata

- **WHEN** the skill is validated
- **THEN** `SKILL.md` has valid frontmatter and its directory name matches
  `name`

### Requirement: Skill instructions cover setup and use

The skill SHALL document locating or installing the binary, starting the
server with an explicit database path, and using the local REST API to
track applications, contacts, documents, interview preparation, sources
and search settings.

#### Scenario: Agent follows the skill

- **WHEN** a user asks an agent to record an application or inspect a
  source
- **THEN** the agent can follow `SKILL.md` and its references without
  needing undocumented steps

### Requirement: Skill preserves local-data boundaries

The skill SHALL instruct agents to use the REST API or CLI, SHALL NOT
read or edit the SQLite database directly, and SHALL NOT send
application data to external services other than the GitHub release
lookup used for install and updates.

#### Scenario: Local-only operation

- **WHEN** the agent handles application, contact or document data
- **THEN** it keeps that data local and uses the documented API rather
  than the database file

### Requirement: Skill helper uses the standard library

The skill's helper script SHALL run with Python 3 and use only the
Python standard library.

#### Scenario: No third-party Python packages

- **WHEN** a user runs `scripts/jobwatch_ctl.py`
- **THEN** it works without installing third-party Python packages

### Requirement: Skill declares its runtime requirements

The `SKILL.md` frontmatter SHALL declare `compatibility` with the Python 3
standard-library requirement, GitHub release network access and the need
for the host to run the JobWatch binary, within the Agent Skills
500-character limit.

#### Scenario: Host reads the requirements

- **WHEN** an agent or marketplace reads the skill metadata
- **THEN** it can determine the Python, network and JobWatch binary
  requirements without opening the instructions

### Requirement: Bootstrap selects a Python 3 interpreter

The bootstrap instructions SHALL try `python3`, then `python`, then
`py -3`, and SHALL use a candidate only when it reports Python 3; the
instructions SHALL NOT assume `python3` exists.

#### Scenario: Windows host with only py -3

- **WHEN** `python3` is unavailable and `py -3` reports Python 3
- **THEN** the agent runs the helper with `py -3` and the bootstrap
  succeeds

### Requirement: Manual install path exists without Python

The skill SHALL include a manual installation reference for hosts without
Python, covering Linux/macOS and Windows, an explicit pinned release tag,
SHA-256 verification, the Unix executable bit and starting the server with
an explicit database path.

#### Scenario: Host without Python

- **WHEN** no Python 3 interpreter is available
- **THEN** the agent can install and start JobWatch using the documented
  manual commands

#### Scenario: Manual install verifies the download

- **WHEN** the agent follows the manual installation reference
- **THEN** it downloads an explicit release tag and verifies the binary's
  SHA-256 against `sha256sums.txt`

### Requirement: Shipped package is lean

The `jobwatch.skill` artifact SHALL be a ZIP archive whose top-level
folder is `jobwatch/` and whose contents are `SKILL.md`, `references/`,
`scripts/` and `LICENSE`; it SHALL NOT contain the evaluation suite,
repository documentation or other maintainer-only files.

#### Scenario: Package manifest

- **WHEN** a user lists the `jobwatch.skill` archive
- **THEN** it contains only the documented skill files and no `evals/`
  directory

### Requirement: Release publishes a stable skill asset

Every `v*` release SHALL attach a `jobwatch.skill` asset built from the
tagged source, and `sha256sums.txt` SHALL include that asset.

#### Scenario: Tagged release

- **WHEN** a `v*` tag is pushed
- **THEN** the release contains `jobwatch.skill` and a checksum entry for
  it

### Requirement: CI validates the package

CI SHALL build the skill package and SHALL fail when `SKILL.md`
frontmatter is invalid, `LICENSE` is missing, the archive lacks a
top-level `jobwatch/` folder, or `evals/` is present.

#### Scenario: Broken skill package

- **WHEN** a pull request breaks the skill metadata or package contents
- **THEN** CI fails before the change can be released

### Requirement: Local packaging matches the release

A local `make skill` command SHALL build the same `jobwatch.skill`
archive as the release workflow.

#### Scenario: Local build

- **WHEN** a maintainer runs `make skill`
- **THEN** the generated archive has the same structure and contents as
  the release asset

### Requirement: Evaluation fixtures stay maintainer-only

The evaluation cases and fixtures under `skill/jobwatch/evals/` SHALL be
tracked, and the `*.db` ignore exception SHALL apply only under that
path; no other `*.db` file SHALL become tracked.

#### Scenario: Eval fixture is tracked

- **WHEN** a maintainer clones the repository
- **THEN** the eval `jobwatch.db` fixtures are present

#### Scenario: Other databases stay ignored

- **WHEN** a runtime database is created outside the eval paths
- **THEN** Git continues to ignore it
