import { describe, expect, it } from 'vitest'
import styles from '../../styles.css?raw'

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

  it('maps each state kind to its own property in nodes, edges and bars', () => {
    for (const kind of KINDS) {
      expect(styles).toMatch(
        new RegExp(`\\.kind-${kind} circle \\{[^}]*stroke:\\s*var\\(--journey-${kind}\\)`),
      )
      expect(styles).toMatch(
        new RegExp(
          `\\.kind-${kind} \\.journey-node-count[^{]*\\{[^}]*fill:\\s*var\\(--journey-${kind}\\)`,
        ),
      )
      expect(styles).toMatch(
        new RegExp(`\\.journey-edge\\.kind-${kind} \\{[^}]*stroke:\\s*var\\(--journey-${kind}\\)`),
      )
    }
    // There is deliberately no None bar; every other state paints its fill.
    for (const kind of KINDS.filter((kind) => kind !== 'none')) {
      expect(styles).toMatch(
        new RegExp(
          `\\.journey-bar\\.kind-${kind} \\.journey-bar-fill \\{[^}]*background:\\s*var\\(--journey-${kind}\\)`,
        ),
      )
    }
  })

  it('leaves Inbound outside the state palette', () => {
    const inbound = block('.kind-inbound circle {')
    expect(inbound).not.toContain('--journey-')
    expect(inbound).toContain('stroke-dasharray')
  })
})
