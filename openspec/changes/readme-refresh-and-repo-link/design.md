# Design

## Context

See `proposal.md` for motivation. Current state:

- `README.md` is 372 lines. It opens with a fixed "Platform Engineer / SRE in
  France" target, although role and geography are now search-profile settings.
  It duplicates `docs/USAGE.md` sections and carries release/CI/hook detail.
- The header renders `ThemeControl` inside `header-controls`; `icons.tsx`
  already provides inline SVG icons that use `currentColor`.
- `openspec/specs/web-ui-shell/spec.md` requires the header to contain the
  brand mark and right-aligned controls.

## Goals / Non-Goals

**Goals:**

- A short, generic README that points to the detailed docs.
- A visible link from the app to the source repository.

**Non-Goals:**

- A new documentation site or moving docs out of `docs/`.
- Changing the theme control or the sidebar navigation.
- Adding a runtime dependency.

## Decisions

### Keep the README to user-facing essentials

Sections: title and generic description, features, install (prebuilt binary
and build from source), quick start, commands, a short development section and
documentation links. The Status section, release-publishing instructions, CI
job detail and git-hook detail are removed; the workflow files remain the
source of truth for release and CI behavior.

### Put the repository link in the header

The link sits in `header-controls`, next to `ThemeControl`, reuses the
`icon-button` styling and the inline-SVG approach, and carries
`aria-label="View source on GitHub"`. It opens in a new tab with
`rel="noreferrer"`. The header is always visible, including when the sidebar
collapses at 900px, which a sidebar-bottom link would not guarantee.

## Risks / Trade-offs

- **Removed README detail becomes harder to find.** Mitigation: the CI and
  release behavior stays in `.github/workflows/`, and the README links to it
  and to `docs/USAGE.md`.
- **An external link in a local-only app.** Mitigation: the link is explicit,
  labelled, and opens only when clicked; the app makes no outbound request on
  its own.

## Migration Plan

Documentation and UI only. No database change, no migration, no backup step.

## Open Questions

None.
