import type { JourneyMilestone, JourneyOffer } from '../types'
import { addDays } from '../pages/journey/clock'

// Shared fixtures for the journey tests. The reference cohort is synthetic:
// it never reads the local database, and its counts are the picture the
// change design is drawn against.

// localNoon keeps a milestone on the same calendar day in every timezone,
// which is the local-day bucket the page prints.
export function localNoon(day: string): string {
  return `${day}T12:00:00`
}

export function journeyOffer(id: number, milestones: JourneyMilestone[]): JourneyOffer {
  return { id, title: `Role ${id}`, company: `Company ${id}`, milestones }
}

export const JOURNEY_END_DAY = '2026-12-13'

export type ReferenceOutcome = 'rejected' | 'ghosted' | 'unrecorded' | 'waiting'

export interface ReferenceRow {
  id: number
  inbound?: boolean
  rounds: number
  outcome: ReferenceOutcome
  cause?: string
}

// 23 applications: 19 applied, 9 at round 1 (5 applied + 4 inbound), 4 at
// round 2, none at offer; 12 rejected, 2 ghosted, 3 unrecorded, 6 waiting.
export const REFERENCE_ROWS: ReferenceRow[] = [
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

// referenceJourney gives each application its own start day so the ribbon
// order (outcome group, first stop, id) stays observable.
export function referenceJourney(row: ReferenceRow): JourneyOffer {
  const start = addDays('2026-11-01', row.id - 1)
  const milestones: JourneyMilestone[] = row.inbound
    ? [{ at: localNoon(start), kind: 'inbound' }]
    : [
        { at: localNoon(start), kind: 'none' },
        { at: localNoon(start), kind: 'applied' },
      ]
  for (let round = 1; round <= row.rounds; round++) {
    milestones.push({ at: localNoon(addDays(start, round)), kind: 'interview', round })
  }
  if (row.outcome !== 'waiting') {
    const cause = row.outcome === 'unrecorded' ? (row.cause ?? 'manual') : row.outcome
    milestones.push({
      at: localNoon(addDays(start, row.rounds + 1)),
      kind: 'negative',
      cause,
    })
  }
  return journeyOffer(row.id, milestones)
}

export function referenceCohort(): JourneyOffer[] {
  return REFERENCE_ROWS.map(referenceJourney)
}
