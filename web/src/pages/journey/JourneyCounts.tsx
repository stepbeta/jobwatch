import { useMemo } from 'react'
import type { JourneyOffer } from '../../types'
import { buildStageCounts } from './counts'

// JourneyCounts shows the current stage of every cohort offer at the cursor.
// Bars always exist for the range's node set; a bar stays greyed until the
// stage first holds an offer and is skipped for None and Inbound.
export function JourneyCounts({ offers, through }: { offers: JourneyOffer[]; through?: Date }) {
  const counts = useMemo(() => buildStageCounts(offers, through), [offers, through])
  const applications = counts.cohort === 1 ? 'application' : 'applications'

  return (
    <div className="journey-counts">
      <p className="muted journey-counts-caption">
        {counts.started} of {counts.cohort} {applications} started.
      </p>
      <div className="journey-bars">
        {counts.bars.map((bar) => {
          // The cohort of the range is the fixed denominator, so a bar is the
          // share of the user's applications it holds and never stretches to
          // fill the track just because it is the largest at the cursor.
          const width = counts.cohort === 0 ? 0 : (bar.count / counts.cohort) * 100
          return (
            <div
              key={bar.id}
              className={`journey-bar kind-${bar.kind}${bar.active ? '' : ' unfilled'}`}
              data-stage={bar.id}
              data-count={bar.count}
            >
              <span className="journey-bar-label">{bar.label}</span>
              <span
                className="journey-bar-track"
                role="img"
                aria-label={`${bar.label}: ${bar.count} ${
                  bar.count === 1 ? 'application' : 'applications'
                }`}
              >
                <span className="journey-bar-fill" style={{ width: `${width}%` }} />
              </span>
              <span className="journey-bar-count">{bar.count}</span>
            </div>
          )
        })}
      </div>
    </div>
  )
}
