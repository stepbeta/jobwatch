import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import { JourneyCounts } from './JourneyCounts'
import type { JourneyOffer } from '../../types'

const rejected: JourneyOffer = {
  id: 1,
  title: 'SRE',
  company: 'Acme',
  milestones: [
    { at: '2026-11-01T09:00:00Z', kind: 'applied' },
    { at: '2026-11-02T09:00:00Z', kind: 'interview', round: 1 },
    { at: '2026-11-03T09:00:00Z', kind: 'negative', cause: 'rejected' },
  ],
}

const stillApplied: JourneyOffer = {
  id: 2,
  title: 'SRE',
  company: 'Beta',
  milestones: [{ at: '2026-11-02T10:00:00Z', kind: 'applied' }],
}

const secondRound: JourneyOffer = {
  id: 3,
  title: 'SRE',
  company: 'Gamma',
  milestones: [
    { at: '2026-11-01T09:00:00Z', kind: 'applied' },
    { at: '2026-11-02T09:00:00Z', kind: 'interview', round: 1 },
    { at: '2026-11-03T09:00:00Z', kind: 'interview', round: 2 },
  ],
}

function through(day: string): Date {
  return new Date(`${day}T23:59:59Z`)
}

function bar(container: HTMLElement, stage: string): Element | null {
  return container.querySelector(`[data-stage="${stage}"]`)
}

function widthOf(container: HTMLElement, stage: string): number {
  const style =
    bar(container, stage)?.querySelector('.journey-bar-fill')?.getAttribute('style') ?? ''
  const match = style.match(/width:\s*([\d.]+)%/)
  return match ? Number(match[1]) : Number.NaN
}

function cohortOffer(id: number, milestones: JourneyOffer['milestones']): JourneyOffer {
  return { id, title: `Offer ${id}`, company: 'Acme', milestones }
}

describe('JourneyCounts', () => {
  it('moves an offer from its stage to Negative through a rejection', () => {
    const before = render(<JourneyCounts offers={[rejected]} through={through('2026-11-02')} />)
    expect(bar(before.container, 'interview:1')?.getAttribute('data-count')).toBe('1')
    expect(bar(before.container, 'negative')?.getAttribute('data-count')).toBe('0')
    const interviewFill = bar(before.container, 'interview:1')?.querySelector('.journey-bar-fill')
    expect(interviewFill?.getAttribute('style')).toContain('width: 100%')
    before.unmount()

    const after = render(<JourneyCounts offers={[rejected]} through={through('2026-11-03')} />)
    expect(bar(after.container, 'interview:1')?.getAttribute('data-count')).toBe('0')
    expect(bar(after.container, 'negative')?.getAttribute('data-count')).toBe('1')
    const negativeFill = bar(after.container, 'negative')?.querySelector('.journey-bar-fill')
    expect(negativeFill?.getAttribute('style')).toContain('width: 100%')
    // The bar stays coloured because Applied and Interview 1 held an offer
    // earlier in the range, even though both are empty now.
    expect(bar(after.container, 'applied')?.getAttribute('class')).not.toContain('unfilled')
    expect(bar(after.container, 'interview:1')?.getAttribute('class')).not.toContain('unfilled')
  })

  it('counts started applications against the cohort in the caption', () => {
    const early = render(
      <JourneyCounts offers={[rejected, stillApplied]} through={through('2026-11-01')} />,
    )
    expect(screen.getByText('1 of 2 applications started.')).toBeTruthy()
    early.unmount()

    render(<JourneyCounts offers={[rejected, stillApplied]} through={through('2026-11-03')} />)
    expect(screen.getByText('2 of 2 applications started.')).toBeTruthy()
  })

  it('shows every bar empty before the first application', () => {
    const { container } = render(
      <JourneyCounts offers={[rejected, stillApplied]} through={through('2026-10-01')} />,
    )

    expect(screen.getByText('0 of 2 applications started.')).toBeTruthy()
    const bars = container.querySelectorAll('[data-stage]')
    expect(bars.length).toBeGreaterThan(0)
    for (const item of bars) {
      expect(item.getAttribute('data-count')).toBe('0')
      expect(item.getAttribute('class')).toContain('unfilled')
    }
  })

  it('scales every bar against the cohort instead of the largest bar at the cursor', () => {
    const offers: JourneyOffer[] = []
    for (let i = 1; i <= 12; i++) {
      offers.push(
        cohortOffer(i, [
          { at: '2026-11-01T09:00:00Z', kind: 'applied' },
          { at: '2026-11-02T09:00:00Z', kind: 'negative', cause: 'rejected' },
        ]),
      )
    }
    for (let i = 13; i <= 22; i++) {
      offers.push(cohortOffer(i, [{ at: '2026-11-01T09:00:00Z', kind: 'applied' }]))
    }
    // A second-round-free offer stays in Interview 1 throughout and acts as
    // the constant bar whose width must not move with the cursor.
    offers.push(
      cohortOffer(23, [
        { at: '2026-11-01T09:00:00Z', kind: 'applied' },
        { at: '2026-11-01T10:00:00Z', kind: 'interview', round: 1 },
      ]),
    )

    const early = render(<JourneyCounts offers={offers} through={through('2026-11-01')} />)
    expect(widthOf(early.container, 'applied')).toBeCloseTo((22 / 23) * 100, 4)
    expect(widthOf(early.container, 'negative')).toBe(0)
    expect(widthOf(early.container, 'interview:1')).toBeCloseTo((1 / 23) * 100, 4)
    early.unmount()

    const late = render(<JourneyCounts offers={offers} through={through('2026-11-02')} />)
    expect(widthOf(late.container, 'negative')).toBeCloseTo((12 / 23) * 100, 4)
    expect(widthOf(late.container, 'applied')).toBeCloseTo((10 / 23) * 100, 4)
    expect(widthOf(late.container, 'interview:1')).toBeCloseTo((1 / 23) * 100, 4)
    // The largest bar is a share of the cohort, not a full track.
    expect(widthOf(late.container, 'negative')).toBeLessThan(100)
  })

  it('keeps the node set fixed, skips None and Inbound, and greys unseen stages', () => {
    const { container } = render(<JourneyCounts offers={[rejected, secondRound]} />)

    for (const stage of [
      'saved',
      'applied',
      'interview:1',
      'interview:2',
      'offer',
      'accepted',
      'turned_down',
      'negative',
    ]) {
      expect(bar(container, stage)).toBeTruthy()
    }
    expect(bar(container, 'none')).toBeNull()
    expect(bar(container, 'inbound')).toBeNull()

    expect(bar(container, 'interview:1')?.getAttribute('class')).toContain('kind-interview')
    expect(bar(container, 'interview:2')?.getAttribute('class')).toContain('kind-interview')
    expect(bar(container, 'negative')?.getAttribute('class')).toContain('kind-negative')
    expect(bar(container, 'offer')?.getAttribute('class')).toContain('unfilled')
    expect(bar(container, 'accepted')?.getAttribute('class')).toContain('unfilled')
    expect(bar(container, 'negative')?.getAttribute('class')).not.toContain('unfilled')
    expect(screen.getByRole('img', { name: 'Negative: 1 application' })).toBeTruthy()
    expect(screen.getByRole('img', { name: 'Interview 2: 1 application' })).toBeTruthy()
  })
})
