import type { JourneyMilestone, JourneyMilestoneKind, JourneyOffer } from '../../types'

// The flow map is a fixed ladder: None → Saved → Applied on the bottom row,
// interview rounds stacked upward, Negative to the left as the sink and
// Offer → Accepted / Turned down on the right. Coordinates are computed
// from the highest round the cohort reaches, so no layout engine is needed.

const NODE_RADIUS = 22
const INBOUND_RADIUS = 14
const ROUND_GAP = 78
const TOP_PAD = 40
const BOTTOM_PAD = 60
const ENTRY_X = 70
const SAVED_X = 210
const LADDER_X = 370
const OFFER_X = 530
const TERMINAL_X = 670
const WIDTH = 760

const STAGE_LABELS: Record<Exclude<JourneyMilestoneKind, 'interview'>, string> = {
  none: 'None',
  saved: 'Saved',
  applied: 'Applied',
  offer: 'Offer',
  accepted: 'Accepted',
  turned_down: 'Turned down',
  negative: 'Negative',
  inbound: 'Inbound',
}

export interface JourneyGraphNode {
  id: string
  kind: JourneyMilestoneKind
  round: number | null
  label: string
  x: number
  y: number
  radius: number
  count: number
  reached: boolean
}

export interface JourneyGraphEdge {
  id: string
  from: string
  to: string
  toKind: JourneyMilestoneKind
  count: number
  width: number
  x1: number
  y1: number
  x2: number
  y2: number
}

export interface JourneyGraph {
  cohort: number
  nodes: JourneyGraphNode[]
  edges: JourneyGraphEdge[]
  width: number
  height: number
  maxRound: number
  summary: string
}

export function milestoneNodeID(m: Pick<JourneyMilestone, 'kind' | 'round'>): string {
  return m.kind === 'interview' ? `interview:${m.round ?? 1}` : m.kind
}

export function milestoneLabel(kind: JourneyMilestoneKind, round?: number): string {
  return kind === 'interview' ? `Interview ${round ?? 1}` : STAGE_LABELS[kind]
}

interface NodeSpec {
  id: string
  kind: JourneyMilestoneKind
  round: number | null
  label: string
  x: number
  y: number
  radius: number
}

function layout(maxRound: number, hasInbound: boolean): NodeSpec[] {
  // Two rows of headroom keep Offer/Accepted/Turned down readable even when
  // the cohort has not reached a single interview yet.
  const levels = Math.max(maxRound, 2)
  const bottomY = TOP_PAD + levels * ROUND_GAP
  const specs: NodeSpec[] = [
    { id: 'none', kind: 'none', round: null, label: 'None', x: ENTRY_X, y: bottomY, radius: NODE_RADIUS },
    { id: 'saved', kind: 'saved', round: null, label: 'Saved', x: SAVED_X, y: bottomY, radius: NODE_RADIUS },
    { id: 'applied', kind: 'applied', round: null, label: 'Applied', x: LADDER_X, y: bottomY, radius: NODE_RADIUS },
  ]
  for (let round = 1; round <= maxRound; round++) {
    specs.push({
      id: `interview:${round}`,
      kind: 'interview',
      round,
      label: `Interview ${round}`,
      x: LADDER_X,
      y: bottomY - round * ROUND_GAP,
      radius: NODE_RADIUS,
    })
  }
  specs.push(
    {
      id: 'negative',
      kind: 'negative',
      round: null,
      label: 'Negative',
      x: SAVED_X,
      y: bottomY - ROUND_GAP * 0.72,
      radius: NODE_RADIUS,
    },
    {
      id: 'offer',
      kind: 'offer',
      round: null,
      label: 'Offer',
      x: OFFER_X,
      y: bottomY - ROUND_GAP,
      radius: NODE_RADIUS,
    },
    {
      id: 'accepted',
      kind: 'accepted',
      round: null,
      label: 'Accepted',
      x: TERMINAL_X,
      y: bottomY - ROUND_GAP * 1.55,
      radius: NODE_RADIUS,
    },
    {
      id: 'turned_down',
      kind: 'turned_down',
      round: null,
      label: 'Turned down',
      x: TERMINAL_X,
      y: bottomY - ROUND_GAP * 0.45,
      radius: NODE_RADIUS,
    },
  )
  if (hasInbound) {
    specs.push({
      id: 'inbound',
      kind: 'inbound',
      round: null,
      label: 'Inbound',
      x: ENTRY_X,
      y: bottomY - ROUND_GAP,
      radius: INBOUND_RADIUS,
    })
  }
  return specs
}

// buildJourneyGraph folds the cohort's mileage into nodes, aggregated hops
// and a fixed layout. Every state node is present; interview nodes exist for
// every round up to the highest one in the cohort, so a hole left by the
// `to` cutoff renders greyed like any other unreached node. through, when
// set, is the playback cursor: milestones after it are not counted or drawn,
// while the node set stays fixed at the range's full ladder.
export function buildJourneyGraph(offers: JourneyOffer[], through?: Date): JourneyGraph {
  // The node set comes from the whole range, not the cursor: the ladder keeps
  // its rounds and the Inbound entrance stays present (greyed) throughout
  // playback even though its milestones are filtered below.
  let maxRound = 0
  let hasInbound = false
  for (const offer of offers) {
    for (const milestone of offer.milestones) {
      if (milestone.kind === 'interview') {
        maxRound = Math.max(maxRound, milestone.round ?? 1)
      }
      if (milestone.kind === 'inbound') hasInbound = true
    }
  }

  const cutoff = through ? through.getTime() : null
  const visits = new Map<string, Set<number>>()
  const hops = new Map<string, number>()
  const entries = new Set<string>()

  for (const offer of offers) {
    const visible =
      cutoff === null
        ? offer.milestones
        : offer.milestones.filter((milestone) => new Date(milestone.at).getTime() <= cutoff)
    const seen = new Set<string>()
    let previous: string | null = null
    for (const milestone of visible) {
      const id = milestoneNodeID(milestone)
      seen.add(id)
      if (previous !== null && previous !== id) {
        const key = `${previous}->${id}`
        hops.set(key, (hops.get(key) ?? 0) + 1)
      }
      previous = id
    }
    if (visible.length > 0) entries.add(milestoneNodeID(visible[0]))
    for (const id of seen) {
      let ids = visits.get(id)
      if (!ids) {
        ids = new Set<number>()
        visits.set(id, ids)
      }
      ids.add(offer.id)
    }
  }

  const incoming = new Set<string>()
  for (const key of hops.keys()) {
    incoming.add(key.slice(key.indexOf('->') + 2))
  }

  const specs = layout(maxRound, hasInbound)
  const nodes: JourneyGraphNode[] = specs.map((spec) => ({
    ...spec,
    count: visits.get(spec.id)?.size ?? 0,
    // None is the map's own entrance and every journey's first milestone is
    // an entry; everything else must earn its colour through an incoming hop.
    reached: spec.id === 'none' || entries.has(spec.id) || incoming.has(spec.id),
  }))
  const byID = new Map(nodes.map((node) => [node.id, node]))

  const maxCount = Math.max(0, ...hops.values())
  const edges: JourneyGraphEdge[] = []
  for (const [key, count] of hops) {
    const [fromID, toID] = key.split('->')
    const from = byID.get(fromID)
    const to = byID.get(toID)
    if (!from || !to) continue
    const dx = to.x - from.x
    const dy = to.y - from.y
    const length = Math.hypot(dx, dy) || 1
    const ux = dx / length
    const uy = dy / length
    const gap = 3
    edges.push({
      id: key,
      from: fromID,
      to: toID,
      toKind: to.kind,
      count,
      width: 2 + 6 * Math.sqrt(count / maxCount),
      x1: from.x + ux * (from.radius + gap),
      y1: from.y + uy * (from.radius + gap),
      x2: to.x - ux * (to.radius + gap),
      y2: to.y - uy * (to.radius + gap),
    })
  }

  return {
    cohort: offers.length,
    nodes,
    edges,
    width: WIDTH,
    height: TOP_PAD + Math.max(maxRound, 2) * ROUND_GAP + BOTTOM_PAD,
    maxRound,
    summary: graphSummary(offers.length, nodes),
  }
}

function graphSummary(cohort: number, nodes: JourneyGraphNode[]): string {
  const reached = nodes.filter((node) => node.reached)
  const unreached = nodes.filter((node) => !node.reached)
  const applications = cohort === 1 ? 'application' : 'applications'
  const describe = (group: JourneyGraphNode[]) =>
    group.map((node) => `${node.label} (${node.count})`).join(', ')
  let summary = `${cohort} ${applications}. Reached: ${describe(reached)}.`
  if (unreached.length > 0) {
    summary += ` Not reached: ${describe(unreached)}.`
  }
  return summary
}
