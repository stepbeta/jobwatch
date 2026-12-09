import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { OfferPage } from './OfferPage'
import styles from '../styles.css?raw'
import { api } from '../api'
import {
  OFFER_TEMPLATE_KEY,
  defaultOfferTemplate,
  type SectionConfig,
  type SectionID,
} from '../layout/offerTemplate'
import type { Attachment, Contact, Note, OfferDetail, OfferDuplicate } from '../types'

vi.mock('../api', () => ({
  api: {
    getOffer: vi.fn(),
    patchOffer: vi.fn(),
    createEvent: vi.fn(),
    updateEvent: vi.fn(),
    deleteEvent: vi.fn(),
    createNote: vi.fn(),
    updateNote: vi.fn(),
    deleteNote: vi.fn(),
    getSnapshotText: vi.fn(),
    getSnapshotDiff: vi.fn(),
    listOffers: vi.fn(),
    mergeOffer: vi.fn(),
    splitOffer: vi.fn(),
    uploadAttachment: vi.fn(),
    deleteAttachment: vi.fn(),
    listContacts: vi.fn(),
    createContact: vi.fn(),
    updateContact: vi.fn(),
    deleteContact: vi.fn(),
  },
  errorMessage: (e: unknown) => (e instanceof Error ? e.message : String(e)),
}))

function makeAttachment(overrides: Partial<Attachment> = {}): Attachment {
  return {
    id: 3,
    offer_id: 7,
    sha256: '9f2c',
    kind: 'cv',
    filename: 'cv-2026.pdf',
    size: 122880,
    mime: 'application/pdf',
    attached_at: '2026-11-20T10:00:00Z',
    first_uploaded_at: '2026-10-02T09:00:00Z',
    pdf: {
      title: 'Acme CV',
      author: 'Alice Martin',
      producer: 'Test Producer',
      creation_date: '2026-10-02T08:30:00Z',
      modification_date: null,
      page_count: 2,
      version: '1.7',
    },
    download_url: '/api/offers/7/attachments/3/file',
    ...overrides,
  }
}

function makeContact(overrides: Partial<Contact> = {}): Contact {
  return {
    id: 4,
    offer_id: 7,
    name: 'Marie Dupont',
    role: 'Recruiter',
    link: 'mailto:marie@example.com',
    created_at: '2026-11-18T09:00:00Z',
    updated_at: '2026-11-20T14:00:00Z',
    ...overrides,
  }
}

function makeNote(overrides: Partial<Note> = {}): Note {
  return {
    id: 2,
    entity_type: 'offer',
    entity_id: 7,
    body: 'prep notes',
    pinned_event_id: 4,
    created_at: '2026-11-12T11:00:00Z',
    updated_at: null,
    ...overrides,
  }
}

function makeSnapshot(
  id: number,
  origin: 'scan' | 'manual',
  capturedAt: string,
  rawText: string,
) {
  return { id, origin, captured_at: capturedAt, text_length: rawText.length, raw_text: rawText }
}

function makeDetail(overrides: Partial<OfferDetail> = {}): OfferDetail {
  return {
    offer: {
      id: 7,
      company_id: 2,
      company_name: 'Acme',
      title: 'Site Reliability Engineer',
      location: 'Paris, France',
      remote_policy: 'remote',
      url: null,
      offer_state: 'active',
      application_state: 'applied',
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
    },
    company: {
      id: 2,
      name: 'Acme',
      name_normalized: 'acme',
      website: null,
      created_at: null,
      offer_count: 1,
      note_count: 0,
    },
    provenance: [],
    possible_duplicates: [],
    events: [
      {
        id: 4,
        offer_id: 7,
        type: 'interview',
        description: 'call with the team',
        occurred_at: '2026-11-12T10:00:00Z',
        created_at: null,
      },
    ],
    state_changes: [],
    notes: [makeNote()],
    attachments: [],
    contacts: [],
    snapshots: [],
    latest_snapshot: null,
    snapshot_diff: null,
    snapshot_count: 0,
    ...overrides,
  }
}

function makeStateChange(overrides: Partial<OfferDetail['state_changes'][number]> = {}) {
  return {
    id: 1,
    offer_id: 7,
    from_state: 'none' as const,
    to_state: 'applied' as const,
    occurred_at: '2026-11-01T09:00:00Z',
    recorded_at: '2026-11-01T09:00:00Z',
    source: 'manual' as const,
    event_id: null,
    duration_seconds: null,
    ...overrides,
  }
}

function storeTemplate(
  overrides: Partial<Record<SectionID, Partial<SectionConfig>>> = {},
  order?: SectionID[],
): void {
  const base = defaultOfferTemplate()
  const byID = new Map(base.sections.map((section) => [section.id, section]))
  const ids = order ?? base.sections.map((section) => section.id)
  const sections = ids.map((id) => ({ ...byID.get(id)!, ...overrides[id] }))
  window.localStorage.setItem(
    OFFER_TEMPLATE_KEY,
    JSON.stringify({ version: 1, sections }),
  )
}

function renderPage() {
  const onNotice = vi.fn()
  const view = render(<OfferPage id={7} onNotice={onNotice} />)
  return { ...view, onNotice }
}

beforeEach(() => {
  vi.clearAllMocks()
  window.localStorage.clear()
  vi.mocked(api.getOffer).mockResolvedValue(makeDetail())
  vi.mocked(api.uploadAttachment).mockResolvedValue({ attachment: makeAttachment() })
  vi.mocked(api.deleteAttachment).mockResolvedValue(undefined)
  vi.mocked(api.getSnapshotDiff).mockResolvedValue({
    snapshot_diff: {
      from: { id: 1, captured_at: '2026-11-01T00:00:00Z' },
      to: { id: 2, captured_at: '2026-11-02T00:00:00Z' },
      lines: [],
    },
  })
  vi.mocked(api.createContact).mockResolvedValue({ contact: makeContact() })
  vi.mocked(api.updateContact).mockResolvedValue({ contact: makeContact() })
  vi.mocked(api.deleteContact).mockResolvedValue(undefined)
  vi.mocked(api.createEvent).mockResolvedValue({
    event: {
      id: 9,
      offer_id: 7,
      type: 'cv_sent',
      description: null,
      occurred_at: '2026-11-01T00:00:00Z',
      created_at: null,
    },
    application_state: 'none',
    state_changed: false,
  })
})

describe('OfferPage timeline events', () => {
  it('saves a backdated event from the inline editor', async () => {
    const user = userEvent.setup()
    renderPage()

    const editButton = await screen.findByRole('button', { name: 'Edit event' })
    const row = editButton.closest('li') as HTMLElement
    await user.click(editButton)

    fireEvent.change(within(row).getByLabelText('Type'), { target: { value: 'cv_sent' } })
    fireEvent.change(within(row).getByLabelText('Occurred at date'), {
      target: { value: '2026-11-01' },
    })
    fireEvent.change(within(row).getByLabelText('Occurred at time (optional)'), {
      target: { value: '' },
    })
    fireEvent.change(within(row).getByLabelText('Description'), {
      target: { value: 'sent again' },
    })
    await user.click(within(row).getByRole('button', { name: 'Save' }))

    await waitFor(() =>
      expect(api.updateEvent).toHaveBeenCalledWith(7, 4, {
        type: 'cv_sent',
        description: 'sent again',
        occurred_at: new Date('2026-11-01T00:00').toISOString(),
      }),
    )
  })

  it('discards the edit without a request when cancelled', async () => {
    const user = userEvent.setup()
    renderPage()

    const editButton = await screen.findByRole('button', { name: 'Edit event' })
    const row = editButton.closest('li') as HTMLElement
    await user.click(editButton)
    await user.click(within(row).getByRole('button', { name: 'Cancel' }))

    expect(api.updateEvent).not.toHaveBeenCalled()
    expect(within(row).getByText('call with the team')).toBeTruthy()
  })

  it('records a rejection instead of a message when the shortcut is used', async () => {
    const user = userEvent.setup()
    renderPage()

    await screen.findByRole('button', { name: 'Add event' })
    fireEvent.change(screen.getByLabelText('Type'), { target: { value: 'message_received' } })
    await user.click(await screen.findByLabelText('This is a rejection'))
    await user.click(screen.getByRole('button', { name: 'Add event' }))

    await waitFor(() =>
      expect(api.createEvent).toHaveBeenCalledWith(
        7,
        expect.objectContaining({ type: 'rejected' }),
      ),
    )
  })

  it('announces the application state change after adding an event', async () => {
    const user = userEvent.setup()
    vi.mocked(api.createEvent).mockResolvedValue({
      event: {
        id: 9,
        offer_id: 7,
        type: 'cv_sent',
        description: null,
        occurred_at: '2026-11-01T00:00:00Z',
        created_at: null,
      },
      application_state: 'applied',
      state_changed: true,
    })
    const { onNotice } = renderPage()

    await screen.findByRole('button', { name: 'Add event' })
    await user.click(screen.getByRole('button', { name: 'Add event' }))

    await waitFor(() =>
      expect(onNotice).toHaveBeenCalledWith(
        'success',
        'Timeline event added. Application state is now Applied.',
      ),
    )
  })

  it('shows a pinned-note cue with the event type and date and highlights the event', async () => {
    const user = userEvent.setup()
    renderPage()

    const cue = await screen.findByRole('button', { name: /Interview ·/ })
    expect(cue.textContent).toContain('Interview ·')

    await user.click(cue)
    expect(document.getElementById('event-4')?.className).toContain('timeline-highlight')
  })

  it('marks an event with its pinned-note count and expands the notes inline', async () => {
    const user = userEvent.setup()
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({
        notes: [
          makeNote({ id: 2, body: 'prep notes' }),
          makeNote({ id: 3, body: 'ask about on-call' }),
        ],
      }),
    )
    renderPage()

    const marker = await screen.findByTitle('2 pinned notes')
    const row = document.getElementById('event-4') as HTMLElement
    expect(within(row).queryByText('ask about on-call')).toBeNull()

    await user.click(marker)
    expect(within(row).getByText('prep notes')).toBeTruthy()
    expect(within(row).getByText('ask about on-call')).toBeTruthy()
  })

  it('clears the note pin display after deleting the pinned event', async () => {
    const user = userEvent.setup()
    vi.mocked(api.getOffer)
      .mockResolvedValueOnce(makeDetail())
      .mockResolvedValueOnce(
        makeDetail({
          events: [],
          notes: [makeNote({ pinned_event_id: null })],
        }),
      )
    vi.mocked(api.deleteEvent).mockResolvedValue(undefined)
    renderPage()

    expect(await screen.findByTitle('Show this event in the timeline')).toBeTruthy()
    await user.click(screen.getByRole('button', { name: 'Delete event' }))

    const dialog = await screen.findByRole('dialog')
    await user.click(within(dialog).getByRole('button', { name: 'Delete event' }))

    await waitFor(() => expect(api.deleteEvent).toHaveBeenCalledWith(7, 4))
    await waitFor(() =>
      expect(screen.queryByTitle('Show this event in the timeline')).toBeNull(),
    )
    expect(screen.getByText('prep notes')).toBeTruthy()
  })
})

describe('OfferPage header', () => {
  it('keeps the title and badges in one header row with metadata below', async () => {
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({
        provenance: [
          {
            id: 1,
            source_id: 1,
            source_name: 'Acme board',
            external_uid: 'uid-1',
            url: 'https://boards.greenhouse.io/acme/jobs/1',
            first_seen_at: '2026-11-01T00:00:00Z',
            last_seen_at: '2026-11-02T00:00:00Z',
          },
          {
            id: 2,
            source_id: 2,
            source_name: 'Acme careers',
            external_uid: null,
            url: 'https://acme.example/jobs/1',
            first_seen_at: '2026-11-01T00:00:00Z',
            last_seen_at: '2026-11-03T00:00:00Z',
          },
        ],
      }),
    )
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    const header = document.querySelector('section.offer-header') as HTMLElement
    expect(header).toBeTruthy()
    expect(document.querySelector('details.panel.offer-header')).toBeNull()

    const titleRow = header.querySelector('.offer-title-row') as HTMLElement
    expect(
      within(titleRow).getByRole('heading', { name: 'Site Reliability Engineer' }),
    ).toBeTruthy()
    expect(within(titleRow).getByText('Title 80')).toBeTruthy()
    expect(within(titleRow).getByText('Location 80')).toBeTruthy()
    expect(within(titleRow).getByTitle(/Full remote — accepted/)).toBeTruthy()

    const meta = header.querySelector('.offer-meta') as HTMLElement
    expect(meta.textContent).toContain('Paris, France')
    expect(meta.textContent).toContain('Full remote')
    expect(meta.textContent).toContain('first seen')
    expect(meta.textContent).toContain('0 description versions')
    expect(meta.querySelector('.badges')).toBeNull()

    expect(within(header).getByLabelText('Application')).toBeTruthy()
    expect(within(header).getByLabelText('Offer')).toBeTruthy()
    expect(within(header).getByLabelText('Location')).toBeTruthy()
    expect(within(header).getByRole('button', { name: 'Save' })).toBeTruthy()
    expect(within(header).getByRole('button', { name: 'Merge into another offer…' })).toBeTruthy()
    expect(within(header).getByRole('button', { name: 'Split offer…' })).toBeTruthy()

    // Provenance moved out of the header into its own panel.
    const links = document.querySelector('details#links') as HTMLElement
    expect(links).toBeTruthy()
    expect(header.contains(links)).toBe(false)
    expect(within(links).getByText('boards.greenhouse.io')).toBeTruthy()
    expect(within(links).getByText(/Acme board/)).toBeTruthy()
    expect(within(links).getByText(/uid-1/)).toBeTruthy()

    // Full width: no header grid, and the title row wraps on narrow screens.
    expect(styles).not.toMatch(/\.offer-header\s*\{/)
    expect(styles).toMatch(/\.offer-title-row\s*\{[^}]*flex-wrap:\s*wrap;/)
  })
})

describe('OfferPage links and duplicates', () => {
  const provenance = [
    {
      id: 1,
      source_id: 1,
      source_name: 'Acme board',
      external_uid: 'uid-1',
      url: 'https://boards.greenhouse.io/acme/jobs/1',
      first_seen_at: '2026-11-01T00:00:00Z',
      last_seen_at: '2026-11-02T00:00:00Z',
    },
    {
      id: 2,
      source_id: 2,
      source_name: 'Acme careers',
      external_uid: null,
      url: 'https://acme.example/jobs/1',
      first_seen_at: '2026-11-01T00:00:00Z',
      last_seen_at: '2026-11-03T00:00:00Z',
    },
  ]
  const candidate: OfferDuplicate = {
    id: 9,
    title: 'Site Reliability Engineer',
    location: 'Lyon',
    url: 'https://acme.example/jobs/9',
    offer_state: 'active',
    application_state: 'none',
    last_seen_at: '2026-11-02T00:00:00Z',
    sources: ['Acme board', 'Manual import'],
  }

  function linksPanel(): HTMLDetailsElement {
    return document.querySelector('details#links') as HTMLDetailsElement
  }

  it('reports links and possible duplicates in the collapsed summary', async () => {
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({ provenance, possible_duplicates: [candidate] }),
    )
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    const panel = linksPanel()
    expect(panel).toBeTruthy()
    expect(panel.open).toBe(false)
    const summary = panel.querySelector('summary') as HTMLElement
    expect(summary.textContent).toContain('Links & duplicates')
    expect(summary.textContent).toContain('2 link(s)')
    expect(summary.textContent).toContain('1 possible duplicate(s)')
  })

  it('expands to the provenance cards, duplicate rows and split controls', async () => {
    const user = userEvent.setup()
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({ provenance, possible_duplicates: [candidate] }),
    )
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    const panel = linksPanel()
    await user.click(panel.querySelector('summary') as HTMLElement)
    expect(panel.open).toBe(true)

    expect(within(panel).getByText('boards.greenhouse.io')).toBeTruthy()
    expect(within(panel).getByText(/Acme board · uid uid-1/)).toBeTruthy()
    expect(within(panel).getByText('Acme board · Manual import')).toBeTruthy()
    expect(within(panel).getByText('Possible duplicate offers')).toBeTruthy()
    expect(within(panel).getByText('Site Reliability Engineer')).toBeTruthy()

    await user.click(screen.getByRole('button', { name: 'Split offer…' }))
    expect(within(panel).getByText('Split selected links')).toBeTruthy()
    expect(within(panel).getByLabelText('New offer title')).toBeTruthy()
    expect(within(panel).getByLabelText('New offer location')).toBeTruthy()
  })

  it('says so when there is no provenance but keeps the duplicate rows', async () => {
    const user = userEvent.setup()
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({ possible_duplicates: [candidate] }),
    )
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    const panel = linksPanel()
    expect(panel.querySelector('summary')?.textContent).toContain('0 link(s)')
    await user.click(panel.querySelector('summary') as HTMLElement)
    expect(within(panel).getByText('No provenance rows.')).toBeTruthy()
    expect(within(panel).getByText('Possible duplicate offers')).toBeTruthy()
  })

  it('opens the merge picker from a duplicate row and preselects it', async () => {
    const user = userEvent.setup()
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({ provenance, possible_duplicates: [candidate] }),
    )
    const peer: OfferDetail['offer'] = {
      ...makeDetail().offer,
      id: 9,
      title: 'Site Reliability Engineer',
      location: 'Lyon',
      application_state: 'none',
    }
    const unrelated: OfferDetail['offer'] = {
      ...makeDetail().offer,
      id: 11,
      title: 'Platform Engineer',
      location: 'Paris',
    }
    vi.mocked(api.listOffers).mockResolvedValue({
      offers: [unrelated, peer],
      total: 2,
      limit: 200,
      offset: 0,
    })
    vi.mocked(api.mergeOffer).mockResolvedValue({
      offer: peer,
      merged_offer_id: 7,
      moved_provenance: 1,
      moved_events: 0,
      moved_notes: 0,
      moved_snapshots: 0,
      moved_state_changes: 0,
    })
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    const panel = linksPanel()
    await user.click(panel.querySelector('summary') as HTMLElement)
    await user.click(within(panel).getByRole('button', { name: 'Merge Site Reliability Engineer' }))
    await waitFor(() =>
      expect(api.listOffers).toHaveBeenCalledWith({
        company_id: 2,
        include_hidden: true,
        limit: 200,
      }),
    )
    const select = (await screen.findByLabelText('Merge into')) as HTMLSelectElement
    await waitFor(() => expect(select.value).toBe('9'))
    expect(
      within(select).getByRole('option', {
        name: /possible duplicate: Acme board · Manual import/,
      }),
    ).toBeTruthy()

    await user.click(screen.getByRole('button', { name: 'Merge offers' }))
    await waitFor(() => expect(api.mergeOffer).toHaveBeenCalledWith(7, 9))
  })

  it('hides the duplicate section and its count without candidates', async () => {
    const user = userEvent.setup()
    vi.mocked(api.getOffer).mockResolvedValue(makeDetail({ provenance }))
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    const panel = linksPanel()
    expect(panel.querySelector('summary')?.textContent).not.toContain('possible duplicate')
    await user.click(panel.querySelector('summary') as HTMLElement)
    expect(within(panel).queryByText('Possible duplicate offers')).toBeNull()
  })

  it('dismisses one candidate, persists it and changes no data', async () => {
    const user = userEvent.setup()
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({ provenance, possible_duplicates: [candidate] }),
    )
    const first = renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    await user.click(linksPanel().querySelector('summary') as HTMLElement)
    await user.click(within(linksPanel()).getByRole('button', { name: 'Dismiss Site Reliability Engineer' }))

    expect(within(linksPanel()).queryByText('Possible duplicate offers')).toBeNull()
    expect(linksPanel().querySelector('summary')?.textContent).not.toContain(
      'possible duplicate',
    )
    expect(
      JSON.parse(
        window.localStorage.getItem('jobwatch.dismissed-offer-duplicates:7') ?? 'null',
      ),
    ).toEqual([9])
    // Advisory only: no write and no reload.
    expect(api.patchOffer).not.toHaveBeenCalled()
    expect(api.mergeOffer).not.toHaveBeenCalled()
    expect(api.getOffer).toHaveBeenCalledTimes(1)

    // Dismissal survives a reload.
    first.unmount()
    renderPage()
    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    await user.click(linksPanel().querySelector('summary') as HTMLElement)
    expect(within(linksPanel()).queryByText('Possible duplicate offers')).toBeNull()
  })

  it('dismisses all candidates and keeps the panel available', async () => {
    const user = userEvent.setup()
    const other: OfferDuplicate = { ...candidate, id: 10, location: 'Nantes' }
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({ provenance, possible_duplicates: [candidate, other] }),
    )
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    await user.click(linksPanel().querySelector('summary') as HTMLElement)
    await user.click(within(linksPanel()).getByRole('button', { name: 'Dismiss all duplicates' }))

    expect(within(linksPanel()).queryByText('Possible duplicate offers')).toBeNull()
    expect(
      JSON.parse(
        window.localStorage.getItem('jobwatch.dismissed-offer-duplicates:7') ?? 'null',
      ),
    ).toEqual([9, 10])
    expect(linksPanel().querySelector('summary')?.textContent).toContain('2 link(s)')
  })

  it('scopes dismissal to the current offer', async () => {
    const user = userEvent.setup()
    const base = makeDetail()
    const candidateOfSeven: OfferDuplicate = {
      ...candidate,
      id: 7,
      location: 'Paris',
      sources: ['Acme careers'],
    }
    vi.mocked(api.getOffer).mockImplementation((offerID) =>
      Promise.resolve(
        offerID === 9
          ? {
              ...base,
              offer: { ...base.offer, id: 9 },
              possible_duplicates: [candidateOfSeven],
            }
          : { ...base, provenance, possible_duplicates: [candidate] },
      ),
    )

    const first = renderPage()
    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    await user.click(linksPanel().querySelector('summary') as HTMLElement)
    await user.click(within(linksPanel()).getByRole('button', { name: 'Dismiss Site Reliability Engineer' }))
    expect(
      window.localStorage.getItem('jobwatch.dismissed-offer-duplicates:7'),
    ).not.toBeNull()

    first.unmount()
    render(<OfferPage id={9} onNotice={vi.fn()} />)
    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    // Offer 9 has its own dismissal list, so its suggestion stays visible.
    expect(linksPanel().querySelector('summary')?.textContent).toContain(
      '1 possible duplicate(s)',
    )
    await user.click(linksPanel().querySelector('summary') as HTMLElement)
    expect(within(linksPanel()).getByText('Acme careers')).toBeTruthy()
  })
})

describe('OfferPage description panel', () => {
  it('starts collapsed under the header with versions, recency and a one-line preview', async () => {
    const first = makeSnapshot(1, 'scan', '2026-11-01T00:00:00Z', 'first description')
    const second = makeSnapshot(2, 'scan', '2026-11-10T00:00:00Z', 'second description')
    const latest = makeSnapshot(3, 'manual', '2026-11-20T00:00:00Z', 'Platform work\nsecond line')
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({
        snapshots: [first, second, latest],
        latest_snapshot: {
          id: 3,
          origin: 'manual',
          raw_text: 'Platform work\nsecond line',
          captured_at: '2026-11-20T00:00:00Z',
        },
        snapshot_count: 3,
      }),
    )
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    const panel = document.querySelector('details#description') as HTMLDetailsElement
    expect(panel).toBeTruthy()
    expect(panel.open).toBe(false)
    const header = document.querySelector('section.offer-header') as HTMLElement
    const grid = header.nextElementSibling as HTMLElement
    expect(grid.className).toContain('section-grid')
    expect(grid.firstElementChild?.getAttribute('data-section')).toBe('description')
    expect(grid.firstElementChild?.firstElementChild).toBe(panel)

    const summary = panel.querySelector('summary') as HTMLElement
    expect(summary.textContent).toContain('3 version(s)')
    expect(summary.textContent).toContain('last updated')
    expect(summary.textContent).toContain('Platform work')
    expect(summary.textContent).not.toContain('second line')
    expect(within(summary).queryByRole('button')).toBeNull()
  })

  it('expands to the version navigation, text, diff and edit control', async () => {
    const user = userEvent.setup()
    const first = makeSnapshot(1, 'scan', '2026-11-01T00:00:00Z', 'first description')
    const latest = makeSnapshot(2, 'manual', '2026-11-02T00:00:00Z', 'latest description')
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({
        snapshots: [first, latest],
        latest_snapshot: {
          id: 2,
          origin: 'manual',
          raw_text: 'latest description',
          captured_at: '2026-11-02T00:00:00Z',
        },
        snapshot_count: 2,
      }),
    )
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    const panel = document.querySelector('details#description') as HTMLDetailsElement
    await user.click(panel.querySelector('summary') as HTMLElement)
    expect(panel.open).toBe(true)
    expect(within(panel).getByText('Version 2 of 2')).toBeTruthy()
    expect(within(panel).getByLabelText('Version')).toBeTruthy()
    expect(within(panel).getByRole('button', { name: 'Older version' })).toBeTruthy()
    expect(within(panel).getByRole('button', { name: 'Newer version' })).toBeTruthy()
    expect(panel.querySelector('.snapshot-viewer pre')?.textContent).toBe('latest description')
    expect(within(panel).getByText(/Changes from version 1/)).toBeTruthy()
    expect(within(panel).getByRole('button', { name: 'Edit description' })).toBeTruthy()
  })

  it('edits the description through the shared Edit/View toggle and saves a manual snapshot', async () => {
    const user = userEvent.setup()
    const snap = {
      id: 3,
      origin: 'scan' as const,
      raw_text: 'old description',
      captured_at: '2026-11-01T00:00:00Z',
    }
    const withSnapshot = makeDetail({
      snapshots: [{ id: 3, origin: 'scan', captured_at: snap.captured_at, text_length: 15, raw_text: 'old description' }],
      latest_snapshot: snap,
      snapshot_count: 1,
    })
    vi.mocked(api.getOffer).mockResolvedValue(withSnapshot)
    vi.mocked(api.patchOffer).mockResolvedValue({ offer: withSnapshot.offer })
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    const snapshotPanel = document.querySelector('details#description') as HTMLElement
    await user.click(snapshotPanel.querySelector('summary') as HTMLElement)
    await user.click(within(snapshotPanel).getByRole('button', { name: 'Edit description' }))
    expect(within(snapshotPanel).getByRole('tab', { name: 'Edit' })).toBeTruthy()
    expect(within(snapshotPanel).getByRole('tab', { name: 'View' })).toBeTruthy()

    const textarea = within(snapshotPanel).getByLabelText('Description') as HTMLTextAreaElement
    expect(textarea.value).toBe('old description')
    await user.clear(textarea)
    await user.type(textarea, 'new description')
    await user.click(within(snapshotPanel).getByRole('tab', { name: 'View' }))
    expect(within(snapshotPanel).getByText('new description')).toBeTruthy()

    await user.click(within(snapshotPanel).getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(api.patchOffer).toHaveBeenCalledWith(7, { description: 'new description' }),
    )
  })

  it('offers an add entry point when no description was captured', async () => {
    const user = userEvent.setup()
    const base = makeDetail()
    vi.mocked(api.patchOffer).mockResolvedValue({ offer: base.offer })
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    const panel = document.querySelector('details#description') as HTMLDetailsElement
    expect(panel.open).toBe(false)
    expect(panel.querySelector('summary')?.textContent).toContain('not captured yet')

    await user.click(panel.querySelector('summary') as HTMLElement)
    const add = within(panel).getByRole('button', { name: 'Add description' })
    expect(add).toBeTruthy()
    await user.click(add)
    const textarea = within(panel).getByLabelText('Description') as HTMLTextAreaElement
    expect(textarea.value).toBe('')
    await user.type(textarea, 'fresh description')
    await user.click(within(panel).getByRole('button', { name: 'Save' }))

    await waitFor(() =>
      expect(api.patchOffer).toHaveBeenCalledWith(7, { description: 'fresh description' }),
    )
  })
})

describe('OfferPage classification signals', () => {
  it('shows title and location affinity with term reasons and the remote badge', async () => {    const base = makeDetail()
    vi.mocked(api.getOffer).mockResolvedValue({
      ...base,
      offer: {
        ...base.offer,
        title_affinity: 85,
        location_affinity: 15,
        match_reasons: {
          title: [{ term: 'site reliability', weight: 60, bucket: 'strong_positive' }],
          location: {
            score: 15,
            winner: {
              alternative: 'Remote - Europe',
              place: 'Europe',
              axis: 'window',
              value: 15,
              policy: 'remote',
            },
            alternatives: [
              { alternative: 'Berlin, Germany', place: 'Berlin', axis: 'live', value: -40 },
              { alternative: 'Remote - Europe', place: 'Europe', axis: 'window', value: 15 },
            ],
            unmapped: ['Israel'],
            source: 'location',
          },
        },
      },
    })
    renderPage()

    expect(await screen.findByText('Title 85')).toBeTruthy()
    expect(screen.getByText('Location 15')).toBeTruthy()
    expect(screen.getByTitle(/Strong positive "site reliability" \(\+60\)/)).toBeTruthy()
    expect(screen.getByTitle(/\* Remote - Europe — Europe \(window \+15\) \[Full remote\]/)).toBeTruthy()
    expect(screen.getByTitle(/Berlin, Germany — Berlin \(live -40\)/)).toBeTruthy()
    expect(screen.getByTitle(/Unmapped: Israel/)).toBeTruthy()
    expect(screen.getByTitle(/Full remote — accepted/)).toBeTruthy()
  })

  it('marks the description fallback in the location tooltip', async () => {
    const base = makeDetail()
    vi.mocked(api.getOffer).mockResolvedValue({
      ...base,
      offer: {
        ...base.offer,
        location: 'Israel',
        location_affinity: 15,
        match_reasons: {
          title: [],
          location: {
            score: 15,
            winner: {
              alternative: 'Paris, France',
              place: 'Paris',
              axis: 'live',
              value: 15,
              policy: 'unknown',
            },
            alternatives: [
              { alternative: 'Paris, France', place: 'Paris', axis: 'live', value: 15 },
            ],
            unmapped: ['Israel'],
            source: 'description',
          },
        },
      },
    })
    renderPage()

    expect(await screen.findByText('Location 15')).toBeTruthy()
    expect(screen.getByTitle(/From the description \(the location resolved no place\)/)).toBeTruthy()
  })

  it('shows a not-accepted remote policy from the profile', async () => {
    const base = makeDetail()
    vi.mocked(api.getOffer).mockResolvedValue({
      ...base,
      offer: { ...base.offer, remote_policy: 'hybrid', remote_policy_accepted: false },
    })
    renderPage()

    expect(await screen.findByTitle(/Hybrid — not accepted/)).toBeTruthy()
  })
})

describe('OfferPage browser identity', () => {
  it('titles the page with the offer and company but never the state', async () => {
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    await waitFor(() =>
      expect(document.title).toBe('Site Reliability Engineer — Acme · JobWatch'),
    )
    expect(document.title).not.toContain('Applied')
  })

  it('uses the loading fallback title until the offer is known', () => {
    vi.mocked(api.getOffer).mockReturnValue(new Promise(() => {}))
    renderPage()

    expect(document.title).toBe('Offer — JobWatch')
  })

  it('shows the state favicon and restores the default on unmount', async () => {
    const base = makeDetail()
    vi.mocked(api.getOffer).mockResolvedValue({
      ...base,
      offer: { ...base.offer, application_state: 'interview' },
    })
    const { unmount } = renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    const link = document.querySelector('link[rel~="icon"]') as HTMLLinkElement
    await waitFor(() =>
      expect(decodeURIComponent(link.getAttribute('href') ?? '')).toContain('#7c3aed'),
    )

    unmount()
    expect(link.getAttribute('href')).toBe('/favicon.svg')
  })

  it('updates the favicon when the application state changes', async () => {
    const user = userEvent.setup()
    const base = makeDetail()
    vi.mocked(api.getOffer)
      .mockResolvedValueOnce(base)
      .mockResolvedValueOnce({
        ...base,
        offer: { ...base.offer, application_state: 'interview' },
      })
    vi.mocked(api.patchOffer).mockResolvedValue({ offer: base.offer })
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    const link = document.querySelector('link[rel~="icon"]') as HTMLLinkElement
    expect(link.getAttribute('href')).toMatch(/^data:image\/svg\+xml,/)

    await user.selectOptions(screen.getByLabelText('Application'), 'interview')
    await user.click(screen.getByRole('button', { name: 'Save' }))

    await waitFor(() =>
      expect(decodeURIComponent(link.getAttribute('href') ?? '')).toContain('#7c3aed'),
    )
    expect(api.patchOffer).toHaveBeenCalledWith(
      7,
      expect.objectContaining({ application_state: 'interview' }),
    )
  })
})

describe('OfferPage documents', () => {
  it('shows the empty state and the upload row when nothing is attached', async () => {
    renderPage()

    expect(await screen.findByText('No document is attached.')).toBeTruthy()
    expect(
      (screen.getByRole('button', { name: 'Upload' }) as HTMLButtonElement).disabled,
    ).toBe(true)
    expect(screen.queryByRole('button', { name: '+ Add another' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Detach' })).toBeNull()
  })

  it('enables the upload action only once a PDF is chosen, and can clear the choice', async () => {
    const user = userEvent.setup()
    renderPage()

    const upload = (await screen.findByRole('button', { name: 'Upload' })) as HTMLButtonElement
    expect(upload.disabled).toBe(true)
    expect(screen.getByText('Choose PDF…')).toBeTruthy()

    const file = new File(['%PDF-1.7\n'], 'letter.pdf', { type: 'application/pdf' })
    await user.upload(screen.getByLabelText('PDF file') as HTMLInputElement, file)

    expect(upload.disabled).toBe(false)
    const chip = screen.getByText('letter.pdf').closest('.file-chip') as HTMLElement
    expect(chip).toBeTruthy()
    expect(within(chip).getByText('9 B')).toBeTruthy()
    // The chooser button is replaced by the chip.
    expect(screen.queryByText('Choose PDF…')).toBeNull()

    await user.click(screen.getByRole('button', { name: 'Remove chosen file' }))
    expect(upload.disabled).toBe(true)
    expect(screen.queryByText('letter.pdf')).toBeNull()
    expect(screen.getByText('Choose PDF…')).toBeTruthy()
  })

  it('starts collapsed and keeps the file count in the summary', async () => {
    const user = userEvent.setup()
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({
        attachments: [
          makeAttachment(),
          makeAttachment({ id: 5, sha256: 'beef', filename: 'cv-2026-v2.pdf' }),
        ],
      }),
    )
    renderPage()

    await screen.findByText('cv-2026.pdf')
    const panel = document.getElementById('documents') as HTMLDetailsElement
    expect(panel.tagName).toBe('DETAILS')
    expect(panel.open).toBe(false)
    const summary = panel.querySelector('summary') as HTMLElement
    expect(summary.textContent).toContain('Documents')
    expect(summary.textContent).toContain('2 file(s)')
    expect(within(summary).queryByRole('button')).toBeNull()

    await user.click(summary)
    expect(panel.open).toBe(true)
    expect(within(panel).getByRole('button', { name: 'Add another document' })).toBeTruthy()
  })

  it('reveals the upload row through Add another when documents exist', async () => {
    const user = userEvent.setup()
    vi.mocked(api.getOffer).mockResolvedValue(makeDetail({ attachments: [makeAttachment()] }))
    renderPage()

    await screen.findByText('cv-2026.pdf')
    expect(screen.queryByRole('button', { name: 'Upload' })).toBeNull()

    await user.click(screen.getByRole('button', { name: 'Add another document' }))
    expect(screen.getByRole('button', { name: 'Upload' })).toBeTruthy()
  })

  it('filters documents by kind and shows the counts', async () => {
    const user = userEvent.setup()
    const cvA = makeAttachment()
    const cvB = makeAttachment({ id: 5, filename: 'cv-2026-v2.pdf', sha256: 'beef' })
    const letter = makeAttachment({
      id: 4,
      kind: 'cover_letter',
      filename: 'letter.pdf',
      download_url: '/api/offers/7/attachments/4/file',
    })
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({ attachments: [cvA, cvB, letter] }),
    )
    renderPage()

    await screen.findByText('cv-2026.pdf')
    const filters = screen.getByRole('group', { name: 'Filter documents by kind' })
    expect(within(filters).getByRole('button', { name: 'All 3' })).toBeTruthy()
    expect(within(filters).getByRole('button', { name: 'CV 2' })).toBeTruthy()
    expect(within(filters).getByRole('button', { name: 'Cover letter 1' })).toBeTruthy()

    await user.click(within(filters).getByRole('button', { name: 'CV 2' }))
    expect(screen.getByText('cv-2026.pdf')).toBeTruthy()
    expect(screen.getByText('cv-2026-v2.pdf')).toBeTruthy()
    expect(screen.queryByText('letter.pdf')).toBeNull()

    await user.click(within(filters).getByRole('button', { name: 'All 3' }))
    expect(screen.getByText('letter.pdf')).toBeTruthy()
  })

  it('hides the kind filters when every document has the same kind', async () => {
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({
        attachments: [makeAttachment(), makeAttachment({ id: 5, sha256: 'beef', filename: 'cv-2026-v2.pdf' })],
      }),
    )
    renderPage()

    await screen.findByText('cv-2026.pdf')
    expect(screen.queryByRole('group', { name: 'Filter documents by kind' })).toBeNull()
  })

  it('lists two documents with kind, size, pages and a download link', async () => {
    const cv = makeAttachment()
    const letter = makeAttachment({
      id: 4,
      kind: 'cover_letter',
      filename: 'letter.pdf',
      size: 2048,
      download_url: '/api/offers/7/attachments/4/file',
      pdf: {
        title: null,
        author: null,
        producer: null,
        creation_date: null,
        modification_date: null,
        page_count: null,
        version: null,
      },
    })
    vi.mocked(api.getOffer).mockResolvedValue(makeDetail({ attachments: [cv, letter] }))
    renderPage()

    await screen.findByText('cv-2026.pdf')
    const section = document.getElementById('documents') as HTMLElement
    expect(within(section).getByText('2 file(s)')).toBeTruthy()
    const badges = Array.from(section.querySelectorAll('.kind-badge')).map((b) => b.textContent)
    expect(badges).toEqual(['CV', 'Cover letter'])
    expect(within(section).getByText('cv-2026.pdf')).toBeTruthy()
    expect(within(section).getByText('letter.pdf')).toBeTruthy()
    expect(within(section).getByText('120 KB')).toBeTruthy()
    expect(within(section).getByText('2 KB')).toBeTruthy()
    expect(within(section).getByText('2 pages')).toBeTruthy()

    const downloads = within(section).getAllByRole('link', { name: /^Download / })
    expect(downloads).toHaveLength(2)
    expect(downloads[0].getAttribute('href')).toBe('/api/offers/7/attachments/3/file')
    expect(downloads[0].getAttribute('download')).toBe('cv-2026.pdf')
    expect(downloads[1].getAttribute('href')).toBe('/api/offers/7/attachments/4/file')
  })

  it('uploads a PDF with the selected kind and reloads the offer', async () => {
    const user = userEvent.setup()
    const { onNotice } = renderPage()

    const file = new File(['%PDF-1.7\n'], 'letter.pdf', {
      type: 'application/pdf',
      lastModified: Date.UTC(2020, 0, 1),
    })
    const input = (await screen.findByLabelText('PDF file')) as HTMLInputElement
    await user.upload(input, file)
    await user.selectOptions(screen.getByLabelText('Kind'), 'cover_letter')
    await user.click(screen.getByRole('button', { name: 'Upload' }))

    await waitFor(() =>
      expect(api.uploadAttachment).toHaveBeenCalledWith(7, file, 'cover_letter'),
    )
    await waitFor(() => expect(api.getOffer).toHaveBeenCalledTimes(2))
    expect(onNotice).toHaveBeenCalledWith('success', 'Document attached.')
    expect(input.value).toBe('')
  })

  it('detaches a document after confirmation', async () => {
    const user = userEvent.setup()
    const attachment = makeAttachment()
    vi.mocked(api.getOffer).mockResolvedValue(makeDetail({ attachments: [attachment] }))
    const { onNotice } = renderPage()

    await screen.findByText('cv-2026.pdf')
    const section = document.getElementById('documents') as HTMLElement
    await user.click(within(section).getByRole('button', { name: 'Detach cv-2026.pdf' }))
    const dialog = await screen.findByRole('dialog')
    expect(within(dialog).getByText(/The stored file is deleted only/)).toBeTruthy()
    await user.click(within(dialog).getByRole('button', { name: 'Detach document' }))

    await waitFor(() => expect(api.deleteAttachment).toHaveBeenCalledWith(7, 3))
    await waitFor(() => expect(api.getOffer).toHaveBeenCalledTimes(2))
    expect(onNotice).toHaveBeenCalledWith('success', 'Document detached.')
  })

  it('labels the PDF dates and the two JobWatch times without a browser modification time', async () => {
    const attachment = makeAttachment({
      pdf: {
        title: null,
        author: null,
        producer: null,
        creation_date: null,
        modification_date: null,
        page_count: null,
        version: null,
      },
    })
    vi.mocked(api.getOffer).mockResolvedValue(makeDetail({ attachments: [attachment] }))
    renderPage()

    await screen.findByText('cv-2026.pdf')
    expect(screen.getByText(/PDF creation: Unknown/)).toBeTruthy()
    expect(screen.getByText(/PDF modified: Unknown/)).toBeTruthy()
    expect(screen.getByText(/First uploaded:/)).toBeTruthy()
    expect(screen.getByText(/Attached:/)).toBeTruthy()
    expect(screen.getByText(/The PDF creation and modification dates come from the file/)).toBeTruthy()
    expect(screen.queryByText(/last modified/i)).toBeNull()
    expect(screen.queryByText(/file modified/i)).toBeNull()
  })
})

describe('OfferPage contacts', () => {
  it('shows the empty state and adds a contact', async () => {
    const user = userEvent.setup()
    const { onNotice } = renderPage()

    expect(await screen.findByText('No contact yet.')).toBeTruthy()
    await user.type(screen.getByLabelText('New contact name'), 'Marie Dupont')
    await user.type(screen.getByLabelText('New contact role'), 'Recruiter')
    await user.type(screen.getByLabelText('New contact link'), 'https://example.com/in/marie')
    await user.click(screen.getByRole('button', { name: 'Add contact' }))

    await waitFor(() =>
      expect(api.createContact).toHaveBeenCalledWith(7, {
        name: 'Marie Dupont',
        role: 'Recruiter',
        link: 'https://example.com/in/marie',
      }),
    )
    expect(onNotice).toHaveBeenCalledWith('success', 'Contact added.')
  })

  it('lists the name, role and safe link of every contact', async () => {
    const marie = makeContact()
    const jean = makeContact({
      id: 5,
      name: 'Jean Martin',
      role: null,
      link: 'tel:+33612345678',
    })
    vi.mocked(api.getOffer).mockResolvedValue(makeDetail({ contacts: [marie, jean] }))
    renderPage()

    const section = (await screen.findByText('Marie Dupont')).closest('#contacts') as HTMLElement
    expect(within(section).getByText('Recruiter')).toBeTruthy()
    const mail = within(section).getByRole('link', { name: 'mailto:marie@example.com' })
    expect(mail.getAttribute('href')).toBe('mailto:marie@example.com')
    expect(mail.getAttribute('rel')).toBe('noreferrer')
    expect(within(section).getByText('Jean Martin')).toBeTruthy()
    expect(within(section).getByRole('link', { name: 'tel:+33612345678' })).toBeTruthy()
    expect(within(section).getByText('2 contact(s)')).toBeTruthy()
  })

  it('edits a contact inline without changing its position', async () => {
    const user = userEvent.setup()
    const marie = makeContact()
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({ contacts: [marie, makeContact({ id: 5, name: 'Jean Martin' })] }),
    )
    const { onNotice } = renderPage()

    await user.click(await screen.findByRole('button', { name: 'Edit Marie Dupont' }))
    const name = screen.getByLabelText('Edit contact name') as HTMLInputElement
    expect(name.value).toBe('Marie Dupont')
    fireEvent.change(screen.getByLabelText('Edit contact role'), {
      target: { value: 'Hiring manager' },
    })
    await user.click(screen.getByRole('button', { name: 'Save contact' }))

    await waitFor(() =>
      expect(api.updateContact).toHaveBeenCalledWith(7, 4, {
        name: 'Marie Dupont',
        role: 'Hiring manager',
        link: 'mailto:marie@example.com',
      }),
    )
    expect(onNotice).toHaveBeenCalledWith('success', 'Contact updated.')
    expect(api.getOffer).toHaveBeenCalledTimes(2)
  })

  it('rejects a blank name in the edit form without a request', async () => {
    const user = userEvent.setup()
    vi.mocked(api.getOffer).mockResolvedValue(makeDetail({ contacts: [makeContact()] }))
    renderPage()

    await user.click(await screen.findByRole('button', { name: 'Edit Marie Dupont' }))
    fireEvent.change(screen.getByLabelText('Edit contact name'), { target: { value: ' ' } })
    fireEvent.submit(screen.getByRole('button', { name: 'Save contact' }).closest('form')!)

    expect(api.updateContact).not.toHaveBeenCalled()
    expect(screen.getByLabelText('Edit contact name')).toBeTruthy()
  })

  it('deletes a contact after confirmation', async () => {
    const user = userEvent.setup()
    vi.mocked(api.getOffer).mockResolvedValue(makeDetail({ contacts: [makeContact()] }))
    const { onNotice } = renderPage()

    await user.click(await screen.findByRole('button', { name: 'Delete Marie Dupont' }))
    const dialog = await screen.findByRole('dialog')
    expect(within(dialog).getByText(/Delete Marie Dupont from this offer/)).toBeTruthy()
    await user.click(within(dialog).getByRole('button', { name: 'Delete contact' }))

    await waitFor(() => expect(api.deleteContact).toHaveBeenCalledWith(7, 4))
    await waitFor(() => expect(api.getOffer).toHaveBeenCalledTimes(2))
    expect(onNotice).toHaveBeenCalledWith('success', 'Contact deleted.')
  })
})

describe('OfferPage state history', () => {
  it('shows the state timeline in order with stage durations', async () => {
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({
        state_changes: [
          makeStateChange({
            id: 1,
            from_state: 'none',
            to_state: 'saved',
            occurred_at: '2026-11-02T09:00:00Z',
            duration_seconds: null,
          }),
          makeStateChange({
            id: 2,
            from_state: 'saved',
            to_state: 'applied',
            occurred_at: '2026-11-04T09:00:00Z',
            duration_seconds: 2 * 86400,
          }),
          makeStateChange({
            id: 3,
            from_state: 'applied',
            to_state: 'interview',
            occurred_at: '2026-11-18T09:00:00Z',
            duration_seconds: 14 * 86400,
            source: 'event',
            event_id: 4,
          }),
        ],
      }),
    )
    renderPage()

    const section = (await screen.findByRole('heading', { name: 'State history' })).closest(
      '#state-history',
    ) as HTMLElement
    const items = within(section).getAllByRole('listitem')
    expect(items).toHaveLength(3)
    expect(items[0].textContent).toContain('None')
    expect(items[0].textContent).toContain('Saved')
    expect(items[1].textContent).toContain('Applied')
    expect(items[2].textContent).toContain('Interview')
    expect(within(section).getByText('After 14 days in Applied')).toBeTruthy()
    expect(within(section).getByText('After 2 days in Saved')).toBeTruthy()
    expect(within(section).getByText('Event')).toBeTruthy()
    expect(within(section).getAllByText('Manual').length).toBeGreaterThan(0)
  })

  it('shows both effective and recorded time for a backdated change', async () => {
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({
        state_changes: [
          makeStateChange({
            id: 1,
            from_state: 'none',
            to_state: 'applied',
            occurred_at: '2026-11-01T09:00:00Z',
            recorded_at: '2026-11-25T18:00:00Z',
            source: 'event',
            event_id: 9,
          }),
        ],
      }),
    )
    renderPage()

    const section = (await screen.findByRole('heading', { name: 'State history' })).closest(
      '#state-history',
    ) as HTMLElement
    expect(within(section).getByText(/Recorded/)).toBeTruthy()
    expect(section.textContent).toContain('Recorded')
  })

  it('shows an empty state when no transition was recorded', async () => {
    renderPage()

    const section = (await screen.findByRole('heading', { name: 'State history' })).closest(
      '#state-history',
    ) as HTMLElement
    expect(within(section).getByText('No application-state changes recorded yet.')).toBeTruthy()
  })

  it('shows the offer header staleness badge and hides it when ok', async () => {
    const base = makeDetail()
    vi.mocked(api.getOffer).mockResolvedValue({
      ...base,
      offer: {
        ...base.offer,
        staleness: { level: 'warn', days: 21, clock: 'state' },
      },
    })
    const first = renderPage()
    expect(await screen.findByLabelText('Warn: Applied for 21 days')).toBeTruthy()
    first.unmount()

    vi.mocked(api.getOffer).mockResolvedValue(base)
    renderPage()
    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    expect(screen.queryByLabelText(/Warn:/)).toBeNull()
  })
})

describe('OfferPage visibility', () => {
  it('hides the offer from the header and offers Undo', async () => {
    const user = userEvent.setup()
    const base = makeDetail()
    vi.mocked(api.patchOffer).mockResolvedValue({ offer: base.offer })
    const { onNotice } = renderPage()

    await user.click(await screen.findByRole('button', { name: 'Hide offer' }))

    await waitFor(() => expect(api.patchOffer).toHaveBeenCalledWith(7, { hidden: true }))
    const call = onNotice.mock.calls.find((c) => c[2]?.label === 'Undo')
    expect(call).toBeTruthy()
    await call![2].onClick()
    await waitFor(() => expect(api.patchOffer).toHaveBeenCalledWith(7, { hidden: false }))
  })

  it('marks a hidden offer and restores it from the header', async () => {
    const user = userEvent.setup()
    const base = makeDetail()
    vi.mocked(api.getOffer).mockResolvedValue({
      ...base,
      offer: { ...base.offer, hidden_at: '2026-11-29T10:00:00Z' },
    })
    vi.mocked(api.patchOffer).mockResolvedValue({ offer: base.offer })
    const { onNotice } = renderPage()

    expect(await screen.findByText(/Hidden since/)).toBeTruthy()
    await user.click(screen.getByRole('button', { name: 'Unhide offer' }))

    await waitFor(() => expect(api.patchOffer).toHaveBeenCalledWith(7, { hidden: false }))
    expect(onNotice).toHaveBeenCalledWith('success', 'Offer restored.', undefined)
  })
})

function expectIconButton(root: HTMLElement, name: string) {
  const el = within(root).getByRole('button', { name }) as HTMLElement
  expect(el.getAttribute('title')).toBe(name)
  expect(el.querySelector('svg')).toBeTruthy()
  expect(el.textContent?.trim()).toBe('')
}

describe('OfferPage template layout', () => {
  function grid(): HTMLElement {
    return document.querySelector('.section-grid') as HTMLElement
  }
  function order(): (string | null)[] {
    return Array.from(grid().children).map((el) => el.getAttribute('data-section'))
  }

  it('renders sections in the stored template order after the fixed header', async () => {
    storeTemplate({}, [
      'notes',
      'timeline',
      'description',
      'links',
      'state-history',
      'contacts',
      'documents',
    ])
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    const header = document.querySelector('section.offer-header') as HTMLElement
    expect(header).toBeTruthy()
    expect(grid().previousElementSibling).toBe(header)
    expect(order().slice(0, 2)).toEqual(['notes', 'timeline'])
  })

  it('does not render a hidden section', async () => {
    storeTemplate({ contacts: { visible: false } })
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    expect(order()).not.toContain('contacts')
    expect(document.getElementById('contacts')).toBeNull()
  })

  it('applies the stored width span to the section slot', async () => {
    storeTemplate({ notes: { span: 4 }, timeline: { span: 8 } })
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    expect(
      grid().querySelector('[data-section="notes"]')?.className,
    ).toContain('span-4')
    expect(
      grid().querySelector('[data-section="timeline"]')?.className,
    ).toContain('span-8')
  })

  it('starts a collapsed section closed and an open one expanded', async () => {
    storeTemplate({ notes: { collapsed: true }, timeline: { collapsed: false } })
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    expect((document.getElementById('notes') as HTMLDetailsElement).open).toBe(false)
    expect((document.getElementById('timeline') as HTMLDetailsElement).open).toBe(true)
  })

  it('keeps collapse and visibility independent of the narrow stack rule', async () => {
    // jsdom does not apply media queries, so assert the 900px rule itself and
    // then verify the data-level states it must preserve on a narrow viewport.
    storeTemplate({
      contacts: { visible: false },
      notes: { collapsed: true },
      timeline: { collapsed: false },
    })
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    expect(styles).toMatch(
      /@media \(max-width: 900px\) \{[\s\S]*?\.section-grid > \.span-4,[\s\S]*?\.section-grid > \.span-12\s*\{[^}]*grid-column:\s*span 12;/,
    )
    expect(order()).not.toContain('contacts')
    expect(document.getElementById('contacts')).toBeNull()
    expect((document.getElementById('notes') as HTMLDetailsElement).open).toBe(false)
    expect((document.getElementById('timeline') as HTMLDetailsElement).open).toBe(true)
  })

  it('uses the default template when nothing is stored', async () => {
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    expect(order()).toEqual([
      'description',
      'links',
      'timeline',
      'state-history',
      'notes',
      'contacts',
      'documents',
    ])
    expect((document.getElementById('description') as HTMLDetailsElement).open).toBe(false)
    expect((document.getElementById('timeline') as HTMLDetailsElement).open).toBe(true)
  })

  it('falls back to the default template for malformed storage', async () => {
    window.localStorage.setItem(OFFER_TEMPLATE_KEY, '{broken')
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    expect(order()[0]).toBe('description')
    expect(order()).toHaveLength(7)
  })
})

describe('OfferPage section layout', () => {
  it('places the sections on the 12-column grid with the density spans', async () => {
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    const grid = document.querySelector('.section-grid') as HTMLElement
    expect(grid).toBeTruthy()
    const classes = (id: string) => document.getElementById(id)?.className ?? ''
    expect(classes('description')).toContain('span-12')
    expect(classes('links')).toContain('span-12')
    expect(classes('timeline')).toContain('span-6')
    expect(classes('state-history')).toContain('span-6')
    expect(classes('notes')).toContain('span-6')
    expect(classes('contacts')).toContain('span-6')
    expect(classes('documents')).toContain('span-12')

    expect(Array.from(grid.children).map((el) => el.getAttribute('data-section'))).toEqual([
      'description',
      'links',
      'timeline',
      'state-history',
      'notes',
      'contacts',
      'documents',
    ])
  })

  it('stacks every section in one column at the 900px breakpoint', () => {
    expect(styles).toMatch(
      /\.section-grid\s*\{[^}]*grid-template-columns:\s*repeat\(12,\s*minmax\(0,\s*1fr\)\);/,
    )
    // Sections keep their natural height and align at the top of their row, so
    // a short panel (State history) is not stretched to the Timeline height.
    expect(styles).toMatch(/\.section-grid\s*\{[^}]*align-items:\s*start;/)
    // No section may add its own outer margin: the old full-width
    // `.state-history { margin-top: 16px }` offset the grid item.
    expect(styles).not.toMatch(/\.state-history\s*\{[^}]*margin-top:/)
    expect(styles).toMatch(/\.section-grid > \.span-6\s*\{[^}]*grid-column:\s*span 6;/)
    expect(styles).toMatch(
      /@media \(max-width: 900px\) \{[\s\S]*?\.section-grid > \.span-4,[\s\S]*?\.section-grid > \.span-6,[\s\S]*?\.section-grid > \.span-8,[\s\S]*?\.section-grid > \.span-12\s*\{[^}]*grid-column:\s*span 12;/,
    )
  })
})

describe('OfferPage section summaries', () => {
  it('keeps every quantity next to its title with the (s) suffix', async () => {
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    for (const id of ['links', 'timeline', 'state-history', 'notes', 'contacts', 'documents']) {
      const summary = document.getElementById(id)?.querySelector('summary') as HTMLElement
      expect(summary).toBeTruthy()
      expect(summary.querySelector('.section-summary')).toBeTruthy()
      const title = summary.querySelector('.section-summary-title') as HTMLElement
      const count = title.nextElementSibling as HTMLElement
      expect(count.className).toContain('section-summary-count')
      expect(count.textContent).toContain('(s)')
    }
  })
})

describe('OfferPage icon actions', () => {
  const candidate: OfferDuplicate = {
    id: 9,
    title: 'Site Reliability Engineer',
    location: 'Lyon',
    url: 'https://acme.example/jobs/9',
    offer_state: 'active',
    application_state: 'none',
    last_seen_at: '2026-11-02T00:00:00Z',
    sources: ['Acme board'],
  }
  const provenance = [
    {
      id: 1,
      source_id: 1,
      source_name: 'Acme board',
      external_uid: 'uid-1',
      url: 'https://boards.greenhouse.io/acme/jobs/1',
      first_seen_at: '2026-11-01T00:00:00Z',
      last_seen_at: '2026-11-02T00:00:00Z',
    },
    {
      id: 2,
      source_id: 2,
      source_name: 'Acme careers',
      external_uid: null,
      url: 'https://acme.example/jobs/1',
      first_seen_at: '2026-11-01T00:00:00Z',
      last_seen_at: '2026-11-03T00:00:00Z',
    },
  ]

  it('renders note, contact, document and duplicate actions as labelled icons', async () => {
    const user = userEvent.setup()
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({
        notes: [makeNote()],
        contacts: [makeContact()],
        attachments: [makeAttachment()],
        possible_duplicates: [candidate],
        provenance,
      }),
    )
    renderPage()

    await screen.findByText('cv-2026.pdf')
    const header = document.querySelector('section.offer-header') as HTMLElement
    expectIconButton(header, 'Hide offer')
    expectIconButton(header, 'Merge into another offer…')
    expectIconButton(header, 'Split offer…')

    const note = screen.getByText('prep notes').closest('article') as HTMLElement
    expectIconButton(note, 'Edit note')
    expectIconButton(note, 'Delete note')

    const contact = screen.getByText('Marie Dupont').closest('article') as HTMLElement
    expectIconButton(contact, 'Edit Marie Dupont')
    expectIconButton(contact, 'Delete Marie Dupont')

    const documentSection = document.getElementById('documents') as HTMLElement
    const download = within(documentSection).getByRole('link', {
      name: 'Download cv-2026.pdf',
    })
    expect(download.getAttribute('title')).toBe('Download cv-2026.pdf')
    expect(download.querySelector('svg')).toBeTruthy()
    expect(download.textContent?.trim()).toBe('')
    expectIconButton(documentSection, 'Detach cv-2026.pdf')
    expectIconButton(documentSection, 'Add another document')

    const panel = document.getElementById('links') as HTMLDetailsElement
    await user.click(panel.querySelector('summary') as HTMLElement)
    expectIconButton(panel, 'Dismiss all duplicates')
    expectIconButton(panel, 'Merge Site Reliability Engineer')
    expectIconButton(panel, 'Dismiss Site Reliability Engineer')
    const open = within(panel).getByRole('link', { name: 'Open Site Reliability Engineer' })
    expect(open.getAttribute('title')).toBe('Open Site Reliability Engineer')
    expect(open.querySelector('svg')).toBeTruthy()
  })

  it('keeps primary and save actions textual', async () => {
    renderPage()

    await screen.findByRole('heading', { name: 'Site Reliability Engineer' })
    expect(screen.getByRole('button', { name: 'Save' }).textContent).toContain('Save')
    expect(screen.getByRole('button', { name: 'Add event' }).textContent).toContain('Add event')
    expect(screen.getByRole('button', { name: 'Add note' }).textContent).toContain('Add note')
    expect(screen.getByRole('button', { name: 'Add contact' }).textContent).toContain('Add contact')
    expect(screen.getByRole('button', { name: 'Upload' }).textContent).toContain('Upload')
  })
})

describe('OfferPage note previews', () => {
  const longNote = 'This note is long enough to need clamping. '.repeat(10).trim()

  it('clamps a long note and toggles between Show more and Show less', async () => {
    const user = userEvent.setup()
    vi.mocked(api.getOffer).mockResolvedValue(
      makeDetail({ notes: [makeNote({ body: longNote })] }),
    )
    renderPage()

    const preview = await screen.findByText(longNote)
    const note = preview.closest('article') as HTMLElement
    expect(preview.className).toContain('clamped-text-body')
    expect(preview.className).not.toContain('is-expanded')
    expectIconButton(note, 'Edit note')
    expectIconButton(note, 'Delete note')

    await user.click(within(note).getByRole('button', { name: 'Show more' }))
    expect(preview.className).toContain('is-expanded')
    expectIconButton(note, 'Edit note')
    expectIconButton(note, 'Delete note')

    await user.click(within(note).getByRole('button', { name: 'Show less' }))
    expect(preview.className).not.toContain('is-expanded')
    expect(within(note).getByRole('button', { name: 'Show more' })).toBeTruthy()
  })

  it('shows no toggle for a short note', async () => {
    renderPage()

    const preview = await screen.findByText('prep notes')
    const note = preview.closest('article') as HTMLElement
    expect(within(note).queryByRole('button', { name: 'Show more' })).toBeNull()
    expect(within(note).queryByRole('button', { name: 'Show less' })).toBeNull()
    expectIconButton(note, 'Edit note')
  })

  it('uses measured overflow when the layout is available', async () => {
    const clientHeight = vi
      .spyOn(Element.prototype, 'clientHeight', 'get')
      .mockReturnValue(60)
    const scrollHeight = vi
      .spyOn(Element.prototype, 'scrollHeight', 'get')
      .mockReturnValue(200)
    try {
      renderPage()

      const preview = await screen.findByText('prep notes')
      const note = preview.closest('article') as HTMLElement
      expect(within(note).getByRole('button', { name: 'Show more' })).toBeTruthy()
    } finally {
      clientHeight.mockRestore()
      scrollHeight.mockRestore()
    }
  })
})

