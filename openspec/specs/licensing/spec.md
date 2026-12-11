# licensing Specification

## Purpose

Makes the terms under which JobWatch and its distributed artifacts may be
used, modified and redistributed explicit and consistent.

## Requirements

### Requirement: Repository carries the Apache-2.0 license

The project SHALL be licensed under the Apache License, Version 2.0, and
the full license text SHALL be present at `LICENSE` in the repository
root.

#### Scenario: Reader finds the license

- **WHEN** a user opens the repository root or the README license section
- **THEN** the Apache-2.0 license text is available and the README
  identifies Apache-2.0 as the project license

### Requirement: Distributed artifacts include the license

Every release archive and the `jobwatch.skill` package SHALL contain a
copy of the repository `LICENSE` file.

#### Scenario: Release archive contains LICENSE

- **WHEN** a user downloads a Linux, macOS or Windows release archive
- **THEN** the archive contains `LICENSE` alongside the binary and README

#### Scenario: Skill package contains LICENSE

- **WHEN** a user inspects the `jobwatch.skill` archive
- **THEN** the top-level `jobwatch/` folder contains `LICENSE`

### Requirement: Package metadata declares the license

The web package metadata SHALL declare `Apache-2.0` as its license, and
the skill frontmatter SHALL declare `license: Apache-2.0`.

#### Scenario: Tooling reads the declared license

- **WHEN** a package scanner reads `web/package.json` or the skill's
  `SKILL.md`
- **THEN** both identify Apache-2.0

### Requirement: License covers every project component

The Apache-2.0 license SHALL apply to the Go source, the web source, the
migrations, the documentation and the agent skill.

#### Scenario: Redistributor checks coverage

- **WHEN** a redistributor checks the licensed material
- **THEN** the repository's license statement covers every component the
  project publishes
