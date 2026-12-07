# Design

## Context

See `proposal.md` - Why. `OfferPage.tsx` is a single ~1,800-line component that
owns the detail load, state controls, event/note/contact/document editors,
description snapshots/diffs, split and merge. Its render order is header
(identity plus provenance), Documents, Contacts, Timeline/Notes, State history,
then the description `<details>` at the bottom.

Two existing patterns shape the implementation:

- `CompanyPage.tsx` dismisses possible-duplicate companies with a per-page
  `localStorage` list and per-candidate / dismiss-all controls.
- `InterviewPrepPage.tsx` uses native HTML5 drag-and-drop with grip handles and
  a `localStorage` preference, and the icon set already has `edit`, `trash`,
  `note` and `refresh` action icons.

Existing tests assert `.offer-header`, `.offer-identity`,
`.offer-provenance-panel`, `details.snapshot` and several action labels. The
change keeps behavior and updates those structural assertions.

## Goals / Non-Goals

**Goals:**

- Reduce the page's vertical length and make the description, timeline and
  notes reachable without a long scroll.
- Extract the page into named sections that a later template change can order
  and size.
- Keep every existing handler, API call and confirmation flow.
- Reuse the in-repo dismissal and icon patterns; add no dependency.

**Non-Goals:**

- Reordering or sizing sections from Settings (next change).
- Changing duplicate detection to consider location.
- Changing the document, contact, note or snapshot data model.
- Height-based resizing or fixed panel heights.

## Decisions

### Extract sections, keep state in the page

Create `web/src/pages/offer/` with presentational section components:
`OfferHeader`, `OfferDescription`, `OfferLinks`, `OfferTimeline`,
`OfferStateHistory`, `OfferNotes`, `OfferContacts` and `OfferDocuments`, plus a
shared `ClampedText`. `OfferPage.tsx` stays the orchestrator: it loads the
detail, owns the editor/dialog state and passes data and callbacks down.

Lifting each section's state into the section was rejected because the handlers
are cross-cutting (a note pins to an event, a document reloads the detail,
merge changes the route). Props are more verbose but keep one source of truth
and make the later template registry a simple `id -> component` map.

The section IDs are fixed now so the template change can reuse them:
`description`, `links`, `timeline`, `state-history`, `notes`, `contacts`,
`documents`. The identity header is not a template section.

### Full-width header with badges beside the title

The header becomes a full-width panel with a title row (`h1` plus the score,
remote and staleness badges) and a secondary metadata line. The existing
Application/Offer/Location/Save form stays textual and below the metadata.
Secondary header actions (hide/unhide, merge, split) move to icon buttons after
the icon set is extended.

### Description moves under the header

Move the existing `details.snapshot` markup and state to the top, directly below
the header. It stays a `<details>` (collapsed by default) so the version
navigation, diff, edit toggle and snapshot save behavior are reused unchanged.
The `<summary>` shows `Description · N versions · last updated …` and a
one-line preview from `latest_snapshot.raw_text`. When no description exists,
the summary says so and expanding exposes the existing `Add description`
control. A button inside `<summary>` is avoided; `summary` remains a clean
toggle, and the spec's "action to add one" is satisfied by the expanded control.

### Provenance and duplicates share one collapsible panel

The right-hand provenance column and the duplicate prompt become one
`details.panel.links-duplicates` section. The summary carries `N links` and,
when candidates remain, `N possible duplicate(s)`. Inside, provenance cards
render first, then duplicate rows with source names and open/merge/dismiss icon
actions. Split mode and its fields stay inside this panel. The merge modal and
the header's merge action are unchanged.

Dismissal borrows the `CompanyPage` implementation with a per-offer key:

```
jobwatch.dismissed-offer-duplicates:<offerID>  ->  JSON number[]
```

The list is read when the offer id changes, filtered before render, and written
on dismiss/dismiss-all. No API call, no schema, no mutation. The per-offer
scope matches the existing company behavior; dismissing on offer A does not
alter offer B's list.

### A 12-column section grid

Introduce a `.section-grid` with 12 columns and span classes (`span-4`,
`span-6`, `span-8`, `span-12`, i.e. 1/3, 1/2, 2/3, full). The density layout
hardcodes: description/links full, timeline/state-history half, notes/contacts
half, documents full. At `max-width: 900px` every section spans all 12 columns
and stacks in DOM order. This is the same grid the template change will drive;
introducing it now avoids a second layout rewrite.

`grid-auto-flow: row` is kept, not `dense`, so visual order always matches the
template order; a combination such as 2/3 + 1/2 may leave a gap, which is an
accepted trade-off.

### Documents collapse, other sections stay open

Documents becomes a `<details>` with a file count in the summary and the upload
form inside. Timeline, State history, Notes and Contacts stay expanded by
default; Description and Links & duplicates start collapsed. This keeps the
page short without hiding the working surfaces.

### Icons for secondary actions

Extend `ActionIconName` with `download`, `detach`, `external`, `merge`,
`split`, `hide`, `show`, `dismiss`, `plus` and `chevron`, reusing `edit`,
`trash` and `note`. Icon buttons use the existing `.icon-button` class plus
`aria-label` and `title`; link-shaped actions use an `<a>` with the same class.
Primary actions (Save, Add event, Add note, Add contact, Upload, Merge offers)
keep text labels.

### Notes clamp by measured overflow

`ClampedText` renders a line-clamped preview (four lines via
`-webkit-line-clamp`) and measures `scrollHeight > clientHeight` after mount and
on resize with a `ResizeObserver` when available. A character-count fallback
(roughly 280 characters) covers environments without layout, including jsdom.
`Show more` / `Show less` toggles the clamp; notes that fit render no toggle.
The note editor stays outside the clamp, and edit/delete actions remain
available in both states.

## Risks / Trade-offs

- **Extraction regressions** -> move one section at a time, keeping handlers and
  markup behavior; run the existing OfferPage tests after each extraction.
- **`<details>` summary interactions** -> keep interactive controls out of
  summaries where possible and stop propagation on any button that must live
  there.
- **Duplicate dismissal is browser-local** -> same limitation as the existing
  company dismissal and other preferences; documented in the change.
- **Clamp measurement in tests** -> the character fallback keeps the toggle
  testable, and tests can also stub `scrollHeight`/`clientHeight`.
- **Icon-only discoverability** -> every icon has a tooltip and accessible name;
  destructive actions still open the existing confirmation dialog.
- **Grid gaps** -> accepted in exchange for stable DOM/template order.
- **Large diff** -> the section files are mostly moved markup; the orchestrator
  keeps the state and callbacks, so review is mechanical.

## Migration Plan

No schema, API or data change. Deploy the frontend bundle; rollback is the
previous bundle. Existing offers, notes, contacts, documents and snapshots are
untouched. No database backup is required because this change does not write to
SQLite.
