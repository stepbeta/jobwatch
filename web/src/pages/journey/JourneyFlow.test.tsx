import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import { JourneyFlow } from './JourneyFlow'
import type { JourneyOffer } from '../../types'

const direct: JourneyOffer = {
  id: 1,
  title: 'SRE',
  company: 'Acme',
  milestones: [
    { at: '2026-11-01T09:00:00Z', kind: 'none' },
    { at: '2026-11-02T09:00:00Z', kind: 'applied' },
    { at: '2026-11-03T09:00:00Z', kind: 'interview', round: 1 },
  ],
}

const savedThenRejected: JourneyOffer = {
  id: 2,
  title: 'SRE',
  company: 'Beta',
  milestones: [
    { at: '2026-11-01T09:00:00Z', kind: 'saved' },
    { at: '2026-11-02T09:00:00Z', kind: 'applied' },
    { at: '2026-11-05T09:00:00Z', kind: 'negative', cause: 'rejected' },
  ],
}

const secondRound: JourneyOffer = {
  id: 3,
  title: 'SRE',
  company: 'Gamma',
  milestones: [
    { at: '2026-11-01T09:00:00Z', kind: 'saved' },
    { at: '2026-11-02T09:00:00Z', kind: 'applied' },
    { at: '2026-11-03T09:00:00Z', kind: 'interview', round: 1 },
    { at: '2026-11-04T09:00:00Z', kind: 'interview', round: 2 },
    { at: '2026-11-05T09:00:00Z', kind: 'negative', cause: 'rejected' },
  ],
}

const inbound: JourneyOffer = {
  id: 4,
  title: 'SRE',
  company: 'Delta',
  milestones: [
    { at: '2026-11-01T09:00:00Z', kind: 'inbound' },
    { at: '2026-11-02T09:00:00Z', kind: 'interview', round: 1 },
  ],
}

function node(container: HTMLElement, id: string): Element | null {
  return container.querySelector(`[data-node="${id}"]`)
}

function edge(container: HTMLElement, from: string, to: string): Element | null {
  return container.querySelector(`line[data-from="${from}"][data-to="${to}"]`)
}

describe('JourneyFlow', () => {
  it('keeps every state node and adds one interview node per reached round', () => {
    const first = render(<JourneyFlow offers={[direct, savedThenRejected]} />)
    for (const id of [
      'none',
      'saved',
      'applied',
      'negative',
      'offer',
      'accepted',
      'turned_down',
      'interview:1',
    ]) {
      expect(node(first.container, id)).toBeTruthy()
    }
    expect(node(first.container, 'interview:2')).toBeNull()
    expect(node(first.container, 'inbound')).toBeNull()
    first.unmount()

    const second = render(<JourneyFlow offers={[secondRound, inbound]} />)
    expect(node(second.container, 'interview:1')).toBeTruthy()
    expect(node(second.container, 'interview:2')).toBeTruthy()
    expect(node(second.container, 'interview:1')?.getAttribute('class')).toContain(
      'kind-interview',
    )
    expect(node(second.container, 'interview:2')?.getAttribute('class')).toContain(
      'kind-interview',
    )
    const inboundNode = node(second.container, 'inbound')
    expect(inboundNode).toBeTruthy()
    expect(inboundNode?.getAttribute('class')).toContain('kind-inbound')
    expect(inboundNode?.querySelector('circle')?.getAttribute('r')).toBe('14')
    second.unmount()

    // The entrance is part of the range's node set even before the cursor
    // reaches it; it is greyed until then, like any other unreached node.
    const cursor = render(
      <JourneyFlow offers={[inbound]} through={new Date('2026-10-31T23:59:59')} />,
    )
    expect(node(cursor.container, 'inbound')?.getAttribute('class')).toContain('unreached')
  })

  it('draws observed hops only and greys the nodes nothing reaches', () => {
    const { container } = render(<JourneyFlow offers={[direct, savedThenRejected]} />)

    expect(edge(container, 'none', 'applied')?.getAttribute('data-count')).toBe('1')
    expect(edge(container, 'applied', 'interview:1')).toBeTruthy()
    expect(edge(container, 'saved', 'applied')?.getAttribute('data-count')).toBe('1')
    expect(edge(container, 'applied', 'negative')?.getAttribute('data-count')).toBe('1')

    // An offer that never passed through a stage draws no hop into it.
    expect(edge(container, 'none', 'saved')).toBeNull()
    expect(edge(container, 'saved', 'negative')).toBeNull()
    expect(edge(container, 'none', 'negative')).toBeNull()

    for (const id of ['offer', 'accepted', 'turned_down']) {
      expect(node(container, id)?.getAttribute('class')).toContain('unreached')
    }
    for (const id of ['none', 'saved', 'applied', 'interview:1', 'negative']) {
      expect(node(container, id)?.getAttribute('class')).not.toContain('unreached')
    }
  })

  it('keeps the ladder fixed while the cursor only moves the mileage', () => {
    const { container } = render(
      <JourneyFlow offers={[secondRound]} through={new Date('2026-11-02T23:59:59')} />,
    )

    // Interview 2 belongs to the range's ladder even though the cursor has
    // not reached it yet, so the layout does not jump during playback.
    expect(node(container, 'interview:2')?.getAttribute('class')).toContain('unreached')
    expect(edge(container, 'interview:1', 'interview:2')).toBeNull()
    expect(edge(container, 'saved', 'applied')).toBeTruthy()
    expect(edge(container, 'applied', 'interview:1')).toBeNull()
  })

  it('draws a rejection after the second round from Interview 2', () => {
    const { container } = render(<JourneyFlow offers={[secondRound]} />)

    expect(edge(container, 'interview:2', 'negative')?.getAttribute('data-count')).toBe('1')
    expect(edge(container, 'interview:1', 'negative')).toBeNull()
  })

  it('widens an edge with the number of hops it carries', () => {
    const twice: JourneyOffer = { ...direct, id: 5, title: 'SRE (again)' }
    const { container } = render(<JourneyFlow offers={[direct, twice, savedThenRejected]} />)

    const heavy = edge(container, 'none', 'applied')
    const light = edge(container, 'saved', 'applied')
    expect(heavy?.getAttribute('data-count')).toBe('2')
    expect(light?.getAttribute('data-count')).toBe('1')
    expect(Number(heavy?.getAttribute('stroke-width'))).toBeGreaterThan(
      Number(light?.getAttribute('stroke-width')),
    )
  })

  it('exposes each node label and reaching count plus a textual summary', () => {
    render(<JourneyFlow offers={[direct, savedThenRejected]} />)

    expect(screen.getByRole('group', { name: 'Application flow map' })).toBeTruthy()
    expect(screen.getByRole('img', { name: 'Applied: 2 applications reached' })).toBeTruthy()
    expect(screen.getByRole('img', { name: 'Interview 1: 1 application reached' })).toBeTruthy()
    expect(screen.getByRole('img', { name: 'Offer: 0 applications reached' })).toBeTruthy()
    expect(screen.getByText('Interview 1')).toBeTruthy()

    const summary = document.querySelector('.journey-map-summary')?.textContent ?? ''
    expect(summary).toContain('2 applications.')
    expect(summary).toContain('Reached: None (1), Saved (1), Applied (2), Interview 1 (1), Negative (1).')
    expect(summary).toContain('Not reached: Offer (0), Accepted (0), Turned down (0).')
  })
})
