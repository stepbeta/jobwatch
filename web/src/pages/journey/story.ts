import type { JourneyMilestone, JourneyOffer } from '../../types'
import { daysBetween, milestoneDay } from './clock'

// The story is a fixed left-to-right alluvial: one column per stage
// (Applied, Interview 1..N, Offer), the outcome bands at the right edge and
// the range end at the today line. Every ribbon is one unit thick and the
// whole layout is computed once per cohort from the milestone times only.
// Nothing here takes a cursor: playback truncates a ribbon's stop list with
// revealStops, so neither a coordinate nor a band count can move during the
// reveal.

export type JourneyOutcome =
  | 'accepted'
  | 'turned_down'
  | 'waiting'
  | 'rejected'
  | 'ghosted'
  | 'unrecorded'

export type StoryStageKind = 'applied' | 'interview' | 'offer'
export type StoryBandKind = StoryStageKind | JourneyOutcome

// Ribbon thickness in px. One ribbon is one unit everywhere, so a band's
// thickness is the number of ribbons that hold a stop at it.
export const STORY_UNIT = 8
// Gap between two outcome groups in the rightmost column.
export const STORY_GROUP_GAP = 10
// Layout height of a band nobody reached, drawn as a 1px dashed lane.
export const STORY_ZERO_LANE = 12
// Length of the dashed inbound inlet, i.e. the gap left of the first stage
// a contact-first application reaches.
export const STORY_INLET = 60

const COLUMN_STEP = 140
const FIRST_COLUMN_X = 40
const TOP_MARGIN = 40
const BOTTOM_MARGIN = 20
const LABEL_GUTTER = 140
const LABEL_OFFSET = 16

// OUTCOME_ORDER is the ribbon order and the outcome column's stacking order:
// closed successes first, then the open waiting band, then the deaths.
const OUTCOME_ORDER: JourneyOutcome[] = [
  'accepted',
  'turned_down',
  'waiting',
  'rejected',
  'ghosted',
  'unrecorded',
]

const OUTCOME_LABELS: Record<JourneyOutcome, string> = {
  accepted: 'Accepted',
  turned_down: 'Turned down',
  waiting: 'Waiting',
  rejected: 'Rejected',
  ghosted: 'Ghosted',
  unrecorded: 'Unrecorded',
}

const STAGE_LABELS: Record<StoryStageKind, string> = {
  applied: 'Applied',
  interview: 'Interview',
  offer: 'Offer',
}

const OUTCOME_RANK = new Map(OUTCOME_ORDER.map((outcome, index) => [outcome, index]))

export interface StoryRound {
  round: number
  at: string
  day: string
}

// StoryApplication is what one cohort offer is, read from its milestones: the
// dates the detail panel prints and the stage and outcome the ribbon draws.
export interface StoryApplication {
  id: number
  title: string
  company: string
  // applied is the first recorded applied stage; an inbound application has
  // none and enters through its contact instead.
  appliedAt: string | null
  appliedDay: string | null
  inbound: boolean
  inboundAt: string | null
  inboundDay: string | null
  rounds: StoryRound[]
  outcome: JourneyOutcome
  // The terminal milestone's date, or null when the application waits.
  outcomeAt: string | null
  outcomeDay: string | null
  // The last stage milestone (applied, a round or offer) before the right
  // edge; null for a journey that never reached a stage.
  lastStageID: string | null
  // Range end day minus the last milestone's local day; the detail prints it
  // for a waiting application.
  silentDays: number
}

// StoryStop is one point of a ribbon: a stage it entered or its outcome. The
// waiting stop has no date, so it is disclosed with the last dated stop.
export interface StoryStop {
  // Column id: 'applied', 'interview:k', 'offer', 'outcome' for a waiting
  // tail, or 'sink' for the nub where a death ends.
  column: string
  kind: StoryBandKind
  round: number | null
  at: string | null
  // Epoch milliseconds of at, null for the undated waiting stop.
  time: number | null
  x: number
  y: number
}

export interface StoryRibbon extends StoryApplication {
  stops: StoryStop[]
  // The point the dashed inbound inlet starts from; it joins the ribbon at
  // its first stop. Null for an application that was not inbound.
  inlet: StoryInlet | null
}

export interface StoryInlet {
  x: number
  y: number
}

export interface StoryBand {
  id: string
  kind: StoryBandKind
  round: number | null
  label: string
  count: number
  // zero marks a band nobody reached: it stays in the picture, greyed and
  // drawn as a 1px dashed lane.
  zero: boolean
  y: number
  height: number
}

export interface StoryColumn {
  id: string
  kind: StoryStageKind
  round: number | null
  label: string
  x: number
  count: number
  band: StoryBand
}

export interface StoryOutcome {
  id: 'outcome'
  x: number
  // Right edge of the outcome bands and the today line: the range end.
  todayX: number
  count: number
  bands: StoryBand[]
}

export interface JourneyStory {
  cohort: number
  endDay: string
  maxRound: number
  hasInbound: boolean
  columns: StoryColumn[]
  outcome: StoryOutcome
  ribbons: StoryRibbon[]
  width: number
  height: number
  // Top edge of the band area; the space above it holds the column labels.
  top: number
  // Left edge of the band labels, in the gutter after the today line.
  labelX: number
}

interface StageStop {
  id: string
  kind: StoryStageKind
  round: number | null
  at: string
}

// stageStops lists the stage milestones a journey reached, in recorded order.
// A journey never holds the same column twice: a later pass through a stage
// it already drew keeps the first stop, while rounds keep their own column.
function stageStops(milestones: JourneyMilestone[]): StageStop[] {
  const stops: StageStop[] = []
  const seen = new Set<string>()
  for (const milestone of milestones) {
    let stop: StageStop | null = null
    if (milestone.kind === 'applied') {
      stop = { id: 'applied', kind: 'applied', round: null, at: milestone.at }
    } else if (milestone.kind === 'interview') {
      const round = milestone.round ?? 1
      stop = { id: `interview:${round}`, kind: 'interview', round, at: milestone.at }
    } else if (milestone.kind === 'offer') {
      stop = { id: 'offer', kind: 'offer', round: null, at: milestone.at }
    }
    if (stop === null || seen.has(stop.id)) continue
    seen.add(stop.id)
    stops.push(stop)
  }
  return stops
}

// terminalOutcome reads the last milestone: a negative row splits by its
// recorded cause, and anything that is not a closed state keeps waiting.
function terminalOutcome(milestone: JourneyMilestone): JourneyOutcome {
  switch (milestone.kind) {
    case 'accepted':
      return 'accepted'
    case 'turned_down':
      return 'turned_down'
    case 'negative':
      if (milestone.cause === 'rejected') return 'rejected'
      if (milestone.cause === 'ghosted') return 'ghosted'
      return 'unrecorded'
    default:
      return 'waiting'
  }
}

// deriveApplication reads one cohort offer. It only interprets the milestones
// the endpoint returns: no milestone is added, moved or merged here.
export function deriveApplication(offer: JourneyOffer, endDay: string): StoryApplication | null {
  const milestones = offer.milestones
  if (milestones.length === 0) return null

  const applied = milestones.find((milestone) => milestone.kind === 'applied') ?? null
  const entrance = milestones.find((milestone) => milestone.kind === 'inbound') ?? null

  const rounds: StoryRound[] = []
  for (const milestone of milestones) {
    if (milestone.kind !== 'interview') continue
    rounds.push({
      round: milestone.round ?? rounds.length + 1,
      at: milestone.at,
      day: milestoneDay(milestone.at),
    })
  }

  const terminal = milestones[milestones.length - 1]
  const outcome = terminalOutcome(terminal)
  const closed = outcome === 'waiting' ? null : terminal
  const stages = stageStops(milestones)

  return {
    id: offer.id,
    title: offer.title,
    company: offer.company,
    appliedAt: applied ? applied.at : null,
    appliedDay: applied ? milestoneDay(applied.at) : null,
    inbound: entrance !== null,
    inboundAt: entrance ? entrance.at : null,
    inboundDay: entrance ? milestoneDay(entrance.at) : null,
    rounds,
    outcome,
    outcomeAt: closed ? closed.at : null,
    outcomeDay: closed ? milestoneDay(closed.at) : null,
    lastStageID: stages.length > 0 ? stages[stages.length - 1].id : null,
    silentDays: Math.max(0, daysBetween(milestoneDay(terminal.at), endDay)),
  }
}

interface DraftRibbon {
  application: StoryApplication
  stops: StoryStop[]
}

// compareDrafts is the one global order: outcome group, then the deepest
// stage reached (so survivors sit above the deaths of their group), then the
// first stop's time, then the offer id. Every column stacks its ribbons in
// this order, so survivors rise and deaths drop out without crossing.
function compareDrafts(
  left: DraftRibbon,
  right: DraftRibbon,
  depthOf: (stageID: string | null) => number,
): number {
  const rank =
    (OUTCOME_RANK.get(left.application.outcome) ?? 0) -
    (OUTCOME_RANK.get(right.application.outcome) ?? 0)
  if (rank !== 0) return rank
  const depth =
    depthOf(right.application.lastStageID) - depthOf(left.application.lastStageID)
  if (depth !== 0) return depth
  const firstLeft = left.stops[0].time ?? 0
  const firstRight = right.stops[0].time ?? 0
  if (firstLeft !== firstRight) return firstLeft - firstRight
  return left.application.id - right.application.id
}

function draftStops(milestones: JourneyMilestone[], application: StoryApplication): StoryStop[] {
  const stops: StoryStop[] = stageStops(milestones).map((stage) => ({
    column: stage.id,
    kind: stage.kind,
    round: stage.round,
    at: stage.at,
    time: new Date(stage.at).getTime(),
    x: 0,
    y: 0,
  }))
  stops.push({
    column: 'outcome',
    kind: application.outcome,
    round: null,
    at: application.outcomeAt,
    time: application.outcomeAt === null ? null : new Date(application.outcomeAt).getTime(),
    x: 0,
    y: 0,
  })
  return stops
}

function bandLabel(kind: StoryBandKind, round: number | null): string {
  switch (kind) {
    case 'applied':
      return STAGE_LABELS.applied
    case 'interview':
      return `${STAGE_LABELS.interview} ${round ?? 1}`
    case 'offer':
      return STAGE_LABELS.offer
    default:
      return outcomeLabel(kind)
  }
}

// outcomeLabel is the printed name of a journey's terminal outcome.
export function outcomeLabel(outcome: JourneyOutcome): string {
  return OUTCOME_LABELS[outcome]
}

// buildStory lays the cohort out once. endDay is the range end the page
// draws, labelled on the today line and used for silent days; the milestones
// themselves are already cut at the end of that day by the endpoint.
export function buildStory(offers: JourneyOffer[], endDay: string): JourneyStory {
  const drafts: DraftRibbon[] = []
  let maxRound = 0
  let hasInbound = false

  for (const offer of offers) {
    const application = deriveApplication(offer, endDay)
    if (application === null) continue
    if (application.inbound) hasInbound = true
    for (const round of application.rounds) maxRound = Math.max(maxRound, round.round)
    drafts.push({ application, stops: draftStops(offer.milestones, application) })
  }

  // Column x is a fixed grid that only follows the range's highest round, so
  // the layout is independent of both the cursor and the cohort's arrival
  // order.
  const specs: { id: string; kind: StoryStageKind; round: number | null }[] = [
    { id: 'applied', kind: 'applied', round: null },
  ]
  for (let round = 1; round <= maxRound; round++) {
    specs.push({ id: `interview:${round}`, kind: 'interview', round })
  }
  specs.push({ id: 'offer', kind: 'offer', round: null })

  // depthOf ranks the stage a journey last reached, so a deeper survivor is
  // stacked above a shallower one inside its outcome group.
  const depthOf = (stageID: string | null): number =>
    stageID === null ? 0 : specs.findIndex((spec) => spec.id === stageID) + 1

  drafts.sort((left, right) => compareDrafts(left, right, depthOf))

  const columnX = new Map(
    specs.map((spec, index) => [spec.id, FIRST_COLUMN_X + COLUMN_STEP * index]),
  )
  const outcomeX = FIRST_COLUMN_X + COLUMN_STEP * specs.length
  const todayX = outcomeX + COLUMN_STEP

  // Each spine column stacks the ribbons present at it, in global order,
  // with no gap: the river narrows, the survivors move upward and the deaths
  // end at the column where they stopped.
  const nextSlot = new Map<string, number>()
  for (const draft of drafts) {
    for (const stop of draft.stops) {
      if (stop.column === 'outcome') continue
      const slot = nextSlot.get(stop.column) ?? 0
      stop.x = columnX.get(stop.column) ?? FIRST_COLUMN_X
      stop.y = TOP_MARGIN + (slot + 0.5) * STORY_UNIT
      nextSlot.set(stop.column, slot + 1)
    }
  }

  // A death ends where it died. Its last stop moves a short nub past the last
  // stage it reached, in the sink's colour, so no ribbon crosses the chart to
  // the right edge and the sink bands stay the totals they print.
  const SINK_STUB = 10
  const endsAtStage = (draft: DraftRibbon): boolean =>
    draft.application.outcome !== 'waiting' && draft.stops.length >= 2

  const columns: StoryColumn[] = specs.map((spec) => {
    const count = nextSlot.get(spec.id) ?? 0
    const band: StoryBand = {
      id: spec.id,
      kind: spec.kind,
      round: spec.round,
      label: bandLabel(spec.kind, spec.round),
      count,
      zero: count === 0,
      y: TOP_MARGIN,
      height: count > 0 ? count * STORY_UNIT : STORY_ZERO_LANE,
    }
    return {
      id: spec.id,
      kind: spec.kind,
      round: spec.round,
      label: band.label,
      x: columnX.get(spec.id) ?? FIRST_COLUMN_X,
      count,
      band,
    }
  })

  // The outcome column stacks the groups in the same order, with a gap
  // between groups. A zero group keeps a short lane so the tail is legible
  // even when nobody reached it.
  const outcomeBands: StoryBand[] = []
  let bandTop = TOP_MARGIN
  for (const outcome of OUTCOME_ORDER) {
    const group = drafts.filter((draft) => draft.application.outcome === outcome)
    const height = group.length > 0 ? group.length * STORY_UNIT : STORY_ZERO_LANE
    outcomeBands.push({
      id: outcome,
      kind: outcome,
      round: null,
      label: OUTCOME_LABELS[outcome],
      count: group.length,
      zero: group.length === 0,
      y: bandTop,
      height,
    })
    let arrivals = 0
    for (const draft of group) {
      // A death ended at its last stage; only a waiting tail, or a journey
      // that never reached a stage, arrives at the band.
      if (endsAtStage(draft)) continue
      const stop = draft.stops[draft.stops.length - 1]
      stop.x = outcomeX
      stop.y = bandTop + (arrivals + 0.5) * STORY_UNIT
      arrivals++
    }
    bandTop += height + STORY_GROUP_GAP
  }
  const outcomeHeight = bandTop - STORY_GROUP_GAP - TOP_MARGIN

  for (const draft of drafts) {
    if (!endsAtStage(draft)) continue
    const stop = draft.stops[draft.stops.length - 1]
    const lastStage = draft.stops[draft.stops.length - 2]
    stop.column = 'sink'
    stop.x = lastStage.x + SINK_STUB
    stop.y = lastStage.y
  }

  const ribbons: StoryRibbon[] = drafts.map((draft) => ({
    ...draft.application,
    stops: draft.stops,
    // A contact-first application joins the spine at its first stop through
    // a dashed inlet; one that never reached a stage starts one gap left of
    // its sink.
    inlet:
      draft.application.inbound && draft.stops.length > 0
        ? { x: draft.stops[0].x - STORY_INLET, y: draft.stops[0].y }
        : null,
  }))

  const spineHeight = columns.reduce((max, column) => Math.max(max, column.band.height), 0)

  return {
    cohort: ribbons.length,
    endDay,
    maxRound,
    hasInbound,
    columns,
    outcome: {
      id: 'outcome',
      x: outcomeX,
      todayX,
      count: ribbons.length,
      bands: outcomeBands,
    },
    ribbons,
    width: todayX + LABEL_GUTTER,
    height: Math.max(spineHeight, outcomeHeight) + TOP_MARGIN + BOTTOM_MARGIN,
    top: TOP_MARGIN,
    labelX: todayX + LABEL_OFFSET,
  }
}

// revealStops is the playback helper: the prefix of a ribbon's fixed stop
// list that is dated on or before the cursor. The undated waiting tail is
// disclosed with the last dated stop, while a dated sink segment stays hidden
// until its own day. No coordinate is recomputed here.
export function revealStops(ribbon: StoryRibbon, cursor: Date): StoryStop[] {
  const cutoff = cursor.getTime()
  const revealed: StoryStop[] = []
  for (const stop of ribbon.stops) {
    if (stop.time === null) {
      // The waiting tail belongs to the last dated stop before it.
      if (revealed.length > 0) revealed.push(stop)
      break
    }
    if (stop.time > cutoff) break
    revealed.push(stop)
  }
  return revealed
}
