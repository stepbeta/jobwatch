# Proposal

## Why

The README still describes a fixed full-remote Platform Engineer / SRE search
in France, but the target role and geography are now configurable search
profiles. It is also 372 lines, carries a stale status section and duplicates
developer details (release publishing, CI jobs, git hooks) that are visible in
the workflow files. The UI has no link back to the source repository.

## What Changes

- Rewrite the README as a short, generic project overview: what JobWatch does,
  features, install (prebuilt binary and source build), quick start, commands,
  development and documentation links.
- Remove the Status section, release-publishing instructions, CI job detail and
  git-hook detail.
- Add a GitHub icon link in the header, next to the theme control, opening the
  repository in a new tab with an accessible label.
- Update `docs/ARCHITECTURE.md` and `CHANGELOG.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-ui-shell`: the header controls requirement now includes a link to the
  source repository.

## Impact

- `README.md`.
- `web/src/components/Shell.tsx`, `web/src/components/icons.tsx` and their
  tests.
- `openspec/specs/web-ui-shell/spec.md` (via the delta).
- `docs/ARCHITECTURE.md`, `CHANGELOG.md`.
