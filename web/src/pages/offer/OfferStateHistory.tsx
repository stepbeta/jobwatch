import { appLabel, fmtDateTime, fmtDuration, stateChangeSourceLabel } from '../../format'
import { StatePill } from '../../components/StatePill'
import type { OfferDetail } from '../../types'

// Presentational section: application-stage transitions, separate from the
// timeline events. `currentStageSeconds` is measured by OfferPage.
export function OfferStateHistory({
  stateChanges,
  currentStageSeconds,
  collapsed,
}: {
  stateChanges: OfferDetail['state_changes']
  currentStageSeconds: number | null
  collapsed: boolean
}) {
  const lastChange = stateChanges[stateChanges.length - 1]

  return (
    <details className="panel state-history span-6" id="state-history" open={collapsed ? undefined : true}>
      <summary>
        <span className="section-summary">
          <h2 className="section-summary-title">State history</h2>
          <span className="muted section-summary-count">{stateChanges.length} change(s)</span>
          <span className="muted section-summary-note">
            Application-stage transitions, separate from timeline events
          </span>
        </span>
      </summary>
      {stateChanges.length === 0 ? (
        <p className="empty">No application-state changes recorded yet.</p>
      ) : (
        <>
          <ol className="timeline state-timeline">
            {stateChanges.map((change) => (
              <li key={change.id}>
                <span className="timeline-dot" />
                <div className="timeline-body">
                  <div className="timeline-head">
                    <div className="timeline-title state-change-title">
                      <StatePill kind={`app-${change.from_state}`}>
                        {appLabel(change.from_state)}
                      </StatePill>
                      <span className="state-arrow" aria-hidden="true">
                        →
                      </span>
                      <StatePill kind={`app-${change.to_state}`}>
                        {appLabel(change.to_state)}
                      </StatePill>
                      <span className="muted small">
                        {stateChangeSourceLabel(change.source)}
                      </span>
                    </div>
                    <span className="muted small">{fmtDateTime(change.occurred_at)}</span>
                  </div>
                  {change.recorded_at !== change.occurred_at && (
                    <div className="muted small">
                      Recorded {fmtDateTime(change.recorded_at)}
                    </div>
                  )}
                  {change.duration_seconds !== null && (
                    <div className="muted small">
                      After {fmtDuration(change.duration_seconds)} in{' '}
                      {appLabel(change.from_state)}
                    </div>
                  )}
                </div>
              </li>
            ))}
          </ol>
          {lastChange && (
            <p className="muted small state-history-current">
              Current stage: {appLabel(lastChange.to_state)} for{' '}
              {fmtDuration(currentStageSeconds)}
            </p>
          )}
        </>
      )}
    </details>
  )
}
