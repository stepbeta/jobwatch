# Proposal

## Why

The offer detail page has grown into a long stack of full-width panels: the
description sits last, provenance is always expanded, the possible-duplicate box
cannot be dismissed, long notes are always fully rendered, and secondary actions
are text buttons that add visual noise. The most useful content is the hardest
to reach.

## What Changes

- Recompose the offer detail into named sections with a compact full-width
  identity header. Badges sit beside the title instead of the grey meta line;
  the Application/Offer/Location/Save controls stay textual.
- Move the description directly under the header as a collapsed `<details>`
  whose summary carries the version count, last update and a one-line preview.
- Merge provenance and possible duplicates into one collapsed
  `Links & duplicates` panel whose summary keeps a visible duplicate-count
  badge.
- Add per-candidate and dismiss-all duplicate dismissal persisted in
  `localStorage`, mirroring the existing `CompanyPage` behavior. Dismissal
  changes neither offer and needs no API or schema change.
- Put Timeline and State history side by side, then Notes and Contacts side by
  side, with Documents collapsible below.
- Replace secondary text actions (edit, delete, detach, download, open, merge,
  split, hide) with icon buttons that keep `aria-label` and `title`; primary and
  save actions stay textual.
- Clamp long notes with a measured `Show more` / `Show less` toggle that only
  appears when the note actually overflows.
- No new dependency.

## Capabilities

### New Capabilities

- `offer-page-layout`: the composition and density of the offer detail page,
  including the identity header, description placement, collapsible link and
  duplicate evidence, section arrangement, action affordances and note display.

### Modified Capabilities

- `offer-lifecycle`: possible-duplicate suggestions gain a local dismissal path
  that hides a candidate without changing either offer.

## Impact

- `web/src/pages/OfferPage.tsx`: split into section components and reorganize
  the page.
- `web/src/components/icons.tsx`: new action icons.
- `web/src/styles.css`: header, grid, collapsible panels, icon buttons and note
  clamp.
- `web/src/pages/OfferPage.test.tsx` and new component tests: header badges,
  description placement, links/duplicates collapse, dismissal persistence,
  icon labels, note clamping and section arrangement.
- Docs: `CHANGELOG.md`, `docs/MILESTONES.md`; replace the matching
  `docs/SPEC.md` section with a pointer when the change is archived.
- No backend, API or schema change.
