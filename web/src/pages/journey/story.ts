import type { JourneyMilestone, JourneyOffer } from '../../types'
import { daysBetween, milestoneDay } from './clock'

// The story is a fixed node-and-link Sankey: one column per stage (Applied,
// Interview 1..N, Offer), and, in the column after each stage, the
// applications that stopped there (their outcome) together with the next
// stage. A link only ever spans one gap, its ribbons are stacked as one
// contiguous bundle at both ends, and the bundles are ordered by the node
// they leave and the node they enter, so no ribbon crosses another.
// The whole layout is computed once per cohort from the milestone times only:
// playback truncates each ribbon's link list with revealSegments, so no
// coordinate and no count can move during the reveal.

export type JourneyOutcome =
  | 'accepted'
  | 'turned_down'
  | 'waiting'
  | 'rejected'
  | 'ghosted'
  | 'unrecorded'

export type StoryStageKind = 'applied' | 'interview' | 'offer'
export type StoryBandKind = StoryStageKind | JourneyOutcome

// Ribbon thickness in px. One ribbon is one unit inside every link.
export const STORY_UNIT = 8
// Height of a stage node nobody reached, drawn as a 1px dashed lane.
export const STORY_ZERO_LANE = 12
// Length of the dashed inbound inlet.
export const STORY_INLET = 40
// Width of a node bar.
export const STORY_NODE_BAR = 6

const NODE_GAP = 14
const COLUMN_STEP = 160
const FIRST_COLUMN_X = 60
const TOP_MARGIN = 40
const BOTTOM_MARGIN = 24
const LABEL_GUTTER = 170
const LABEL_OFFSET = 16
const LEGEND_ROW = 20

// OUTCOME_ORDER is the order of the outcome nodes inside a column and of the
// totals in the right gutter: closed successes first, then waiting, then the
// deaths.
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
  // The last stage milestone (applied, a round or offer) before the terminal
  // one; null for a journey that never reached a stage.
  lastStageID: string | null
  // Range end day minus the last milestone's local day; the detail prints it
  // for a waiting application.
  silentDays: number
}

export interface StoryPoint {
  x: number
  y: number
}

// StorySegment is one link of a ribbon: the gap between two nodes. time is
// the instant the link is disclosed (the target's date, or the source's when
// the target is the undated waiting node).
export interface StorySegment {
  // The nodes the link joins.
  fromID: string
  toID: string
  // The band the segment enters, used for the outcome texture classes.
  kind: StoryBandKind
  // The CSS palette token the segment is stroked with.
  palette: string
  at: string | null
  time: number
  from: StoryPoint
  to: StoryPoint
}

export interface StoryRibbon extends StoryApplication {
  segments: StorySegment[]
  // The point the dashed inbound inlet starts from; it joins the ribbon at
  // its first node. Null for an application that was not inbound.
  inlet: StoryPoint | null
  // The instant the application enters the picture.
  startTime: number
}

// StoryNode is one bar of a column: a stage, or the outcomes of the
// applications that stopped at the stage before it.
export interface StoryNode {
  id: string
  kind: StoryBandKind
  label: string
  // The CSS palette token the bar is filled with.
  palette: string
  count: number
  zero: boolean
  column: number
  x: number
  y: number
  height: number
  round: number | null
  // A stage node owns the column header; an outcome node is labelled beside
  // its bar.
  stage: boolean
}

export interface StoryLegendRow {
  id: JourneyOutcome
  label: string
  palette: string
  count: number
  zero: boolean
  y: number
}

export interface JourneyStory {
  cohort: number
  endDay: string
  maxRound: number
  hasInbound: boolean
  nodes: StoryNode[]
  legend: StoryLegendRow[]
  ribbons: StoryRibbon[]
  width: number
  height: number
  // Top edge of the picture; the space above it holds the column headers.
  top: number
  // The range end and the left edge of the gutter.
  todayX: number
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

// stagePalette is the CSS token of a stage; a journey with no stage uses the
// neutral entrance colour.
function stagePalette(stageID: string | null): string {
  if (stageID === 'applied') return 'applied'
  if (stageID === 'offer') return 'offer'
  if (stageID !== null && stageID.startsWith('interview:')) return 'interview'
  return 'none'
}

// outcomePalette is the token of an outcome node: a waiting node keeps the
// colour of the stage it waits in, and the sinks keep their own colours.
function outcomePalette(outcome: JourneyOutcome, lastStageID: string | null): string {
  switch (outcome) {
    case 'accepted':
      return 'accepted'
    case 'turned_down':
      return 'turned_down'
    case 'waiting':
      return stagePalette(lastStageID)
    case 'rejected':
    case 'ghosted':
      return 'negative'
    case 'unrecorded':
      return 'none'
  }
}

// legendPalette is the token of a total row; the waiting total has no stage
// to borrow, so it stays muted.
function legendPalette(outcome: JourneyOutcome): string {
  switch (outcome) {
    case 'accepted':
      return 'accepted'
    case 'turned_down':
      return 'turned_down'
    case 'rejected':
    case 'ghosted':
      return 'negative'
    case 'unrecorded':
      return 'none'
    case 'waiting':
      return 'waiting'
  }
}

// segmentPalette strokes a link. A link into a sink takes the sink's colour; a
// link into a stage or the waiting node takes the colour of the stage it
// leaves, so only the applied colour ever starts at the Applied column.
function segmentPalette(from: StoryBandKind, to: StoryBandKind): string {
  switch (to) {
    case 'accepted':
      return 'accepted'
    case 'turned_down':
      return 'turned_down'
    case 'rejected':
    case 'ghosted':
      return 'negative'
    case 'unrecorded':
      return 'none'
    default:
      return from === 'applied' || from === 'interview' || from === 'offer' ? from : 'none'
  }
}

interface StageSpec {
  id: string
  kind: StoryStageKind
  round: number | null
}

interface ChainStep {
  nodeID: string
  kind: StoryBandKind
  at: string | null
  time: number
}

interface DraftLink {
  fromID: string
  toID: string
  members: { application: StoryApplication; order: number; at: string | null; time: number }[]
  fromTop: number
  toTop: number
}

interface AppEntry {
  application: StoryApplication
  stages: StageStop[]
  chain: ChainStep[]
  order: number
}

function pushLink(map: Map<string, DraftLink[]>, key: string, link: DraftLink): void {
  const list = map.get(key)
  if (list === undefined) map.set(key, [link])
  else list.push(link)
}

// compareApplications is the one global order: outcome group, then the
// deepest stage reached, then the first stop's time, then the offer id. It
// fixes the order inside a link and the totals, so the picture is stable
// whatever order the cohort arrives in.
function compareApplications(
  left: StoryApplication,
  right: StoryApplication,
  depthOf: (stageID: string | null) => number,
): number {
  const rank =
    (OUTCOME_RANK.get(left.outcome) ?? 0) - (OUTCOME_RANK.get(right.outcome) ?? 0)
  if (rank !== 0) return rank
  const depth = depthOf(right.lastStageID) - depthOf(left.lastStageID)
  if (depth !== 0) return depth
  if (left.id !== right.id) return left.id - right.id
  return 0
}

// buildStory lays the cohort out once. endDay is the range end the page
// draws, labelled on the today line and used for silent days; the milestones
// themselves are already cut at the end of that day by the endpoint.
export function buildStory(offers: JourneyOffer[], endDay: string): JourneyStory {
  const entries: AppEntry[] = []
  let maxRound = 0
  let hasInbound = false

  for (const offer of offers) {
    const application = deriveApplication(offer, endDay)
    if (application === null) continue
    if (application.inbound) hasInbound = true
    for (const round of application.rounds) maxRound = Math.max(maxRound, round.round)
    const stages = stageStops(offer.milestones)
    const chain: ChainStep[] = stages.map((stage) => ({
      nodeID: `stage:${stage.id}`,
      kind: stage.kind,
      at: stage.at,
      time: new Date(stage.at).getTime(),
    }))
    chain.push({
      nodeID: `outcome:${application.lastStageID ?? 'none'}:${application.outcome}`,
      kind: application.outcome,
      at: application.outcomeAt,
      // A waiting link is disclosed when the application reached its stage.
      time:
        application.outcomeAt === null
          ? chain[chain.length - 1]?.time ?? 0
          : new Date(application.outcomeAt).getTime(),
    })
    entries.push({ application, stages, chain, order: 0 })
  }

  // Column x is a fixed grid that only follows the range's highest round.
  const specs: StageSpec[] = [{ id: 'applied', kind: 'applied', round: null }]
  for (let round = 1; round <= maxRound; round++) {
    specs.push({ id: `interview:${round}`, kind: 'interview', round })
  }
  specs.push({ id: 'offer', kind: 'offer', round: null })
  const stageColumn = new Map(specs.map((spec, index) => [spec.id, index]))
  const columnX = (column: number) => FIRST_COLUMN_X + COLUMN_STEP * column

  const depthOf = (stageID: string | null): number =>
    stageID === null ? 0 : (stageColumn.get(stageID) ?? -1) + 1
  entries.sort((left, right) => compareApplications(left.application, right.application, depthOf))
  entries.forEach((entry, index) => {
    entry.order = index
  })

  // Nodes: one per stage, plus one per (stage, outcome) pair that happened.
  const nodes: StoryNode[] = []
  const nodeMap = new Map<string, StoryNode>()
  for (let column = 0; column < specs.length; column++) {
    const spec = specs[column]
    const count = entries.filter((entry) => entry.stages.some((stage) => stage.id === spec.id)).length
    const node: StoryNode = {
      id: `stage:${spec.id}`,
      kind: spec.kind,
      label: bandLabel(spec.kind, spec.round),
      palette: spec.kind,
      count,
      zero: count === 0,
      column,
      x: columnX(column),
      y: TOP_MARGIN,
      height: count > 0 ? count * STORY_UNIT : STORY_ZERO_LANE,
      round: spec.round,
      stage: true,
    }
    nodeMap.set(node.id, node)
    nodes.push(node)
  }
  for (const entry of entries) {
    const id = entry.chain[entry.chain.length - 1].nodeID
    const existing = nodeMap.get(id)
    if (existing !== undefined) {
      existing.count++
      existing.height = existing.count * STORY_UNIT
      continue
    }
    const outcome = entry.application.outcome
    const column = depthOf(entry.application.lastStageID)
    const node: StoryNode = {
      id,
      kind: outcome,
      label: OUTCOME_LABELS[outcome],
      palette: outcomePalette(outcome, entry.application.lastStageID),
      count: 1,
      zero: false,
      column,
      x: columnX(column),
      y: TOP_MARGIN,
      height: STORY_UNIT,
      round: null,
      stage: false,
    }
    nodeMap.set(id, node)
    nodes.push(node)
  }
  nodeMap.forEach((node) => {
    node.zero = node.count === 0
    node.height = node.count > 0 ? node.count * STORY_UNIT : STORY_ZERO_LANE
  })

  // Stack each column: the stage on top, then the outcomes it left behind.
  const columnsCount = nodes.reduce((max, node) => Math.max(max, node.column), 0) + 1
  let columnHeight = 0
  for (let column = 0; column < columnsCount; column++) {
    const header = nodes.find((node) => node.stage && node.column === column)
    const outcomes = nodes
      .filter((node) => !node.stage && node.column === column)
      .sort(
        (left, right) =>
          (OUTCOME_RANK.get(left.kind as JourneyOutcome) ?? 0) -
          (OUTCOME_RANK.get(right.kind as JourneyOutcome) ?? 0),
      )
    let top = TOP_MARGIN
    for (const node of [...(header === undefined ? [] : [header]), ...outcomes]) {
      node.y = top
      top += node.height + NODE_GAP
    }
    columnHeight = Math.max(columnHeight, top - NODE_GAP - TOP_MARGIN)
  }

  // Links: one per gap, with the applications that cross it.
  const links = new Map<string, DraftLink>()
  for (const entry of entries) {
    for (let index = 1; index < entry.chain.length; index++) {
      const from = entry.chain[index - 1]
      const to = entry.chain[index]
      const id = `${from.nodeID}->${to.nodeID}`
      let link = links.get(id)
      if (link === undefined) {
        link = { fromID: from.nodeID, toID: to.nodeID, members: [], fromTop: 0, toTop: 0 }
        links.set(id, link)
      }
      link.members.push({
        application: entry.application,
        order: entry.order,
        at: to.at,
        time: to.time,
      })
    }
  }

  // Stack the links inside their nodes: out by the target's position, in by
  // the source's. Every link is one contiguous bundle at both ends.
  const outgoing = new Map<string, DraftLink[]>()
  const incoming = new Map<string, DraftLink[]>()
  const yOf = (nodeID: string) => nodeMap.get(nodeID)?.y ?? 0
  for (const link of links.values()) {
    link.members.sort((left, right) => left.order - right.order)
    pushLink(outgoing, link.fromID, link)
    pushLink(incoming, link.toID, link)
  }
  for (const [nodeID, list] of outgoing) {
    const node = nodeMap.get(nodeID)
    if (node === undefined) continue
    list.sort((left, right) => yOf(left.toID) - yOf(right.toID) || left.toID.localeCompare(right.toID))
    let top = node.y
    for (const link of list) {
      link.fromTop = top
      top += link.members.length * STORY_UNIT
    }
  }
  for (const [nodeID, list] of incoming) {
    const node = nodeMap.get(nodeID)
    if (node === undefined) continue
    list.sort((left, right) => yOf(left.fromID) - yOf(right.fromID) || left.fromID.localeCompare(right.fromID))
    let top = node.y
    for (const link of list) {
      link.toTop = top
      top += link.members.length * STORY_UNIT
    }
  }

  // A journey that never reached a stage enters its outcome node directly;
  // its slot sits below the links that arrive from a stage.
  const stageLess = new Map<string, number[]>()
  for (const entry of entries) {
    if (entry.chain.length > 1) continue
    const nodeID = entry.chain[0].nodeID
    const node = nodeMap.get(nodeID)
    if (node === undefined) continue
    const list = stageLess.get(nodeID) ?? []
    list.push(entry.order)
    stageLess.set(nodeID, list)
  }

  const ribbons: StoryRibbon[] = entries.map((entry) => {
    const segments: StorySegment[] = []
    for (let index = 1; index < entry.chain.length; index++) {
      const from = entry.chain[index - 1]
      const to = entry.chain[index]
      const link = links.get(`${from.nodeID}->${to.nodeID}`)
      const fromNode = nodeMap.get(from.nodeID)
      const toNode = nodeMap.get(to.nodeID)
      if (link === undefined || fromNode === undefined || toNode === undefined) continue
      const slot = link.members.findIndex(
        (member) => member.application.id === entry.application.id,
      )
      segments.push({
        fromID: from.nodeID,
        toID: to.nodeID,
        kind: to.kind,
        palette: segmentPalette(from.kind, to.kind),
        at: to.at,
        time: to.time,
        from: {
          x: fromNode.x + STORY_NODE_BAR,
          y: link.fromTop + (slot + 0.5) * STORY_UNIT,
        },
        to: {
          x: toNode.x,
          y: link.toTop + (slot + 0.5) * STORY_UNIT,
        },
      })
    }
    if (entry.chain.length === 1) {
      const node = nodeMap.get(entry.chain[0].nodeID)
      if (node !== undefined) {
        const arrivals = incoming.get(node.id) ?? []
        const arrived = arrivals.reduce((sum, link) => sum + link.members.length, 0)
        const list = stageLess.get(node.id) ?? []
        const slot = list.indexOf(entry.order)
        const y = node.y + (arrived + Math.max(slot, 0) + 0.5) * STORY_UNIT
        segments.push({
          fromID: 'inlet',
          toID: entry.chain[0].nodeID,
          kind: entry.chain[0].kind,
          palette: outcomePalette(entry.application.outcome, null),
          at: entry.chain[0].at,
          time: entry.chain[0].time,
          from: { x: node.x - STORY_INLET, y },
          to: { x: node.x, y },
        })
      }
    }
    const first = segments[0]
    return {
      ...entry.application,
      segments,
      inlet:
        entry.application.inbound && first !== undefined
          ? { x: first.from.x - STORY_NODE_BAR - STORY_INLET, y: first.from.y }
          : null,
      startTime: entry.chain[0].time,
    }
  })

  // The gutter prints the cohort's totals, zero included, so the fragments in
  // the columns are always readable as one story.
  const legend: StoryLegendRow[] = OUTCOME_ORDER.map((outcome, index) => {
    const count = entries.filter((entry) => entry.application.outcome === outcome).length
    return {
      id: outcome,
      label: OUTCOME_LABELS[outcome],
      palette: legendPalette(outcome),
      count,
      zero: count === 0,
      y: TOP_MARGIN + index * LEGEND_ROW,
    }
  })

  const todayX = columnX(columnsCount)
  const labelX = todayX + LABEL_OFFSET
  const legendHeight = OUTCOME_ORDER.length * LEGEND_ROW

  return {
    cohort: ribbons.length,
    endDay,
    maxRound,
    hasInbound,
    nodes,
    legend,
    ribbons,
    width: todayX + LABEL_GUTTER,
    height: Math.max(columnHeight, legendHeight) + TOP_MARGIN + BOTTOM_MARGIN,
    top: TOP_MARGIN,
    todayX,
    labelX,
  }
}

// revealSegments is the playback helper: the prefix of a ribbon's fixed link
// list disclosed on or before the cursor. A waiting link carries the instant
// of the stage it waits in, so it is disclosed with it. No coordinate is
// recomputed here.
export function revealSegments(ribbon: StoryRibbon, cursor: Date): StorySegment[] {
  const cutoff = cursor.getTime()
  const revealed: StorySegment[] = []
  for (const segment of ribbon.segments) {
    if (segment.time > cutoff) break
    revealed.push(segment)
  }
  return revealed
}
