import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, fireEvent, render, screen } from '@testing-library/react'
import { JourneyPage } from './JourneyPage'
import { api } from '../api'
import type { JourneyOffer } from '../types'

vi.mock('../api', () => ({
  api: {
    getJourney: vi.fn(),
  },
  errorMessage: (e: unknown) => (e instanceof Error ? e.message : String(e)),
}))

const offer: JourneyOffer = {
  id: 1,
  title: 'Site Reliability Engineer',
  company: 'Acme',
  milestones: [
    { at: '2026-11-01T10:00:00Z', kind: 'applied' },
    { at: '2026-11-02T10:00:00Z', kind: 'interview', round: 1 },
    { at: '2026-11-03T10:00:00Z', kind: 'negative', cause: 'rejected' },
  ],
}

async function flush(): Promise<void> {
  await act(async () => {
    await Promise.resolve()
  })
}

async function renderPage() {
  const view = render(<JourneyPage />)
  await flush()
  return view
}

function slider(): HTMLInputElement {
  return screen.getByLabelText('Journey day') as HTMLInputElement
}

beforeEach(() => {
  vi.useFakeTimers()
  vi.clearAllMocks()
  vi.mocked(api.getJourney).mockResolvedValue({ cohort: 1, offers: [offer] })
  window.location.hash = '#/journey?from=2026-11-01&to=2026-11-03'
})

afterEach(() => {
  vi.useRealTimers()
})

describe('JourneyPage playback', () => {
  it('opens on the finished picture and never autoplays', async () => {
    const { container } = await renderPage()

    expect(container.querySelector('.journey-story-svg')).toBeTruthy()
    expect(slider().value).toBe('2')
    expect(screen.getByRole('button', { name: 'Replay' })).toBeTruthy()
  })

  it('replays from the first day and stops at the range end', async () => {
    await renderPage()

    fireEvent.click(screen.getByRole('button', { name: 'Replay' }))
    expect(slider().value).toBe('0')
    expect(screen.getByRole('button', { name: 'Pause' })).toBeTruthy()

    act(() => {
      vi.advanceTimersByTime(1000)
    })
    expect(slider().value).toBe('1')

    act(() => {
      vi.advanceTimersByTime(1000)
    })
    expect(slider().value).toBe('2')
    expect(screen.getByRole('button', { name: 'Replay' })).toBeTruthy()
  })

  it('stops playback and moves to the new finished picture on a range change', async () => {
    await renderPage()
    fireEvent.click(screen.getByRole('button', { name: 'Replay' }))
    act(() => {
      vi.advanceTimersByTime(1000)
    })
    expect(slider().value).toBe('1')

    fireEvent.change(screen.getByLabelText('To'), { target: { value: '2026-11-04' } })
    await flush()

    expect(slider().value).toBe('3')
    expect(screen.getByRole('button', { name: 'Replay' })).toBeTruthy()
    act(() => {
      vi.advanceTimersByTime(3000)
    })
    expect(slider().value).toBe('3')
  })

  it('advances one day per tick at the chosen speed and supports scrubbing', async () => {
    await renderPage()

    fireEvent.click(screen.getByRole('button', { name: 'Replay' }))
    fireEvent.click(screen.getByRole('button', { name: '4×' }))

    act(() => {
      vi.advanceTimersByTime(250)
    })
    expect(slider().value).toBe('1')

    fireEvent.change(slider(), { target: { value: '0' } })
    expect(slider().value).toBe('0')
    expect(screen.getByRole('button', { name: 'Play' })).toBeTruthy()
  })
})
