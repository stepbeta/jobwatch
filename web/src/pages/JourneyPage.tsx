import { useEffect, useMemo, useState } from 'react'
import { api, errorMessage } from '../api'
import { fmtLocalDay, localDay } from '../format'
import { currentRouteQuery, enumParam, replaceRouteQuery } from '../router'
import type { JourneyResponse } from '../types'
import { addDays, daysBetween, endOfDay, milestoneDay } from './journey/clock'
import { JourneyCounts } from './journey/JourneyCounts'
import { JourneyFlow } from './journey/JourneyFlow'

const JOURNEY_VIEWS = ['flow', 'counts'] as const
type JourneyView = (typeof JOURNEY_VIEWS)[number]
const SPEEDS = [1, 2, 4] as const
type Speed = (typeof SPEEDS)[number]
const FLOW_TAB_ID = 'journey-tab-flow'
const COUNTS_TAB_ID = 'journey-tab-counts'
const PANEL_ID = 'journey-tabpanel'

function readView(): JourneyView {
  return enumParam(currentRouteQuery(), 'view', JOURNEY_VIEWS) ?? 'flow'
}

function readDay(key: string): string {
  const value = currentRouteQuery().get(key) ?? ''
  return /^\d{4}-\d{2}-\d{2}$/.test(value) ? value : ''
}

// JourneyPage is the read-only view of the application cohort. The range
// selects the cohort (from) and caps the drawing (to); the view chooses
// between the flow map and the stage counts. One clock drives both: it opens
// on the finished picture, never autoplays, and only moves when the user
// presses Play or scrubs.
export function JourneyPage() {
  const [view, setView] = useState<JourneyView>(readView)
  const [from, setFrom] = useState(() => readDay('from'))
  const [to, setTo] = useState(() => readDay('to'))
  const [day, setDay] = useState(() => readDay('to') || localDay())
  const [playing, setPlaying] = useState(false)
  const [speed, setSpeed] = useState<Speed>(1)
  const [data, setData] = useState<JourneyResponse | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  // Keep the page state in the URL without flooding the history.
  useEffect(() => {
    const params = new URLSearchParams()
    params.set('view', view)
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

  const endDay = to || localDay()
  // The cohort's first application day is the playback start when no
  // explicit from is set; with one, the range itself starts there.
  const firstDay = useMemo(() => {
    if (from) return from
    let earliest: string | null = null
    for (const offer of data?.offers ?? []) {
      for (const milestone of offer.milestones) {
        const day = milestoneDay(milestone.at)
        if (earliest === null || day < earliest) earliest = day
      }
    }
    return earliest ?? endDay
  }, [from, data, endDay])
  const lastDay = endDay < firstDay ? firstDay : endDay
  const span = Math.max(0, daysBetween(firstDay, lastDay))
  const dayIndex = Math.min(span, Math.max(0, daysBetween(firstDay, day)))
  const cursorDay = addDays(firstDay, dayIndex)
  const through = useMemo(() => endOfDay(cursorDay), [cursorDay])

  // A new range stops playback and shows the new range's finished picture.
  useEffect(() => {
    setPlaying(false)
    setDay(to || localDay())
  }, [from, to])

  // One day per second at 1x. Playback is user-initiated and never starts
  // on its own, so a reduced-motion preference needs no further guard; the
  // cursor simply moves when the user asks it to.
  useEffect(() => {
    if (!playing) return
    const timer = window.setInterval(() => {
      setDay((current) => {
        const next = addDays(current, 1)
        return next > endDay ? endDay : next
      })
    }, 1000 / speed)
    return () => window.clearInterval(timer)
  }, [playing, speed, endDay])

  useEffect(() => {
    if (playing && day >= endDay) setPlaying(false)
  }, [playing, day, endDay])

  const togglePlay = () => {
    if (playing) {
      setPlaying(false)
      return
    }
    // Play from the finished map replays from the range's first day; a
    // pause mid-way resumes where it stopped.
    if (day >= endDay) setDay(firstDay)
    setPlaying(true)
  }

  const scrub = (index: number) => {
    setPlaying(false)
    setDay(addDays(firstDay, index))
  }

  // Switching views stops playback but keeps the cursor.
  const changeView = (next: JourneyView) => {
    setPlaying(false)
    setView(next)
  }

  const cohort = data?.cohort ?? 0
  const empty = data !== null && cohort === 0
  // The tablist and its panel appear together: a tab never points at a
  // missing panel while loading or when the range has no applications.
  const hasPanel = data !== null && !empty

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
        {hasPanel && (
          <div className="segmented journey-view-tabs" role="tablist" aria-label="Journey view">
            <button
              type="button"
              role="tab"
              id={FLOW_TAB_ID}
              aria-controls={PANEL_ID}
              className={view === 'flow' ? 'active' : undefined}
              aria-selected={view === 'flow'}
              onClick={() => changeView('flow')}
            >
              Flow
            </button>
            <button
              type="button"
              role="tab"
              id={COUNTS_TAB_ID}
              aria-controls={PANEL_ID}
              className={view === 'counts' ? 'active' : undefined}
              aria-selected={view === 'counts'}
              onClick={() => changeView('counts')}
            >
              Counts
            </button>
          </div>
        )}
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
        <section className="panel journey-playback" aria-label="Playback">
          <button type="button" className="journey-play" onClick={togglePlay}>
            {playing ? 'Pause' : day >= endDay ? 'Replay' : 'Play'}
          </button>
          <input
            type="range"
            min={0}
            max={span}
            value={dayIndex}
            aria-label="Journey day"
            onChange={(e) => scrub(Number(e.target.value))}
          />
          <span className="journey-day" aria-live="polite">
            {fmtLocalDay(cursorDay)}
          </span>
          <div className="journey-speeds" role="group" aria-label="Playback speed">
            {SPEEDS.map((value) => (
              <button
                key={value}
                type="button"
                className={speed === value ? 'active' : undefined}
                aria-pressed={speed === value}
                onClick={() => setSpeed(value)}
              >
                {value}×
              </button>
            ))}
          </div>
        </section>
      )}

      {hasPanel && (
        <section
          className="journey-view"
          data-view={view}
          id={PANEL_ID}
          role="tabpanel"
          aria-labelledby={view === 'flow' ? FLOW_TAB_ID : COUNTS_TAB_ID}
        >
          {view === 'flow' && <JourneyFlow offers={data.offers} through={through} />}
          {view === 'counts' && <JourneyCounts offers={data.offers} through={through} />}
        </section>
      )}
    </div>
  )
}
