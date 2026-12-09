import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ApplicationAgeRule, PlaceNode, SearchProfile } from '../types'
import { defaultOfferTemplate, readOfferTemplate } from '../layout/offerTemplate'

vi.mock('../api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../api')>()
  return {
    ...actual,
    api: {
      listSearchProfiles: vi.fn(),
      replaceSearchProfile: vi.fn(),
      listPlaces: vi.fn(),
      createPlace: vi.fn(),
      updatePlace: vi.fn(),
      deletePlace: vi.fn(),
      addPlaceAlias: vi.fn(),
      deletePlaceAlias: vi.fn(),
      getApplicationAgeRules: vi.fn(),
      updateApplicationAgeRules: vi.fn(),
    },
  }
})

import { ApiError, api } from '../api'
import { SettingsPage } from './SettingsPage'

function makeProfile(overrides: Partial<SearchProfile> = {}): SearchProfile {
  return {
    id: 1,
    name: 'Default',
    title_label: 'Platform Engineer / SRE',
    location_label: 'France / full remote',
    bucket_scale: 'five',
    is_default: true,
    terms: [
      {
        id: 1,
        profile_id: 1,
        affinity: 'title',
        bucket: 'strong_positive',
        term: 'platform engineer',
        weight: 60,
        sort_order: 0,
      },
    ],
    places: [
      { place_id: 2, value: 35 },
      { place_id: 3, value: 50 },
    ],
    remote: [
      { policy: 'remote', accepted: true },
      { policy: 'hybrid', accepted: false },
      { policy: 'onsite', accepted: false },
      { policy: 'unknown', accepted: true },
    ],
    created_at: null,
    updated_at: null,
    ...overrides,
  }
}

function makePlaceTree(): PlaceNode[] {
  return [
    {
      id: 1,
      name: 'Globe',
      kind: 'globe',
      sort_order: 0,
      aliases: ['anywhere', 'global', 'worldwide'],
      children: [
        {
          id: 30,
          name: 'EMEA',
          kind: 'region',
          sort_order: 10,
          aliases: ['emea'],
          children: [
            {
              id: 2,
              name: 'Europe',
              kind: 'region',
              sort_order: 10,
              aliases: ['eu', 'europe'],
              children: [
                {
                  id: 3,
                  name: 'France',
                  kind: 'country',
                  sort_order: 10,
                  aliases: ['france'],
                  children: [
                    {
                      id: 4,
                      name: 'Paris',
                      kind: 'city',
                      sort_order: 10,
                      aliases: ['paris'],
                      children: [],
                    },
                  ],
                },
                {
                  id: 11,
                  name: 'Central European Time',
                  kind: 'timezone',
                  sort_order: 110,
                  aliases: ['cet', 'central european time'],
                  children: [],
                },
              ],
            },
          ],
        },
        {
          id: 31,
          name: 'APAC',
          kind: 'region',
          sort_order: 20,
          aliases: ['apac'],
          children: [
            {
              id: 32,
              name: 'Asia',
              kind: 'region',
              sort_order: 10,
              aliases: ['asia'],
              children: [],
            },
          ],
        },
        {
          id: 40,
          name: 'North America',
          kind: 'region',
          sort_order: 30,
          aliases: ['north america'],
          children: [],
        },
      ],
    },
  ]
}
function makeRules(): ApplicationAgeRule[] {
  return [
    { state: 'none', clock: 'state', warn_after_days: 0, stale_after_days: 0, updated_at: null },
    { state: 'saved', clock: 'state', warn_after_days: 0, stale_after_days: 0, updated_at: null },
    { state: 'applied', clock: 'state', warn_after_days: 14, stale_after_days: 30, updated_at: null },
    {
      state: 'interview',
      clock: 'activity',
      warn_after_days: 7,
      stale_after_days: 14,
      updated_at: null,
    },
    { state: 'offer', clock: 'state', warn_after_days: 5, stale_after_days: 10, updated_at: null },
    { state: 'accepted', clock: 'state', warn_after_days: 0, stale_after_days: 0, updated_at: null },
    {
      state: 'turned_down',
      clock: 'state',
      warn_after_days: 0,
      stale_after_days: 0,
      updated_at: null,
    },
    { state: 'negative', clock: 'state', warn_after_days: 0, stale_after_days: 0, updated_at: null },
  ]
}

function renderPage() {
  const onNotice = vi.fn()
  const view = render(<SettingsPage onNotice={onNotice} />)
  return { onNotice, view }
}

beforeEach(() => {
  vi.clearAllMocks()
  window.location.hash = '#/settings'
  window.localStorage.removeItem('jobwatch.places.collapsed')
  vi.mocked(api.listSearchProfiles).mockResolvedValue({ profiles: [makeProfile()] })
  vi.mocked(api.listPlaces).mockResolvedValue({ places: makePlaceTree() })
  vi.mocked(api.createPlace).mockResolvedValue({ place: makePlaceTree()[0].children[0] })
  vi.mocked(api.updatePlace).mockResolvedValue({ place: makePlaceTree()[0].children[0].children[0] })
  vi.mocked(api.deletePlace).mockResolvedValue(undefined)
  vi.mocked(api.addPlaceAlias).mockResolvedValue({ place: makePlaceTree()[0].children[0].children[0] })
  vi.mocked(api.deletePlaceAlias).mockResolvedValue({ place: makePlaceTree()[0].children[0].children[0] })
  vi.mocked(api.replaceSearchProfile).mockImplementation(async (_id, input) => ({
    profile: makeProfile({
      name: input.name,
      bucket_scale: input.bucket_scale,
      terms: input.terms.map((t, i) => ({ ...t, id: i + 1, profile_id: 1, sort_order: i })),
      places: input.places ?? makeProfile().places,
      remote: input.remote,
    }),
  }))
  vi.mocked(api.getApplicationAgeRules).mockResolvedValue({ rules: makeRules() })
  vi.mocked(api.updateApplicationAgeRules).mockImplementation(async (rules) => ({
    rules: rules.map((r) => ({ ...r, updated_at: '2026-11-28T12:00:00Z' })),
  }))
})

describe('SettingsPage', () => {
  it('loads the default profile and exposes every tab', async () => {
    renderPage()

    expect(await screen.findByDisplayValue('Default')).toBeTruthy()
    expect(screen.getByDisplayValue('Platform Engineer / SRE')).toBeTruthy()
    expect(screen.getByRole('tab', { name: 'Profile' }).getAttribute('aria-selected')).toBe('true')
    expect(screen.getByRole('tab', { name: 'Title terms' })).toBeTruthy()
    expect(screen.getByRole('tab', { name: 'Places' })).toBeTruthy()
    expect(screen.getByRole('tab', { name: 'Remote' })).toBeTruthy()
    expect(screen.getByText(/Buckets are editor labels/)).toBeTruthy()
  })

  it('shows each field group on its own tab with its explanation', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')

    await user.click(screen.getByRole('tab', { name: 'Title terms' }))
    expect(screen.getAllByLabelText('title term')[0]).toHaveProperty('value', 'platform engineer')
    expect(screen.getByText(/Positive title terms raise title affinity/)).toBeTruthy()

    await user.click(screen.getByRole('tab', { name: 'Places' }))
    expect(screen.getByText(/employment-fit/)).toBeTruthy()
    expect(screen.getByLabelText('France value')).toHaveProperty('value', '50')

    await user.click(screen.getByRole('tab', { name: 'Remote' }))
    expect(screen.getByText(/membership check, not a weighted score/)).toBeTruthy()
  })

  it('browses the place tree with inherited values', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Places' }))

    const france = screen.getByLabelText('France value') as HTMLInputElement
    expect(france.value).toBe('50')
    const paris = screen.getByLabelText('Paris value') as HTMLInputElement
    expect(paris.value).toBe('')
    expect(paris.placeholder).toBe('50')
    const parisRow = paris.closest('tr') as HTMLElement
    expect(within(parisRow).getByText(/inherited from France: 50/)).toBeTruthy()
    expect(screen.queryByText('live')).toBeNull()
    expect(screen.queryByText('window')).toBeNull()
  })

  it('aligns sibling names and indents cities deeper than their country', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Places' }))

    const row = (id: number) => document.querySelector(`tr[data-place-id="${id}"]`) as HTMLElement
    const padding = (id: number) =>
      parseInt((row(id).querySelector('td') as HTMLElement).style.paddingLeft || '0', 10)

    const apac = row(31)
    const northAmerica = row(40)
    expect(northAmerica.querySelector('.place-caret')).toBeNull()
    expect(northAmerica.querySelector('.place-caret-spacer')).not.toBeNull()
    expect(apac.querySelector('.place-caret')).not.toBeNull()
    expect(padding(31)).toBe(padding(40))
    expect(padding(4)).toBeGreaterThan(padding(3))

    const ids = [...document.querySelectorAll('tr[data-place-id]')].map((tr) =>
      Number((tr as HTMLElement).dataset.placeId),
    )
    expect(ids).toEqual([1, 30, 2, 3, 4, 11, 31, 32, 40])
  })

  it('overrides and clears an inherited place value', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Places' }))

    const paris = screen.getByLabelText('Paris value') as HTMLInputElement
    fireEvent.change(paris, { target: { value: '50' } })
    expect(paris.value).toBe('50')
    const parisRow = paris.closest('tr') as HTMLElement
    expect(within(parisRow).queryByText(/inherited from France: 50/)).toBeNull()

    await user.click(screen.getByRole('button', { name: 'Clear Paris value' }))
    expect(paris.value).toBe('')
    expect(within(parisRow).getByText(/inherited from France: 50/)).toBeTruthy()
  })

  it('keeps a place edit when switching tabs', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Places' }))

    const paris = screen.getByLabelText('Paris value') as HTMLInputElement
    fireEvent.change(paris, { target: { value: '70' } })
    await user.click(screen.getByRole('tab', { name: 'Remote' }))
    expect(screen.queryByLabelText('Paris value')).toBeNull()
    await user.click(screen.getByRole('tab', { name: 'Places' }))
    expect((screen.getByLabelText('Paris value') as HTMLInputElement).value).toBe('70')
  })

  it('explains both axes, inheritance and the effect on policy', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Places' }))

    expect(screen.getByText(/employment-fit/)).toBeTruthy()
    expect(screen.getByText(/A higher\s+value means a more plausible employer base/)).toBeTruthy()
    expect(screen.getByText(/deeper place should carry the stronger value/)).toBeTruthy()
    expect(screen.getByText(/inherits the nearest ancestor's value/)).toBeTruthy()
    expect(screen.getByText(/affect location affinity only and never change the detected remote policy/)).toBeTruthy()
    expect(screen.getByText(/matching no place scores nothing/)).toBeTruthy()
    expect(screen.getByText(/does not verify work authorization or\s+whether the employer only hires in its own country/)).toBeTruthy()
  })

  it('warns when a child value is weaker than its parent but still saves', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Places' }))

    const paris = screen.getByLabelText('Paris value') as HTMLInputElement
    fireEvent.change(paris, { target: { value: '10' } })
    expect(screen.getByText(/Weaker than France \(50\)/)).toBeTruthy()

    await user.click(screen.getByRole('button', { name: 'Save profile' }))
    await waitFor(() =>
      expect(api.replaceSearchProfile).toHaveBeenCalledWith(
        1,
        expect.objectContaining({
          places: expect.arrayContaining([{ place_id: 4, value: 10 }]),
        }),
      ),
    )
  })


  it('adds a place under a parent with a kind the parent allows', async () => {
    const user = userEvent.setup()
    const { onNotice } = renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Places' }))

    await user.selectOptions(screen.getByLabelText('New place parent'), '3')
    expect(screen.getByLabelText('New place kind')).toHaveProperty('value', 'city')
    await user.type(screen.getByLabelText('New place name'), 'Lyon')
    await user.click(screen.getByRole('button', { name: 'Add place' }))

    await waitFor(() =>
      expect(api.createPlace).toHaveBeenCalledWith({ parent_id: 3, name: 'Lyon', kind: 'city' }),
    )
    expect(onNotice).toHaveBeenCalledWith('success', expect.stringContaining('Lyon added'))
  })

  it('renames a place without touching its values', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Places' }))

    await user.click(screen.getByRole('button', { name: 'Rename Paris place' }))
    const input = screen.getByLabelText('Rename Paris')
    await user.clear(input)
    await user.type(input, 'Paris Centre')
    await user.click(screen.getByRole('button', { name: 'Save rename Paris' }))

    await waitFor(() => expect(api.updatePlace).toHaveBeenCalledWith(4, { name: 'Paris Centre' }))
  })

  it('adds and removes aliases immediately', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Places' }))

    await user.click(screen.getByRole('button', { name: 'Edit aliases for Paris' }))
    expect(screen.getByText('paris')).toBeTruthy()
    await user.type(screen.getByLabelText('New alias for Paris'), 'Ville')
    await user.click(screen.getByRole('button', { name: 'Add alias to Paris' }))
    await waitFor(() => expect(api.addPlaceAlias).toHaveBeenCalledWith(4, 'Ville'))

    await user.click(screen.getByRole('button', { name: 'Remove alias paris of Paris' }))
    await waitFor(() => expect(api.deletePlaceAlias).toHaveBeenCalledWith(4, 'paris'))
    expect(api.replaceSearchProfile).not.toHaveBeenCalled()
  })

  it('confirms a leaf delete', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Places' }))

    await user.click(screen.getByRole('button', { name: 'Delete Paris place' }))
    const dialog = await screen.findByRole('dialog')
    await user.click(within(dialog).getByRole('button', { name: 'Delete place' }))
    await waitFor(() => expect(api.deletePlace).toHaveBeenCalledWith(4))
  })

  it('refuses a delete with children and lists them', async () => {
    const user = userEvent.setup()
    const { onNotice } = renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Places' }))

    await user.click(screen.getByRole('button', { name: 'Delete France place' }))
    expect(onNotice).toHaveBeenCalledWith(
      'error',
      expect.stringMatching(/remove its children first.*Paris/),
    )
    expect(api.deletePlace).not.toHaveBeenCalled()
    expect(screen.queryByRole('dialog')).toBeNull()
  })

  it('renders place actions as icon-only buttons with accessible names', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Places' }))

    for (const name of ['Rename Paris place', 'Edit aliases for Paris', 'Delete Paris place', 'Clear France value']) {
      const button = screen.getByRole('button', { name })
      expect(button.querySelector('svg')).toBeTruthy()
      expect(button.textContent?.trim()).toBe('')
    }
  })

  it('collapses and expands a subtree and restores the state from storage', async () => {
    const user = userEvent.setup()
    const first = renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Places' }))
    expect(screen.getByLabelText('Paris value')).toBeTruthy()

    await user.click(screen.getByRole('button', { name: 'Collapse France' }))
    expect(screen.queryByLabelText('Paris value')).toBeNull()
    expect(screen.getByRole('button', { name: 'Expand France' })).toBeTruthy()

    await user.click(screen.getByRole('button', { name: 'Expand France' }))
    expect(screen.getByLabelText('Paris value')).toBeTruthy()

    await user.click(screen.getByRole('button', { name: 'Collapse Europe' }))
    expect(screen.queryByLabelText('France value')).toBeNull()
    expect(screen.queryByLabelText('Paris value')).toBeNull()
    await user.click(screen.getByRole('button', { name: 'Expand Europe' }))
    expect(screen.getByLabelText('France value')).toBeTruthy()

    await user.click(screen.getByRole('button', { name: 'Collapse France' }))
    first.view.unmount()
    renderPage()
    await screen.findByRole('tab', { name: 'Places' })
    await user.click(screen.getByRole('tab', { name: 'Places' }))
    await screen.findByLabelText('France value')
    expect(screen.queryByLabelText('Paris value')).toBeNull()
    expect(screen.getByRole('button', { name: 'Expand France' })).toBeTruthy()
  })

  it('lists only parents that accept children in the Add under menu', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Places' }))

    const parent = screen.getByLabelText('New place parent') as HTMLSelectElement
    const labels = within(parent)
      .getAllByRole('option')
      .map((option) => (option.textContent ?? '').trim())
    expect(labels).toEqual([
      'Globe (globe)',
      '— EMEA (region)',
      '—— Europe (region)',
      '——— France (country)',
      '— APAC (region)',
      '—— Asia (region)',
      '— North America (region)',
    ])

    await user.selectOptions(parent, '3')
    expect(screen.getByLabelText('New place kind')).toHaveProperty('value', 'city')
    await user.selectOptions(parent, '2')
    expect(screen.getByLabelText('New place kind')).toHaveProperty('value', 'region')
  })

  it('switches the bucket scale, maps buckets and saves the new scale', async () => {
    const user = userEvent.setup()
    const { onNotice } = renderPage()
    await screen.findByDisplayValue('Default')

    await user.selectOptions(screen.getByLabelText('Bucket scale'), 'three')
    await user.click(screen.getByRole('tab', { name: 'Title terms' }))
    const buckets = screen.getAllByLabelText(/title bucket for/) as HTMLSelectElement[]
    expect(buckets[0].value).toBe('positive')

    await user.click(screen.getByRole('button', { name: 'Save profile' }))
    await waitFor(() =>
      expect(api.replaceSearchProfile).toHaveBeenCalledWith(
        1,
        expect.objectContaining({
          bucket_scale: 'three',
          terms: expect.arrayContaining([
            expect.objectContaining({ affinity: 'title', bucket: 'positive', term: 'platform engineer' }),
          ]),
        }),
      ),
    )
    expect(onNotice).toHaveBeenCalledWith('success', expect.stringContaining('Search profile saved'))
  })

  it('sets a default weight from the bucket and lets the user fine-tune it', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Title terms' }))

    const bucketSelect = screen.getByLabelText('title bucket for platform engineer')
    await user.selectOptions(bucketSelect, 'mild_negative')
    const weight = screen.getByLabelText('title weight for platform engineer') as HTMLInputElement
    expect(weight.value).toBe('-20')

    fireEvent.change(weight, { target: { value: '-5' } })
    expect(weight.value).toBe('-5')
    await user.click(screen.getByRole('button', { name: 'Save profile' }))

    await waitFor(() =>
      expect(api.replaceSearchProfile).toHaveBeenCalledWith(
        1,
        expect.objectContaining({
          terms: expect.arrayContaining([
            expect.objectContaining({ term: 'platform engineer', weight: -5, bucket: 'mild_negative' }),
          ]),
        }),
      ),
    )
  })

  it('edits remote policy checkboxes and sends the full selection', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Remote' }))

    await user.click(screen.getByRole('checkbox', { name: 'Hybrid' }))
    await user.click(screen.getByRole('checkbox', { name: 'Unknown' }))
    await user.click(screen.getByRole('button', { name: 'Save profile' }))

    await waitFor(() =>
      expect(api.replaceSearchProfile).toHaveBeenCalledWith(
        1,
        expect.objectContaining({
          remote: [
            { policy: 'remote', accepted: true },
            { policy: 'hybrid', accepted: true },
            { policy: 'onsite', accepted: false },
            { policy: 'unknown', accepted: false },
          ],
        }),
      ),
    )
  })

  it('adds and removes a term row', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Title terms' }))

    await user.click(screen.getByRole('button', { name: 'Add title term' }))
    const terms = screen.getAllByLabelText('title term') as HTMLInputElement[]
    expect(terms).toHaveLength(2)
    await user.type(terms[1], 'sre')

    const section = terms[1].closest('fieldset') as HTMLElement
    const rows = within(section).getAllByRole('row')
    await user.click(within(rows[rows.length - 1]).getByRole('button', { name: 'Remove' }))
    expect(screen.getAllByLabelText('title term')).toHaveLength(1)
  })

  it('switches tabs without losing unsaved edits', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Title terms' }))

    const title = screen.getAllByLabelText('title term')[0] as HTMLInputElement
    await user.clear(title)
    await user.type(title, 'site reliability')

    await user.click(screen.getByRole('tab', { name: 'Remote' }))
    expect(screen.queryByLabelText('title term')).toBeNull()
    await user.click(screen.getByRole('tab', { name: 'Title terms' }))
    expect((screen.getAllByLabelText('title term')[0] as HTMLInputElement).value).toBe(
      'site reliability',
    )
  })

  it('applies edits from several tabs in one save', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')

    await user.click(screen.getByRole('tab', { name: 'Title terms' }))
    const title = screen.getAllByLabelText('title term')[0] as HTMLInputElement
    await user.clear(title)
    await user.type(title, 'sre')

    await user.click(screen.getByRole('tab', { name: 'Remote' }))
    await user.click(screen.getByRole('checkbox', { name: 'Hybrid' }))
    await user.click(screen.getByRole('button', { name: 'Save profile' }))

    await waitFor(() => expect(api.replaceSearchProfile).toHaveBeenCalledTimes(1))
    expect(api.replaceSearchProfile).toHaveBeenCalledWith(
      1,
      expect.objectContaining({
        terms: expect.arrayContaining([
          expect.objectContaining({ affinity: 'title', term: 'sre' }),
        ]),
        remote: expect.arrayContaining([{ policy: 'hybrid', accepted: true }]),
      }),
    )
  })

  it('writes the active tab to the URL and restores it on load', async () => {
    const user = userEvent.setup()
    window.location.hash = '#/settings?tab=remote'
    const { view } = renderPage()
    await screen.findByRole('tab', { name: 'Remote' })

    expect(screen.getByRole('tab', { name: 'Remote' }).getAttribute('aria-selected')).toBe('true')
    await user.click(screen.getByRole('tab', { name: 'Title terms' }))
    await waitFor(() => expect(window.location.hash).toContain('tab=title'))

    view.unmount()
    window.location.hash = '#/settings?tab=description'
    renderPage()
    await screen.findByRole('tab', { name: 'Places' })
    expect(screen.getByRole('tab', { name: 'Places' }).getAttribute('aria-selected')).toBe('true')
  })

  it('rejects an empty term on its tab before calling the API', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')
    await user.click(screen.getByRole('tab', { name: 'Title terms' }))

    await user.clear(screen.getAllByLabelText('title term')[0])
    await user.click(screen.getByRole('button', { name: 'Save profile' }))

    expect(await screen.findByText(/Every term needs a value/)).toBeTruthy()
    expect(screen.getByRole('tab', { name: /Title terms/ }).getAttribute('aria-selected')).toBe(
      'true',
    )
    expect(screen.getByRole('tab', { name: /Title terms/ }).querySelector('[aria-label="has errors"]')).toBeTruthy()
    expect(api.replaceSearchProfile).not.toHaveBeenCalled()
  })

  it('marks the invalid title tab and opens it on save', async () => {
    const user = userEvent.setup()
    renderPage()
    await screen.findByDisplayValue('Default')

    await user.click(screen.getByRole('tab', { name: 'Title terms' }))
    await user.clear(screen.getAllByLabelText('title term')[0])
    await user.click(screen.getByRole('tab', { name: 'Profile' }))
    await user.click(screen.getByRole('button', { name: 'Save profile' }))

    expect(await screen.findByText(/Every term needs a value/)).toBeTruthy()
    expect(screen.getByRole('tab', { name: /Title terms/ }).getAttribute('aria-selected')).toBe(
      'true',
    )
    expect(screen.getByRole('tab', { name: /Title terms/ }).querySelector('[aria-label="has errors"]')).toBeTruthy()
  })

  it('loads the Tracking tab with the seeded thresholds', async () => {
    const user = userEvent.setup()
    window.location.hash = '#/settings?tab=tracking'
    renderPage()

    expect(await screen.findByLabelText('Applied warning days')).toHaveProperty('value', '14')
    expect(screen.getByLabelText('Applied stale days')).toHaveProperty('value', '30')
    expect(screen.getByLabelText('Offer warning days')).toHaveProperty('value', '5')
    expect(screen.getByLabelText('Interview clock')).toHaveProperty('value', 'activity')
    expect(screen.getByLabelText('Saved warning days')).toHaveProperty('value', '0')
    expect(screen.getByRole('tab', { name: 'Tracking' }).getAttribute('aria-selected')).toBe('true')

    await user.click(screen.getByRole('tab', { name: 'Profile' }))
    expect(screen.getByRole('button', { name: 'Save profile' })).toBeTruthy()
  })

  it('edits and saves tracking rules without saving the profile', async () => {
    const user = userEvent.setup()
    window.location.hash = '#/settings?tab=tracking'
    const { onNotice } = renderPage()
    await screen.findByLabelText('Applied warning days')

    const warning = screen.getByLabelText('Applied warning days')
    await user.clear(warning)
    await user.type(warning, '10')
    await user.click(screen.getByRole('button', { name: 'Save tracking rules' }))

    await waitFor(() =>
      expect(api.updateApplicationAgeRules).toHaveBeenCalledWith(
        expect.arrayContaining([
          expect.objectContaining({
            state: 'applied',
            clock: 'state',
            warn_after_days: 10,
            stale_after_days: 30,
          }),
        ]),
      ),
    )
    expect(api.replaceSearchProfile).not.toHaveBeenCalled()
    expect(onNotice).toHaveBeenCalledWith('success', 'Tracking rules saved.')
  })

  it('rejects invalid tracking thresholds before calling the API', async () => {
    const user = userEvent.setup()
    window.location.hash = '#/settings?tab=tracking'
    renderPage()
    const warning = await screen.findByLabelText('Applied warning days')

    await user.clear(warning)
    await user.type(warning, '40')
    await user.click(screen.getByRole('button', { name: 'Save tracking rules' }))

    expect(await screen.findByText(/cannot exceed its stale threshold/)).toBeTruthy()
    expect(screen.getByRole('tab', { name: /Tracking/ }).getAttribute('aria-selected')).toBe('true')
    expect(api.updateApplicationAgeRules).not.toHaveBeenCalled()
  })

  it('restores the Tracking tab after a reload', async () => {
    window.location.hash = '#/settings?tab=tracking'
    const first = renderPage()
    expect(await screen.findByLabelText('Applied warning days')).toBeTruthy()
    first.view.unmount()

    window.location.hash = '#/settings?tab=tracking'
    renderPage()
    await screen.findByLabelText('Applied warning days')
    expect(screen.getByRole('tab', { name: 'Tracking' }).getAttribute('aria-selected')).toBe('true')
  })

  it('switches to the tab named by a server validation error', async () => {
    const user = userEvent.setup()
    vi.mocked(api.replaceSearchProfile).mockRejectedValue(
      new ApiError('validation_failed', 'invalid search profile: duplicate title term "sre"', 400),
    )
    const { onNotice } = renderPage()
    await screen.findByDisplayValue('Default')

    await user.click(screen.getByRole('button', { name: 'Save profile' }))

    expect(await screen.findByText(/duplicate title term/)).toBeTruthy()
    expect(screen.getByRole('tab', { name: /Title terms/ }).getAttribute('aria-selected')).toBe(
      'true',
    )
    expect(onNotice).toHaveBeenCalledWith('error', expect.stringContaining('duplicate title term'))
    expect(screen.getByRole('button', { name: 'Save profile' })).toBeTruthy()
  })

  it('switches to Places when a place value is rejected', async () => {
    const user = userEvent.setup()
    vi.mocked(api.replaceSearchProfile).mockRejectedValue(
      new ApiError(
        'validation_failed',
        'invalid search profile: place "Paris" value 101 is outside −100..100',
        400,
      ),
    )
    const { onNotice } = renderPage()
    await screen.findByDisplayValue('Default')

    await user.click(screen.getByRole('button', { name: 'Save profile' }))

    expect(await screen.findByText(/outside −100\.\.100/)).toBeTruthy()
    expect(screen.getByRole('tab', { name: /Places/ }).getAttribute('aria-selected')).toBe('true')
    expect(onNotice).toHaveBeenCalledWith(
      'error',
      expect.stringContaining('outside −100..100'),
    )
  })
})

describe('SettingsPage layout tab', () => {
  async function openLayout() {
    const user = userEvent.setup()
    window.location.hash = '#/settings?tab=layout'
    renderPage()
    await screen.findByRole('tab', { name: 'Layout' })
    return user
  }

  function row(id: string): HTMLElement {
    return document.querySelector(`.layout-row[data-section="${id}"]`) as HTMLElement
  }

  beforeEach(() => {
    window.localStorage.clear()
  })

  it('lists every registered section and does not list the fixed header', async () => {
    await openLayout()

    expect(screen.getByRole('tab', { name: 'Layout' }).getAttribute('aria-selected')).toBe('true')
    expect(screen.getAllByRole('combobox', { name: / width$/ })).toHaveLength(7)
    expect(screen.getByLabelText('Description width')).toBeTruthy()
    expect(screen.getByLabelText('Links & duplicates width')).toBeTruthy()
    expect(screen.getByLabelText('Timeline width')).toBeTruthy()
    expect(screen.getByLabelText('State history width')).toBeTruthy()
    expect(screen.getByLabelText('Notes width')).toBeTruthy()
    expect(screen.getByLabelText('Contacts width')).toBeTruthy()
    expect(screen.getByLabelText('Documents width')).toBeTruthy()
    expect(screen.queryByLabelText(/identity header/i)).toBeNull()
    expect(screen.getByText(/The identity header stays fixed/)).toBeTruthy()
  })

  it('persists a width change immediately', async () => {
    const user = await openLayout()

    await user.selectOptions(screen.getByLabelText('Notes width'), '4')

    expect(readOfferTemplate().sections.find((s) => s.id === 'notes')?.span).toBe(4)
    expect((screen.getByLabelText('Notes width') as HTMLSelectElement).value).toBe('4')
    expect(api.replaceSearchProfile).not.toHaveBeenCalled()
  })

  it('persists collapse and visibility changes immediately', async () => {
    const user = await openLayout()

    await user.click(screen.getByLabelText('Notes collapsed'))
    await user.click(screen.getByLabelText('Contacts visible'))

    let stored = readOfferTemplate()
    expect(stored.sections.find((s) => s.id === 'notes')?.collapsed).toBe(true)
    expect(stored.sections.find((s) => s.id === 'contacts')?.visible).toBe(false)
    expect((screen.getByLabelText('Notes collapsed') as HTMLInputElement).checked).toBe(true)
    expect((screen.getByLabelText('Contacts visible') as HTMLInputElement).checked).toBe(false)

    await user.click(screen.getByLabelText('Contacts visible'))

    stored = readOfferTemplate()
    expect(stored.sections.find((s) => s.id === 'contacts')?.visible).toBe(true)
    expect((screen.getByLabelText('Contacts visible') as HTMLInputElement).checked).toBe(true)
  })

  it('reorders with Move up and Move down and disables boundary controls', async () => {
    const user = await openLayout()

    expect((screen.getByRole('button', { name: 'Move Description up' }) as HTMLButtonElement).disabled).toBe(true)
    expect((screen.getByRole('button', { name: 'Move Documents down' }) as HTMLButtonElement).disabled).toBe(true)

    await user.click(screen.getByRole('button', { name: 'Move Timeline up' }))
    let ids = readOfferTemplate().sections.map((s) => s.id)
    expect(ids.slice(0, 3)).toEqual(['description', 'timeline', 'links'])

    await user.click(screen.getByRole('button', { name: 'Move Timeline down' }))
    ids = readOfferTemplate().sections.map((s) => s.id)
    expect(ids.slice(0, 3)).toEqual(['description', 'links', 'timeline'])
  })

  it('reorders by dragging a section onto another row', async () => {
    await openLayout()

    fireEvent.dragStart(row('notes'))
    fireEvent.dragOver(row('timeline'))
    fireEvent.drop(row('timeline'))

    const ids = readOfferTemplate().sections.map((s) => s.id)
    expect(ids.slice(0, 4)).toEqual(['description', 'links', 'notes', 'timeline'])
  })

  it('resets order, widths, collapse and visibility after confirmation', async () => {
    const user = await openLayout()
    await user.selectOptions(screen.getByLabelText('Notes width'), '4')
    await user.click(screen.getByLabelText('Notes collapsed'))
    await user.click(screen.getByLabelText('Contacts visible'))
    await user.click(screen.getByRole('button', { name: 'Move Timeline up' }))

    await user.click(screen.getByRole('button', { name: 'Reset to default' }))
    const dialog = await screen.findByRole('dialog')
    expect(within(dialog).getByText(/Restore the default section order/)).toBeTruthy()
    await user.click(within(dialog).getByRole('button', { name: 'Reset to default' }))

    await waitFor(() => expect(readOfferTemplate()).toEqual(defaultOfferTemplate()))
    expect(row('description').textContent).toContain('Description')
    expect((screen.getByLabelText('Notes width') as HTMLSelectElement).value).toBe('6')
    expect((screen.getByLabelText('Notes collapsed') as HTMLInputElement).checked).toBe(false)
    expect((screen.getByLabelText('Contacts visible') as HTMLInputElement).checked).toBe(true)
  })
})
