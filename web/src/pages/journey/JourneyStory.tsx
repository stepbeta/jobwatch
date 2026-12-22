import { useMemo, useState } from 'react'
import { fmtLocalDay, localDay } from '../../format'
import type { JourneyOffer } from '../../types'
import { milestoneDay } from './clock'
import {
  STORY_NODE_BAR,
  STORY_UNIT,
  buildStory,
  outcomeLabel,
  revealSegments,
  type JourneyStory,
  type StoryBandKind,
  type StoryNode,
  type StoryRibbon,
  type StorySegment,
} from './story'

// The figure is drawn from buildStory alone: this component only paints the
// node bars, the link ribbons it is given and the totals gutter. Hover and
// focus share one selection, so the detail panel and the dimming always
// agree. The optional cursor truncates each ribbon's link list; it never
// moves a coordinate or a count, so the finished picture is the static one.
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

// outcomeClass marks a link into an outcome node, so a sink's texture and the
// waiting tail can be styled without relying on colour.
function outcomeClass(kind: StoryBandKind): string {
  return OUTCOME_KINDS.includes(kind) ? ` journey-outcome-${kind}` : ''
}

// polyline joins two points with a cubic that leaves and arrives
// horizontally, so the bundles read as one alluvial.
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
  const first = ribbon.segments[0]
  return first === undefined || first.at === null
    ? '—'
    : fmtLocalDay(milestoneDay(first.at))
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
// reading the SVG labels: the cohort, the stage counts and the totals.
function storySummary(story: JourneyStory): string {
  const applications = story.cohort === 1 ? 'application' : 'applications'
  const stages = story.nodes
    .filter((node) => node.stage)
    .map((node) => `${node.label} (${node.count})`)
  const totals = story.legend.map((row) => `${row.label} (${row.count})`)
  return `${story.cohort} ${applications}. ${[...stages, ...totals].join(', ')}.`
}

function linkState(active: number | null, id: number): string {
  if (active === null) return ''
  return active === id ? ' active' : ' dimmed'
}

function nodeBottom(node: StoryNode): number {
  return node.y + node.height
}

function isSink(kind: StoryBandKind): boolean {
  return kind === 'rejected' || kind === 'ghosted' || kind === 'unrecorded'
}

export function JourneyStory({
  offers,
  endDay,
  through,
}: {
  offers: JourneyOffer[]
  endDay: string
  // through is the inclusive playback cursor: a ribbon is drawn up to its
  // last link dated on or before it. Omitted, the whole story is drawn.
  through?: Date
}) {
  const story = useMemo(() => buildStory(offers, endDay), [offers, endDay])
  const [active, setActive] = useState<number | null>(null)
  const selected = useMemo(
    () => (active === null ? null : (story.ribbons.find((ribbon) => ribbon.id === active) ?? null)),
    [active, story],
  )
  const bottom = useMemo(
    () =>
      Math.max(
        0,
        ...story.nodes.map(nodeBottom),
        ...story.legend.map((row) => row.y + 8),
      ),
    [story],
  )

  const cursorDay = through === undefined ? null : localDay(through)
  // drawn counts the applications that have entered, so the progress line
  // describes the picture without re-laying it out.
  const drawn = useMemo(() => {
    if (through === undefined) return story.cohort
    const cutoff = through.getTime()
    return story.ribbons.filter((ribbon) => ribbon.startTime <= cutoff).length
  }, [story, through])
  const partial = cursorDay !== null && cursorDay < story.endDay

  const select = (id: number) => setActive(id)
  const clear = () => setActive(null)

  const segmentsOf = (ribbon: StoryRibbon): StorySegment[] =>
    through === undefined ? ribbon.segments : revealSegments(ribbon, through)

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
          <g className="journey-story-links">
            {story.ribbons.map((ribbon) => {
              const segments = segmentsOf(ribbon)
              if (segments.length === 0) return null
              const first = segments[0]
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
                      d={polyline([
                        ribbon.inlet,
                        { x: first.from.x - STORY_NODE_BAR, y: ribbon.inlet.y },
                      ])}
                      fill="none"
                    />
                  )}
                  {segments.map((segment, index) => (
                    <path
                      key={`${segment.at ?? 'open'}-${index}`}
                      className={`journey-ribbon kind-${segment.palette}${outcomeClass(
                        segment.kind,
                      )}`}
                      d={polyline([segment.from, segment.to])}
                      fill="none"
                      strokeWidth={STORY_UNIT}
                      strokeLinecap="butt"
                    />
                  ))}
                  <path
                    className="journey-ribbon-hit"
                    d={polyline(segments.flatMap((segment) => [segment.from, segment.to]))}
                    fill="none"
                    stroke="transparent"
                    strokeWidth={HIT_STROKE}
                    strokeLinecap="butt"
                  />
                </a>
              )
            })}
          </g>

          <g className="journey-story-nodes">
            {story.nodes.map((node) => (
              <g
                key={node.id}
                className={`journey-node kind-${node.palette}${node.zero ? ' zero' : ''}${
                  node.stage ? ' stage' : ' outcome'
                }`}
                data-node={node.id}
                data-count={node.count}
              >
                <rect
                  className="journey-node-bar"
                  x={node.x}
                  y={node.y}
                  width={STORY_NODE_BAR}
                  height={node.height}
                />
                {!node.stage && (
                  <text
                    className={`journey-outcome-label${isSink(node.kind) ? ' sink' : ''}`}
                    x={node.x + STORY_NODE_BAR + 8}
                    y={node.y + node.height / 2 + 4}
                  >
                    {node.label} {node.count}
                  </text>
                )}
              </g>
            ))}
          </g>

          <g className="journey-story-labels">
            {story.nodes
              .filter((node) => node.stage)
              .map((node) => (
                <g key={node.id} className="journey-stage-header">
                  <text
                    className="journey-stage-name"
                    x={node.x + STORY_NODE_BAR / 2}
                    y={story.top - 24}
                    textAnchor="middle"
                  >
                    {node.label}
                  </text>
                  <text
                    className="journey-stage-count"
                    x={node.x + STORY_NODE_BAR / 2}
                    y={story.top - 8}
                    textAnchor="middle"
                  >
                    {node.count}
                  </text>
                </g>
              ))}
            <text
              className="journey-today-label"
              x={story.todayX + 4}
              y={story.top - 24}
              textAnchor="start"
            >
              {fmtLocalDay(story.endDay)}
            </text>
            <g className="journey-legend">
              <text
                className="journey-legend-title"
                x={story.labelX}
                y={story.top - 24}
              >
                Totals
              </text>
              {story.legend.map((row) => (
                <g
                  key={row.id}
                  className={`journey-legend-row kind-${row.palette}${row.zero ? ' zero' : ''}`}
                  data-outcome={row.id}
                  data-count={row.count}
                >
                  <rect
                    className="journey-legend-swatch"
                    x={story.labelX}
                    y={row.y}
                    width={8}
                    height={8}
                  />
                  <text className="journey-legend-label" x={story.labelX + 14} y={row.y + 8}>
                    {row.label}
                  </text>
                  <text
                    className="journey-legend-count"
                    x={story.width - 12}
                    y={row.y + 8}
                    textAnchor="end"
                  >
                    {row.count}
                  </text>
                </g>
              ))}
            </g>
          </g>

          <line
            className="journey-today-line"
            x1={story.todayX}
            y1={story.top}
            x2={story.todayX}
            y2={bottom}
          />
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
            <span className={`journey-detail-outcome kind-${legendToken(selected)}`}>
              {outcomeFact(selected)}
            </span>
          </div>
        )}
      </div>
    </div>
  )
}

function stageToken(ribbon: StoryRibbon): string {
  const last = ribbon.lastStageID
  if (last === 'applied') return 'applied'
  if (last === 'offer') return 'offer'
  if (last !== null) return 'interview'
  return 'none'
}

function legendToken(ribbon: StoryRibbon): string {
  switch (ribbon.outcome) {
    case 'accepted':
      return 'accepted'
    case 'turned_down':
      return 'turned_down'
    case 'rejected':
    case 'ghosted':
      return 'negative'
    case 'unrecorded':
      return 'none'
    case 'waiting':
      return stageToken(ribbon)
  }
}
