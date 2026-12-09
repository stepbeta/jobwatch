import { Fragment, useEffect, useState, type DragEvent, type FormEvent } from 'react'
import { api, errorMessage } from '../api'
import { APP_STATES, appLabel, BUCKET_LABELS, remoteLabel } from '../format'
import { ConfirmDialog, type ConfirmRequest } from '../components/ConfirmDialog'
import { ActionIcon } from '../components/icons'
import { currentRouteQuery, replaceRouteQuery } from '../router'
import {
  OFFER_SECTION_REGISTRY,
  SECTION_SPANS,
  SPAN_LABELS,
  defaultOfferTemplate,
  moveSection,
  readOfferTemplate,
  writeOfferTemplate,
  type OfferTemplate,
  type SectionID,
  type SectionSpan,
} from '../layout/offerTemplate'
import type {
  ApplicationAgeRule,
  ApplicationAgeRuleInput,
  BucketScale,
  PlaceKind,
  PlaceNode,
  RemotePolicy,
  SearchProfile,
  SearchProfileInput,
  TermAffinity,
  TermBucket,
} from '../types'

const THREE_BUCKETS: TermBucket[] = ['positive', 'neutral', 'negative']
const FIVE_BUCKETS: TermBucket[] = [
  'strong_positive',
  'mild_positive',
  'neutral',
  'mild_negative',
  'strong_negative',
]
const REMOTE_POLICIES_UI: RemotePolicy[] = ['remote', 'hybrid', 'onsite', 'unknown']

type TabID =
  | 'profile'
  | 'title'
  | 'places'
  | 'remote'
  | 'tracking'
  | 'layout'

const TABS: { id: TabID; label: string }[] = [
  { id: 'profile', label: 'Profile' },
  { id: 'title', label: 'Title terms' },
  { id: 'places', label: 'Places' },
  { id: 'remote', label: 'Remote' },
  { id: 'tracking', label: 'Tracking' },
  { id: 'layout', label: 'Layout' },
]

const TAB_IDS = TABS.map((tab) => tab.id)

// The old term tabs are gone; a bookmarked URL opens the Places editor.
const LEGACY_TABS: Record<string, TabID> = { location: 'places', description: 'places' }

function readTab(): TabID {
  const raw = currentRouteQuery().get('tab') ?? ''
  const mapped = LEGACY_TABS[raw] ?? (raw as TabID)
  return TAB_IDS.includes(mapped) ? mapped : 'profile'
}

function writeTab(tab: TabID): void {
  const params = new URLSearchParams()
  params.set('tab', tab)
  replaceRouteQuery(params)
}

// tabForServerError maps the API's validation message to the tab that owns
// the offending field, so the error is never hidden behind another tab.
function tabForServerError(message: string): TabID | null {
  if (/title term/i.test(message)) return 'title'
  if (/place|kind/i.test(message)) return 'places'
  if (/remote/i.test(message)) return 'remote'
  if (/age|threshold|clock|tracking/i.test(message)) return 'tracking'
  if (/profile name|\bname\b/i.test(message)) return 'profile'
  return null
}

// profileBuckets is the bucket list offered for a scale. The editor uses
// the profile's buckets; the stored weight stays authoritative.
export function profileBuckets(scale: BucketScale): TermBucket[] {
  return scale === 'three' ? THREE_BUCKETS : FIVE_BUCKETS
}

// mapBucket converts a bucket when the user switches scale. Positive and
// negative collapse into the three-bucket values and expand to the mild
// variants on the way back.
export function mapBucket(bucket: TermBucket, to: BucketScale): TermBucket {
  if (to === 'five') {
    if (bucket === 'positive') return 'mild_positive'
    if (bucket === 'negative') return 'mild_negative'
    return bucket
  }
  if (bucket === 'strong_positive' || bucket === 'mild_positive') return 'positive'
  if (bucket === 'strong_negative' || bucket === 'mild_negative') return 'negative'
  return bucket
}

// bucketWeight is the default numeric weight of a bucket. The editor uses
// the title scale; the legacy location/description scale is retained for
// mapping old input, not for scoring.
export function bucketWeight(affinity: TermAffinity, bucket: TermBucket): number {
  const title = affinity === 'title'
  switch (bucket) {
    case 'strong_positive':
      return title ? 60 : 35
    case 'mild_positive':
      return title ? 25 : 20
    case 'positive':
      return title ? 60 : 35
    case 'neutral':
      return 0
    case 'mild_negative':
      return -20
    case 'strong_negative':
      return title ? -120 : -35
    case 'negative':
      return title ? -120 : -35
  }
}

interface EditableTerm {
  key: number
  affinity: TermAffinity
  bucket: TermBucket
  term: string
  weight: number
}

let termSeq = 0

function editableTerms(p: SearchProfile): EditableTerm[] {
  return p.terms.map((t) => ({
    key: ++termSeq,
    affinity: t.affinity,
    bucket: t.bucket,
    term: t.term,
    weight: t.weight,
  }))
}

function remoteMap(p: SearchProfile): Record<RemotePolicy, boolean> {
  const out: Record<RemotePolicy, boolean> = {
    remote: false,
    hybrid: false,
    onsite: false,
    unknown: false,
  }
  for (const r of p.remote) out[r.policy] = r.accepted
  return out
}

function placeKey(placeID: number): string {
  return String(placeID)
}

export function childKinds(parent: PlaceNode['kind']): PlaceKind[] {
  switch (parent) {
    case 'globe':
      return ['region', 'timezone']
    case 'region':
      return ['region', 'country', 'timezone']
    case 'country':
      return ['city']
    default:
      return []
  }
}

function placeValuesFromProfile(p: SearchProfile): Record<string, number> {
  const out: Record<string, number> = {}
  for (const value of p.places ?? []) out[placeKey(value.place_id)] = value.value
  return out
}

interface FlatPlace {
  node: PlaceNode
  depth: number
  parent: PlaceNode | null
}

const COLLAPSED_PLACES_KEY = 'jobwatch.places.collapsed'

function readCollapsedPlaces(): Set<number> {
  try {
    const raw = window.localStorage.getItem(COLLAPSED_PLACES_KEY)
    const ids = raw ? (JSON.parse(raw) as unknown) : []
    return new Set(Array.isArray(ids) ? ids.filter((id): id is number => typeof id === 'number') : [])
  } catch {
    return new Set()
  }
}

function writeCollapsedPlaces(ids: Set<number>): void {
  try {
    window.localStorage.setItem(COLLAPSED_PLACES_KEY, JSON.stringify([...ids]))
  } catch {
    // Storage can be unavailable; collapsing still works for this visit.
  }
}

function flattenPlaces(roots: PlaceNode[]): FlatPlace[] {
  const out: FlatPlace[] = []
  const walk = (nodes: PlaceNode[], depth: number, parent: PlaceNode | null) => {
    for (const node of nodes) {
      out.push({ node, depth, parent })
      walk(node.children, depth + 1, node)
    }
  }
  walk(roots, 0, null)
  return out
}

function visiblePlaces(roots: PlaceNode[], collapsed: Set<number>): FlatPlace[] {
  const out: FlatPlace[] = []
  const walk = (nodes: PlaceNode[], depth: number, parent: PlaceNode | null) => {
    for (const node of nodes) {
      out.push({ node, depth, parent })
      if (!collapsed.has(node.id)) walk(node.children, depth + 1, node)
    }
  }
  walk(roots, 0, null)
  return out
}

export function SettingsPage({
  onNotice,
}: {
  onNotice: (kind: 'info' | 'success' | 'error', text: string) => void
}) {
  const [profile, setProfile] = useState<SearchProfile | null>(null)
  const [name, setName] = useState('')
  const [titleLabel, setTitleLabel] = useState('')
  const [locationLabel, setLocationLabel] = useState('')
  const [scale, setScale] = useState<BucketScale>('five')
  const [terms, setTerms] = useState<EditableTerm[]>([])
  const [places, setPlaces] = useState<PlaceNode[]>([])
  const [placeValues, setPlaceValues] = useState<Record<string, number>>({})
  const [newPlaceParentID, setNewPlaceParentID] = useState(0)
  const [newPlaceKind, setNewPlaceKind] = useState<PlaceKind>('city')
  const [newPlaceName, setNewPlaceName] = useState('')
  const [renamingID, setRenamingID] = useState<number | null>(null)
  const [renameDraft, setRenameDraft] = useState('')
  const [aliasPlaceID, setAliasPlaceID] = useState<number | null>(null)
  const [aliasDraft, setAliasDraft] = useState('')
  const [collapsedPlaces, setCollapsedPlaces] = useState<Set<number>>(readCollapsedPlaces)
  const [remote, setRemote] = useState<Record<RemotePolicy, boolean>>({
    remote: true,
    hybrid: false,
    onsite: false,
    unknown: true,
  })
  const [rules, setRules] = useState<ApplicationAgeRule[] | null>(null)
  const [error, setError] = useState('')
  const [tabErrors, setTabErrors] = useState<Partial<Record<TabID, string>>>({})
  const [activeTab, setActiveTab] = useState<TabID>(readTab)
  const [saving, setSaving] = useState(false)
  const [savingRules, setSavingRules] = useState(false)
  const [template, setTemplate] = useState<OfferTemplate>(readOfferTemplate)
  const [confirm, setConfirm] = useState<ConfirmRequest | null>(null)
  const [dragIndex, setDragIndex] = useState<number | null>(null)
  const [dropIndex, setDropIndex] = useState<number | null>(null)

  useEffect(() => {
    writeTab(activeTab)
  }, [activeTab])

  useEffect(() => {
    let cancelled = false
    api
      .listSearchProfiles()
      .then((r) => {
        if (cancelled) return
        const def = r.profiles.find((p) => p.is_default) ?? r.profiles[0]
        if (!def) {
          setError('No search profile exists. Run the database migration first.')
          return
        }
        setProfile(def)
        setName(def.name)
        setTitleLabel(def.title_label)
        setLocationLabel(def.location_label)
        setScale(def.bucket_scale)
        setTerms(editableTerms(def))
        setPlaceValues(placeValuesFromProfile(def))
        setRemote(remoteMap(def))
      })
      .catch((e) => {
        if (!cancelled) setError(errorMessage(e))
      })
    return () => {
      cancelled = true
    }
  }, [])

  useEffect(() => {
    let cancelled = false
    api
      .listPlaces()
      .then((r) => {
        if (!cancelled) setPlaces(r.places)
      })
      .catch((e) => {
        if (!cancelled) setError(errorMessage(e))
      })
    return () => {
      cancelled = true
    }
  }, [])

  useEffect(() => {
    let cancelled = false
    api
      .getApplicationAgeRules()
      .then((r) => {
        if (!cancelled) setRules(r.rules)
      })
      .catch((e) => {
        if (!cancelled) setError(errorMessage(e))
      })
    return () => {
      cancelled = true
    }
  }, [])

  function setRule(state: ApplicationAgeRule['state'], patch: Partial<ApplicationAgeRule>) {
    setRules((list) =>
      list === null ? list : list.map((r) => (r.state === state ? { ...r, ...patch } : r)),
    )
  }

  function ruleProblem(list: ApplicationAgeRule[]): string | null {
    for (const rule of list) {
      if (
        !Number.isInteger(rule.warn_after_days) ||
        !Number.isInteger(rule.stale_after_days) ||
        rule.warn_after_days < 0 ||
        rule.stale_after_days < 0
      ) {
        return `Thresholds for ${appLabel(rule.state)} must be whole days, zero or more.`
      }
      if (rule.stale_after_days > 0 && rule.warn_after_days > rule.stale_after_days) {
        return `The warning threshold for ${appLabel(rule.state)} cannot exceed its stale threshold.`
      }
    }
    return null
  }

  async function saveRules() {
    if (!rules) return
    const problem = ruleProblem(rules)
    if (problem) {
      setTabErrors({ tracking: problem })
      setActiveTab('tracking')
      return
    }
    setTabErrors({})
    const input: ApplicationAgeRuleInput[] = rules.map((r) => ({
      state: r.state,
      clock: r.clock,
      warn_after_days: r.warn_after_days,
      stale_after_days: r.stale_after_days,
    }))
    setSavingRules(true)
    try {
      const r = await api.updateApplicationAgeRules(input)
      setRules(r.rules)
      onNotice('success', 'Tracking rules saved.')
    } catch (err) {
      const text = errorMessage(err)
      setTabErrors({ tracking: text })
      setActiveTab('tracking')
      onNotice('error', text)
    } finally {
      setSavingRules(false)
    }
  }

  function changeScale(next: BucketScale) {
    setScale(next)
    setTerms((list) => list.map((t) => ({ ...t, bucket: mapBucket(t.bucket, next) })))
  }

  function setTerm(key: number, patch: Partial<EditableTerm>) {
    setTerms((list) => list.map((t) => (t.key === key ? { ...t, ...patch } : t)))
  }

  function changeBucket(term: EditableTerm, bucket: TermBucket) {
    setTerm(term.key, { bucket, weight: bucketWeight(term.affinity, bucket) })
  }

  function addTerm(affinity: TermAffinity) {
    const bucket = affinity === 'title' ? 'strong_positive' : 'mild_positive'
    setTerms((list) => [
      ...list,
      { key: ++termSeq, affinity, bucket, term: '', weight: bucketWeight(affinity, bucket) },
    ])
  }

  function removeTerm(key: number) {
    setTerms((list) => list.filter((t) => t.key !== key))
  }

  function applyTemplate(next: OfferTemplate) {
    writeOfferTemplate(next)
    setTemplate(next)
  }

  function patchSection(id: SectionID, patch: Partial<OfferTemplate['sections'][number]>) {
    applyTemplate({
      ...template,
      sections: template.sections.map((section) =>
        section.id === id ? { ...section, ...patch } : section,
      ),
    })
  }

  function reorderSection(from: number, to: number) {
    const sections = moveSection(template.sections, from, to)
    if (sections === template.sections) return
    applyTemplate({ ...template, sections })
  }

  function resetTemplate() {
    setConfirm({
      title: 'Reset Offer page layout',
      message:
        'Restore the default section order, widths, collapse and visibility? Your current arrangement is discarded.',
      confirmLabel: 'Reset to default',
      danger: false,
      onConfirm: async () => {
        const next = defaultOfferTemplate()
        applyTemplate(next)
      },
    })
  }

  function startSectionDrag(
    e: DragEvent<HTMLElement>,
    index: number,
  ) {
    setDragIndex(index)
    e.dataTransfer?.setData('text/plain', String(index))
    if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move'
  }

  function dragOverSection(e: DragEvent<HTMLElement>, index: number) {
    if (dragIndex === null) return
    e.preventDefault()
    if (e.dataTransfer) e.dataTransfer.dropEffect = 'move'
    setDropIndex(index)
  }

  function dropOnSection(e: DragEvent<HTMLElement>, index: number) {
    e.preventDefault()
    if (dragIndex !== null) reorderSection(dragIndex, index)
    setDragIndex(null)
    setDropIndex(null)
  }

  function endSectionDrag() {
    setDragIndex(null)
    setDropIndex(null)
  }

  async function save(e: FormEvent) {
    e.preventDefault()
    if (activeTab === 'layout') return
    if (activeTab === 'tracking') {
      await saveRules()
      return
    }
    if (!profile) return
    const problems: { tab: TabID; message: string }[] = []
    if (name.trim() === '') {
      problems.push({ tab: 'profile', message: 'Profile name is required.' })
    }
    if (terms.some((t) => t.affinity === 'title' && t.term.trim() === '')) {
      problems.push({
        tab: 'title',
        message: 'Every term needs a value; remove empty rows or fill them in.',
      })
    }
    if (problems.length > 0) {
      const next: Partial<Record<TabID, string>> = {}
      for (const problem of problems) {
        if (!next[problem.tab]) next[problem.tab] = problem.message
      }
      setTabErrors(next)
      setActiveTab(problems[0].tab)
      return
    }
    setTabErrors({})
    const input: SearchProfileInput = {
      name: name.trim(),
      title_label: titleLabel.trim(),
      location_label: locationLabel.trim(),
      bucket_scale: scale,
      terms: terms.map((t) => ({
        affinity: t.affinity,
        bucket: t.bucket,
        term: t.term.trim(),
        weight: t.weight,
      })),
      places: Object.entries(placeValues).map(([id, value]) => ({
        place_id: Number(id),
        value,
      })),
      remote: REMOTE_POLICIES_UI.map((policy) => ({ policy, accepted: remote[policy] })),
    }
    setSaving(true)
    try {
      const r = await api.replaceSearchProfile(profile.id, input)
      setProfile(r.profile)
      setName(r.profile.name)
      setTerms(editableTerms(r.profile))
      setPlaceValues(placeValuesFromProfile(r.profile))
      setRemote(remoteMap(r.profile))
      setTabErrors({})
      onNotice('success', 'Search profile saved. Offer affinities update on the next view.')
    } catch (err) {
      const text = errorMessage(err)
      const tab = tabForServerError(text) ?? activeTab
      setTabErrors({ [tab]: text })
      setActiveTab(tab)
      onNotice('error', text)
    } finally {
      setSaving(false)
    }
  }

  if (!profile && !error) {
    return (
      <div className="page">
        <p className="muted" aria-busy="true">
          Loading search profile…
        </p>
      </div>
    )
  }

  const buckets = profileBuckets(scale)
  const flatPlaces = flattenPlaces(places)
  const renderedPlaces = visiblePlaces(places, collapsedPlaces)
  const placeParents = new Map<number, PlaceNode | null>()
  for (const row of flatPlaces) placeParents.set(row.node.id, row.parent)
  const parentOptions = flatPlaces.filter((row) => childKinds(row.node.kind).length > 0)
  const addParent = parentOptions.find((row) => row.node.id === newPlaceParentID) ?? parentOptions[0]
  const addKinds = addParent ? childKinds(addParent.node.kind) : []
  const addKind: PlaceKind = addKinds.includes(newPlaceKind)
    ? newPlaceKind
    : (addKinds[0] ?? 'city')

  function toggleCollapsed(placeID: number) {
    setCollapsedPlaces((current) => {
      const next = new Set(current)
      if (next.has(placeID)) next.delete(placeID)
      else next.add(placeID)
      writeCollapsedPlaces(next)
      return next
    })
  }

  function inheritedValue(node: PlaceNode): { value: number; from: string } | null {
    let parent = placeParents.get(node.id) ?? null
    while (parent) {
      const value = placeValues[placeKey(parent.id)]
      if (value !== undefined) return { value, from: parent.name }
      parent = placeParents.get(parent.id) ?? null
    }
    return null
  }

  function setPlaceValue(placeID: number, raw: string) {
    setPlaceValues((current) => {
      const next = { ...current }
      const key = placeKey(placeID)
      if (raw.trim() === '') {
        delete next[key]
      } else {
        const value = Number(raw)
        if (Number.isFinite(value)) next[key] = value
      }
      return next
    })
  }

  function clearPlaceValue(placeID: number) {
    setPlaceValues((current) => {
      const next = { ...current }
      delete next[placeKey(placeID)]
      return next
    })
  }

  async function refreshPlaces(): Promise<PlaceNode[]> {
    const r = await api.listPlaces()
    setPlaces(r.places)
    return r.places
  }

  async function addPlace() {
    const parent = flatPlaces.find((row) => row.node.id === newPlaceParentID) ?? flatPlaces[0]
    if (!parent) {
      onNotice('error', 'Choose a parent place first.')
      return
    }
    const allowed = childKinds(parent.node.kind)
    if (allowed.length === 0) {
      onNotice('error', `${parent.node.name} cannot contain another place.`)
      return
    }
    const kind = allowed.includes(newPlaceKind) ? newPlaceKind : allowed[0]
    const name = newPlaceName.trim()
    if (name === '') {
      onNotice('error', 'Enter a name for the new place.')
      return
    }
    try {
      await api.createPlace({ parent_id: parent.node.id, name, kind })
      setNewPlaceName('')
      await refreshPlaces()
      onNotice('success', `${name} added under ${parent.node.name}.`)
    } catch (err) {
      onNotice('error', errorMessage(err))
    }
  }

  function startRename(node: PlaceNode) {
    setRenamingID(node.id)
    setRenameDraft(node.name)
  }

  async function saveRename(node: PlaceNode) {
    const name = renameDraft.trim()
    if (name === '') {
      onNotice('error', 'Place name is required.')
      return
    }
    try {
      await api.updatePlace(node.id, { name })
      setRenamingID(null)
      await refreshPlaces()
      onNotice('success', 'Place renamed.')
    } catch (err) {
      onNotice('error', errorMessage(err))
    }
  }

  function startAliases(node: PlaceNode) {
    setAliasPlaceID(node.id)
    setAliasDraft('')
  }

  async function addAlias(node: PlaceNode) {
    const alias = aliasDraft.trim()
    if (alias === '') return
    try {
      await api.addPlaceAlias(node.id, alias)
      setAliasDraft('')
      await refreshPlaces()
      onNotice('success', `Alias added to ${node.name}.`)
    } catch (err) {
      onNotice('error', errorMessage(err))
    }
  }

  async function removeAlias(node: PlaceNode, alias: string) {
    try {
      await api.deletePlaceAlias(node.id, alias)
      await refreshPlaces()
      onNotice('success', `Alias removed from ${node.name}.`)
    } catch (err) {
      onNotice('error', errorMessage(err))
    }
  }

  function requestDeletePlace(node: PlaceNode) {
    if (node.children.length > 0) {
      onNotice(
        'error',
        `Cannot delete ${node.name}: remove its children first (${node.children
          .map((child) => child.name)
          .join(', ')}).`,
      )
      return
    }
    setConfirm({
      title: `Delete ${node.name}`,
      message:
        'The place, its aliases and its profile values will be removed. Offers are untouched: they store location text and become unmapped on the next read.',
      confirmLabel: 'Delete place',
      danger: true,
      onConfirm: async () => {
        await api.deletePlace(node.id)
        setPlaceValues((current) => {
          const next = { ...current }
          delete next[placeKey(node.id)]
          return next
        })
        await refreshPlaces()
        onNotice('success', `${node.name} deleted.`)
      },
    })
  }

  const titleSection = (explanation: string) => {
    const list = terms.filter((t) => t.affinity === 'title')
    return (
      <fieldset className="profile-section">
        <legend>Title terms</legend>
        <p className="hint">{explanation}</p>
        <table className="grid profile-terms">
          <thead>
            <tr>
              <th>Term</th>
              <th>Bucket</th>
              <th>Weight</th>
              <th aria-label="Remove" />
            </tr>
          </thead>
          <tbody>
            {list.map((t) => (
              <tr key={t.key}>
                <td>
                  <input
                    aria-label="title term"
                    value={t.term}
                    onChange={(e) => setTerm(t.key, { term: e.target.value })}
                  />
                </td>
                <td>
                  <select
                    aria-label={`title bucket for ${t.term || 'new term'}`}
                    value={t.bucket}
                    onChange={(e) => changeBucket(t, e.target.value as TermBucket)}
                  >
                    {buckets.map((b) => (
                      <option key={b} value={b}>
                        {BUCKET_LABELS[b]}
                      </option>
                    ))}
                  </select>
                </td>
                <td>
                  <input
                    type="number"
                    aria-label={`title weight for ${t.term || 'new term'}`}
                    value={t.weight}
                    onChange={(e) => setTerm(t.key, { weight: Number(e.target.value) })}
                  />
                </td>
                <td>
                  <button type="button" onClick={() => removeTerm(t.key)}>
                    Remove
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        <button type="button" onClick={() => addTerm('title')}>
          Add title term
        </button>
      </fieldset>
    )
  }

  return (
    <div className="page">
      <section className="panel">
        <div className="section-head">
          <h2>Settings</h2>
          <span className="muted">
            Affinity is computed from this profile on every read; no reclassification is needed.
          </span>
        </div>
        {error && <div className="error-box">{error}</div>}
        <form className="profile-form" onSubmit={(e) => void save(e)}>
          <div className="settings-tabs" role="tablist" aria-label="Settings sections">
            {TABS.map((tab) => {
              const selected = activeTab === tab.id
              return (
                <button
                  key={tab.id}
                  type="button"
                  role="tab"
                  id={`settings-tab-${tab.id}`}
                  aria-selected={selected}
                  aria-controls={`settings-panel-${tab.id}`}
                  className={selected ? 'active' : undefined}
                  onClick={() => setActiveTab(tab.id)}
                >
                  {tab.label}
                  {tabErrors[tab.id] && (
                    <span className="tab-error-marker" aria-label="has errors">
                      !
                    </span>
                  )}
                </button>
              )
            })}
          </div>

          <div
            className="settings-panel"
            role="tabpanel"
            id={`settings-panel-${activeTab}`}
            aria-labelledby={`settings-tab-${activeTab}`}
          >
            {tabErrors[activeTab] && <div className="error-box">{tabErrors[activeTab]}</div>}

            {activeTab === 'profile' && (
              <>
                <div className="filters">
                  <label>
                    Name
                    <input value={name} onChange={(e) => setName(e.target.value)} />
                  </label>
                  <label>
                    Title label
                    <input value={titleLabel} onChange={(e) => setTitleLabel(e.target.value)} />
                  </label>
                  <label>
                    Location label
                    <input
                      value={locationLabel}
                      onChange={(e) => setLocationLabel(e.target.value)}
                    />
                  </label>
                  <label>
                    Bucket scale
                    <select
                      value={scale}
                      onChange={(e) => changeScale(e.target.value as BucketScale)}
                    >
                      <option value="five">5 buckets</option>
                      <option value="three">3 buckets</option>
                    </select>
                  </label>
                </div>
                <p className="hint">
                  Buckets are editor labels. Choosing one sets a default weight; the numeric weight
                  next to each term is the value used for scoring, so advanced users can fine-tune
                  it.
                </p>
              </>
            )}

            {activeTab === 'title' &&
              titleSection(
                'Positive title terms raise title affinity, negative terms lower it. Neutral terms only appear in the reasons.',
              )}

            {activeTab === 'places' && (
              <fieldset className="profile-section">
                <legend>Places</legend>
                <div className="hint">
                  <p>
                    A place value is an <strong>employment-fit</strong> score: how plausible it is
                    that an employer based there can employ you, given where you live. A higher
                    value means a more plausible employer base.
                  </p>
                  <p>
                    A deeper place should carry the stronger value: a more specific match is a
                    stronger statement.
                  </p>
                  <p>
                    A place without its own value inherits the nearest ancestor's value. Clearing an
                    explicit value falls back to that ancestor.
                  </p>
                  <p>
                    These values affect location affinity only and never change the detected remote
                    policy. Location text matching no place scores nothing and is reported as
                    unmapped.
                  </p>
                  <p>
                    The score is a hint, not a guarantee: it does not verify work authorization or
                    whether the employer only hires in its own country.
                  </p>
                </div>
                <div className="filters place-admin">
                  <label>
                    Add under
                    <select
                      aria-label="New place parent"
                      value={addParent?.node.id ?? ''}
                      onChange={(e) => {
                        const parentID = Number(e.target.value)
                        setNewPlaceParentID(parentID)
                        const parent = flatPlaces.find((row) => row.node.id === parentID)
                        const kinds = parent ? childKinds(parent.node.kind) : []
                        if (kinds.length > 0 && !kinds.includes(newPlaceKind)) setNewPlaceKind(kinds[0])
                      }}
                    >
                      {parentOptions.map(({ node, depth }) => (
                        <option key={node.id} value={node.id}>
                          {'—'.repeat(depth)} {node.name} ({node.kind})
                        </option>
                      ))}
                    </select>
                  </label>
                  <label>
                    Kind
                    <select
                      aria-label="New place kind"
                      value={addKind}
                      onChange={(e) => setNewPlaceKind(e.target.value as PlaceKind)}
                      disabled={addKinds.length === 0}
                    >
                      {addKinds.map((kind) => (
                        <option key={kind} value={kind}>
                          {kind}
                        </option>
                      ))}
                    </select>
                  </label>
                  <label>
                    Name
                    <input
                      aria-label="New place name"
                      value={newPlaceName}
                      onChange={(e) => setNewPlaceName(e.target.value)}
                    />
                  </label>
                  <button type="button" onClick={() => void addPlace()} disabled={addKinds.length === 0}>
                    Add place
                  </button>
                </div>
                <table className="grid place-tree">
                  <thead>
                    <tr>
                      <th>Place</th>
                      <th>Fit</th>
                      <th>Actions</th>
                    </tr>
                  </thead>
                  <tbody>
                    {renderedPlaces.map(({ node, depth }) => {
                      const key = placeKey(node.id)
                      const explicit = placeValues[key]
                      const inherited = inheritedValue(node)
                      const weaker =
                        explicit !== undefined && inherited !== null && explicit < inherited.value
                      return (
                        <Fragment key={node.id}>
                          <tr data-place-id={node.id}>
                            <td style={{ paddingLeft: `${depth * 16}px` }}>
                              {node.children.length > 0 ? (
                                <button
                                  type="button"
                                  className="icon-button place-caret"
                                  aria-label={`${collapsedPlaces.has(node.id) ? 'Expand' : 'Collapse'} ${node.name}`}
                                  aria-expanded={!collapsedPlaces.has(node.id)}
                                  title={`${collapsedPlaces.has(node.id) ? 'Expand' : 'Collapse'} ${node.name}`}
                                  onClick={() => toggleCollapsed(node.id)}
                                >
                                  <ActionIcon name="chevron" />
                                </button>
                              ) : (
                                <span className="place-caret-spacer" aria-hidden="true" />
                              )}
                              {renamingID === node.id ? (
                                <>
                                  <input
                                    aria-label={`Rename ${node.name}`}
                                    value={renameDraft}
                                    onChange={(e) => setRenameDraft(e.target.value)}
                                  />
                                  <button
                                    type="button"
                                    aria-label={`Save rename ${node.name}`}
                                    onClick={() => void saveRename(node)}
                                  >
                                    Save
                                  </button>
                                  <button
                                    type="button"
                                    aria-label={`Cancel rename ${node.name}`}
                                    onClick={() => setRenamingID(null)}
                                  >
                                    Cancel
                                  </button>
                                </>
                              ) : (
                                <>
                                  {node.name} <span className="muted">{node.kind}</span>
                                </>
                              )}
                            </td>
                            <td>
                              <input
                                type="number"
                                min={-100}
                                max={100}
                                aria-label={`${node.name} value`}
                                value={explicit ?? ''}
                                placeholder={inherited ? String(inherited.value) : ''}
                                onChange={(e) => setPlaceValue(node.id, e.target.value)}
                              />
                              {explicit === undefined && inherited && (
                                <span className="muted">
                                  {' '}
                                  inherited from {inherited.from}: {inherited.value}
                                </span>
                              )}
                              {explicit !== undefined && (
                                <button
                                  type="button"
                                  className="icon-button"
                                  aria-label={`Clear ${node.name} value`}
                                  title={`Clear ${node.name} value`}
                                  onClick={() => clearPlaceValue(node.id)}
                                >
                                  <ActionIcon name="dismiss" />
                                </button>
                              )}
                              {weaker && inherited && (
                                <span className="hint">
                                  {' '}
                                  Weaker than {inherited.from} ({inherited.value})
                                </span>
                              )}
                            </td>
                            <td className="place-actions">
                              <button
                                type="button"
                                className="icon-button"
                                aria-label={`Rename ${node.name} place`}
                                title={`Rename ${node.name}`}
                                onClick={() => startRename(node)}
                              >
                                <ActionIcon name="edit" />
                              </button>
                              <button
                                type="button"
                                className="icon-button"
                                aria-label={`Edit aliases for ${node.name}`}
                                title={`Edit aliases for ${node.name}`}
                                onClick={() => startAliases(node)}
                              >
                                <ActionIcon name="alias" />
                              </button>
                              <button
                                type="button"
                                className="icon-button danger"
                                aria-label={`Delete ${node.name} place`}
                                title={`Delete ${node.name}`}
                                onClick={() => requestDeletePlace(node)}
                              >
                                <ActionIcon name="trash" />
                              </button>
                            </td>
                          </tr>
                          {aliasPlaceID === node.id && (
                            <tr className="alias-row">
                              <td colSpan={3}>
                                <div className="hint">
                                  Aliases match location text and save immediately in the shared
                                  vocabulary.
                                </div>
                                <ul className="alias-list">
                                  {node.aliases.map((alias) => (
                                    <li key={alias}>
                                      {alias}{' '}
                                      <button
                                        type="button"
                                        aria-label={`Remove alias ${alias} of ${node.name}`}
                                        onClick={() => void removeAlias(node, alias)}
                                      >
                                        Remove
                                      </button>
                                    </li>
                                  ))}
                                </ul>
                                <input
                                  aria-label={`New alias for ${node.name}`}
                                  value={aliasDraft}
                                  onChange={(e) => setAliasDraft(e.target.value)}
                                  placeholder="add an alias"
                                />
                                <button
                                  type="button"
                                  aria-label={`Add alias to ${node.name}`}
                                  onClick={() => void addAlias(node)}
                                >
                                  Add alias
                                </button>
                              </td>
                            </tr>
                          )}
                        </Fragment>
                      )
                    })}
                  </tbody>
                </table>
              </fieldset>
            )}

            {activeTab === 'remote' && (
              <fieldset className="profile-section">
                <legend>Remote policy</legend>
                <p className="hint">
                  The policy is detected from the offer text. Check the policies you accept; this is
                  a membership check, not a weighted score.
                </p>
                <div className="remote-choices">
                  {REMOTE_POLICIES_UI.map((policy) => (
                    <label key={policy} className="checkbox">
                      <input
                        type="checkbox"
                        checked={remote[policy]}
                        onChange={(e) => setRemote((r) => ({ ...r, [policy]: e.target.checked }))}
                      />
                      {remoteLabel(policy)}
                    </label>
                  ))}
                </div>
              </fieldset>
            )}

            {activeTab === 'tracking' && (
              <fieldset className="profile-section">
                <legend>Application age thresholds</legend>
                <p className="hint">
                  A stage warns and eventually turns stale after the configured number of whole
                  days. Time in state measures from entering the stage; since last activity uses
                  the later of that and the last timeline event. Zero disables that level; saved,
                  none and terminal states are off by default.
                </p>
                {rules === null ? (
                  <p className="muted" aria-busy="true">
                    Loading tracking rules…
                  </p>
                ) : (
                  <table className="grid tracking-rules">
                    <thead>
                      <tr>
                        <th>State</th>
                        <th>Clock</th>
                        <th>Warn after (days)</th>
                        <th>Stale after (days)</th>
                      </tr>
                    </thead>
                    <tbody>
                      {APP_STATES.map((state) => {
                        const rule = rules.find((r) => r.state === state)
                        if (!rule) return null
                        const label = appLabel(state)
                        return (
                          <tr key={state}>
                            <td>{label}</td>
                            <td>
                              <select
                                aria-label={`${label} clock`}
                                value={rule.clock}
                                onChange={(e) =>
                                  setRule(state, { clock: e.target.value as ApplicationAgeRule['clock'] })
                                }
                              >
                                <option value="state">Time in state</option>
                                <option value="activity">Since last activity</option>
                              </select>
                            </td>
                            <td>
                              <input
                                type="number"
                                min={0}
                                step={1}
                                aria-label={`${label} warning days`}
                                value={rule.warn_after_days}
                                onChange={(e) =>
                                  setRule(state, { warn_after_days: Number(e.target.value) })
                                }
                              />
                            </td>
                            <td>
                              <input
                                type="number"
                                min={0}
                                step={1}
                                aria-label={`${label} stale days`}
                                value={rule.stale_after_days}
                                onChange={(e) =>
                                  setRule(state, { stale_after_days: Number(e.target.value) })
                                }
                              />
                            </td>
                          </tr>
                        )
                      })}
                    </tbody>
                  </table>
                )}
              </fieldset>
            )}

            {activeTab === 'layout' && (
              <fieldset className="profile-section">
                <legend>Offer page sections</legend>
                <div className="section-head">
                  <p className="hint">
                    The identity header stays fixed. Drag a row or use Move up / Move down;
                    every change is saved immediately in this browser.
                  </p>
                  <button type="button" className="link-button" onClick={resetTemplate}>
                    Reset to default
                  </button>
                </div>
                <div className="layout-editor">
                  {template.sections.map((section, index) => {
                    const def = OFFER_SECTION_REGISTRY.find((entry) => entry.id === section.id)
                    const label = def?.label ?? section.id
                    const rowClass = [
                      'layout-row',
                      dragIndex === index ? 'is-dragging' : '',
                      dropIndex === index ? 'is-drop-target' : '',
                    ]
                      .filter(Boolean)
                      .join(' ')
                    return (
                      <div
                        key={section.id}
                        className={rowClass}
                        data-section={section.id}
                        draggable
                        onDragStart={(e) => startSectionDrag(e, index)}
                        onDragOver={(e) => dragOverSection(e, index)}
                        onDrop={(e) => dropOnSection(e, index)}
                        onDragEnd={endSectionDrag}
                      >
                        <span className="layout-grip" aria-hidden="true">
                          ⠿
                        </span>
                        <span className="layout-label">{label}</span>
                        <label className="layout-field">
                          Width
                          <select
                            aria-label={`${label} width`}
                            value={section.span}
                            onChange={(e) =>
                              patchSection(section.id, {
                                span: Number(e.target.value) as SectionSpan,
                              })
                            }
                          >
                            {SECTION_SPANS.map((span) => (
                              <option key={span} value={span}>
                                {SPAN_LABELS[span]}
                              </option>
                            ))}
                          </select>
                        </label>
                        <label className="checkbox">
                          <input
                            type="checkbox"
                            aria-label={`${label} collapsed`}
                            checked={section.collapsed}
                            onChange={(e) =>
                              patchSection(section.id, { collapsed: e.target.checked })
                            }
                          />
                          Collapsed
                        </label>
                        <label className="checkbox">
                          <input
                            type="checkbox"
                            aria-label={`${label} visible`}
                            checked={section.visible}
                            onChange={(e) =>
                              patchSection(section.id, { visible: e.target.checked })
                            }
                          />
                          Visible
                        </label>
                        <div className="layout-moves">
                          <button
                            type="button"
                            aria-label={`Move ${label} up`}
                            title={`Move ${label} up`}
                            disabled={index === 0}
                            onClick={() => reorderSection(index, index - 1)}
                          >
                            Move up
                          </button>
                          <button
                            type="button"
                            aria-label={`Move ${label} down`}
                            title={`Move ${label} down`}
                            disabled={index === template.sections.length - 1}
                            onClick={() => reorderSection(index, index + 1)}
                          >
                            Move down
                          </button>
                        </div>
                      </div>
                    )
                  })}
                </div>
              </fieldset>
            )}
          </div>

          <div className="form-actions">
            {activeTab === 'tracking' ? (
              <button
                type="button"
                className="primary"
                disabled={savingRules || rules === null}
                onClick={() => void saveRules()}
              >
                {savingRules ? 'Saving…' : 'Save tracking rules'}
              </button>
            ) : activeTab === 'layout' ? (
              <span className="muted small">Layout changes save immediately.</span>
            ) : (
              <button type="submit" className="primary" disabled={saving}>
                {saving ? 'Saving…' : 'Save profile'}
              </button>
            )}
          </div>
        </form>
      </section>

      {confirm && <ConfirmDialog request={confirm} onClose={() => setConfirm(null)} />}
    </div>
  )
}
