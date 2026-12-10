import { fmtDateTime } from '../format'
import type { ApplicationState } from '../types'

// InterviewCountBadge shows interview progress as one tally bar per
// interview event. The bars are visual only; the accessible label carries
// the count and the tooltip lists the event dates. The count is only
// meaningful while the application is in the interview stage, so every
// other state (and a zero count) renders nothing. The guard lives here so
// every listing surface shares the same rule.
export function InterviewCountBadge({
  count,
  dates,
  state,
}: {
  count: number | undefined
  dates?: string[]
  state: ApplicationState
}) {
  if (state !== 'interview' || !count || count <= 0) return null
  const label = `${count} interview${count === 1 ? '' : 's'} recorded`
  const formatted = (dates ?? [])
    .map((date) => fmtDateTime(date))
    .filter((date) => date !== '—')
  const title = formatted.length
    ? `Interview dates:\n${formatted.join('\n')}`
    : label
  return (
    <span className="interview-count" title={title} aria-label={label}>
      <span aria-hidden="true">{'I'.repeat(count)}</span>
    </span>
  )
}
