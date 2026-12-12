import type { JourneyMilestoneKind, JourneyOffer } from '../../types'
import { milestoneLabel, milestoneNodeID } from './graph'

export interface StageCountBar {
  id: string
  kind: JourneyMilestoneKind
  round: number | null
  label: string
  count: number
  // active is true once the stage has held at least one offer up to the
  // cursor, even if it is empty now; unfilled bars stay greyed.
  active: boolean
}

export interface StageCounts {
  cohort: number
  started: number
  bars: StageCountBar[]
  max: number
}

// buildStageCounts is the counts view's projection: each offer contributes
// one to the stage it holds at the cursor, except the entrance-only nodes
// None and Inbound, which have no bar. The bar set is fixed from the whole
// range so the layout does not change while the cursor advances.
export function buildStageCounts(offers: JourneyOffer[], through?: Date): StageCounts {
  let maxRound = 0
  for (const offer of offers) {
    for (const milestone of offer.milestones) {
      if (milestone.kind === 'interview') {
        maxRound = Math.max(maxRound, milestone.round ?? 1)
      }
    }
  }

  const stages: { id: string; kind: JourneyMilestoneKind; round: number | null }[] = [
    { id: 'saved', kind: 'saved', round: null },
    { id: 'applied', kind: 'applied', round: null },
  ]
  for (let round = 1; round <= maxRound; round++) {
    stages.push({ id: `interview:${round}`, kind: 'interview', round })
  }
  stages.push(
    { id: 'offer', kind: 'offer', round: null },
    { id: 'accepted', kind: 'accepted', round: null },
    { id: 'turned_down', kind: 'turned_down', round: null },
    { id: 'negative', kind: 'negative', round: null },
  )

  const cutoff = through ? through.getTime() : null
  const filled = new Set<string>()
  const current = new Map<string, number>()
  let started = 0

  for (const offer of offers) {
    const visible =
      cutoff === null
        ? offer.milestones
        : offer.milestones.filter((milestone) => new Date(milestone.at).getTime() <= cutoff)
    if (visible.length === 0) continue
    for (const milestone of visible) {
      const id = milestoneNodeID(milestone)
      if (id !== 'none' && id !== 'inbound') filled.add(id)
    }
    const last = visible[visible.length - 1]
    const id = milestoneNodeID(last)
    if (id === 'none' || id === 'inbound') continue
    current.set(id, (current.get(id) ?? 0) + 1)
    started++
  }

  const bars: StageCountBar[] = stages.map((stage) => ({
    ...stage,
    label: milestoneLabel(stage.kind, stage.round ?? undefined),
    count: current.get(stage.id) ?? 0,
    active: filled.has(stage.id),
  }))

  return {
    cohort: offers.length,
    started,
    bars,
    max: Math.max(0, ...bars.map((bar) => bar.count)),
  }
}
