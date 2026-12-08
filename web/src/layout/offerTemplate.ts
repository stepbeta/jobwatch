// Offer page layout templates: the ordered section registry, the persisted
// template model and the merge that reconciles a stored template with the
// sections the current bundle knows about.
//
// The identity header is not part of the registry: it always renders first and
// is never configurable.

export const OFFER_TEMPLATE_KEY = 'jobwatch.offerPage.template'
export const OFFER_TEMPLATE_VERSION = 1

export type SectionSpan = 4 | 6 | 8 | 12
export const SECTION_SPANS: SectionSpan[] = [4, 6, 8, 12]

export const SPAN_LABELS: Record<SectionSpan, string> = {
  4: '1/3',
  6: '1/2',
  8: '2/3',
  12: 'Full',
}

export type SectionID =
  | 'description'
  | 'links'
  | 'timeline'
  | 'state-history'
  | 'notes'
  | 'contacts'
  | 'documents'

export interface SectionConfig {
  id: SectionID
  span: SectionSpan
  collapsed: boolean
  visible: boolean
}

export interface OfferTemplate {
  version: 1
  sections: SectionConfig[]
}

export interface SectionDef {
  id: SectionID
  label: string
  defaultSpan: SectionSpan
  defaultCollapsed: boolean
  defaultVisible: boolean
}

// Registry order is the default render order. The settings editor lists this
// same array, so a section without content on the current offer is still
// configurable.
export const OFFER_SECTION_REGISTRY: SectionDef[] = [
  {
    id: 'description',
    label: 'Description',
    defaultSpan: 12,
    defaultCollapsed: true,
    defaultVisible: true,
  },
  {
    id: 'links',
    label: 'Links & duplicates',
    defaultSpan: 12,
    defaultCollapsed: true,
    defaultVisible: true,
  },
  {
    id: 'timeline',
    label: 'Timeline',
    defaultSpan: 6,
    defaultCollapsed: false,
    defaultVisible: true,
  },
  {
    id: 'state-history',
    label: 'State history',
    defaultSpan: 6,
    defaultCollapsed: false,
    defaultVisible: true,
  },
  {
    id: 'notes',
    label: 'Notes',
    defaultSpan: 6,
    defaultCollapsed: false,
    defaultVisible: true,
  },
  {
    id: 'contacts',
    label: 'Contacts',
    defaultSpan: 6,
    defaultCollapsed: false,
    defaultVisible: true,
  },
  {
    id: 'documents',
    label: 'Documents',
    defaultSpan: 12,
    defaultCollapsed: true,
    defaultVisible: true,
  },
]

const SECTION_IDS = new Set<string>(OFFER_SECTION_REGISTRY.map((def) => def.id))

export function isSectionID(value: unknown): value is SectionID {
  return typeof value === 'string' && SECTION_IDS.has(value)
}

export function isSectionSpan(value: unknown): value is SectionSpan {
  return value === 4 || value === 6 || value === 8 || value === 12
}

// normalizeSpan maps an out-of-range stored number to the closest allowed
// span, so a hand-edited or legacy value still renders sensibly.
export function normalizeSpan(value: unknown, fallback: SectionSpan): SectionSpan {
  if (isSectionSpan(value)) return value
  if (typeof value !== 'number' || !Number.isFinite(value)) return fallback
  if (value <= 4) return 4
  if (value <= 6) return 6
  if (value <= 8) return 8
  return 12
}

export function defaultOfferTemplate(registry: SectionDef[] = OFFER_SECTION_REGISTRY): OfferTemplate {
  return {
    version: OFFER_TEMPLATE_VERSION,
    sections: registry.map((def) => ({
      id: def.id,
      span: def.defaultSpan,
      collapsed: def.defaultCollapsed,
      visible: def.defaultVisible,
    })),
  }
}

// parseOfferTemplate validates a value read from storage. It returns null when
// the shape, the version or any span is invalid; callers then use defaults.
// Unknown section ids are accepted here so mergeOfferTemplate can drop them.
export function parseOfferTemplate(raw: unknown): OfferTemplate | null {
  if (raw === null || typeof raw !== 'object') return null
  const candidate = raw as Partial<OfferTemplate>
  if (candidate.version !== OFFER_TEMPLATE_VERSION) return null
  if (!Array.isArray(candidate.sections)) return null
  const sections: SectionConfig[] = []
  for (const entry of candidate.sections) {
    if (entry === null || typeof entry !== 'object') return null
    const config = entry as unknown as Record<string, unknown>
    const id = config.id
    if (typeof id !== 'string' || id === '') return null
    if (!isSectionSpan(config.span)) return null
    if (typeof config.collapsed !== 'boolean' || typeof config.visible !== 'boolean') return null
    sections.push({
      id: id as SectionID,
      span: config.span,
      collapsed: config.collapsed,
      visible: config.visible,
    })
  }
  return { version: OFFER_TEMPLATE_VERSION, sections }
}

// mergeOfferTemplate reconciles a stored template with the registry: known
// sections keep their settings once, unknown ids are dropped, missing sections
// are appended with defaults, and spans/flags are normalized.
export function mergeOfferTemplate(
  stored: OfferTemplate | null,
  registry: SectionDef[] = OFFER_SECTION_REGISTRY,
): OfferTemplate {
  const byID = new Map(registry.map((def) => [def.id, def]))
  const merged: SectionConfig[] = []
  const seen = new Set<SectionID>()

  for (const config of stored?.sections ?? []) {
    const def = byID.get(config.id)
    if (!def || seen.has(config.id)) continue
    seen.add(config.id)
    merged.push({
      id: config.id,
      span: normalizeSpan(config.span, def.defaultSpan),
      collapsed:
        typeof config.collapsed === 'boolean' ? config.collapsed : def.defaultCollapsed,
      visible: typeof config.visible === 'boolean' ? config.visible : def.defaultVisible,
    })
  }

  for (const def of registry) {
    if (seen.has(def.id)) continue
    merged.push({
      id: def.id,
      span: def.defaultSpan,
      collapsed: def.defaultCollapsed,
      visible: def.defaultVisible,
    })
  }

  return { version: OFFER_TEMPLATE_VERSION, sections: merged }
}

// readOfferTemplate returns the merged stored template, or defaults when the
// value is missing, malformed or localStorage is unavailable.
export function readOfferTemplate(): OfferTemplate {
  try {
    const raw = window.localStorage.getItem(OFFER_TEMPLATE_KEY)
    if (raw === null) return defaultOfferTemplate()
    const parsed = parseOfferTemplate(JSON.parse(raw))
    if (parsed === null) return defaultOfferTemplate()
    return mergeOfferTemplate(parsed)
  } catch {
    return defaultOfferTemplate()
  }
}

// Writing is best-effort: a blocked or full storage leaves the in-memory
// template active and the page usable.
export function writeOfferTemplate(
  template: OfferTemplate,
  storage: Storage | undefined = safeStorage(),
): void {
  try {
    storage?.setItem(OFFER_TEMPLATE_KEY, JSON.stringify(template))
  } catch {
    // localStorage may be unavailable; the current tab keeps the selection.
  }
}

function safeStorage(): Storage | undefined {
  try {
    return window.localStorage
  } catch {
    return undefined
  }
}

// moveSection returns a new array with one item moved to another index. Invalid
// indexes and no-op moves return the input unchanged.
export function moveSection<T>(sections: T[], from: number, to: number): T[] {
  if (
    from === to ||
    from < 0 ||
    to < 0 ||
    from >= sections.length ||
    to >= sections.length
  ) {
    return sections
  }
  const next = sections.slice()
  const [moved] = next.splice(from, 1)
  next.splice(to, 0, moved)
  return next
}
