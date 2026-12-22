import { describe, expect, it } from 'vitest'
import styles from '../../styles.css?raw'

// Every state keeps a colour of its own in both themes. `saved` stays defined
// even though the spine has no Saved stage to paint.
const KINDS = [
  'none',
  'saved',
  'applied',
  'interview',
  'offer',
  'accepted',
  'turned_down',
  'negative',
] as const

// The story paints a stage, a sink or the waiting tail with these tokens.
const STORY_KINDS = [
  'applied',
  'interview',
  'offer',
  'accepted',
  'turned_down',
  'negative',
  'none',
] as const

const THEME_BLOCKS = [
  ':root {',
  ":root[data-theme='dark'] {",
  ':root:not([data-theme=\'light\']) {',
] as const

function block(selector: string): string {
  const start = styles.indexOf(selector)
  if (start < 0) throw new Error(`missing stylesheet block ${selector}`)
  const open = styles.indexOf('{', start)
  const close = styles.indexOf('}', open)
  return styles.slice(open + 1, close)
}

function colorMap(css: string): Map<string, string> {
  const out = new Map<string, string>()
  for (const match of css.matchAll(/--journey-([a-z_]+):\s*(#[0-9a-fA-F]{6})\s*;/g)) {
    out.set(match[1], match[2].toLowerCase())
  }
  return out
}

describe('journey state colours', () => {
  it('defines one distinct colour per state in both themes', () => {
    for (const selector of THEME_BLOCKS) {
      const colors = colorMap(block(selector))
      expect([...colors.keys()].sort()).toEqual([...KINDS].sort())
      expect(new Set(colors.values()).size).toBe(KINDS.length)
    }
  })

  it('paints every story ribbon with the variable of the stage it enters', () => {
    for (const kind of STORY_KINDS) {
      expect(styles).toMatch(
        new RegExp(
          `\\.journey-ribbon\\.kind-${kind} \\{[^}]*stroke:\\s*var\\(--journey-${kind}\\)`,
        ),
      )
      // The counts printed on the gates and the outcome bands take the same
      // variables, so the picture reads without hover or focus.
      expect(styles).toMatch(
        new RegExp(
          `\\.kind-${kind} \\.journey-legend-count[^{]*\\{[^}]*fill:\\s*var\\(--journey-${kind}\\)`,
        ),
      )
    }
    // A stage nobody drew is never painted: the spine has no Saved band.
    expect(styles).not.toContain('.kind-saved')
  })

  it('gives the ghosted sink a texture as well as the colour', () => {
    expect(styles).toMatch(/\.journey-ribbon\.journey-outcome-ghosted \{[^}]*stroke-dasharray:/)
  })

  it('lets the panel scroll instead of shrinking a large cohort', () => {
    const scroll = block('.journey-story-scroll {')
    expect(scroll).toContain('overflow: auto')
    expect(scroll).toContain('max-height')
  })

  it('leaves Inbound outside the state palette', () => {
    // There is no inbound colour or band: a contact-first application enters
    // through the cohort node in the applied colour.
    expect(styles).not.toContain('--journey-inbound')
    expect(styles).not.toContain('.kind-inbound')
  })
})
