import { describe, expect, it } from 'vitest'
import type { JourneyMilestone } from '../../types'
import {
  JOURNEY_END_DAY as END_DAY,
  journeyOffer,
  localNoon as at,
  referenceCohort,
} from '../../test/journey'
import { endOfDay } from './clock'
import {
  STORY_UNIT,
  STORY_ZERO_LANE,
  buildStory,
  deriveApplication,
  revealSegments,
  type JourneyStory,
  type StoryApplication,
  type StoryNode,
  type StoryRibbon,
  type StorySegment,
} from './story'

function ribbonByID(story: JourneyStory, id: number): StoryRibbon {
  const ribbon = story.ribbons.find((entry) => entry.id === id)
  if (!ribbon) throw new Error(`no ribbon ${id}`)
  return ribbon
}

function nodeByID(story: JourneyStory, id: string): StoryNode {
  const node = story.nodes.find((entry) => entry.id === id)
  if (!node) throw new Error(`no node ${id}`)
  return node
}

function outcomeNode(story: JourneyStory, stage: string, outcome: string): StoryNode | undefined {
  return story.nodes.find((node) => node.id === `outcome:${stage}:${outcome}`)
}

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
    name: 'a migration negative is a rejection',
    milestones: [
      { at: at('2026-11-05'), kind: 'saved' },
      { at: at('2026-11-07'), kind: 'applied' },
      { at: at('2026-11-08'), kind: 'negative', cause: 'migration' },
    ],
    want: {
      appliedDay: '2026-11-07',
      outcome: 'rejected',
      outcomeDay: '2026-11-08',
      lastStageID: 'applied',
      silentDays: 35,
    },
  },
  {
    name: 'a manual negative is a rejection',
    milestones: [
      { at: at('2026-11-10'), kind: 'applied' },
      { at: at('2026-11-12'), kind: 'negative', cause: 'manual' },
    ],
    want: {
      outcome: 'rejected',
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
    expect(deriveApplication(journeyOffer(99, []), END_DAY)).toBeNull()
  })

  for (const testCase of derivationCases) {
    it(testCase.name, () => {
      const got = deriveApplication(journeyOffer(1, testCase.milestones), END_DAY)
      expect(got).not.toBeNull()
      expect(got).toMatchObject(testCase.want)
    })
  }
})

const referenceOffers = referenceCohort()
const reference = buildStory(referenceOffers, END_DAY)

describe('buildStory columns', () => {
  it('draws one stage node per stage with the survivors it holds', () => {
    const stages = reference.nodes.filter((node) => node.stage)
    expect(reference.cohort).toBe(23)
    expect(reference.ribbons).toHaveLength(23)
    expect(reference.maxRound).toBe(2)
    expect(stages.map((node) => [node.label, node.count])).toEqual([
      ['Applications', 23],
      ['Interview 1', 9],
      ['Interview 2', 4],
      ['Offer', 0],
    ])
    expect(stages.map((node) => node.height)).toEqual([
      23 * STORY_UNIT,
      9 * STORY_UNIT,
      4 * STORY_UNIT,
      STORY_ZERO_LANE,
    ])
    expect(nodeByID(reference, 'stage:offer').zero).toBe(true)
  })

  it('puts the outcomes that stopped at a stage in the next column', () => {
    expect(outcomeNode(reference, 'applied', 'rejected')?.count).toBe(11)
    expect(outcomeNode(reference, 'applied', 'waiting')?.count).toBe(3)
    expect(outcomeNode(reference, 'interview:1', 'rejected')?.count).toBe(2)
    expect(outcomeNode(reference, 'interview:1', 'waiting')?.count).toBe(2)
    expect(outcomeNode(reference, 'interview:2', 'rejected')?.count).toBe(2)
    expect(outcomeNode(reference, 'interview:2', 'ghosted')?.count).toBe(1)
    expect(outcomeNode(reference, 'interview:2', 'waiting')?.count).toBe(1)
    expect(outcomeNode(reference, 'offer', 'rejected')).toBeUndefined()

    // The outcome node shares the next stage's column.
    expect(nodeByID(reference, 'outcome:applied:rejected').column).toBe(
      nodeByID(reference, 'stage:interview:1').column,
    )
  })

  it('prints every total in the gutter, zero included', () => {
    expect(
      reference.legend.map((row) => [row.id, row.label, row.count, row.zero]),
    ).toEqual([
      ['accepted', 'Accepted', 0, true],
      ['turned_down', 'Turned down', 0, true],
      ['waiting', 'Waiting', 6, false],
      ['rejected', 'Rejected', 15, false],
      ['ghosted', 'Ghosted', 2, false],
    ])
    const total = reference.legend.reduce((sum, row) => sum + row.count, 0)
    expect(total).toBe(reference.cohort)
  })

  it('stacks the next stage above the outcomes it left behind', () => {
    for (const column of [0, 1, 2, 3]) {
      const nodes = reference.nodes
        .filter((node) => node.column === column)
        .sort((left, right) => left.y - right.y)
      expect(nodes.length).toBeGreaterThan(0)
      expect(nodes[0].stage).toBe(true)
      for (let index = 1; index < nodes.length; index++) {
        expect(nodes[index].y).toBeGreaterThan(nodes[index - 1].y)
      }
    }
  })
})

describe('buildStory links', () => {
  it('bundles every link contiguously, so applications that go together stay together', () => {
    const links = new Map<string, StorySegment[]>()
    for (const ribbon of reference.ribbons) {
      for (const segment of ribbon.segments) {
        const key = `${segment.fromID}->${segment.toID}`
        const list = links.get(key) ?? []
        list.push(segment)
        links.set(key, list)
      }
    }
    for (const list of links.values()) {
      const froms = list.map((segment) => segment.from.y).sort((left, right) => left - right)
      const tos = list.map((segment) => segment.to.y).sort((left, right) => left - right)
      for (let index = 1; index < froms.length; index++) {
        expect(froms[index] - froms[index - 1]).toBeCloseTo(STORY_UNIT, 5)
        expect(tos[index] - tos[index - 1]).toBeCloseTo(STORY_UNIT, 5)
      }
    }
  })

  it('never lets a link cross another', () => {
    const gaps = new Map<string, StorySegment[]>()
    for (const ribbon of reference.ribbons) {
      for (const segment of ribbon.segments) {
        const key = `${segment.from.x}->${segment.to.x}`
        const list = gaps.get(key) ?? []
        list.push(segment)
        gaps.set(key, list)
      }
    }
    for (const list of gaps.values()) {
      const sorted = [...list].sort((left, right) => left.from.y - right.from.y)
      for (let index = 1; index < sorted.length; index++) {
        expect(sorted[index].to.y).toBeGreaterThanOrEqual(sorted[index - 1].to.y)
      }
    }
  })

  it('strokes an interview link from the interview column, never from Applied', () => {
    // Applied → Interview 1 carries the Applied colour; only the link that
    // leaves Interview 1 is amber.
    const rejectedAfterTwoRounds = ribbonByID(reference, 5)
    expect(rejectedAfterTwoRounds.segments.map((segment) => segment.palette)).toEqual([
      'applied',
      'interview',
      'negative',
    ])
    expect(rejectedAfterTwoRounds.segments.map((segment) => segment.kind)).toEqual([
      'interview',
      'interview',
      'rejected',
    ])
    // A waiting tail keeps the colour of the stage it waits in.
    expect(ribbonByID(reference, 8).segments.map((segment) => segment.palette)).toEqual([
      'applied',
      'interview',
      'interview',
    ])
    // A death at Applied is the sink colour alone.
    expect(ribbonByID(reference, 10).segments.map((segment) => segment.palette)).toEqual([
      'negative',
    ])
  })

  it('keeps the columns and the gutter on one grid', () => {
    const stages = reference.nodes.filter((node) => node.stage)
    const step = stages[1].x - stages[0].x
    expect(step).toBeGreaterThan(0)
    for (let index = 1; index < stages.length; index++) {
      expect(stages[index].x - stages[index - 1].x).toBe(step)
    }
    const last = stages[stages.length - 1]
    expect(reference.todayX).toBeGreaterThan(last.x)
    expect(reference.labelX).toBeGreaterThan(reference.todayX)
    expect(reference.width).toBeGreaterThan(reference.labelX)
  })

  it('breaks a same-group tie by first stop before id', () => {
    const earlyId = journeyOffer(9, [
      { at: at('2026-11-04'), kind: 'applied' },
      { at: at('2026-11-05'), kind: 'negative', cause: 'rejected' },
    ])
    const lateId = journeyOffer(2, [
      { at: at('2026-11-01'), kind: 'applied' },
      { at: at('2026-11-02'), kind: 'negative', cause: 'rejected' },
    ])
    const story = buildStory([earlyId, lateId], END_DAY)
    // Same outcome and depth: the earlier first stop wins, not the lower id.
    expect(story.ribbons.map((ribbon) => ribbon.id)).toEqual([2, 9])
  })

  it('fills every node with exactly the links it holds', () => {
    const segments = reference.ribbons.flatMap((ribbon) => ribbon.segments)
    for (const node of reference.nodes) {
      if (node.id === 'cohort') continue
      const incoming = segments.filter((segment) => segment.toID === node.id)
      expect(incoming).toHaveLength(node.count)
      const ys = incoming.map((segment) => segment.to.y).sort((left, right) => left - right)
      for (let index = 0; index < ys.length; index++) {
        expect(ys[index]).toBeCloseTo(node.y + (index + 0.5) * STORY_UNIT, 5)
      }
    }
  })

  it('draws no round beyond the highest the cohort reached', () => {
    const story = buildStory(
      [journeyOffer(1, [{ at: at('2026-11-02'), kind: 'applied' }])],
      END_DAY,
    )
    expect(story.maxRound).toBe(0)
    expect(story.nodes.some((node) => node.id === 'stage:interview:1')).toBe(false)
  })

  it('keeps the same slots whatever order the cohort arrives in', () => {
    const reversed = buildStory([...referenceOffers].reverse(), END_DAY)
    expect(reversed.ribbons.map((ribbon) => ribbon.id)).toEqual(
      reference.ribbons.map((ribbon) => ribbon.id),
    )
    for (let index = 0; index < reference.ribbons.length; index++) {
      expect(reversed.ribbons[index].segments).toEqual(reference.ribbons[index].segments)
    }
    expect(reversed.legend).toEqual(reference.legend)
    const byID = (story: JourneyStory) =>
      [...story.nodes].sort((left, right) => left.id.localeCompare(right.id))
    expect(byID(reversed)).toEqual(byID(reference))
  })
})

describe('revealSegments', () => {
  it('discloses a waiting link with the stage it waits in', () => {
    const waiting = ribbonByID(reference, 8)
    expect(waiting.segments).toHaveLength(3)
    expect(revealSegments(waiting, endOfDay('2026-11-09'))).toHaveLength(1)
    expect(revealSegments(waiting, endOfDay('2026-11-10'))).toHaveLength(3)
  })

  it('holds a dated link back until its day', () => {
    const rejected = ribbonByID(reference, 10)
    expect(rejected.segments).toHaveLength(1)
    expect(revealSegments(rejected, endOfDay('2026-11-10'))).toEqual([])
    expect(revealSegments(rejected, endOfDay('2026-11-11'))).toEqual(rejected.segments)
  })

  it('draws nothing before a ribbon enters', () => {
    expect(revealSegments(reference.ribbons[0], endOfDay('2026-10-31'))).toEqual([])
  })
})

describe('the inbound entrance', () => {
  it('enters from the cohort column, not from an applied node', () => {
    const inbound = ribbonByID(reference, 3)
    expect(inbound.segments[0].fromID).toBe('cohort')
    expect(inbound.segments[0].palette).toBe('applied')
    expect(ribbonByID(reference, 10).segments[0].fromID).toBe('cohort')
  })

  it('enters a stage-less outcome from the cohort', () => {
    const story = buildStory(
      [
        journeyOffer(1, [
          { at: at('2026-11-02'), kind: 'inbound' },
          { at: at('2026-11-03'), kind: 'negative', cause: 'rejected' },
        ]),
      ],
      END_DAY,
    )
    const ribbon = story.ribbons[0]
    expect(ribbon.lastStageID).toBeNull()
    expect(ribbon.segments).toHaveLength(1)
    expect(ribbon.segments[0].fromID).toBe('cohort')
    expect(ribbon.segments[0].kind).toBe('rejected')
    expect(ribbon.segments[0].palette).toBe('negative')
  })
})
