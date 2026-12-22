import { describe, expect, it } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { JourneyOffer } from '../../types'
import { fmtLocalDay } from '../../format'
import {
  JOURNEY_END_DAY,
  journeyOffer,
  localNoon as at,
  referenceCohort,
} from '../../test/journey'
import { endOfDay } from './clock'
import { JourneyStory } from './JourneyStory'

const reference = referenceCohort()

// One application per stage and sink, so every palette class and texture
// hook appears in a single picture.
const paletteCohort: JourneyOffer[] = [
  journeyOffer(1, [
    { at: at('2026-11-01'), kind: 'applied' },
    { at: at('2026-11-02'), kind: 'interview', round: 1 },
    { at: at('2026-11-03'), kind: 'offer' },
    { at: at('2026-11-05'), kind: 'accepted' },
  ]),
  journeyOffer(2, [
    { at: at('2026-11-01'), kind: 'applied' },
    { at: at('2026-11-02'), kind: 'interview', round: 1 },
    { at: at('2026-11-06'), kind: 'turned_down' },
  ]),
  journeyOffer(3, [
    { at: at('2026-11-01'), kind: 'applied' },
    { at: at('2026-11-04'), kind: 'negative', cause: 'rejected' },
  ]),
  journeyOffer(4, [
    { at: at('2026-11-01'), kind: 'applied' },
    { at: at('2026-11-02'), kind: 'interview', round: 1 },
    { at: at('2026-11-07'), kind: 'negative', cause: 'ghosted' },
  ]),
  journeyOffer(5, [
    { at: at('2026-11-01'), kind: 'applied' },
    { at: at('2026-11-08'), kind: 'negative', cause: 'migration' },
  ]),
  journeyOffer(6, [{ at: at('2026-11-01'), kind: 'applied' }]),
  // An offer nobody answered: the only link that leaves the Offer column.
  journeyOffer(7, [
    { at: at('2026-11-01'), kind: 'applied' },
    { at: at('2026-11-02'), kind: 'interview', round: 1 },
    { at: at('2026-11-03'), kind: 'offer' },
  ]),
]

function renderStory(offers: JourneyOffer[] = reference) {
  return render(<JourneyStory offers={offers} endDay={JOURNEY_END_DAY} />)
}

function links(container: HTMLElement): Element[] {
  return Array.from(container.querySelectorAll('a[data-ribbon]'))
}

function link(container: HTMLElement, id: number): Element {
  const found = container.querySelector(`a[data-ribbon="${id}"]`)
  if (!found) throw new Error(`no ribbon ${id}`)
  return found
}

function texts(container: HTMLElement, selector: string): string[] {
  return Array.from(container.querySelectorAll(selector)).map((node) => node.textContent ?? '')
}

function segmentClasses(container: HTMLElement, id: number): string[] {
  return Array.from(link(container, id).querySelectorAll('.journey-ribbon')).map(
    (node) => node.getAttribute('class') ?? '',
  )
}

describe('JourneyStory bands', () => {
  it('prints every band count with nothing focused', () => {
    const { container } = renderStory()

    expect(container.querySelectorAll('.journey-ribbon-link.active')).toHaveLength(0)
    expect(container.querySelectorAll('.journey-ribbon-link.dimmed')).toHaveLength(0)
    expect(texts(container, '.journey-stage-count')).toEqual(['23', '9', '4', '0'])
    expect(texts(container, '.journey-legend-count')).toEqual(['0', '0', '6', '15', '2'])
  })

  it('labels every gate, every outcome band and the range end', () => {
    const { container } = renderStory()

    expect(screen.getByRole('group', { name: 'Application journey story' })).toBeTruthy()
    // The picture is drawn at its intrinsic size, so one ribbon stays one
    // unit thick and a tall cohort scrolls instead of shrinking.
    const svg = container.querySelector('.journey-story-svg')
    expect(svg?.getAttribute('viewBox')).toBe(
      `0 0 ${svg?.getAttribute('width')} ${svg?.getAttribute('height')}`,
    )
    expect(texts(container, '.journey-stage-name')).toEqual([
      'Applications',
      'Interview 1',
      'Interview 2',
      'Offer',
    ])
    expect(texts(container, '.journey-legend-label')).toEqual([
      'Accepted',
      'Turned down',
      'Waiting',
      'Rejected',
      'Ghosted',
    ])
    expect(container.querySelector('.journey-today-label')?.textContent).toBe(
      fmtLocalDay(JOURNEY_END_DAY),
    )
    const today = container.querySelector('.journey-today-line')
    expect(today?.getAttribute('x1')).toBe(today?.getAttribute('x2'))
    expect(today?.getAttribute('y1')).not.toBe(today?.getAttribute('y2'))
  })

  it('keeps the zero Offer, Accepted and Turned down nodes marked zero', () => {
    const { container } = renderStory()

    const offer = container.querySelector('[data-node="stage:offer"]')
    expect(offer?.getAttribute('class')).toContain('zero')
    expect(offer?.getAttribute('data-count')).toBe('0')

    for (const id of ['accepted', 'turned_down']) {
      const row = container.querySelector(`[data-outcome="${id}"]`)
      expect(row?.getAttribute('class')).toContain('zero')
      expect(row?.getAttribute('data-count')).toBe('0')
    }

    // A total that holds applications is not greyed.
    const waiting = container.querySelector('[data-outcome="waiting"]')
    expect(waiting?.getAttribute('class')).not.toContain('zero')
    expect(waiting?.getAttribute('data-count')).toBe('6')
  })

  it('draws a node for every stage and every outcome that happened', () => {
    const { container } = renderStory()

    const rejected = container.querySelector('[data-node="outcome:applied:rejected"]')
    expect(rejected?.getAttribute('data-count')).toBe('11')
    expect(rejected?.querySelector('.journey-outcome-label')?.textContent).toBe('Rejected 11')
    expect(
      container.querySelector('[data-node="outcome:interview:2:waiting"] .journey-outcome-label')
        ?.textContent,
    ).toBe('Waiting 1')
    for (const node of Array.from(container.querySelectorAll('.journey-node'))) {
      expect(node.querySelector('.journey-node-bar')).toBeTruthy()
    }
    // A sink closes on a solid cap; the waiting node stays open.
    for (const id of ['outcome:applied:rejected', 'outcome:interview:1:ghosted']) {
      expect(container.querySelector(`[data-node="${id}"] .journey-node-cap`)).toBeTruthy()
    }
    expect(container.querySelector('[data-node="outcome:applied:waiting"] .journey-node-cap')).toBeNull()
  })
})

describe('JourneyStory ribbons', () => {
  it('draws one link per application, pointing at the offer', () => {
    const { container } = renderStory()

    const anchors = links(container)
    expect(anchors).toHaveLength(23)
    expect(
      anchors
        .map((anchor) => Number(anchor.getAttribute('data-ribbon')))
        .sort((left, right) => left - right),
    ).toEqual(reference.map((offer) => offer.id))
    for (const anchor of anchors) {
      expect(anchor.getAttribute('href')).toBe(`#/offers/${anchor.getAttribute('data-ribbon')}`)
    }
  })

  it('takes the palette of the stage each segment enters', () => {
    const { container } = renderStory(paletteCohort)

    const tokens = new Set(
      Array.from(container.querySelectorAll('.journey-ribbon'))
        .map((node) => node.getAttribute('class') ?? '')
        .map((value) => /kind-(\w+)/.exec(value)?.[1])
        .filter((token): token is string => token !== undefined),
    )
    expect([...tokens].sort()).toEqual([
      'accepted',
      'applied',
      'interview',
      'negative',
      'offer',
      'turned_down',
    ])

    expect(segmentClasses(container, 3)).toEqual([
      'journey-ribbon kind-negative journey-outcome-rejected',
    ])
    expect(segmentClasses(container, 4).at(-1)).toContain('journey-outcome-ghosted')
    expect(segmentClasses(container, 5).at(-1)).toContain('journey-outcome-rejected')
    // A waiting tail keeps the colour of the stage it waits in.
    expect(segmentClasses(container, 6)).toEqual(['journey-ribbon kind-applied journey-outcome-waiting'])
    // A link that leaves Offer is the only offer-coloured stroke.
    expect(segmentClasses(container, 7).at(-1)).toContain('kind-offer')
    // Stage nodes and total rows carry the same tokens for their bars.
    expect(container.querySelector('[data-node="stage:interview:1"]')?.getAttribute('class')).toContain(
      'kind-interview',
    )
    expect(container.querySelector('[data-outcome="ghosted"]')?.getAttribute('class')).toContain(
      'kind-negative',
    )
    expect(container.querySelector('[data-outcome="waiting"]')?.getAttribute('class')).toContain(
      'kind-waiting',
    )
  })

  it('lays a 12px transparent hit stroke over every ribbon', () => {
    const { container } = renderStory()

    for (const anchor of links(container)) {
      const hit = anchor.querySelector('.journey-ribbon-hit')
      expect(hit?.getAttribute('stroke-width')).toBe('12')
      expect(hit?.getAttribute('stroke')).toBe('transparent')
    }
  })

  it('starts every ribbon at the cohort column', () => {
    const { container } = renderStory()
    expect(container.querySelectorAll('.journey-ribbon-inlet')).toHaveLength(0)
    const cohort = container.querySelector('[data-node="cohort"]')
    expect(cohort?.getAttribute('data-count')).toBe('23')
    // No applied node: the applied stage is the cohort's entry state.
    expect(container.querySelector('[data-node="stage:applied"]')).toBeNull()
  })
})

describe('JourneyStory interaction', () => {
  it('highlights one ribbon on hover and fills the detail panel', async () => {
    const user = userEvent.setup()
    const { container } = renderStory()
    const waiting = link(container, 8)

    await user.hover(waiting)

    expect(waiting.getAttribute('class')).toContain('active')
    for (const other of links(container)) {
      if (other === waiting) continue
      expect(other.getAttribute('class')).toContain('dimmed')
    }

    const detail = screen.getByRole('status')
    expect(detail.getAttribute('aria-live')).toBe('polite')
    expect(detail.textContent).toContain('Company 8')
    expect(detail.textContent).toContain('Role 8')
    expect(detail.textContent).toContain(fmtLocalDay('2026-11-08'))
    expect(detail.textContent).toContain(fmtLocalDay('2026-11-09'))
    expect(detail.textContent).toContain(fmtLocalDay('2026-11-10'))
    expect(detail.textContent).toContain('33 silent days')
    // The dates sit under labelled captions and the outcome is a chip.
    expect(
      Array.from(detail.querySelectorAll('dt')).map((node) => node.textContent),
    ).toEqual(['Applied', 'Interview 1', 'Interview 2'])
    const chip = detail.querySelector('.journey-detail-outcome')
    expect(chip?.textContent).toBe('Waiting · 33 silent days')
    expect(chip?.getAttribute('class')).toContain('kind-interview')
  })

  it('shows the same detail on focus and restores the picture on blur and leave', async () => {
    const user = userEvent.setup()
    const { container } = renderStory()
    const rejected = link(container, 10)

    fireEvent.focus(rejected)
    expect(rejected.getAttribute('class')).toContain('active')
    expect(screen.getByRole('status').textContent).toContain(fmtLocalDay('2026-11-11'))

    fireEvent.blur(rejected)
    expect(container.querySelectorAll('.journey-ribbon-link.active')).toHaveLength(0)
    expect(container.querySelectorAll('.journey-ribbon-link.dimmed')).toHaveLength(0)
    expect(screen.getByRole('status').textContent).toContain('Hover or focus a ribbon')

    await user.hover(rejected)
    await user.unhover(rejected)
    expect(container.querySelectorAll('.journey-ribbon-link.active')).toHaveLength(0)
  })

  it('names each ribbon with the facts the detail prints', () => {
    const { container } = renderStory()

    const name = link(container, 10).getAttribute('aria-label') ?? ''
    expect(name).toContain('Company 10')
    expect(name).toContain('Role 10')
    expect(name).toContain(`Applied ${fmtLocalDay('2026-11-10')}`)
    expect(name).toContain(`Rejected ${fmtLocalDay('2026-11-11')}`)
  })

  it('opens the offer on activation', () => {
    const { container } = renderStory()
    const target = link(container, 10)

    expect(target.getAttribute('href')).toBe('#/offers/10')
    window.location.hash = '#/journey'
    fireEvent.click(target)
    expect(window.location.hash).toBe('#/offers/10')
  })

  it('lists the cohort and every band count in a visually hidden summary', () => {
    const { container } = renderStory()

    const summary = container.querySelector('.journey-story-summary')
    expect(summary?.getAttribute('class')).toContain('sr-only')
    expect(summary?.textContent).toContain('23 applications.')
    expect(summary?.textContent).toContain('Applications (23)')
    expect(summary?.textContent).toContain('Accepted (0)')
    expect(summary?.textContent).toContain('Waiting (6)')
    expect(summary?.textContent).toContain('Rejected (15)')
  })
})

describe('JourneyStory reveal', () => {
  it('draws the prefix dated on or before the cursor and reports progress', () => {
    const { container } = render(
      <JourneyStory
        offers={reference}
        endDay={JOURNEY_END_DAY}
        through={endOfDay('2026-11-09')}
      />,
    )

    // Applications whose first stop is still in the future are not drawn.
    expect(container.querySelector('[data-ribbon="10"]')).toBeNull()
    expect(segmentClasses(container, 8)).toHaveLength(1)
    // The counts stay the range's counts while the picture is partial.
    expect(texts(container, '.journey-stage-count')).toEqual(['23', '9', '4', '0'])
    expect(texts(container, '.journey-legend-count')).toEqual(['0', '0', '6', '15', '2'])

    const progress = container.querySelector('.journey-story-progress')
    expect(progress?.getAttribute('aria-live')).toBe('polite')
    expect(progress?.textContent).toBe(
      `8 of 23 applications drawn by ${fmtLocalDay('2026-11-09')}`,
    )
  })

  it('shows no progress line on the finished picture', () => {
    const { container } = renderStory()

    expect(container.querySelector('.journey-story-progress')).toBeNull()
    expect(segmentClasses(container, 8)).toHaveLength(3)
    expect(segmentClasses(container, 10).at(-1)).toContain('journey-outcome-rejected')
  })
})
