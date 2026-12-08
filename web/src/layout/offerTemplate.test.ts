import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  OFFER_SECTION_REGISTRY,
  OFFER_TEMPLATE_KEY,
  defaultOfferTemplate,
  mergeOfferTemplate,
  moveSection,
  normalizeSpan,
  parseOfferTemplate,
  readOfferTemplate,
  writeOfferTemplate,
  type OfferTemplate,
  type SectionConfig,
  type SectionDef,
  type SectionSpan,
} from './offerTemplate'

function config(overrides: Partial<SectionConfig> & Pick<SectionConfig, 'id'>): SectionConfig {
  return { span: 12, collapsed: false, visible: true, ...overrides }
}

describe('defaultOfferTemplate', () => {
  it('follows the registry order and defaults', () => {
    const template = defaultOfferTemplate()
    expect(template.version).toBe(1)
    expect(template.sections.map((s) => s.id)).toEqual([
      'description',
      'links',
      'timeline',
      'state-history',
      'notes',
      'contacts',
      'documents',
    ])
    const byID = new Map(template.sections.map((s) => [s.id, s]))
    expect(byID.get('description')).toMatchObject({ span: 12, collapsed: true, visible: true })
    expect(byID.get('timeline')).toMatchObject({ span: 6, collapsed: false, visible: true })
    expect(byID.get('documents')).toMatchObject({ span: 12, collapsed: true, visible: true })
  })

  it('can build from a subset registry', () => {
    const registry: SectionDef[] = [
      { id: 'notes', label: 'Notes', defaultSpan: 8, defaultCollapsed: false, defaultVisible: true },
    ]
    expect(defaultOfferTemplate(registry).sections).toEqual([
      { id: 'notes', span: 8, collapsed: false, visible: true },
    ])
  })
})

describe('parseOfferTemplate', () => {
  it('accepts a valid template including unknown ids', () => {
    const raw = {
      version: 1,
      sections: [config({ id: 'notes' }), config({ id: 'removed-section' as never })],
    }
    expect(parseOfferTemplate(raw)).toEqual(raw)
  })

  it.each([
    ['a future version', { version: 2, sections: [] }],
    ['a missing sections array', { version: 1 }],
    ['a non-object entry', { version: 1, sections: ['nope'] }],
    ['an invalid span', { version: 1, sections: [{ ...config({ id: 'notes' }), span: 5 }] }],
    [
      'non-boolean flags',
      { version: 1, sections: [{ ...config({ id: 'notes' }), visible: 'yes' }] },
    ],
    ['an empty id', { version: 1, sections: [config({ id: '' as never })] }],
    ['null', null],
  ])('rejects %s', (_label, raw) => {
    expect(parseOfferTemplate(raw)).toBeNull()
  })
})

describe('mergeOfferTemplate', () => {
  it('keeps stored order and settings', () => {
    const stored: OfferTemplate = {
      version: 1,
      sections: [
        config({ id: 'notes', span: 4, collapsed: true }),
        config({ id: 'timeline', span: 8, visible: false }),
      ],
    }
    const merged = mergeOfferTemplate(stored)
    expect(merged.sections.slice(0, 2)).toEqual([
      { id: 'notes', span: 4, collapsed: true, visible: true },
      { id: 'timeline', span: 8, collapsed: false, visible: false },
    ])
  })

  it('appends registry sections missing from the stored template', () => {
    const stored: OfferTemplate = {
      version: 1,
      sections: [config({ id: 'notes' })],
    }
    const merged = mergeOfferTemplate(stored)
    expect(merged.sections.map((s) => s.id)).toEqual([
      'notes',
      'description',
      'links',
      'timeline',
      'state-history',
      'contacts',
      'documents',
    ])
    expect(merged.sections.find((s) => s.id === 'contacts')).toMatchObject({
      span: 6,
      collapsed: false,
      visible: true,
    })
  })

  it('drops unknown ids and duplicate ids', () => {
    const stored: OfferTemplate = {
      version: 1,
      sections: [
        config({ id: 'notes' }),
        config({ id: 'gone' as never }),
        config({ id: 'notes', span: 4 }),
      ],
    }
    const merged = mergeOfferTemplate(stored)
    expect(merged.sections.filter((s) => s.id === 'notes')).toHaveLength(1)
    expect(merged.sections.some((s) => (s.id as string) === 'gone')).toBe(false)
  })

  it('normalizes out-of-range spans and restores missing flags', () => {
    const stored: OfferTemplate = {
      version: 1,
      sections: [
        {
          id: 'notes',
          span: 5 as SectionSpan,
          collapsed: undefined as unknown as boolean,
          visible: undefined as unknown as boolean,
        },
      ],
    }
    const merged = mergeOfferTemplate(stored)
    expect(merged.sections[0]).toMatchObject({ id: 'notes', span: 6, collapsed: false, visible: true })
  })

  it('returns defaults for a null template', () => {
    expect(mergeOfferTemplate(null)).toEqual(defaultOfferTemplate())
  })
})

describe('normalizeSpan', () => {
  it.each([
    [2, 4],
    [4, 4],
    [5, 6],
    [6, 6],
    [7, 8],
    [8, 8],
    [10, 12],
    [12, 12],
  ])('maps %i to %i', (value, expected) => {
    expect(normalizeSpan(value, 12)).toBe(expected)
  })

  it('keeps the fallback for non-numeric values', () => {
    expect(normalizeSpan('wide', 6)).toBe(6)
    expect(normalizeSpan(Number.NaN, 8)).toBe(8)
  })
})

describe('offer template storage', () => {
  beforeEach(() => {
    window.localStorage.clear()
  })

  it('persists a template and reloads it merged', () => {
    const template: OfferTemplate = {
      version: 1,
      sections: [
        config({ id: 'notes', span: 4 }),
        config({ id: 'timeline', span: 8 }),
      ],
    }
    writeOfferTemplate(template)
    expect(JSON.parse(window.localStorage.getItem(OFFER_TEMPLATE_KEY) ?? 'null')).toEqual(template)
    expect(readOfferTemplate().sections.slice(0, 2)).toEqual([
      { id: 'notes', span: 4, collapsed: false, visible: true },
      { id: 'timeline', span: 8, collapsed: false, visible: true },
    ])
    expect(readOfferTemplate().sections).toHaveLength(OFFER_SECTION_REGISTRY.length)
  })

  it('falls back to defaults for malformed JSON', () => {
    window.localStorage.setItem(OFFER_TEMPLATE_KEY, '{not json')
    expect(readOfferTemplate()).toEqual(defaultOfferTemplate())
  })

  it('falls back to defaults for a wrong version', () => {
    window.localStorage.setItem(
      OFFER_TEMPLATE_KEY,
      JSON.stringify({ version: 99, sections: [] }),
    )
    expect(readOfferTemplate()).toEqual(defaultOfferTemplate())
  })

  it('falls back to defaults when storage reads are unavailable', () => {
    const spy = vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('blocked')
    })
    expect(readOfferTemplate()).toEqual(defaultOfferTemplate())
    spy.mockRestore()
  })

  it('swallows storage write failures', () => {
    const spy = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('blocked')
    })
    expect(() => writeOfferTemplate(defaultOfferTemplate())).not.toThrow()
    spy.mockRestore()
  })
})

describe('moveSection', () => {
  it('moves an item down and up', () => {
    expect(moveSection(['a', 'b', 'c'], 0, 2)).toEqual(['b', 'c', 'a'])
    expect(moveSection(['a', 'b', 'c'], 2, 0)).toEqual(['c', 'a', 'b'])
  })

  it('returns the input for boundary and no-op moves', () => {
    const sections = ['a', 'b', 'c']
    expect(moveSection(sections, 0, 0)).toBe(sections)
    expect(moveSection(sections, -1, 1)).toBe(sections)
    expect(moveSection(sections, 0, 3)).toBe(sections)
    expect(moveSection(sections, 3, 0)).toBe(sections)
  })
})
