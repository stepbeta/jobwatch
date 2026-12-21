import { describe, expect, it } from 'vitest'
import type { JourneyMilestone, JourneyOffer } from '../../types'
import { addDays, endOfDay } from './clock'
import {
  STORY_GROUP_GAP,
  STORY_INLET,
  STORY_UNIT,
  STORY_ZERO_LANE,
  buildStory,
  deriveApplication,
  revealStops,
  type JourneyStory,
  type StoryApplication,
  type StoryRibbon,
} from './story'

// Fixtures use local noon so every milestone lands on the same calendar day
// whatever the test machine's zone is; milestoneDay buckets local days.
function at(day: string): string {
  return `${day}T12:00:00`
}

function journey(id: number, milestones: JourneyMilestone[]): JourneyOffer {
  return { id, title: `Role ${id}`, company: `Company ${id}`, milestones }
}

function ribbonByID(story: JourneyStory, id: number): StoryRibbon {
  const ribbon = story.ribbons.find((entry) => entry.id === id)
  if (!ribbon) throw new Error(`no ribbon ${id}`)
  return ribbon
}

const END_DAY = '2026-12-13'

interface DerivationCase {
  name: string
  milestones: JourneyMilestone[]
  want: Partial<StoryApplication>
}

// One row per terminal shape the story has to read from the stored history.
const derivationCases: DerivationCase[] = [
  {
    name: 'rejected after the second round',
    milestones: [
      { at: at('2026-11-01'), kind: 'none' },
      { at: at('2026-11-02'), kind: 'applied' },
      { at: at('2026-11-03'), kind: 'interview', round: 1 },
      { at: at('2026-11-05'), kind: 'interview', round: 2 },
      { at: at('2026-11-09'), kind: 'negative', cause: 'rejected' },
    ],
    want: {
      appliedDay: '2026-11-02',
      inbound: false,
      outcome: 'rejected',
      outcomeDay: '2026-11-09',
      lastStageID: 'interview:2',
      silentDays: 34,
      rounds: [
        { round: 1, at: at('2026-11-03'), day: '2026-11-03' },
        { round: 2, at: at('2026-11-05'), day: '2026-11-05' },
      ],
    },
  },
  {
    name: 'ghosted after the first round',
    milestones: [
      { at: at('2026-11-02'), kind: 'applied' },
      { at: at('2026-11-06'), kind: 'interview', round: 1 },
      { at: at('2026-11-20'), kind: 'negative', cause: 'ghosted' },
    ],
    want: {
      outcome: 'ghosted',
      outcomeDay: '2026-11-20',
      lastStageID: 'interview:1',
      silentDays: 23,
      rounds: [{ round: 1, at: at('2026-11-06'), day: '2026-11-06' }],
    },
  },
  {
    name: 'a migration negative is unrecorded',
    milestones: [
      { at: at('2026-11-05'), kind: 'saved' },
      { at: at('2026-11-07'), kind: 'applied' },
      { at: at('2026-11-08'), kind: 'negative', cause: 'migration' },
    ],
    want: {
      appliedDay: '2026-11-07',
      outcome: 'unrecorded',
      outcomeDay: '2026-11-08',
      lastStageID: 'applied',
      silentDays: 35,
    },
  },
  {
    name: 'a manual negative is unrecorded',
    milestones: [
      { at: at('2026-11-10'), kind: 'applied' },
      { at: at('2026-11-12'), kind: 'negative', cause: 'manual' },
    ],
    want: {
      outcome: 'unrecorded',
      outcomeDay: '2026-11-12',
      lastStageID: 'applied',
      silentDays: 31,
    },
  },
  {
    name: 'an application with no outcome waits',
    milestones: [
      { at: at('2026-12-01'), kind: 'applied' },
      { at: at('2026-12-02'), kind: 'interview', round: 1 },
    ],
    want: {
      appliedDay: '2026-12-01',
      outcome: 'waiting',
      outcomeAt: null,
      outcomeDay: null,
      lastStageID: 'interview:1',
      silentDays: 11,
    },
  },
  {
    name: 'an accepted application ends on its offer',
    milestones: [
      { at: at('2026-11-02'), kind: 'applied' },
      { at: at('2026-11-04'), kind: 'interview', round: 1 },
      { at: at('2026-11-10'), kind: 'offer' },
      { at: at('2026-11-15'), kind: 'accepted' },
    ],
    want: {
      outcome: 'accepted',
      outcomeDay: '2026-11-15',
      lastStageID: 'offer',
      silentDays: 28,
    },
  },
  {
    name: 'a turned-down application ends on its last round',
    milestones: [
      { at: at('2026-11-02'), kind: 'applied' },
      { at: at('2026-11-06'), kind: 'interview', round: 1 },
      { at: at('2026-11-12'), kind: 'turned_down' },
    ],
    want: {
      outcome: 'turned_down',
      outcomeDay: '2026-11-12',
      lastStageID: 'interview:1',
      silentDays: 31,
    },
  },
  {
    name: 'an inbound application has no applied date',
    milestones: [
      { at: at('2026-11-02'), kind: 'inbound' },
      { at: at('2026-11-02'), kind: 'interview', round: 1 },
      { at: at('2026-11-08'), kind: 'negative', cause: 'rejected' },
    ],
    want: {
      appliedAt: null,
      appliedDay: null,
      inbound: true,
      inboundDay: '2026-11-02',
      outcome: 'rejected',
      outcomeDay: '2026-11-08',
      lastStageID: 'interview:1',
      silentDays: 35,
    },
  },
  {
    name: 'an inbound rejection before any interview reaches no stage',
    milestones: [
      { at: at('2026-11-02'), kind: 'inbound' },
      { at: at('2026-11-03'), kind: 'negative', cause: 'rejected' },
    ],
    want: {
      inbound: true,
      outcome: 'rejected',
      outcomeDay: '2026-11-03',
      lastStageID: null,
      silentDays: 40,
    },
  },
]

describe('deriveApplication', () => {
  it('has nothing to draw for a journey with no milestone', () => {
    expect(deriveApplication(journey(99, []), END_DAY)).toBeNull()
  })

  for (const testCase of derivationCases) {
    it(testCase.name, () => {
      const got = deriveApplication(journey(1, testCase.milestones), END_DAY)
      expect(got).not.toBeNull()
      expect(got).toMatchObject(testCase.want)
    })
  }
})

// Reference picture of a synthetic cohort shaped like the local database:
// 23 applications, 19 applied, 9 at round 1 (5 applied + 4 inbound), 4 at
// round 2, none at offer; 12 rejected, 2 ghosted, 3 unrecorded, 6 waiting.
type ReferenceOutcome = 'rejected' | 'ghosted' | 'unrecorded' | 'waiting'

interface ReferenceRow {
  id: number
  inbound?: boolean
  rounds: number
  outcome: ReferenceOutcome
  cause?: string
}

const REFERENCE_ROWS: ReferenceRow[] = [
  { id: 1, inbound: true, rounds: 1, outcome: 'rejected' },
  { id: 2, inbound: true, rounds: 1, outcome: 'ghosted' },
  { id: 3, inbound: true, rounds: 1, outcome: 'waiting' },
  { id: 4, inbound: true, rounds: 1, outcome: 'unrecorded', cause: 'migration' },
  { id: 5, rounds: 2, outcome: 'rejected' },
  { id: 6, rounds: 2, outcome: 'rejected' },
  { id: 7, rounds: 2, outcome: 'ghosted' },
  { id: 8, rounds: 2, outcome: 'waiting' },
  { id: 9, rounds: 1, outcome: 'waiting' },
  { id: 10, rounds: 0, outcome: 'rejected' },
  { id: 11, rounds: 0, outcome: 'rejected' },
  { id: 12, rounds: 0, outcome: 'rejected' },
  { id: 13, rounds: 0, outcome: 'rejected' },
  { id: 14, rounds: 0, outcome: 'rejected' },
  { id: 15, rounds: 0, outcome: 'rejected' },
  { id: 16, rounds: 0, outcome: 'rejected' },
  { id: 17, rounds: 0, outcome: 'rejected' },
  { id: 18, rounds: 0, outcome: 'rejected' },
  { id: 19, rounds: 0, outcome: 'unrecorded', cause: 'manual' },
  { id: 20, rounds: 0, outcome: 'unrecorded', cause: 'scan' },
  { id: 21, rounds: 0, outcome: 'waiting' },
  { id: 22, rounds: 0, outcome: 'waiting' },
  { id: 23, rounds: 0, outcome: 'waiting' },
]

function referenceJourney(row: ReferenceRow): JourneyOffer {
  const start = addDays('2026-11-01', row.id - 1)
  const milestones: JourneyMilestone[] = row.inbound
    ? [{ at: at(start), kind: 'inbound' }]
    : [
        { at: at(start), kind: 'none' },
        { at: at(start), kind: 'applied' },
      ]
  for (let round = 1; round <= row.rounds; round++) {
    milestones.push({ at: at(addDays(start, round)), kind: 'interview', round })
  }
  if (row.outcome !== 'waiting') {
    const cause = row.outcome === 'unrecorded' ? (row.cause ?? 'manual') : row.outcome
    milestones.push({ at: at(addDays(start, row.rounds + 1)), kind: 'negative', cause })
  }
  return journey(row.id, milestones)
}

const referenceOffers = REFERENCE_ROWS.map(referenceJourney)
const reference = buildStory(referenceOffers, END_DAY)

describe('buildStory bands', () => {
  it('draws the reference funnel: one band per stage with the survivors it holds', () => {
    expect(reference.cohort).toBe(23)
    expect(reference.ribbons).toHaveLength(23)
    expect(reference.maxRound).toBe(2)
    expect(reference.columns.map((column) => [column.id, column.count])).toEqual([
      ['applied', 19],
      ['interview:1', 9],
      ['interview:2', 4],
      ['offer', 0],
    ])
    expect(reference.columns.map((column) => column.band.height)).toEqual([
      19 * STORY_UNIT,
      9 * STORY_UNIT,
      4 * STORY_UNIT,
      STORY_ZERO_LANE,
    ])
  })

  it('prints a count on every outcome band and never drops a zero one', () => {
    expect(
      reference.outcome.bands.map((band) => [band.id, band.label, band.count, band.zero]),
    ).toEqual([
      ['accepted', 'Accepted', 0, true],
      ['turned_down', 'Turned down', 0, true],
      ['waiting', 'Waiting', 6, false],
      ['rejected', 'Rejected', 12, false],
      ['ghosted', 'Ghosted', 2, false],
      ['unrecorded', 'Unrecorded', 3, false],
    ])
    const total = reference.outcome.bands.reduce((sum, band) => sum + band.count, 0)
    expect(total).toBe(reference.cohort)
  })

  it('keeps the zero tail in the layout as a short grey lane', () => {
    const offer = reference.columns.find((column) => column.id === 'offer')
    expect(offer?.band).toMatchObject({ count: 0, zero: true, height: STORY_ZERO_LANE })
    for (const id of ['accepted', 'turned_down']) {
      const band = reference.outcome.bands.find((entry) => entry.id === id)
      expect(band).toMatchObject({ count: 0, zero: true, height: STORY_ZERO_LANE })
    }
  })

  it('adds one interview band per round the range reaches and no more', () => {
    const oneRound = buildStory(
      [journey(1, [{ at: at('2026-11-02'), kind: 'applied' }])],
      END_DAY,
    )
    expect(oneRound.columns.map((column) => column.id)).toEqual(['applied', 'offer'])
    expect(oneRound.maxRound).toBe(0)

    const twoRounds = buildStory(
      [
        journey(1, [
          { at: at('2026-11-02'), kind: 'applied' },
          { at: at('2026-11-03'), kind: 'interview', round: 2 },
        ]),
      ],
      END_DAY,
    )
    expect(twoRounds.columns.map((column) => column.id)).toEqual([
      'applied',
      'interview:1',
      'interview:2',
      'offer',
    ])
    // A ribbon that skips a column is drawn across it and leaves its count
    // alone, so the gap round holds nobody.
    expect(twoRounds.columns.map((column) => column.count)).toEqual([1, 0, 1, 0])
  })
})

describe('the global ribbon order', () => {
  it('groups by outcome, then first stop, then id', () => {
    const bandOrder = reference.outcome.bands.map((band) => band.id)
    let current = -1
    for (const ribbon of reference.ribbons) {
      const rank = bandOrder.indexOf(ribbon.outcome)
      expect(rank).toBeGreaterThanOrEqual(current)
      current = rank
    }
    for (let index = 1; index < reference.ribbons.length; index++) {
      const left = reference.ribbons[index - 1]
      const right = reference.ribbons[index]
      if (left.outcome !== right.outcome) continue
      const leftAt = left.stops[0].time ?? 0
      const rightAt = right.stops[0].time ?? 0
      expect(leftAt).toBeLessThanOrEqual(rightAt)
      if (leftAt === rightAt) expect(left.id).toBeLessThan(right.id)
    }
  })

  it('keeps the same slots whatever order the cohort arrives in', () => {
    const reversed = buildStory([...referenceOffers].reverse(), END_DAY)
    expect(reversed.ribbons.map((ribbon) => ribbon.id)).toEqual(
      reference.ribbons.map((ribbon) => ribbon.id),
    )
    for (let index = 0; index < reference.ribbons.length; index++) {
      expect(reversed.ribbons[index].stops).toEqual(reference.ribbons[index].stops)
    }
    expect(reversed.columns).toEqual(reference.columns)
    expect(reversed.outcome).toEqual(reference.outcome)
  })
})

describe('fixed coordinates', () => {
  it('keeps the columns and the today line on one grid', () => {
    const step = reference.columns[1].x - reference.columns[0].x
    expect(step).toBeGreaterThan(0)
    for (let index = 1; index < reference.columns.length; index++) {
      expect(reference.columns[index].x - reference.columns[index - 1].x).toBe(step)
    }
    const last = reference.columns[reference.columns.length - 1]
    expect(reference.outcome.x - last.x).toBe(step)
    expect(reference.outcome.todayX - reference.outcome.x).toBe(step)
    expect(reference.labelX).toBeGreaterThan(reference.outcome.todayX)
    expect(reference.width).toBeGreaterThan(reference.labelX)
  })

  it('stacks every column in the global order, so no two ribbons swap', () => {
    const columns = [...reference.columns.map((column) => column.id), reference.outcome.id]
    for (const column of columns) {
      const slots = reference.ribbons.flatMap((ribbon) =>
        ribbon.stops
          .filter((stop) => stop.column === column)
          .map((stop) => ({ id: ribbon.id, y: stop.y })),
      )
      expect(slots.map((slot) => slot.id)).toEqual(
        reference.ribbons
          .map((ribbon) => ribbon.id)
          .filter((id) => slots.some((slot) => slot.id === id)),
      )
      for (let index = 1; index < slots.length; index++) {
        expect(slots[index].y).toBeGreaterThan(slots[index - 1].y)
      }
    }
  })

  it('stacks the outcome groups in order with a gap between them', () => {
    const bands = reference.outcome.bands
    for (let index = 1; index < bands.length; index++) {
      expect(bands[index].y).toBe(bands[index - 1].y + bands[index - 1].height + STORY_GROUP_GAP)
    }
    const lastBand = bands[bands.length - 1]
    expect(lastBand.y + lastBand.height).toBeLessThan(reference.height)
    for (const ribbon of reference.ribbons) {
      const sink = ribbon.stops[ribbon.stops.length - 1]
      expect(sink.x).toBe(reference.outcome.x)
    }
  })

  it('keeps every coordinate fixed while the cursor moves', () => {
    const rejected = ribbonByID(reference, 10)
    const fixed = structuredClone(rejected.stops)
    const before = revealStops(rejected, endOfDay('2026-11-10'))
    const after = revealStops(rejected, endOfDay('2026-11-11'))
    const finished = revealStops(rejected, endOfDay(END_DAY))
    expect(before).toEqual(fixed.slice(0, 1))
    expect(after).toEqual(fixed)
    expect(finished).toEqual(fixed)
    // Revealing a prefix never rewrites the fixed layout.
    expect(rejected.stops).toEqual(fixed)
  })
})

describe('revealStops', () => {
  it('discloses the waiting tail with the last dated stop', () => {
    const waiting = ribbonByID(reference, 8)
    expect(waiting.outcome).toBe('waiting')
    expect(waiting.stops.map((stop) => stop.column)).toEqual([
      'applied',
      'interview:1',
      'interview:2',
      'outcome',
    ])
    expect(revealStops(waiting, endOfDay('2026-11-09')).map((stop) => stop.column)).toEqual([
      'applied',
      'interview:1',
    ])
    const finished = revealStops(waiting, endOfDay('2026-11-10'))
    expect(finished.map((stop) => stop.column)).toEqual([
      'applied',
      'interview:1',
      'interview:2',
      'outcome',
    ])
    expect(finished[finished.length - 1].time).toBeNull()
  })

  it('holds a dated sink segment back until its day', () => {
    const rejected = ribbonByID(reference, 10)
    expect(revealStops(rejected, endOfDay('2026-11-10')).map((stop) => stop.kind)).toEqual([
      'applied',
    ])
    expect(revealStops(rejected, endOfDay('2026-11-11')).map((stop) => stop.kind)).toEqual([
      'applied',
      'rejected',
    ])
  })

  it('draws nothing before a ribbon has a stop', () => {
    expect(revealStops(reference.ribbons[0], endOfDay('2026-10-31'))).toEqual([])
  })
})

describe('the inbound entrance', () => {
  const story = buildStory(
    [
      journey(1, [
        { at: at('2026-11-02'), kind: 'inbound' },
        { at: at('2026-11-03'), kind: 'interview', round: 1 },
        { at: at('2026-11-09'), kind: 'negative', cause: 'rejected' },
      ]),
      journey(2, [
        { at: at('2026-11-04'), kind: 'inbound' },
        { at: at('2026-11-05'), kind: 'negative', cause: 'rejected' },
      ]),
    ],
    END_DAY,
  )

  it('joins the first stage an inbound application reaches through an inlet', () => {
    const ribbon = ribbonByID(story, 1)
    expect(story.hasInbound).toBe(true)
    expect(ribbon.stops[0].column).toBe('interview:1')
    expect(ribbon.inlet).toEqual({
      x: ribbon.stops[0].x - STORY_INLET,
      y: ribbon.stops[0].y,
    })
  })

  it('starts a stage-less inbound rejection one gap left of its sink', () => {
    const ribbon = ribbonByID(story, 2)
    expect(ribbon.stops).toHaveLength(1)
    expect(ribbon.lastStageID).toBeNull()
    expect(ribbon.inlet).toEqual({
      x: ribbon.stops[0].x - STORY_INLET,
      y: ribbon.stops[0].y,
    })
  })

  it('draws no inlet for an application that was not inbound', () => {
    expect(ribbonByID(reference, 10).inlet).toBeNull()
    expect(buildStory([referenceOffers[4]], END_DAY).hasInbound).toBe(false)
  })
})
