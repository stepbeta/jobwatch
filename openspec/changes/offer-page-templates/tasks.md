# Tasks

## 1. Template model and storage

- [x] 1.1 Add the template types, the ordered section registry, the default-template builder, validation and `mergeTemplate` for known/new/unknown IDs, span normalization and version mismatch; verify unit tests cover each case
- [x] 1.2 Add read/write helpers for `jobwatch.offerPage.template` with malformed-value and unavailable-storage fallbacks; verify tests cover reload persistence and both fallback paths, and update `docs/ARCHITECTURE.md` and the `AGENTS.md` layout note if a new frontend module is added

## 2. Offer page rendering

- [x] 2.1 Render the fixed identity header first, then the visible template sections in order with their span, collapse and visibility applied; verify tests cover order, a hidden section, a span class, a collapsed section, the default template and the header staying first
- [x] 2.2 Add the 900px responsive rule that ignores spans and stacks in template order while keeping collapse and visibility; verify a style assertion covers the media rule and add the `CHANGELOG.md` bullet for template-driven rendering

## 3. Settings editor

- [ ] 3.1 Add the `layout` tab to `SettingsPage` and list every registry section with a width select (`1/3`, `1/2`, `2/3`, Full), Collapse and Visible controls; verify tests cover the tab, each control and immediate persistence
- [ ] 3.2 Add the pure `moveSection` helper, `Move up` / `Move down` buttons and native HTML5 drag-and-drop with a grip and drop target; verify unit tests cover reorder and boundaries and component tests cover the keyboard path and persistence
- [ ] 3.3 Add `Reset to default` with the existing confirmation pattern and verify it restores order, widths, collapse and visibility; add the `CHANGELOG.md` bullet for the editor and reset

## 4. Integration

- [ ] 4.1 Run `make test`, `cd web && npm run build` and `openspec validate offer-page-templates`; verify all pass
- [ ] 4.2 Update `docs/MILESTONES.md` with the Offer-only v1 scope and verify the known-gaps table is current

## Workflow follow-up

- Archive the change after review and sync `page-layout-templates` into `openspec/specs/`.
- Replace the matching `docs/SPEC.md` section with a pointer if one exists.
