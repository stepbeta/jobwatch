import { useEffect, useState, type FormEvent } from 'react'
import { ApiError, api, errorMessage, type OfferQuery } from '../api'
import { ColumnPicker, PageSizeSelect, isPageSize, toggleSort, useColumnVisibility, useDebouncedValue, type SortOrder } from '../components/TableControls'
import { CompanyCombobox } from '../components/CompanyCombobox'
import { ActionIcon } from '../components/icons'
import { Modal } from '../components/Modal'
import { OFFER_COLUMNS, OFFER_SORT_VALUES, OfferTable, defaultOfferSortOrder } from '../components/OfferTable'
import { APP_STATES, OFFER_STATES, REMOTE_POLICIES, appLabel } from '../format'
import { currentRouteQuery, enumParam, intParam, navigate, replaceRouteQuery } from '../router'
import type { NoticeAction } from '../App'
import type { Company, Offer, OfferList } from '../types'

const COLUMNS_KEY = 'offers.columns'
const PER_PAGE_KEY = 'offers.perPage'
const DEFAULT_PER_PAGE = 50
const DEFAULT_SORT = 'last_seen'

function selectValue(value: string): string | undefined {
  return value === '' ? undefined : value
}

function numberValue(value: string): number | undefined {
  if (value === '') return undefined
  const n = Number(value)
  return Number.isFinite(n) ? n : undefined
}

function triState(value: string | null): boolean | undefined {
  if (value === 'yes' || value === 'true') return true
  if (value === 'no' || value === 'false') return false
  return undefined
}

type HiddenView = 'include' | 'only'

interface OffersView {
  q?: string
  search_in?: 'all'
  application_state?: string
  offer_state?: string
  remote_policy?: string
  remote_accepted?: boolean
  min_title_affinity?: number
  min_location_affinity?: number
  company_id?: number
  hidden?: HiddenView
  sort: string
  order: SortOrder
  page: number
  perPage: number
}

// FilterChip is one removable active-filter badge. Chips are derived from
// the view so the URL stays the single source of truth.
interface FilterChip {
  key: string
  label: string
  clear: () => void
}

function readPerPage(): number {
  try {
    const raw = window.localStorage.getItem(PER_PAGE_KEY)
    const n = raw === null ? undefined : Number(raw)
    if (isPageSize(n)) return n
  } catch {
    // fall through to the default
  }
  return DEFAULT_PER_PAGE
}

function writePerPage(value: number): void {
  try {
    window.localStorage.setItem(PER_PAGE_KEY, String(value))
  } catch {
    // presentation-only preference; ignore blocked storage
  }
}

function scoreParam(value: number | undefined): number | undefined {
  return value !== undefined && value >= 0 && value <= 100 ? value : undefined
}

function positiveID(value: number | undefined): number | undefined {
  return value !== undefined && value > 0 ? value : undefined
}

function hiddenParam(params: URLSearchParams): HiddenView | undefined {
  if (params.get('hidden_only') === 'true') return 'only'
  if (params.get('include_hidden') === 'true') return 'include'
  return undefined
}

export function readOffersView(): OffersView {
  const params = currentRouteQuery()
  const sort = enumParam(params, 'sort', OFFER_SORT_VALUES) ?? DEFAULT_SORT
  const rawOrder = enumParam(params, 'order', ['asc', 'desc'] as const)
  const perPage = intParam(params, 'per_page')
  const page = intParam(params, 'page')
  return {
    q: params.get('q')?.trim() || undefined,
    search_in: params.get('search_in') === 'all' ? 'all' : undefined,
    application_state: enumParam(params, 'application_state', APP_STATES),
    offer_state: enumParam(params, 'offer_state', OFFER_STATES),
    remote_policy: enumParam(params, 'remote_policy', REMOTE_POLICIES),
    remote_accepted: triState(params.get('remote_accepted')),
    min_title_affinity: scoreParam(intParam(params, 'min_title_affinity')),
    min_location_affinity: scoreParam(intParam(params, 'min_location_affinity')),
    company_id: positiveID(intParam(params, 'company_id')),
    hidden: hiddenParam(params),
    sort,
    order: rawOrder ?? defaultOfferSortOrder(sort),
    page: page !== undefined && page > 0 ? page : 1,
    perPage: isPageSize(perPage) ? perPage : readPerPage(),
  }
}

function viewQuery(view: OffersView): OfferQuery {
  return {
    q: view.q,
    search_in: view.search_in,
    application_state: view.application_state,
    offer_state: view.offer_state,
    remote_policy: view.remote_policy,
    remote_accepted: view.remote_accepted,
    min_title_affinity: view.min_title_affinity,
    min_location_affinity: view.min_location_affinity,
    company_id: view.company_id,
    include_hidden: view.hidden === 'include' ? true : undefined,
    hidden_only: view.hidden === 'only' ? true : undefined,
    sort: view.sort,
    order: view.order,
    limit: view.perPage,
    offset: (view.page - 1) * view.perPage,
  }
}

function writeURL(view: OffersView): void {
  const params = new URLSearchParams()
  if (view.q) params.set('q', view.q)
  if (view.search_in === 'all') params.set('search_in', 'all')
  if (view.application_state) params.set('application_state', view.application_state)
  if (view.offer_state) params.set('offer_state', view.offer_state)
  if (view.remote_policy) params.set('remote_policy', view.remote_policy)
  if (view.remote_accepted !== undefined)
    params.set('remote_accepted', view.remote_accepted ? 'true' : 'false')
  if (view.min_title_affinity !== undefined)
    params.set('min_title_affinity', String(view.min_title_affinity))
  if (view.min_location_affinity !== undefined)
    params.set('min_location_affinity', String(view.min_location_affinity))
  if (view.company_id !== undefined) params.set('company_id', String(view.company_id))
  if (view.hidden === 'include') params.set('include_hidden', 'true')
  if (view.hidden === 'only') params.set('hidden_only', 'true')
  if (view.sort !== DEFAULT_SORT || view.order !== defaultOfferSortOrder(DEFAULT_SORT)) {
    params.set('sort', view.sort)
    params.set('order', view.order)
  }
  if (view.page > 1) params.set('page', String(view.page))
  params.set('per_page', String(view.perPage))
  replaceRouteQuery(params)
}

export function OffersPage({
  refreshToken,
  onDataChanged,
  onNotice,
}: {
  refreshToken: number
  onDataChanged: () => void
  onNotice: (kind: 'info' | 'success' | 'error', text: string, action?: NoticeAction) => void
}) {
  const [view, setView] = useState<OffersView>(() => readOffersView())
  const [search, setSearch] = useState(() => view.q ?? '')
  const debouncedSearch = useDebouncedValue(search)
  const [filtersOpen, setFiltersOpen] = useState(false)
  const [companies, setCompanies] = useState<Company[]>([])
  const [offers, setOffers] = useState<OfferList | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const [importOpen, setImportOpen] = useState(false)
  const columns = useColumnVisibility(COLUMNS_KEY, OFFER_COLUMNS)

  useEffect(() => {
    setView((v) => {
      const q = debouncedSearch.trim() || undefined
      return v.q === q ? v : { ...v, q, page: 1 }
    })
  }, [debouncedSearch])

  useEffect(() => {
    writeURL(view)
  }, [view])

  useEffect(() => {
    let cancelled = false
    api
      .listCompanies({ limit: 500 })
      .then((r) => {
        if (!cancelled) setCompanies(r.companies)
      })
      .catch((e) => {
        if (!cancelled) setError(errorMessage(e))
      })
    return () => {
      cancelled = true
    }
  }, [refreshToken])

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    api
      .listOffers(viewQuery(view))
      .then((r) => {
        if (!cancelled) {
          setOffers(r)
          setError('')
        }
      })
      .catch((e) => {
        if (!cancelled) setError(errorMessage(e))
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [view, refreshToken])

  function patchView(patch: Partial<OffersView>) {
    setView((v) => ({ ...v, ...patch, page: 1 }))
  }

  function resetFilters() {
    setSearch('')
    setView((v) => ({
      sort: v.sort,
      order: v.order,
      page: 1,
      perPage: v.perPage,
    }))
  }

  function clearSearch() {
    setSearch('')
    setView((v) => ({ ...v, q: undefined, page: 1 }))
  }

  function handleSort(sortKey: string) {
    setView((v) => ({ ...v, ...toggleSort(v.sort, v.order, sortKey, defaultOfferSortOrder), page: 1 }))
  }

  function changePerPage(value: number) {
    writePerPage(value)
    setView((v) => ({ ...v, perPage: value, page: 1 }))
  }

  async function undoHide(offer: Offer) {
    try {
      await api.patchOffer(offer.id, { hidden: false })
      onDataChanged()
      onNotice('success', `"${offer.title}" restored.`)
    } catch (err) {
      const text = errorMessage(err)
      setError(text)
      onNotice('error', text)
    }
  }

  async function hideOffer(offer: Offer) {
    const previous = offers
    setOffers((current) =>
      current
        ? {
            ...current,
            offers: current.offers.filter((o) => o.id !== offer.id),
            total: Math.max(0, current.total - 1),
          }
        : current,
    )
    try {
      await api.patchOffer(offer.id, { hidden: true })
      onDataChanged()
      onNotice('success', `"${offer.title}" hidden.`, {
        label: 'Undo',
        onClick: () => void undoHide(offer),
      })
    } catch (err) {
      setOffers(previous)
      const text = errorMessage(err)
      setError(text)
      onNotice('error', text)
    }
  }

  const limit = offers?.limit ?? view.perPage
  const offset = offers?.offset ?? (view.page - 1) * view.perPage
  const total = offers?.total ?? 0
  const hasFilters = Boolean(
    view.q ||
      view.application_state ||
      view.offer_state ||
      view.remote_policy ||
      view.remote_accepted !== undefined ||
      view.min_title_affinity !== undefined ||
      view.min_location_affinity !== undefined ||
      view.company_id !== undefined ||
      view.hidden !== undefined ||
      view.search_in !== undefined,
  )

  // The badge counts the advanced-panel filters; the search and company
  // controls live outside the panel but still produce chips.
  const advancedFilterCount = [
    view.application_state,
    view.offer_state,
    view.remote_policy,
    view.remote_accepted,
    view.min_title_affinity,
    view.min_location_affinity,
    view.hidden,
  ].filter((value) => value !== undefined).length

  const chips: FilterChip[] = []
  if (view.q) {
    chips.push({ key: 'q', label: `Search: “${view.q}”`, clear: clearSearch })
  }
  if (view.search_in === 'all') {
    chips.push({
      key: 'search_in',
      label: 'Descriptions included',
      clear: () => patchView({ search_in: undefined }),
    })
  }
  if (view.application_state) {
    chips.push({
      key: 'application_state',
      label: `Application: ${appLabel(view.application_state as (typeof APP_STATES)[number])}`,
      clear: () => patchView({ application_state: undefined }),
    })
  }
  if (view.offer_state) {
    chips.push({
      key: 'offer_state',
      label: `Offer: ${view.offer_state}`,
      clear: () => patchView({ offer_state: undefined }),
    })
  }
  if (view.remote_policy) {
    chips.push({
      key: 'remote_policy',
      label: `Remote: ${view.remote_policy}`,
      clear: () => patchView({ remote_policy: undefined }),
    })
  }
  if (view.remote_accepted !== undefined) {
    chips.push({
      key: 'remote_accepted',
      label: `Remote accepted: ${view.remote_accepted ? 'accepted' : 'not accepted'}`,
      clear: () => patchView({ remote_accepted: undefined }),
    })
  }
  if (view.min_title_affinity !== undefined) {
    chips.push({
      key: 'min_title_affinity',
      label: `Title affinity ≥ ${view.min_title_affinity}`,
      clear: () => patchView({ min_title_affinity: undefined }),
    })
  }
  if (view.min_location_affinity !== undefined) {
    chips.push({
      key: 'min_location_affinity',
      label: `Location affinity ≥ ${view.min_location_affinity}`,
      clear: () => patchView({ min_location_affinity: undefined }),
    })
  }
  if (view.company_id !== undefined) {
    const name = companies.find((c) => c.id === view.company_id)?.name
    chips.push({
      key: 'company_id',
      label: `Company: ${name ?? `#${view.company_id}`}`,
      clear: () => patchView({ company_id: undefined }),
    })
  }
  if (view.hidden !== undefined) {
    chips.push({
      key: 'hidden',
      label: `Hidden: ${view.hidden === 'only' ? 'only hidden' : 'included'}`,
      clear: () => patchView({ hidden: undefined }),
    })
  }

  return (
    <div className="page">
      <section className="panel">
        <div className="section-head">
          <h2>Offers</h2>
          <div className="actions">
            <span className="muted">
              {total.toLocaleString('en-US')} {total === 1 ? 'match' : 'matches'}
            </span>
            <button type="button" className="primary" onClick={() => setImportOpen(true)}>
              Add offer
            </button>
          </div>
        </div>

        <div className="offers-toolbar">
          <div className="offers-search">
            <label htmlFor="offers-search" className="sr-only">
              Search
            </label>
            <ActionIcon name="search" className="search-icon" />
            <input
              id="offers-search"
              type="search"
              placeholder="Search titles…"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
            {search !== '' && (
              <button
                type="button"
                className="search-clear"
                aria-label="Clear search"
                onClick={clearSearch}
              >
                ×
              </button>
            )}
          </div>
          <label className="checkbox-inline">
            <input
              type="checkbox"
              checked={view.search_in === 'all'}
              onChange={(e) => patchView({ search_in: e.target.checked ? 'all' : undefined })}
            />
            Include descriptions
          </label>
          <CompanyCombobox
            compact
            companies={companies}
            value={view.company_id}
            onChange={(company_id) => patchView({ company_id })}
          />
          <button
            type="button"
            className="filters-toggle"
            aria-expanded={filtersOpen}
            aria-controls="offers-advanced-filters"
            onClick={() => setFiltersOpen((open) => !open)}
          >
            Filters{advancedFilterCount > 0 ? ` (${advancedFilterCount})` : ''}
          </button>
          <button type="button" className="link-button" onClick={resetFilters}>
            Reset filters
          </button>
          <div className="toolbar-spacer" />
          <ColumnPicker
            columns={OFFER_COLUMNS}
            visible={columns.visible}
            onToggle={columns.toggle}
            onReset={columns.reset}
          />
        </div>

        {filtersOpen && (
          <div className="filters-panel" id="offers-advanced-filters">
            <fieldset className="filter-group">
              <legend>Status</legend>
              <label>
                Application
                <select
                  value={view.application_state ?? ''}
                  onChange={(e) => patchView({ application_state: selectValue(e.target.value) })}
                >
                  <option value="">Any</option>
                  {APP_STATES.map((s) => (
                    <option key={s} value={s}>
                      {appLabel(s)}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                Offer
                <select
                  value={view.offer_state ?? ''}
                  onChange={(e) => patchView({ offer_state: selectValue(e.target.value) })}
                >
                  <option value="">Any</option>
                  {OFFER_STATES.map((s) => (
                    <option key={s} value={s}>
                      {s}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                Hidden
                <select
                  value={view.hidden ?? ''}
                  onChange={(e) =>
                    patchView({
                      hidden: e.target.value === '' ? undefined : (e.target.value as HiddenView),
                    })
                  }
                >
                  <option value="">Exclude</option>
                  <option value="include">Include</option>
                  <option value="only">Only hidden</option>
                </select>
              </label>
            </fieldset>
            <fieldset className="filter-group">
              <legend>Remote</legend>
              <label>
                Remote
                <select
                  value={view.remote_policy ?? ''}
                  onChange={(e) => patchView({ remote_policy: selectValue(e.target.value) })}
                >
                  <option value="">Any</option>
                  {REMOTE_POLICIES.map((s) => (
                    <option key={s} value={s}>
                      {s}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                Remote accepted
                <select
                  value={
                    view.remote_accepted === true
                      ? 'yes'
                      : view.remote_accepted === false
                        ? 'no'
                        : ''
                  }
                  onChange={(e) => patchView({ remote_accepted: triState(e.target.value) })}
                >
                  <option value="">Any</option>
                  <option value="yes">Accepted</option>
                  <option value="no">Not accepted</option>
                </select>
              </label>
            </fieldset>
            <fieldset className="filter-group">
              <legend>Affinity</legend>
              <label>
                Title affinity ≥
                <input
                  type="number"
                  min={0}
                  max={100}
                  placeholder="0-100"
                  value={view.min_title_affinity ?? ''}
                  onChange={(e) => patchView({ min_title_affinity: numberValue(e.target.value) })}
                />
              </label>
              <label>
                Location affinity ≥
                <input
                  type="number"
                  min={0}
                  max={100}
                  placeholder="0-100"
                  value={view.min_location_affinity ?? ''}
                  onChange={(e) => patchView({ min_location_affinity: numberValue(e.target.value) })}
                />
              </label>
            </fieldset>
          </div>
        )}

        {chips.length > 0 && (
          <div className="filter-chips" aria-label="Active filters">
            {chips.map((chip) => (
              <span key={chip.key} className="filter-chip">
                {chip.label}
                <button
                  type="button"
                  className="chip-remove"
                  aria-label={`Remove ${chip.label}`}
                  onClick={chip.clear}
                >
                  ×
                </button>
              </span>
            ))}
          </div>
        )}

        {error && <div className="error-box">{error}</div>}
        {loading && !offers ? (
          <p className="muted" aria-busy="true">
            Loading offers…
          </p>
        ) : offers && offers.offers.length === 0 ? (
          <div className="empty-state">
            {hasFilters ? (
              <>
                <p>No offers match these filters.</p>
                <button type="button" onClick={resetFilters}>
                  Clear filters
                </button>
              </>
            ) : (
              <>
                <p>No offers yet.</p>
                <p className="muted">
                  Add a source on the <a href="#/sources">Sources</a> page, or use Add offer above.
                </p>
              </>
            )}
          </div>
        ) : offers ? (
          <OfferTable
            offers={offers.offers}
            columns={columns.visible}
            sort={view.sort}
            order={view.order}
            onSort={handleSort}
            onHide={(offer) => void hideOffer(offer)}
          />
        ) : null}

        <div className="pagination">
          <button
            type="button"
            disabled={offset === 0}
            onClick={() => setView((v) => ({ ...v, page: Math.max(1, v.page - 1) }))}
          >
            ← Previous
          </button>
          <span className="muted">
            {total === 0 ? '0' : `${offset + 1}–${Math.min(offset + limit, total)}`} of {total}
          </span>
          <button
            type="button"
            disabled={offset + limit >= total}
            onClick={() => setView((v) => ({ ...v, page: v.page + 1 }))}
          >
            Next →
          </button>
          <PageSizeSelect value={view.perPage} onChange={changePerPage} />
        </div>
      </section>

      {importOpen && (
        <ImportOfferModal
          onClose={() => setImportOpen(false)}
          onImported={(offerID) => {
            setImportOpen(false)
            onDataChanged()
            navigate(`/offers/${offerID}`)
          }}
          onNotice={onNotice}
        />
      )}
    </div>
  )
}

function ImportOfferModal({
  onClose,
  onImported,
  onNotice,
}: {
  onClose: () => void
  onImported: (offerID: number) => void
  onNotice: (kind: 'info' | 'success' | 'error', text: string) => void
}) {
  const [company, setCompany] = useState('')
  const [title, setTitle] = useState('')
  const [location, setLocation] = useState('')
  const [url, setUrl] = useState('')
  const [description, setDescription] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function submit(e: FormEvent) {
    e.preventDefault()
    setError('')
    const hasFields = company.trim() !== '' && title.trim() !== ''
    if (url.trim() === '' && !hasFields) {
      setError('Enter a URL, or both company and title.')
      return
    }
    setBusy(true)
    try {
      const r = await api.importOffer({
        company: company.trim() || undefined,
        title: title.trim() || undefined,
        location: location.trim() || undefined,
        url: url.trim() || undefined,
        description: description.trim() || undefined,
      })
      onNotice(
        'success',
        r.created
          ? `Created offer #${r.offer_id}.`
          : `Matched an existing offer (#${r.offer_id}); the link was added to it.`,
      )
      onImported(r.offer_id)
    } catch (err) {
      if (
        err instanceof ApiError &&
        err.metadata &&
        (err.code === 'metadata_incomplete' || err.code === 'metadata_unavailable')
      ) {
        const m = err.metadata
        if (!company && m.company) setCompany(m.company)
        if (!title && m.title) setTitle(m.title)
        if (!location && m.location) setLocation(m.location)
        if (!url && m.url) setUrl(m.url)
        if (!description && m.description) setDescription(m.description)
        setError(`${err.message} The available fields were prefilled.`)
      } else {
        const text = errorMessage(err)
        setError(text)
        onNotice('error', text)
      }
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal title="Add an offer" onClose={onClose} wide>
      <p className="hint">
        Paste a job URL and let JobWatch read its title, company and description (JSON-LD, Open Graph
        or the page title). If the page cannot be read, the form falls back to manual entry.
      </p>
      <form className="form-grid" onSubmit={(e) => void submit(e)}>
        <label className="span-2">
          Job URL
          <input
            type="url"
            value={url}
            onChange={(e) => setUrl(e.target.value)}
            placeholder="https://… (fetched only if company and title are empty)"
          />
        </label>
        <label>
          Company
          <input
            value={company}
            onChange={(e) => setCompany(e.target.value)}
            placeholder="filled from the page when possible"
          />
        </label>
        <label>
          Title
          <input
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            placeholder="filled from the page when possible"
          />
        </label>
        <label>
          Location
          <input value={location} onChange={(e) => setLocation(e.target.value)} placeholder="optional" />
        </label>
        <label className="span-2">
          Description
          <textarea
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            rows={3}
            placeholder="optional"
          />
        </label>
        {error && <div className="error-box">{error}</div>}
        <div className="form-actions">
          <button type="submit" className="primary" disabled={busy}>
            {busy ? 'Importing…' : 'Fetch & import'}
          </button>
        </div>
      </form>
    </Modal>
  )
}
