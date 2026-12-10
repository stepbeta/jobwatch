import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { Dashboard } from './Dashboard'
import { api } from '../api'
import { fmtDateTime } from '../format'
import type { Offer, OfferDetail, Source } from '../types'

vi.mock('../api', () => ({
  api: {
    listOffers: vi.fn(),
    getOffer: vi.fn(),
    patchOffer: vi.fn(),
  },
  errorMessage: (e: unknown) => (e instanceof Error ? e.message : String(e)),
}))

function makeOffer(overrides: Partial<Offer> = {}): Offer {
  return {
    id: 1,
    company_id: 1,
    company_name: 'Acme',
    title: 'Site Reliability Engineer',
    location: 'Paris',
    remote_policy: 'remote',
    url: null,
    offer_state: 'active',
    application_state: 'none',
    first_seen_at: '2026-11-01T00:00:00Z',
    last_seen_at: '2026-11-01T00:00:00Z',
    updated_at: '2026-11-01T00:00:00Z',
    title_affinity: 80,
    location_affinity: 80,
    remote_policy_accepted: true,
    match_reasons: { title: [], location: { score: 0, winner: null, alternatives: [], unmapped: [], source: "" } },
    last_event_at: null,
    saved_at: null,
    hidden_at: null,
    staleness: { level: 'ok', days: 0, clock: '' },
    ...overrides,
  }
}

function makeDetail(offer: Offer, sourceIDs: (number | null)[]): OfferDetail {
  return {
    offer,
    company: {
      id: 1,
      name: 'Acme',
      name_normalized: 'acme',
      website: null,
      created_at: null,
      offer_count: 1,
      note_count: 0,
    },
    possible_duplicates: [],
    provenance: sourceIDs.map((sourceID, i) => ({
      id: i + 1,
      source_id: sourceID,
      source_name: sourceID === null ? null : `Source ${sourceID}`,
      external_uid: null,
      url: 'https://example.com/job',
      first_seen_at: null,
      last_seen_at: null,
    })),
    events: [],
    state_changes: [],
    notes: [],
    attachments: [],
    contacts: [],
    snapshots: [],
    latest_snapshot: null,
    snapshot_diff: null,
    snapshot_count: 0,
  }
}

function makeSource(overrides: Partial<Source> = {}): Source {
  return {
    id: 1,
    name: 'Source 1',
    url: 'https://example.com',
    source_type: 'greenhouse',
    config: {},
    resolved_company: '',
    enabled: true,
    last_scan_at: null,
    last_scan_status: null,
    created_at: null,
    ...overrides,
  }
}

const applied = makeOffer({ id: 10, title: 'Applied role', application_state: 'applied' })
const savedOffer = makeOffer({
  id: 12,
  title: 'Saved role',
  application_state: 'saved',
  saved_at: '2026-11-15T09:00:00Z',
})

function renderDashboard(sources: Source[], onScanBatch = vi.fn().mockResolvedValue([])) {
  const onNotice = vi.fn()
  const view = render(
    <Dashboard
      refreshToken={0}
      onNotice={onNotice}
      sources={sources}
      onScanBatch={onScanBatch}
      scanning={false}
    />,
  )
  return { ...view, onNotice, onScanBatch }
}

beforeEach(() => {
  vi.clearAllMocks()
  window.location.hash = '#/'
  vi.mocked(api.listOffers).mockImplementation(async (query = {}) => {
    if (query.application_state === 'saved') {
      return { offers: [savedOffer], total: 1, limit: 200, offset: 0 }
    }
    if (query.has_application) {
      return { offers: [applied], total: 1, limit: query.limit ?? 50, offset: 0 }
    }
    return { offers: [], total: 0, limit: 50, offset: 0 }
  })
  vi.mocked(api.getOffer).mockResolvedValue(makeDetail(applied, [1, null]))
})

describe('Dashboard', () => {
  it('shows Applications and Saved sections independently', async () => {
    renderDashboard([makeSource()])

    expect(await screen.findByRole('heading', { name: 'Applications' })).toBeTruthy()
    expect(screen.getByRole('heading', { name: 'Saved' })).toBeTruthy()
    expect(await screen.findByText('Applied role')).toBeTruthy()
    expect(await screen.findByText('Saved role')).toBeTruthy()
  })

  it('shows disappeared offers in both sections with their listing state', async () => {
    const disappearedApplied = makeOffer({
      id: 20,
      title: 'Disappeared application',
      offer_state: 'disappeared',
      application_state: 'applied',
    })
    const disappearedSaved = makeOffer({
      id: 21,
      title: 'Disappeared saved',
      offer_state: 'disappeared',
      application_state: 'saved',
    })
    vi.mocked(api.listOffers).mockImplementation(async (query = {}) => {
      if (query.application_state === 'saved') {
        return { offers: [disappearedSaved], total: 1, limit: 200, offset: 0 }
      }
      if (query.has_application) {
        return { offers: [disappearedApplied], total: 1, limit: query.limit ?? 50, offset: 0 }
      }
      return { offers: [], total: 0, limit: 50, offset: 0 }
    })
    renderDashboard([makeSource()])

    const applications = (await screen.findByRole('heading', { name: 'Applications' }))
      .closest('section') as HTMLElement
    const saved = screen.getByRole('heading', { name: 'Saved' }).closest('section') as HTMLElement

    expect(await within(applications).findByText('Disappeared application')).toBeTruthy()
    expect(within(saved).getByText('Disappeared saved')).toBeTruthy()
    expect(within(applications).getByText('disappeared')).toBeTruthy()
    expect(within(saved).getByText('disappeared')).toBeTruthy()
  })

  it('loads the Saved section from the saved application state', async () => {
    renderDashboard([makeSource()])

    await screen.findByText('Saved role')
    expect(api.listOffers).toHaveBeenCalledWith(
      expect.objectContaining({
        application_state: 'saved',
        include_hidden: true,
        sort: 'saved',
      }),
    )
  })

  it('shows every application by default with no application-state filter', async () => {
    renderDashboard([makeSource()])

    expect(await screen.findByText('Applied role')).toBeTruthy()
    const applicationsCall = vi
      .mocked(api.listOffers)
      .mock.calls.map(([query]) => query)
      .find((query) => query?.has_application)
    expect(applicationsCall?.application_state).toBeUndefined()
    expect(applicationsCall?.include_hidden).toBe(true)
    expect(
      (screen.getByLabelText('Hide closed applications') as HTMLInputElement).checked,
    ).toBe(false)
  })

  it('restores the hide-closed toggle from the URL and applies it to Applications only', async () => {
    window.location.hash = '#/?closed=1'
    renderDashboard([makeSource()])

    await screen.findByText('Applied role')
    expect(api.listOffers).toHaveBeenCalledWith(
      expect.objectContaining({
        has_application: true,
        application_state: 'applied,interview,offer,accepted,turned_down',
      }),
    )
    expect(api.listOffers).toHaveBeenCalledWith(
      expect.objectContaining({
        application_state: 'saved',
        sort: 'saved',
      }),
    )
    const savedCall = vi
      .mocked(api.listOffers)
      .mock.calls.map(([query]) => query)
      .find((query) => query?.application_state === 'saved')
    expect(savedCall).not.toHaveProperty('offer_state')
    expect(
      (screen.getByLabelText('Hide closed applications') as HTMLInputElement).checked,
    ).toBe(true)
    expect(screen.getByRole('link', { name: /Show all/ }).getAttribute('href')).toBe(
      '#/offers?application_state=saved&sort=saved',
    )
  })

  it('ignores the old listing and application parameters', async () => {
    window.location.hash = '#/?listing=active&application=hide_negative'
    renderDashboard([makeSource()])

    await screen.findByText('Applied role')
    const applicationsCall = vi
      .mocked(api.listOffers)
      .mock.calls.map(([query]) => query)
      .find((query) => query?.has_application)
    expect(applicationsCall?.application_state).toBeUndefined()
    expect(applicationsCall?.include_hidden).toBe(true)
    expect(
      (screen.getByLabelText('Hide closed applications') as HTMLInputElement).checked,
    ).toBe(false)
    await waitFor(() => expect(window.location.hash).toBe('#/'))
  })

  it('persists the hide-closed toggle as closed=1', async () => {
    const user = userEvent.setup()
    renderDashboard([makeSource()])
    await screen.findByText('Applied role')

    await user.click(screen.getByLabelText('Hide closed applications'))
    await waitFor(() => expect(window.location.hash).toContain('closed=1'))
    expect(api.listOffers).toHaveBeenCalledWith(
      expect.objectContaining({
        has_application: true,
        application_state: 'applied,interview,offer,accepted,turned_down',
      }),
    )

    await user.click(screen.getByLabelText('Hide closed applications'))
    await waitFor(() => expect(window.location.hash).not.toContain('closed=1'))
  })

  it('restores the toggle after a reload or history navigation', async () => {
    window.location.hash = '#/?closed=1'
    const first = renderDashboard([makeSource()])
    expect(
      (await screen.findByLabelText('Hide closed applications') as HTMLInputElement).checked,
    ).toBe(true)
    first.unmount()

    window.location.hash = '#/'
    renderDashboard([makeSource()])
    expect(
      (await screen.findByLabelText('Hide closed applications') as HTMLInputElement).checked,
    ).toBe(false)
  })

  it('restores the applications page from the URL and requests its offset', async () => {
    window.location.hash = '#/?page=2'
    mockApplicationPages(57)
    renderDashboard([makeSource()])

    await screen.findByText('Applied role')
    const applicationsCall = vi
      .mocked(api.listOffers)
      .mock.calls.map(([query]) => query)
      .find((query) => query?.has_application && query.limit === 20)
    expect(applicationsCall).toMatchObject({ limit: 20, offset: 20 })
    expect(window.location.hash).toBe('#/?page=2')
  })

  it('writes the hide-closed filter and page as one dashboard query', async () => {
    window.location.hash = '#/?closed=1&page=2'
    mockApplicationPages(57)
    renderDashboard([makeSource()])

    await screen.findByText('Applied role')
    expect(window.location.hash).toBe('#/?closed=1&page=2')
  })

  it('resets the applications page to 1 when the hide-closed toggle changes', async () => {
    const user = userEvent.setup()
    window.location.hash = '#/?closed=1&page=2'
    mockApplicationPages(57)
    renderDashboard([makeSource()])
    await screen.findByText('Applied role')

    await user.click(screen.getByLabelText('Hide closed applications'))

    await waitFor(() => expect(window.location.hash).toBe('#/'))
    const lastApplicationsCall = vi
      .mocked(api.listOffers)
      .mock.calls.map(([query]) => query)
      .filter((query) => query?.has_application && query.limit === 20)
      .at(-1)
    expect(lastApplicationsCall).toMatchObject({ offset: 0 })
    expect(lastApplicationsCall?.application_state).toBeUndefined()
  })

  it('clamps a page beyond the last page without a refetch loop', async () => {
    window.location.hash = '#/?page=5'
    const total = 57
    const pageOffers = Array.from({ length: 20 }, (_, i) =>
      makeOffer({ id: i + 1, title: `Role ${i + 1}`, application_state: 'applied' }),
    )
    vi.mocked(api.listOffers).mockImplementation(async (query = {}) => {
      if (query.application_state === 'saved') {
        return { offers: [], total: 0, limit: 200, offset: 0 }
      }
      if (query.has_application && query.application_state === 'negative') {
        return { offers: [], total: 0, limit: 1, offset: 0 }
      }
      if (query.has_application && query.limit === 1) {
        return { offers: [], total, limit: 1, offset: 0 }
      }
      if (query.has_application) {
        const offset = query.offset ?? 0
        return {
          offers: offset === 40 ? pageOffers.slice(0, 17) : pageOffers,
          total,
          limit: 20,
          offset,
        }
      }
      return { offers: [], total: 0, limit: 50, offset: 0 }
    })
    renderDashboard([makeSource()])

    expect(await screen.findByText('Role 1')).toBeTruthy()
    await waitFor(() => expect(window.location.hash).toBe('#/?page=3'))
    const listOffsets = vi
      .mocked(api.listOffers)
      .mock.calls.map(([query]) => query)
      .filter((query) => query?.has_application && query.limit === 20)
      .map((query) => query?.offset)
    expect(listOffsets).toEqual([80, 40])
  })

  it('keeps toggle counts over every application, independent of the visible page', async () => {
    window.location.hash = '#/?page=2'
    mockApplicationPages(57, [applied], 8)
    renderDashboard([makeSource()])

    expect(await screen.findByText('Hide closed applications (8 of 57)')).toBeTruthy()
    const listCall = vi
      .mocked(api.listOffers)
      .mock.calls.map(([query]) => query)
      .find((query) => query?.has_application && query.limit === 20)
    expect(listCall).toMatchObject({ offset: 20 })
  })

  it('shows the visible range and total for the applications page', async () => {
    window.location.hash = '#/?page=2'
    mockApplicationPages(57)
    renderDashboard([makeSource()])

    expect(await screen.findByText('21–40 of 57')).toBeTruthy()
  })

  it('moves through pages and disables the boundary buttons', async () => {
    const user = userEvent.setup()
    mockApplicationPages(57)
    renderDashboard([makeSource()])

    expect(await screen.findByText('1–20 of 57')).toBeTruthy()
    expect((screen.getByRole('button', { name: '← Previous' }) as HTMLButtonElement).disabled).toBe(
      true,
    )
    expect((screen.getByRole('button', { name: 'Next →' }) as HTMLButtonElement).disabled).toBe(
      false,
    )

    await user.click(screen.getByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('21–40 of 57')).toBeTruthy()
    await waitFor(() => expect(window.location.hash).toBe('#/?page=2'))
    expect((screen.getByRole('button', { name: '← Previous' }) as HTMLButtonElement).disabled).toBe(
      false,
    )

    await user.click(screen.getByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('41–57 of 57')).toBeTruthy()
    await waitFor(() => expect(window.location.hash).toBe('#/?page=3'))
    expect((screen.getByRole('button', { name: 'Next →' }) as HTMLButtonElement).disabled).toBe(
      true,
    )

    await user.click(screen.getByRole('button', { name: '← Previous' }))
    expect(await screen.findByText('21–40 of 57')).toBeTruthy()
    await waitFor(() => expect(window.location.hash).toBe('#/?page=2'))
  })

  it('hides the applications pager when one page is enough', async () => {
    mockApplicationPages(20)
    renderDashboard([makeSource()])

    expect(await screen.findByText('Applied role')).toBeTruthy()
    expect(screen.queryByRole('button', { name: '← Previous' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Next →' })).toBeNull()
    expect(screen.queryByText(/^\d+–\d+ of 20$/)).toBeNull()
  })

  it('refreshes every filtered application, not only the visible page', async () => {
    const user = userEvent.setup()
    window.location.hash = '#/?page=2'
    const pageOne = makeOffer({ id: 40, title: 'Page one role', application_state: 'applied' })
    const pageTwo = makeOffer({ id: 41, title: 'Page two role', application_state: 'applied' })
    vi.mocked(api.listOffers).mockImplementation(async (query = {}) => {
      if (query.application_state === 'saved') {
        return { offers: [], total: 0, limit: 200, offset: 0 }
      }
      if (query.has_application && query.application_state === 'negative') {
        return { offers: [], total: 0, limit: 1, offset: 0 }
      }
      if (query.has_application && query.limit === 1) {
        return { offers: [], total: 57, limit: 1, offset: 0 }
      }
      if (query.has_application && query.limit === 200) {
        return { offers: [pageOne, pageTwo], total: 2, limit: 200, offset: query.offset ?? 0 }
      }
      if (query.has_application) {
        return { offers: [pageTwo], total: 57, limit: 20, offset: query.offset ?? 0 }
      }
      return { offers: [], total: 0, limit: 50, offset: 0 }
    })
    vi.mocked(api.getOffer).mockImplementation(async (id) =>
      makeDetail(id === pageOne.id ? pageOne : pageTwo, id === pageOne.id ? [1] : [2]),
    )
    const { onScanBatch } = renderDashboard([
      makeSource({ id: 1, name: 'Page one source' }),
      makeSource({ id: 2, name: 'Page two source' }),
    ])
    expect(await screen.findByText('Page two role')).toBeTruthy()

    await user.click(screen.getByRole('button', { name: 'Refresh' }))

    await waitFor(() => expect(onScanBatch).toHaveBeenCalledTimes(1))
    const targets = vi.mocked(onScanBatch).mock.calls[0][0] as Source[]
    expect(targets.map((s) => s.id)).toEqual([1, 2])
  })

  it('refreshes every filtered page while hiding closed applications', async () => {
    const user = userEvent.setup()
    window.location.hash = '#/?closed=1&page=2'
    const visibleStates = 'applied,interview,offer,accepted,turned_down'
    const pageOne = makeOffer({ id: 60, title: 'Page one role', application_state: 'applied' })
    const pageTwo = makeOffer({ id: 61, title: 'Page two role', application_state: 'applied' })
    const negative = makeOffer({ id: 62, title: 'Closed role', application_state: 'negative' })
    vi.mocked(api.listOffers).mockImplementation(async (query = {}) => {
      if (query.application_state === 'saved') {
        return { offers: [], total: 0, limit: 200, offset: 0 }
      }
      if (query.has_application && query.application_state === 'negative') {
        return { offers: [], total: 1, limit: 1, offset: 0 }
      }
      if (query.has_application && query.limit === 1) {
        return { offers: [], total: 57, limit: 1, offset: 0 }
      }
      if (query.has_application && query.limit === 200) {
        // The refresh query carries the hide-closed filter, so the negative
        // offer is not part of the set even though it meets has_application.
        const offers =
          query.application_state === visibleStates
            ? [pageOne, pageTwo]
            : [pageOne, pageTwo, negative]
        return { offers, total: offers.length, limit: 200, offset: query.offset ?? 0 }
      }
      if (query.has_application) {
        return { offers: [pageTwo], total: 57, limit: 20, offset: query.offset ?? 0 }
      }
      return { offers: [], total: 0, limit: 50, offset: 0 }
    })
    vi.mocked(api.getOffer).mockImplementation(async (id) => {
      if (id === pageOne.id) return makeDetail(pageOne, [1])
      if (id === pageTwo.id) return makeDetail(pageTwo, [2])
      return makeDetail(negative, [3])
    })
    const { onScanBatch } = renderDashboard([
      makeSource({ id: 1, name: 'Page one source' }),
      makeSource({ id: 2, name: 'Page two source' }),
      makeSource({ id: 3, name: 'Closed source' }),
    ])
    expect(await screen.findByText('Page two role')).toBeTruthy()
    expect(window.location.hash).toBe('#/?closed=1&page=2')

    await user.click(screen.getByRole('button', { name: 'Refresh' }))

    await waitFor(() => expect(onScanBatch).toHaveBeenCalledTimes(1))
    const targets = vi.mocked(onScanBatch).mock.calls[0][0] as Source[]
    expect(targets.map((s) => s.id)).toEqual([1, 2])
    const refreshCall = vi
      .mocked(api.listOffers)
      .mock.calls.map(([query]) => query)
      .find((query) => query?.has_application && query.limit === 200)
    expect(refreshCall?.application_state).toBe(visibleStates)
  })

  it('refreshes only the sources behind the visible applications', async () => {
    const user = userEvent.setup()
    window.location.hash = '#/?closed=1'
    const negative = makeOffer({ id: 11, title: 'Negative role', application_state: 'negative' })
    vi.mocked(api.listOffers).mockImplementation(async (query = {}) => {
      if (query.application_state === 'saved') {
        return { offers: [], total: 0, limit: 200, offset: 0 }
      }
      if (query.has_application) {
        const visible = query.application_state ? [applied] : [applied, negative]
        return { offers: visible, total: visible.length, limit: query.limit ?? 50, offset: 0 }
      }
      return { offers: [], total: 0, limit: 50, offset: 0 }
    })
    vi.mocked(api.getOffer).mockImplementation(async (id) =>
      makeDetail(id === applied.id ? applied : negative, id === applied.id ? [1] : [2]),
    )
    const { onScanBatch } = renderDashboard([
      makeSource({ id: 1, name: 'Visible source' }),
      makeSource({ id: 2, name: 'Hidden source' }),
    ])

    await user.click(await screen.findByRole('button', { name: 'Refresh' }))

    await waitFor(() => expect(onScanBatch).toHaveBeenCalledTimes(1))
    const targets = vi.mocked(onScanBatch).mock.calls[0][0] as Source[]
    expect(targets.map((s) => s.id)).toEqual([1])
  })

  it('uses a filter-aware empty state and refresh notice', async () => {
    const user = userEvent.setup()
    window.location.hash = '#/?closed=1'
    vi.mocked(api.listOffers).mockResolvedValue({ offers: [], total: 0, limit: 20, offset: 0 })
    const { onNotice } = renderDashboard([makeSource()])

    expect(await screen.findByText('No applications match this filter.')).toBeTruthy()
    await user.click(screen.getByRole('button', { name: 'Refresh' }))
    await waitFor(() =>
      expect(onNotice).toHaveBeenCalledWith('info', 'No applications match this filter.'),
    )
  })

  it('refreshes only the enabled sources behind applications', async () => {
    const user = userEvent.setup()
    const sources = [
      makeSource({ id: 1, name: 'App source' }),
      makeSource({ id: 2, name: 'Unrelated source' }),
      makeSource({ id: 3, name: 'Disabled source', enabled: false }),
    ]
    vi.mocked(api.getOffer).mockResolvedValue(makeDetail(applied, [1, 3, null]))
    const { onNotice, onScanBatch } = renderDashboard(sources)

    await user.click(await screen.findByRole('button', { name: 'Refresh' }))

    await waitFor(() => expect(onScanBatch).toHaveBeenCalledTimes(1))
    const targets = vi.mocked(onScanBatch).mock.calls[0][0] as Source[]
    expect(targets.map((s) => s.id)).toEqual([1])
    expect(onNotice).toHaveBeenCalledWith(
      'success',
      '1 source scanned: 0 new, 0 incomplete, 0 disappeared, 0 ghosted; 1 manual link(s) skipped (no fetchable source).',
    )
  })

  it('shows the closed count out of every application', async () => {
    mockApplicationCounts([applied], 20, 8)
    renderDashboard([makeSource()])

    expect(await screen.findByText('Hide closed applications (8 of 20)')).toBeTruthy()
    const countCall = vi
      .mocked(api.listOffers)
      .mock.calls.map(([query]) => query)
      .find((query) => query?.has_application && query.limit === 1)
    expect(countCall).toBeTruthy()
  })

  it('uses "hidden" in the count while hiding closed applications', async () => {
    window.location.hash = '#/?closed=1'
    mockApplicationCounts([applied], 20, 8)
    renderDashboard([makeSource()])

    expect(
      await screen.findByText('Hide closed applications (8 hidden of 20)'),
    ).toBeTruthy()
    const countCall = vi
      .mocked(api.listOffers)
      .mock.calls.map(([query]) => query)
      .find((query) => query?.has_application && query.application_state === 'negative')
    expect(countCall).toMatchObject({ has_application: true, application_state: 'negative', limit: 1 })
  })

  it('shows no count when there are no applications', async () => {
    vi.mocked(api.listOffers).mockResolvedValue({ offers: [], total: 0, limit: 50, offset: 0 })
    renderDashboard([makeSource()])

    expect(await screen.findByText('Hide closed applications')).toBeTruthy()
    expect(screen.queryByText(/of 0/)).toBeNull()
  })

  it('counts every application even when the visible list is truncated', async () => {
    mockApplicationCounts([applied], 20, 8)
    renderDashboard([makeSource()])

    expect(await screen.findByText('Hide closed applications (8 of 20)')).toBeTruthy()
    expect(screen.getByText('Applied role')).toBeTruthy()
  })

  it('shows the staleness badge in the Applications table', async () => {
    const warning = makeOffer({
      id: 30,
      title: 'Warning role',
      application_state: 'applied',
      staleness: { level: 'warn', days: 16, clock: 'state' },
    })
    mockApplicationCounts([warning], 1, 0)
    renderDashboard([makeSource()])

    expect(await screen.findByLabelText('Warn: Applied for 16 days')).toBeTruthy()
  })

  it('shows the interview count only on interviewing applications', async () => {
    const interviewing = makeOffer({
      id: 31,
      title: 'Interviewing role',
      application_state: 'interview',
      interview_count: 2,
      interview_dates: ['2026-12-09T10:00:00Z', '2026-12-12T14:00:00Z'],
    })
    const appliedRole = makeOffer({
      id: 32,
      title: 'Applied role',
      application_state: 'applied',
      interview_count: 1,
    })
    mockApplicationCounts([interviewing, appliedRole], 2, 0)
    renderDashboard([makeSource()])

    const badge = await screen.findByLabelText('2 interviews recorded')
    expect(badge.textContent).toBe('II')
    expect(badge.getAttribute('title')).toContain(fmtDateTime('2026-12-09T10:00:00Z'))
    const appliedRow = screen.getByText('Applied role').closest('tr') as HTMLElement
    expect(within(appliedRow).queryByLabelText('1 interview recorded')).toBeNull()
  })
})

// mockApplicationPages simulates a paged Applications list whose total is
// larger than one page and whose count-only requests stay separate.
function mockApplicationPages(total: number, offers: Offer[] = [applied], closed = 0) {
  vi.mocked(api.listOffers).mockImplementation(async (query = {}) => {
    if (query.application_state === 'saved') {
      return { offers: [], total: 0, limit: 200, offset: 0 }
    }
    if (query.has_application && query.application_state === 'negative') {
      return { offers: [], total: closed, limit: 1, offset: 0 }
    }
    if (query.has_application && query.limit === 1) {
      return { offers: [], total, limit: 1, offset: 0 }
    }
    if (query.has_application) {
      return { offers, total, limit: query.limit ?? 20, offset: query.offset ?? 0 }
    }
    return { offers: [], total: 0, limit: 50, offset: 0 }
  })
}

// mockApplicationCounts simulates a dashboard whose visible page is one row
// but whose total and negative totals are larger.
function mockApplicationCounts(visible: Offer[], total: number, closed: number) {
  vi.mocked(api.listOffers).mockImplementation(async (query = {}) => {
    if (query.application_state === 'saved') {
      return { offers: [], total: 0, limit: 200, offset: 0 }
    }
    if (query.has_application && query.application_state === 'negative') {
      return { offers: [], total: closed, limit: 1, offset: 0 }
    }
    if (query.has_application && query.limit === 1) {
      return { offers: [], total, limit: 1, offset: 0 }
    }
    if (query.has_application) {
      return { offers: visible, total, limit: query.limit ?? 20, offset: 0 }
    }
    return { offers: [], total: 0, limit: 50, offset: 0 }
  })
}
