# Proposal

## Why

A single fixed offer-page layout cannot suit every reading and working style.
The user wants to arrange the offer sections once, resize them by width, and
iterate on that arrangement without code changes. The repository already uses
native drag-and-drop and `localStorage` preferences elsewhere, so a small
template system can cover this without a new dependency.

## What Changes

- Add a `Layout` tab to Settings with an Offer page template editor.
- Keep the identity header fixed at the top; the template covers Description,
  Links & duplicates, Timeline, State history, Notes, Contacts and Documents.
- Let the user reorder sections, set a width span (`1/3`, `1/2`, `2/3`, full),
  collapse a section, and hide it. Native HTML5 drag-and-drop is the primary
  interaction, with `Move up` / `Move down` buttons for keyboard access.
- Persist the template in `localStorage` with a version field. Merge a stored
  template with the section registry so sections added later appear with
  defaults and unknown section IDs are dropped.
- Provide `Reset to default`.
- At the 900px breakpoint, ignore spans and stack sections in template order;
  collapse and visibility still apply.
- Width resizing only: no height resizing and no fixed panel heights.
- Offer page only in v1. The registry and storage shape are designed so
  Dashboard and Company templates can be added later.
- No new dependency.

## Capabilities

### New Capabilities

- `page-layout-templates`: configurable page templates, their order, width,
  collapse and visibility model, persistence, default merge and reset behavior,
  the Settings editor, and the Offer page rendering its sections from the
  active template.

### Modified Capabilities

- `offer-page-layout`: its fixed description placement and density arrangement
  requirements are reconciled with the active template. The default template
  keeps the density layout; the saved template may change order, width,
  collapse and visibility, while the 900px stack behavior still applies.

## Impact

- New frontend layout module (section registry, template model, merge and
  storage helpers) under `web/src/layout/` or `web/src/components/`.
- `web/src/pages/OfferPage.tsx`: render registered sections from the template.
- `web/src/pages/SettingsPage.tsx`: new `Layout` tab and editor.
- `web/src/styles.css`: grid spans, drag handles, drop targets and editor.
- Tests: template merge/versioning, persistence, reorder, span, collapse,
  visibility, reset, responsive fallback and editor accessibility.
- Docs: `CHANGELOG.md`, `docs/MILESTONES.md`, `docs/ARCHITECTURE.md` if a new
  frontend module is added; replace the matching `docs/SPEC.md` section with a
  pointer when the change is archived.
- No backend, API, schema or dependency change.
