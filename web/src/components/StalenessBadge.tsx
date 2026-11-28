import { appLabel } from '../format'
import type { ApplicationState, Staleness } from '../types'

// StalenessBadge renders the warning state of the current application stage.
// A healthy offer renders nothing.
export function StalenessBadge({
  staleness,
  state,
}: {
  staleness: Staleness | null | undefined
  state: ApplicationState
}) {
  if (!staleness || staleness.level === 'ok') return null
  const days = staleness.days
  const unit = `${days} day${days === 1 ? '' : 's'}`
  const explanation =
    staleness.clock === 'activity'
      ? `No activity for ${unit}`
      : `${appLabel(state)} for ${unit}`
  const label = staleness.level === 'stale' ? 'Stale' : 'Warn'
  return (
    <span
      className={`staleness-badge staleness-${staleness.level}`}
      title={explanation}
      aria-label={`${label}: ${explanation}`}
    >
      {label}
    </span>
  )
}
