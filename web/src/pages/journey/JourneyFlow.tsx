import { useMemo } from 'react'
import type { JourneyOffer } from '../../types'
import { buildJourneyGraph } from './graph'

// Edge strokes and arrowheads take the colour of the state they point to.
const ARROW_KINDS = [
  'none',
  'saved',
  'applied',
  'interview',
  'offer',
  'accepted',
  'turned_down',
  'negative',
] as const

// JourneyFlow draws the aggregated journey map. Every node is always
// present; unreached nodes are greyed and the map itself stays a fixed
// layout whose height follows the cohort's highest interview round.
export function JourneyFlow({
  offers,
  through,
}: {
  offers: JourneyOffer[]
  through?: Date
}) {
  const graph = useMemo(() => buildJourneyGraph(offers, through), [offers, through])
  const labels = useMemo(
    () => new Map(graph.nodes.map((node) => [node.id, node.label])),
    [graph.nodes],
  )

  return (
    <div className="journey-map">
      <p className="muted journey-map-summary">{graph.summary}</p>
      <div className="journey-map-scroll">
        <svg
          className="journey-map-svg"
          role="group"
          aria-label="Application flow map"
          viewBox={`0 0 ${graph.width} ${graph.height}`}
        >
          <defs>
            {ARROW_KINDS.map((kind) => (
              <marker
                key={kind}
                id={`journey-arrow-${kind}`}
                viewBox="0 0 10 10"
                refX="9"
                refY="5"
                markerWidth="4"
                markerHeight="4"
                orient="auto"
              >
                <path d="M 0 0 L 10 5 L 0 10 z" className={`journey-arrow kind-${kind}`} />
              </marker>
            ))}
          </defs>
          {graph.edges.map((edge) => (
            <line
              key={edge.id}
              className={`journey-edge kind-${edge.toKind}`}
              data-from={edge.from}
              data-to={edge.to}
              data-count={edge.count}
              x1={edge.x1}
              y1={edge.y1}
              x2={edge.x2}
              y2={edge.y2}
              strokeWidth={edge.width}
              markerEnd={`url(#journey-arrow-${edge.toKind})`}
              aria-hidden="true"
            >
              <title>
                {labels.get(edge.from)} to {labels.get(edge.to)}: {edge.count}{' '}
                {edge.count === 1 ? 'hop' : 'hops'}
              </title>
            </line>
          ))}
          {graph.nodes.map((node) => (
            <g
              key={node.id}
              className={`journey-node kind-${node.kind}${node.reached ? '' : ' unreached'}`}
              data-node={node.id}
              role="img"
              aria-label={`${node.label}: ${node.count} ${
                node.count === 1 ? 'application' : 'applications'
              } reached`}
            >
              <circle cx={node.x} cy={node.y} r={node.radius} />
              <text
                className="journey-node-count"
                x={node.x}
                y={node.y + 4}
                textAnchor="middle"
              >
                {node.count}
              </text>
              <text
                className="journey-node-label"
                x={node.x}
                y={node.y + node.radius + 14}
                textAnchor="middle"
              >
                {node.label}
              </text>
            </g>
          ))}
        </svg>
      </div>
    </div>
  )
}
