# Tasks

## 1. Extract offer sections

- [x] 1.1 Create `web/src/pages/offer/` and move Documents and Contacts into presentational components, keeping all handlers in `OfferPage.tsx`; verify the existing OfferPage tests pass after the move
- [x] 1.2 Move Timeline, State history and Notes into section components; verify the existing event, pin, state-history and note tests still pass
- [x] 1.3 Move Header, Description and Links into section components with the fixed IDs `description`, `links`, `timeline`, `state-history`, `notes`, `contacts`, `documents`; verify tests pass and update `docs/ARCHITECTURE.md` and the `AGENTS.md` layout note for the new folder

## 2. Header and description

- [x] 2.1 Make the identity header full width with the title and badges in one wrapping row, metadata on a secondary line, and the Application/Offer/Location/Save controls still textual; verify tests assert badge placement, metadata and control labels
- [x] 2.2 Move the description directly below the header as a collapsed `<details>` whose summary shows version count, last update and a one-line preview, with the existing version navigation, diff and edit flow inside; verify tests cover collapsed-by-default, summary metadata, edit-and-save snapshot and the empty add path, and add the `CHANGELOG.md` bullet for this section

## 3. Links and duplicates

- [x] 3.1 Merge provenance and possible duplicates into one collapsed `Links & duplicates` panel whose summary reports link and duplicate counts and whose body holds provenance cards, duplicate rows, split controls and the open/merge actions; verify tests cover collapsed counts, expansion, split mode and the empty provenance state
- [x] 3.2 Add per-offer `localStorage` dismissal keyed by offer id with per-candidate and dismiss-all controls, filtering candidates before render and resetting the list when the offer id changes; verify tests cover persistence, no data mutation and per-offer scoping, and add the `CHANGELOG.md` bullet for dismissal

## 4. Grid, actions and notes

- [x] 4.1 Introduce the 12-column `.section-grid` with `span-4/6/8/12` classes, hardcode the density layout (description/links full, timeline/state-history half, notes/contacts half, documents full) and stack at the 900px breakpoint; verify component tests cover the span classes and a style assertion covers the media rule
- [x] 4.2 Extend `ActionIconName` with download, detach, external, merge, split, hide, show, dismiss, plus and chevron, and replace the secondary note/contact/document/duplicate/header actions with icon buttons carrying `aria-label` and `title`; verify tests assert accessible names, tooltips and that primary/save actions stay textual, and add the `CHANGELOG.md` bullet for the icon pass
- [x] 4.3 Add `ClampedText` with a four-line clamp, measured overflow, a character-count fallback and `Show more` / `Show less`, and apply it to notes while keeping edit/delete available; verify tests cover a long note, a short note, expanding/collapsing and actions in both states, and add the `CHANGELOG.md` bullet for note clamping

## 5. Integration

- [ ] 5.1 Run `make test`, `cd web && npm run build` and `openspec validate offer-page-density`; verify all pass
- [ ] 5.2 Update `docs/MILESTONES.md` with the offer-page density outcome and verify the known-gaps table is current

## Workflow follow-up

- Archive the change after review and sync `offer-page-layout` and the `offer-lifecycle` delta into `openspec/specs/`.
- Replace the matching `docs/SPEC.md` section with a pointer if one exists.
