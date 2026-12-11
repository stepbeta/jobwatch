# Tasks

## 1. Apache-2.0 license

- [x] 1.1 Add the unmodified Apache License 2.0 text at `LICENSE`; verify the file starts with `Apache License` and contains `Version 2.0, January 2004`
- [x] 1.2 Add a `License` section to `README.md` naming Apache-2.0 and linking `LICENSE`; verify the link target exists
- [x] 1.3 Declare `"license": "Apache-2.0"` in `web/package.json`; verify `python3 -c 'import json; print(json.load(open("web/package.json"))["license"])'` prints `Apache-2.0`
- [x] 1.4 Update `docs/MILESTONES.md` to remove the `No LICENSE file is added` deviation row and record that the repository now ships Apache-2.0; verify no stale "No `LICENSE`" statement remains
- [x] 1.5 Add an `Unreleased` changelog bullet for the license; verify the entry is under `CHANGELOG.md`'s `Unreleased` heading

## 2. Skill source and tracking

- [x] 2.1 Extract the provided `jobwatch-skill.zip` into `skill/jobwatch/`, preserving `SKILL.md`, `references/`, `scripts/`, `evals/` and executable bits; verify the file count matches the zip and `python3 -m py_compile skill/jobwatch/scripts/jobwatch_ctl.py` succeeds
- [x] 2.2 Add `skill/README.md` documenting the source layout, the maintainer-only evaluation suite, the lean shipped package and the manual fallback; verify it explains that `evals/` is not shipped
- [x] 2.3 Add the scoped `.gitignore` negation `!skill/jobwatch/evals/**/files/*.db` after the existing `*.db` rule; verify `git check-ignore` prints nothing for an eval fixture and prints the `*.db` rule for a runtime `jobwatch.db`
- [x] 2.4 Add `license: Apache-2.0` and a `compatibility` string covering Python 3 standard library, GitHub release network access and the JobWatch binary to the `skill/jobwatch/SKILL.md` frontmatter; verify a small Python frontmatter read returns both fields, the description stays within 1,024 characters and `compatibility` stays within 500
- [x] 2.5 Update the bootstrap in `skill/jobwatch/SKILL.md` to try `python3`, then `python`, then `py -3`, rejecting any candidate that does not report Python 3; verify the instructions name all three in that order
- [x] 2.6 Add `skill/jobwatch/references/manual-install.md` for hosts without Python, covering Linux/macOS and Windows with an explicit pinned tag, SHA-256 verification against `sha256sums.txt`, the Unix executable bit and `serve --db <path>`; verify the commands are complete and match the release asset names
- [x] 2.7 Link the manual fallback from the `SKILL.md` bootstrap and state when to use it; verify the link resolves and the fallback is not presented as the default path
- [x] 2.8 Update the repository layout in `AGENTS.md` with `skill/`, `skill/jobwatch/` and its `evals/` note; verify the documented tree matches the added directories
- [x] 2.9 Add an `Unreleased` changelog bullet for the maintained skill source; verify the entry is under `Unreleased`

## 3. Packaging and CI validation

- [x] 3.1 Add `scripts/package-skill.sh` that validates the `SKILL.md` frontmatter, stages a temporary copy, adds the root `LICENSE`, excludes `evals/`, writes `dist/jobwatch.skill` with a top-level `jobwatch/` folder and checks the resulting manifest; verify with `bash -n`, a direct run and `unzip -l`
- [x] 3.2 Add a `skill` target to the `Makefile` and `/dist/` to `.gitignore`; verify `make skill` produces `dist/jobwatch.skill` and leaves no staging files
- [x] 3.3 Add a CI job or step in `.github/workflows/ci.yml` that runs the packaging script and asserts the archive contains `SKILL.md`, `LICENSE`, `references/`, `scripts/` and no `evals/`; verify the local equivalent command succeeds
- [x] 3.4 Update `docs/ARCHITECTURE.md`'s verification section with the packaging script, `make skill` and the new CI check; verify the section names all three
- [x] 3.5 Update the repository layout in `AGENTS.md` with `scripts/`; verify the documented tree matches
- [x] 3.6 Add an `Unreleased` changelog bullet for packaging and CI validation; verify the entry is under `Unreleased`

## 4. Release artifact and user documentation

- [x] 4.1 Update `.github/workflows/release.yml` to build `jobwatch.skill` before the checksum step, copy `LICENSE` into every binary archive, and include `jobwatch.skill` in `sha256sums.txt`; verify the local equivalents produce an archive containing `LICENSE` and a checksum line naming `jobwatch.skill`
- [x] 4.2 Add an `Agent skill` section to `README.md` with the stable `releases/latest/download/jobwatch.skill` link, upload/installation guidance, the Python 3 requirement and the manual fallback; verify the URLs and file name match the release workflow
- [x] 4.3 Add a `Using the agent skill` section to `docs/USAGE.md` covering download, upload to an Agent Skills host, the compatibility requirements, the manual install path and the local-only boundary; verify the documented steps match `SKILL.md`
- [x] 4.4 Update `docs/ARCHITECTURE.md`'s release paragraph to cover `jobwatch.skill` and `LICENSE` in archives; verify the paragraph names both
- [x] 4.5 Update `docs/MILESTONES.md` current state and the release deviation table for the skill asset and the license; verify no stale release-asset or license statement remains
- [ ] 4.6 Add a `Distribution and licensing` section to `docs/SPEC.md` with pointers to `openspec/specs/agent-skill/spec.md` and `openspec/specs/licensing/spec.md`; verify both links resolve
- [x] 4.7 Add an `Unreleased` changelog bullet for the release artifact and documentation; verify the entry is under `Unreleased`

## 5. Integration verification

- [x] 5.1 Run `go build ./...`, `go vet ./...`, `go test ./...` and `cd web && npm test`; verify all pass
- [x] 5.2 Run `make skill` from a clean tree and verify `dist/jobwatch.skill` contains exactly `jobwatch/SKILL.md`, `jobwatch/LICENSE`, `jobwatch/references/` and `jobwatch/scripts/`, with no `jobwatch/evals/`
- [x] 5.3 Confirm the eval `jobwatch.db` fixtures are tracked, a runtime `*.db` remains ignored, and no generated archive or staging file is staged
- [x] 5.4 Run `npx -y openspec validate "add-license-and-agent-skill" --type change --strict`; verify it passes

## Workflow follow-up

- Archive the change after the implementation is reviewed and the task groups are complete.
- Publish the change's capability deltas into `openspec/specs/` during archive.
