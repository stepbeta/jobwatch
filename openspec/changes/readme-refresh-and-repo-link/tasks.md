# Tasks

## 1. README refresh

- [x] 1.1 Rewrite `README.md` as a short, generic overview: description, features, prebuilt binary, build from source, quick start, commands (including `vacuum`), development and documentation links; verify it no longer names a fixed role, geography or status and is substantially shorter
- [x] 1.2 Remove the Status section and the release-publishing, CI-job and git-hook detail; verify every remaining link points to an existing file or the workflow directory
- [x] 1.3 Add the `CHANGELOG.md` entry for the README refresh; verify it names the sections removed and the generic profile wording

## 2. Repository link

- [x] 2.1 Add a `GithubIcon` to `web/src/components/icons.tsx` and a source-repository link in `web/src/components/Shell.tsx` next to `ThemeControl`, with an accessible label, `target="_blank"` and `rel="noreferrer"`; verify a component test asserts the href, label and new-tab attributes
- [x] 2.2 Update the `docs/ARCHITECTURE.md` shell description with the header repository link; verify it matches the rendered header
- [x] 2.3 Run `cd web && npm test` and `npm run build`; verify the suite and production build pass

## Workflow follow-up

- Archive the change after review and sync the `web-ui-shell` delta into `openspec/specs/web-ui-shell/spec.md`.
