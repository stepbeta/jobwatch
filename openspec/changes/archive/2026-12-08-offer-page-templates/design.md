# Design

## Context

See `proposal.md` - Why. The density change extracts the Offer page into named
sections (`description`, `links`, `timeline`, `state-history`, `notes`,
`contacts`, `documents`) and introduces a 12-column `.section-grid` with
`span-4/6/8/12` classes. The identity header stays fixed and is not a section.

The frontend already stores UI preferences in `localStorage` (`theme`,
`offers.columns`, `offers.perPage`, `interview.categoryOrder`,
`dismissed-duplicates:<company>`). `InterviewPrepPage` implements native HTML5
drag-and-drop with grip handles and a `localStorage` order. The only runtime
dependencies are React and React DOM.

Settings uses a `?tab=` query with a `TABS` list in `SettingsPage.tsx`.

## Goals / Non-Goals

**Goals:**

- A single Offer page template with order, width span, collapse and visibility.
- A Settings editor that is usable with mouse and keyboard.
- Safe persistence and a merge path for sections added in later releases.
- Reuse the in-repo drag-and-drop and preference patterns; no dependency.

**Non-Goals:**

- Height resizing, pixel positioning or freeform drag-resize.
- Dashboard or Company templates in v1 (the registry is extensible).
- Multiple named templates, import/export, server sync or undo/redo.
- Making the identity header configurable.

## Decisions

### Template model and registry

```ts
type SectionSpan = 4 | 6 | 8 | 12        // 1/3, 1/2, 2/3, full
type SectionID =
  | 'description' | 'links' | 'timeline' | 'state-history'
  | 'notes' | 'contacts' | 'documents'

interface SectionConfig {
  id: SectionID
  span: SectionSpan
  collapsed: boolean
  visible: boolean
}

interface OfferTemplate {
  version: 1
  sections: SectionConfig[]   // array order is render order
}

interface SectionDef {
  id: SectionID
  label: string
  defaultSpan: SectionSpan
  defaultCollapsed: boolean
  defaultVisible: boolean
}
```

The registry is an ordered `SectionDef[]`; the default template is built from
it. Defaults: description/links full and collapsed, timeline/state-history and
notes/contacts half and open, documents full and collapsed, all visible.

Only the configurable sections are in the registry. The identity header is
rendered by `OfferPage` before the template output and is never listed.

### One storage key with merge-on-read

Store under `jobwatch.offerPage.template`, matching the existing dotted keys.
`readTemplate()` validates shape, version and allowed spans; on any failure it
returns the default. `mergeTemplate(stored, registry)` then:

1. Walks the stored array in order, keeping known IDs once.
2. Normalizes each span to 4/6/8/12 and coerces flags to booleans.
3. Appends registry sections missing from the stored template with defaults.
4. Drops unknown IDs.

New sections therefore appear at the end; a future release can refine the
placement if needed. Writing is best-effort: a blocked or full storage leaves
the in-memory template active and the page usable.

A database-backed template was rejected: layout is a personal UI preference,
every other preference is local, and a schema/API change would buy nothing for
a single-user local app.

### Rendering from the template

`page-layout-templates` owns the template behavior. The change also modifies
`offer-page-layout` so its fixed description placement and density arrangement
defer to the active template; the default template preserves the previous
layout, and the 900px stack behavior is unchanged.

`OfferPage` holds `const [template, setTemplate] = useState(read...)`, maps
`template.sections.filter(s => s.visible)` to `sectionComponents[s.id]`, and
wraps each in a `div` with `section-grid` span and collapse classes. The header
renders first, outside the map. The page reads the stored template on mount; a
template saved in Settings applies on the next Offer page render without a
rebuild.

### Settings editor with preset widths

Add a `layout` entry to the Settings `TABS` list. The tab renders the section
list from the registry in template order. Each row has:

- a grip handle (drag source, `aria-hidden` on the glyph),
- the section label,
- a width `<select>` (`1/3`, `1/2`, `2/3`, `Full`),
- Collapse and Visible checkboxes,
- `Move up` and `Move down` icon buttons,
- a `Reset to default` button.

Every change writes the template immediately, matching the other local
preferences. The editor is the preview: no separate live page is embedded.
Width presets were chosen over drag-resize because they are precise, accessible
and map directly to the 12-column grid; freeform resize would add pointer
handling and rounding rules for little workflow gain.

`Reset to default` uses the existing confirmation dialog pattern, since it
discards an arrangement the user may have spent time on.

### Native drag-and-drop, with keyboard fallback

Reuse the `InterviewPrepPage` pattern: `draggable`, `onDragStart`, `onDragOver`,
`onDrop`, a grip glyph, and a drop-target class. The pure reorder function
(`moveSection(sections, from, to)`) is unit-tested. The `Move up` / `Move down`
buttons are the keyboard path and are disabled at the boundaries. Drag-and-drop
is an enhancement, not the only way to reorder.

### Responsive behavior

The Offer page grid uses the existing `@media (max-width: 900px)` breakpoint:
every section wrapper spans all 12 columns and stacks in DOM order. Collapse and
visibility are data-level states and continue to apply. The Settings editor
stacks its rows naturally on narrow screens.

### Tests

- Pure model tests: validation, default build, merge with new/unknown IDs,
  version mismatch, span normalization, storage unavailable.
- Settings editor tests: tab renders, width/visible/collapse changes persist,
  Move up/down, boundary disabled, reset.
- Offer page tests: order, hidden section absent, span class, collapsed state,
  default when no stored template, fixed header first.
- CSS assertion for the 900px rule, matching the existing style checks.

## Risks / Trade-offs

- **Stored layout drifts from the registry** -> merge-on-read, unknown IDs
  dropped, new sections appended, malformed data falls back to defaults.
- **User hides a section and forgets it** -> the editor always lists every
  section with a Visible checkbox; Reset is one action away.
- **Grid gaps with mixed spans** -> accepted; `grid-auto-flow: row` keeps
  template order instead of visually reordering sections.
- **Drag-and-drop in jsdom** -> reorder logic is a pure function and the
  keyboard buttons cover the behavior; DnD gets a smoke test only.
- **Browser-local preference** -> same limitation as theme and table
  preferences; changing origin or clearing storage resets the template.
- **Fixed header may surprise** -> documented in the editor copy ("The header
  stays fixed") so the absence from the list is intentional.

## Migration Plan

No schema, API or data change. Deploy the frontend bundle; rollback is the
previous bundle. An old bundle ignores the new storage key; a new bundle with no
key uses defaults. No database backup is required because this change does not
write to SQLite.
