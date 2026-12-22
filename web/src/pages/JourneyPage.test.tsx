import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { JourneyPage } from './JourneyPage'
import { api } from '../api'
import type { JourneyOffer, JourneyResponse } from '../types'

vi.mock('../api', () => ({
  api: {
    getJourney: vi.fn(),
  },
  errorMessage: (e: unknown) => (e instanceof Error ? e.message : String(e)),
}))

const interview: JourneyOffer = {
  id: 42,
  title: 'Site Reliability Engineer',
  company: 'Acme',
  milestones: [
    { at: '2026-11-10T10:00:00Z', kind: 'applied' },
    { at: '2026-11-15T10:00:00Z', kind: 'interview', round: 1 },
  ],
}

function respond(response: JourneyResponse = { cohort: 1, offers: [interview] }) {
  vi.mocked(api.getJourney).mockResolvedValue(response)
}

beforeEach(() => {
  vi.clearAllMocks()
  window.location.hash = '#/journey'
})

describe('JourneyPage', () => {
  it('shows the explanatory note only while a start date narrows the cohort', async () => {
    window.location.hash = '#/journey?from=2026-11-10'
    respond()
    render(<JourneyPage />)

    expect(await screen.findByText(/Only offers whose journey started on or after/)).toBeTruthy()
    expect(api.getJourney).toHaveBeenCalledWith({ from: '2026-11-10', to: '' })

    await userEvent.click(screen.getByRole('button', { name: 'All' }))

    await waitFor(() =>
      expect(screen.queryByText(/Only offers whose journey started on or after/)).toBeNull(),
    )
    expect(window.location.hash).toBe('#/journey')
    await waitFor(() => expect(api.getJourney).toHaveBeenLastCalledWith({ from: '', to: '' }))
  })

  it('hides the note when All is the initial range', async () => {
    respond()
    render(<JourneyPage />)

    await screen.findByRole('heading', { name: 'Your journey' })
    expect(screen.queryByText(/Only offers whose journey started/)).toBeNull()
  })

  it('persists the range in the URL and nothing else', async () => {
    respond()
    render(<JourneyPage />)

    fireEvent.change(screen.getByLabelText('From'), { target: { value: '2026-11-10' } })
    await waitFor(() => expect(window.location.hash).toBe('#/journey?from=2026-11-10'))

    fireEvent.change(screen.getByLabelText('To'), { target: { value: '2026-11-20' } })
    await waitFor(() =>
      expect(window.location.hash).toBe('#/journey?from=2026-11-10&to=2026-11-20'),
    )
  })

  it('renders the story as its only view and ignores a stale view parameter', async () => {
    window.location.hash = '#/journey?view=counts'
    respond()
    render(<JourneyPage />)

    expect(await screen.findByRole('group', { name: 'Application journey story' })).toBeTruthy()
    expect(screen.queryByRole('tablist')).toBeNull()
    expect(screen.queryByRole('tabpanel')).toBeNull()
    expect(screen.queryByRole('tab')).toBeNull()
    expect(screen.queryByText('Counts')).toBeNull()
    expect(screen.queryByText('Flow')).toBeNull()
    // The stale parameter is dropped instead of being carried forward.
    await waitFor(() => expect(window.location.hash).toBe('#/journey'))
  })

  it('renders an empty state without a chart', async () => {
    respond({ cohort: 0, offers: [] })
    const { container } = render(<JourneyPage />)

    expect(await screen.findByText('No applications in this range.')).toBeTruthy()
    // Nothing points at a missing panel: the range controls stay available
    // to widen the cohort and no picture is drawn.
    expect(screen.queryByRole('tablist')).toBeNull()
    expect(screen.queryByRole('tabpanel')).toBeNull()
    expect(screen.getByLabelText('From')).toBeTruthy()
    expect(screen.getByLabelText('To')).toBeTruthy()
    expect(container.querySelector('svg')).toBeNull()
    expect(container.querySelector('.journey-story')).toBeNull()
    expect(screen.queryByRole('status')).toBeNull()
  })
})
