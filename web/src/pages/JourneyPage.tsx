import { useEffect, useState } from 'react'
import { api, errorMessage } from '../api'
import { fmtLocalDay, localDay } from '../format'
import { currentRouteQuery, enumParam, replaceRouteQuery } from '../router'
import type { JourneyResponse } from '../types'
import { JourneyCounts } from './journey/JourneyCounts'
import { JourneyFlow } from './journey/JourneyFlow'

const JOURNEY_VIEWS = ['flow', 'counts'] as const
type JourneyView = (typeof JOURNEY_VIEWS)[number]

function readView(): JourneyView {
  return enumParam(currentRouteQuery(), 'view', JOURNEY_VIEWS) ?? 'flow'
}

function readDay(key: string): string {
  const value = currentRouteQuery().get(key) ?? ''
  return /^\d{4}-\d{2}-\d{2}$/.test(value) ? value : ''
}

// JourneyPage is the read-only view of the application cohort. The range
// selects the cohort (from) and caps the drawing (to); the view chooses
// between the flow map and the stage counts.
export function JourneyPage() {
  const [view, setView] = useState<JourneyView>(readView)
  const [from, setFrom] = useState(() => readDay('from'))
  const [to, setTo] = useState(() => readDay('to'))
  const [data, setData] = useState<JourneyResponse | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  // Keep the page state in the URL without flooding the history.
  useEffect(() => {
    const params = new URLSearchParams()
    if (view !== 'flow') params.set('view', view)
    if (from) params.set('from', from)
    if (to) params.set('to', to)
    replaceRouteQuery(params)
  }, [view, from, to])

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    api
      .getJourney({ from, to })
      .then((res) => {
        if (cancelled) return
        setData(res)
        setError('')
      })
      .catch((e) => {
        if (!cancelled) setError(errorMessage(e))
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [from, to])

  const cohort = data?.cohort ?? 0
  const empty = data !== null && cohort === 0

  return (
    <div className="page">
      <div className="section-head">
        <h1>Your journey</h1>
        {data && (
          <span className="muted">
            {cohort} application{cohort === 1 ? '' : 's'}
          </span>
        )}
      </div>
      <p className="muted">
        How your applications moved through the pipeline, reconstructed from your events and state
        history.
      </p>

      <section className="panel journey-controls" aria-label="Journey range and view">
        <div className="journey-range">
          <label>
            From
            <input type="date" value={from} onChange={(e) => setFrom(e.target.value)} />
          </label>
          <label>
            To
            <input
              type="date"
              value={to || localDay()}
              onChange={(e) => setTo(e.target.value)}
            />
          </label>
          <button
            type="button"
            className={`journey-all${from ? '' : ' active'}`}
            aria-pressed={!from}
            disabled={!from}
            onClick={() => setFrom('')}
          >
            All
          </button>
        </div>
        {from && (
          <p className="hint journey-range-note">
            Only offers whose journey started on or after {fmtLocalDay(from)} are shown. Choose All
            to include earlier applications.
          </p>
        )}
        <div className="segmented journey-view-tabs" role="tablist" aria-label="Journey view">
          <button
            type="button"
            role="tab"
            className={view === 'flow' ? 'active' : undefined}
            aria-selected={view === 'flow'}
            onClick={() => setView('flow')}
          >
            Flow
          </button>
          <button
            type="button"
            role="tab"
            className={view === 'counts' ? 'active' : undefined}
            aria-selected={view === 'counts'}
            onClick={() => setView('counts')}
          >
            Counts
          </button>
        </div>
      </section>

      {error && <div className="error-box">{error}</div>}
      {loading && data === null && !error && (
        <p className="muted" aria-busy="true">
          Loading applications…
        </p>
      )}

      {empty && (
        <div className="empty-state journey-empty">
          <p>No applications in this range.</p>
          <p className="muted">Widen the dates or choose All to see earlier applications.</p>
        </div>
      )}

      {data && !empty && (
        <section
          className="journey-view"
          data-view={view}
          role="tabpanel"
          aria-label={view === 'flow' ? 'Flow map' : 'Stage counts'}
        >
          {view === 'flow' && <JourneyFlow offers={data.offers} />}
          {view === 'counts' && <JourneyCounts offers={data.offers} />}
        </section>
      )}
    </div>
  )
}
