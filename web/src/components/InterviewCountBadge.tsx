import type { ApplicationState } from '../types'
import { EventIcon } from './icons'

// InterviewCountBadge shows how many interview events an offer has. The
// count is only meaningful while the application is in the interview stage,
// so every other state (and a zero count) renders nothing. The guard lives
// here so every listing surface shares the same rule.
export function InterviewCountBadge({
  count,
  state,
}: {
  count: number | undefined
  state: ApplicationState
}) {
  if (state !== 'interview' || !count || count <= 0) return null
  const label = `${count} interview${count === 1 ? '' : 's'} recorded`
  return (
    <span className="interview-count" title={label} aria-label={label}>
      <EventIcon type="interview" />
      {count}
    </span>
  )
}
