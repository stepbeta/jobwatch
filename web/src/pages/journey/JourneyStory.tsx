import { useMemo, useState } from 'react'
import { fmtLocalDay, localDay } from '../../format'
import type { JourneyOffer } from '../../types'
import { milestoneDay } from './clock'
import {
  STORY_UNIT,
  buildStory,
  outcomeLabel,
  revealStops,
  type JourneyStory,
  type StoryBand,
  type StoryBandKind,
  type StoryRibbon,
  type StoryStop,
} from './story'

// The figure is drawn from buildStory alone: this component only paints the
// bands, the fixed slots and the ribbons it is given. Hover and focus share
// one selection, so the detail panel and the dimming always agree. The
// optional cursor truncates each ribbon's stop list; it never moves a
// coordinate or a band count, so the finished picture is the static one.
const HIT_STROKE = 12

const OUTCOME_KINDS: StoryBandKind[] = [
  'accepted',
  'turned_down',
  'waiting',
  'rejected',
  'ghosted',
  'unrecorded',
]

interface Point {
  x: number
  y: number
}

// paletteFor is the per-state colour token of the band a segment enters: the
// stage it moves into, the sink it dies in, or — for a waiting tail — the
// stage it waits in.
function paletteFor(ribbon: StoryRibbon, stop: StoryStop): string {
  switch (stop.kind) {
    case 'applied':
    case 'interview':
    case 'offer':
    case 'accepted':
    case 'turned_down':
      return stop.kind
    case 'rejected':
    case 'ghosted':
      return 'negative'
    case 'unrecorded':
      return 'none'
    case 'waiting':
      if (ribbon.lastStageID === 'applied') return 'applied'
      if (ribbon.lastStageID === 'offer') return 'offer'
      if (ribbon.lastStageID !== null) return 'interview'
      return 'none'
  }
}

// outcomeClass marks the segment that enters an outcome band, so a sink's
// texture and the waiting tail can be styled without relying on colour.
function outcomeClass(kind: StoryBandKind): string {
  return OUTCOME_KINDS.includes(kind) ? ` journey-outcome-${kind}` : ''
}

const SINK_KINDS: StoryBandKind[] = ['rejected', 'ghosted', 'unrecorded']

// isSinkStop marks a ribbon that ends in a sink rather than waiting.
function isSinkStop(stop: StoryStop): boolean {
  return SINK_KINDS.includes(stop.kind)
}

// bandPalette is the state token an outcome band paints with. The waiting
// band has no state of its own: each waiting ribbon keeps the colour of the
// stage it waits in.
function bandPalette(band: StoryBand): string {
  switch (band.kind) {
    case 'applied':
    case 'interview':
    case 'offer':
    case 'accepted':
    case 'turned_down':
      return band.kind
    case 'rejected':
    case 'ghosted':
      return 'negative'
    case 'unrecorded':
      return 'none'
    case 'waiting':
      return 'waiting'
  }
}

// polyline joins two points with a cubic that leaves and arrives
// horizontally, so stacked ribbons read as one alluvial.
function polyline(points: Point[]): string {
  if (points.length === 0) return ''
  const parts = [`M ${points[0].x} ${points[0].y}`]
  for (let index = 1; index < points.length; index++) {
    const from = points[index - 1]
    const to = points[index]
    const midX = (from.x + to.x) / 2
    parts.push(`C ${midX} ${from.y}, ${midX} ${to.y}, ${to.x} ${to.y}`)
  }
  return parts.join(' ')
}

function ribbonPoints(ribbon: StoryRibbon, stops: StoryStop[]): Point[] {
  return ribbon.inlet === null ? stops : [ribbon.inlet, ...stops]
}

function bandBaseline(band: StoryBand): number {
  return band.y + band.height / 2 + 4
}

// bandBottom is the lowest edge any band reaches, so the today line spans the
// picture without guessing at the bottom margin.
function bandBottom(story: JourneyStory): number {
  const spine = story.columns.map((column) => column.band.y + column.band.height)
  const outcomes = story.outcome.bands.map((band) => band.y + band.height)
  return Math.max(...spine, ...outcomes)
}

// entranceLabel and entranceDay split the entrance into the grid's caption
// and value: the applied date, the inbound entrance, or the first dated stop
// of a hand-moved journey.
function entranceLabel(ribbon: StoryRibbon): string {
  if (ribbon.appliedDay !== null) return 'Applied'
  if (ribbon.inboundDay !== null) return 'Inbound'
  return 'Entered'
}

function entranceDay(ribbon: StoryRibbon): string {
  if (ribbon.appliedDay !== null) return fmtLocalDay(ribbon.appliedDay)
  if (ribbon.inboundDay !== null) return fmtLocalDay(ribbon.inboundDay)
  const first = ribbon.stops[0]
  return first.at === null ? '—' : fmtLocalDay(milestoneDay(first.at))
}

function entranceFact(ribbon: StoryRibbon): string {
  return `${entranceLabel(ribbon)} ${entranceDay(ribbon)}`
}

function outcomeFact(ribbon: StoryRibbon): string {
  if (ribbon.outcome === 'waiting') {
    const days = ribbon.silentDays === 1 ? '1 silent day' : `${ribbon.silentDays} silent days`
    return `${outcomeLabel('waiting')} · ${days}`
  }
  const label = outcomeLabel(ribbon.outcome)
  return ribbon.outcomeDay === null ? label : `${label} ${fmtLocalDay(ribbon.outcomeDay)}`
}

// ribbonLabel is the accessible name: every fact the detail panel prints.
function ribbonLabel(ribbon: StoryRibbon): string {
  const facts = [
    entranceFact(ribbon),
    ...ribbon.rounds.map((round) => `Interview ${round.round} on ${fmtLocalDay(round.day)}`),
    outcomeFact(ribbon),
  ]
  return `${ribbon.company}, ${ribbon.title}: ${facts.join(', ')}`
}

// storySummary is the textual picture assistive technology gets instead of
// reading the SVG labels: the cohort and the count of every band.
function storySummary(story: JourneyStory): string {
  const applications = story.cohort === 1 ? 'application' : 'applications'
  const bands = [...story.columns.map((column) => column.band), ...story.outcome.bands]
  return `${story.cohort} ${applications}. ${bands
    .map((band) => `${band.label} (${band.count})`)
    .join(', ')}.`
}

function linkState(active: number | null, id: number): string {
  if (active === null) return ''
  return active === id ? ' active' : ' dimmed'
}

export function JourneyStory({
  offers,
  endDay,
  through,
}: {
  offers: JourneyOffer[]
  endDay: string
  // through is the inclusive playback cursor: a ribbon is drawn up to the
  // last stop dated on or before it. Omitted, the whole story is drawn.
  through?: Date
}) {
  const story = useMemo(() => buildStory(offers, endDay), [offers, endDay])
  const [active, setActive] = useState<number | null>(null)
  const selected = useMemo(
    () => (active === null ? null : (story.ribbons.find((ribbon) => ribbon.id === active) ?? null)),
    [active, story],
  )
  const bottom = useMemo(() => bandBottom(story), [story])

  const cursorDay = through === undefined ? null : localDay(through)
  // drawn counts the ribbons that already have a dated stop, so the progress
  // line describes the picture without re-laying it out.
  const drawn = useMemo(() => {
    if (through === undefined) return story.cohort
    return story.ribbons.filter((ribbon) => revealStops(ribbon, through).length > 0).length
  }, [story, through])
  const partial = cursorDay !== null && cursorDay < story.endDay

  const select = (id: number) => setActive(id)
  const clear = () => setActive(null)

  return (
    <div className="journey-story">
      <p className="sr-only journey-story-summary">{storySummary(story)}</p>
      {partial && (
        <p className="muted journey-story-progress" aria-live="polite">
          {drawn} of {story.cohort}{' '}
          {story.cohort === 1 ? 'application' : 'applications'} drawn by{' '}
          {fmtLocalDay(cursorDay)}
        </p>
      )}
      <div className="journey-story-scroll">
        <svg
          className="journey-story-svg"
          role="group"
          aria-label="Application journey story"
          width={story.width}
          height={story.height}
          viewBox={`0 0 ${story.width} ${story.height}`}
        >
          <g className="journey-story-bands">
            {story.columns.map((column) => (
              <g
                key={column.id}
                className={`journey-gate kind-${column.kind}${column.band.zero ? ' zero' : ''}`}
                data-gate={column.id}
                data-count={column.count}
              >
                <line
                  className="journey-gate-line"
                  x1={column.x}
                  y1={column.band.y}
                  x2={column.x}
                  y2={column.band.y + column.band.height}
                />
              </g>
            ))}
            {story.outcome.bands.map((band) => (
              <g
                key={band.id}
                className={`journey-band kind-${bandPalette(band)}${band.zero ? ' zero' : ''}`}
                data-band={band.id}
                data-count={band.count}
              >
                {band.zero ? (
                  <line
                    className="journey-band-lane"
                    x1={story.outcome.x}
                    y1={band.y + band.height / 2}
                    x2={story.outcome.todayX}
                    y2={band.y + band.height / 2}
                  />
                ) : (
                  <rect
                    className="journey-band-fill"
                    x={story.outcome.x}
                    y={band.y}
                    width={story.outcome.todayX - story.outcome.x}
                    height={band.height}
                  />
                )}
                {!band.zero && band.kind !== 'waiting' && (
                  <rect
                    className="journey-band-cap"
                    x={story.outcome.todayX - 3}
                    y={band.y}
                    width={3}
                    height={band.height}
                  />
                )}
              </g>
            ))}
            <line
              className="journey-today-line"
              x1={story.outcome.todayX}
              y1={story.top}
              x2={story.outcome.todayX}
              y2={bottom}
            />
          </g>

          <g className="journey-story-ribbons">
            {story.ribbons.map((ribbon) => {
              // The reveal is a prefix of the fixed stop list: a ribbon with
              // no dated stop yet is not drawn, but its column keeps its
              // skeleton, label and count.
              const stops = through === undefined ? ribbon.stops : revealStops(ribbon, through)
              if (stops.length === 0) return null
              return (
                <a
                  key={ribbon.id}
                  className={`journey-ribbon-link${linkState(active, ribbon.id)}`}
                  href={`#/offers/${ribbon.id}`}
                  data-ribbon={ribbon.id}
                  aria-label={ribbonLabel(ribbon)}
                  tabIndex={0}
                  onMouseEnter={() => select(ribbon.id)}
                  onMouseLeave={clear}
                  onFocus={() => select(ribbon.id)}
                  onBlur={clear}
                  onClick={(event) => {
                    // The page routes on the hash; setting it here keeps
                    // activation working for an SVG link.
                    event.preventDefault()
                    window.location.hash = `#/offers/${ribbon.id}`
                  }}
                >
                  {ribbon.inlet !== null && (
                    <path
                      className="journey-ribbon-inlet"
                      d={polyline([ribbon.inlet, stops[0]])}
                      fill="none"
                    />
                  )}
                  {stops.slice(1).map((stop, index) => {
                    const from = stops[index]
                    return (
                      <path
                        key={`${from.column}-${stop.column}`}
                        className={`journey-ribbon kind-${paletteFor(ribbon, stop)}${outcomeClass(
                          stop.kind,
                        )}`}
                        d={polyline([from, stop])}
                        fill="none"
                        strokeWidth={STORY_UNIT}
                        strokeLinecap="butt"
                      />
                    )
                  })}
                  {isSinkStop(stops[stops.length - 1]) && (
                    <rect
                      className={`journey-ribbon-cap kind-${paletteFor(
                        ribbon,
                        stops[stops.length - 1],
                      )}`}
                      x={stops[stops.length - 1].x - 3}
                      y={stops[stops.length - 1].y - STORY_UNIT / 2}
                      width={3}
                      height={STORY_UNIT}
                    />
                  )}
                  <path
                    className="journey-ribbon-hit"
                    d={polyline(ribbonPoints(ribbon, stops))}
                    fill="none"
                    stroke="transparent"
                    strokeWidth={HIT_STROKE}
                    strokeLinecap="butt"
                  />
                </a>
              )
            })}
          </g>

          <g className="journey-story-labels">
            {story.columns.map((column) => (
              <g key={column.id} className="journey-gate-labels">
                <text
                  className="journey-gate-label"
                  x={column.x}
                  y={story.top - 26}
                  textAnchor="middle"
                >
                  {column.label}
                </text>
                <text
                  className="journey-gate-count"
                  x={column.x}
                  y={story.top - 10}
                  textAnchor="middle"
                >
                  {column.count}
                </text>
              </g>
            ))}
            <text
              className="journey-today-label"
              x={story.outcome.todayX + 4}
              y={story.top - 26}
              textAnchor="start"
            >
              {fmtLocalDay(story.endDay)}
            </text>
            {story.outcome.bands.map((band) => (
              <g key={band.id} className="journey-band-labels">
                <text
                  className="journey-band-label"
                  x={story.labelX}
                  y={bandBaseline(band)}
                >
                  {band.label}
                </text>
                <text
                  className="journey-band-count"
                  x={story.width - 12}
                  y={bandBaseline(band)}
                  textAnchor="end"
                >
                  {band.count}
                </text>
              </g>
            ))}
          </g>
        </svg>
      </div>

      <div className="journey-story-detail" role="status" aria-live="polite">
        {selected === null ? (
          <p className="muted journey-detail-hint">
            Hover or focus a ribbon to see the application.
          </p>
        ) : (
          <div className="journey-detail">
            <div className="journey-detail-identity">
              <p className="journey-detail-company muted">{selected.company}</p>
              <p className="journey-detail-title">{selected.title}</p>
            </div>
            <dl className="journey-detail-facts">
              <div>
                <dt>{entranceLabel(selected)}</dt>
                <dd>{entranceDay(selected)}</dd>
              </div>
              {selected.rounds.map((round) => (
                <div key={round.round}>
                  <dt>Interview {round.round}</dt>
                  <dd>{fmtLocalDay(round.day)}</dd>
                </div>
              ))}
            </dl>
            <span
              className={`journey-detail-outcome kind-${paletteFor(
                selected,
                selected.stops[selected.stops.length - 1],
              )}`}
            >
              {outcomeFact(selected)}
            </span>
          </div>
        )}
      </div>
    </div>
  )
}
