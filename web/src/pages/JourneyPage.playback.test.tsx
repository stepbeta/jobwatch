import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, fireEvent, render, screen } from '@testing-library/react'
import { JourneyPage } from './JourneyPage'
import { api } from '../api'
import { fmtLocalDay } from '../format'
import { journeyOffer, localNoon as at } from '../test/journey'

vi.mock('../api', () => ({
  api: {
    getJourney: vi.fn(),
  },
  errorMessage: (e: unknown) => (e instanceof Error ? e.message : String(e)),
}))

// One application that dies after round 1 and one that waits, applied on a
// later day, so the picture grows across the range and its last two days
// carry no milestone.
const rejected = journeyOffer(1, [
  { at: at('2026-11-01'), kind: 'applied' },
  { at: at('2026-11-02'), kind: 'interview', round: 1 },
  { at: at('2026-11-03'), kind: 'negative', cause: 'rejected' },
])
const waiting = journeyOffer(2, [{ at: at('2026-11-04'), kind: 'applied' }])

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

function storySVG(container: HTMLElement): Element | null {
  return container.querySelector('.journey-story-svg')
}

function segments(container: HTMLElement): number {
  return container.querySelectorAll('.journey-ribbon').length
}

function progress(container: HTMLElement): string | null {
  return container.querySelector('.journey-story-progress')?.textContent ?? null
}

function tick(milliseconds: number): void {
  act(() => {
    vi.advanceTimersByTime(milliseconds)
  })
}

beforeEach(() => {
  vi.useFakeTimers()
  vi.clearAllMocks()
  vi.mocked(api.getJourney).mockResolvedValue({ cohort: 2, offers: [rejected, waiting] })
  window.location.hash = '#/journey?from=2026-11-01&to=2026-11-05'
})

afterEach(() => {
  vi.useRealTimers()
})

describe('JourneyPage playback', () => {
  it('opens on the finished picture and never autoplays', async () => {
    const { container } = await renderPage()

    expect(storySVG(container)).toBeTruthy()
    expect(slider().value).toBe('4')
    expect(screen.getByRole('button', { name: 'Replay' })).toBeTruthy()
    expect(segments(container)).toBe(3)
    // The progress line belongs to a partial picture only.
    expect(progress(container)).toBeNull()
  })

  it('replays from the first day and ends on the static picture', async () => {
    const { container } = await renderPage()
    const finished = storySVG(container)?.innerHTML

    fireEvent.click(screen.getByRole('button', { name: 'Replay' }))
    expect(slider().value).toBe('0')
    expect(screen.getByRole('button', { name: 'Pause' })).toBeTruthy()
    expect(segments(container)).toBe(0)
    expect(progress(container)).toBe(
      `0 of 2 applications drawn by ${fmtLocalDay('2026-11-01')}`,
    )

    const drawn = [1, 2, 3, 3]
    drawn.forEach((expected, index) => {
      tick(1000)
      expect(slider().value).toBe(String(index + 1))
      expect(segments(container)).toBe(expected)
    })

    expect(screen.getByRole('button', { name: 'Replay' })).toBeTruthy()
    expect(progress(container)).toBeNull()
    expect(storySVG(container)?.innerHTML).toBe(finished)
  })

  it('leaves a day with no milestone unchanged and unskipped', async () => {
    const { container } = await renderPage()

    fireEvent.click(screen.getByRole('button', { name: 'Replay' }))
    tick(3000)
    expect(slider().value).toBe('3')
    const withEveryMilestone = storySVG(container)?.innerHTML
    expect(progress(container)).toBe(`2 of 2 applications drawn by ${fmtLocalDay('2026-11-04')}`)

    // 5 November carries no milestone: the cursor moves, the drawing does not.
    tick(1000)
    expect(slider().value).toBe('4')
    expect(storySVG(container)?.innerHTML).toBe(withEveryMilestone)
    expect(progress(container)).toBeNull()
  })

  it('stops playback and resets to the new finished picture on a range change', async () => {
    const { container } = await renderPage()

    fireEvent.click(screen.getByRole('button', { name: 'Replay' }))
    tick(1000)
    expect(slider().value).toBe('1')
    expect(progress(container)).not.toBeNull()

    fireEvent.change(screen.getByLabelText('To'), { target: { value: '2026-11-06' } })
    await flush()

    expect(slider().value).toBe('5')
    expect(screen.getByRole('button', { name: 'Replay' })).toBeTruthy()
    expect(progress(container)).toBeNull()
    expect(segments(container)).toBe(3)

    tick(3000)
    expect(slider().value).toBe('5')
    expect(segments(container)).toBe(3)
  })

  it('advances one day per tick at the chosen speed and supports scrubbing', async () => {
    await renderPage()

    fireEvent.click(screen.getByRole('button', { name: 'Replay' }))
    fireEvent.click(screen.getByRole('button', { name: '4×' }))

    tick(250)
    expect(slider().value).toBe('1')

    fireEvent.change(slider(), { target: { value: '0' } })
    expect(slider().value).toBe('0')
    expect(screen.getByRole('button', { name: 'Play' })).toBeTruthy()
  })
})
