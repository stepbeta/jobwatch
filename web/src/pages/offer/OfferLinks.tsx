import { fmtDateTime } from '../../format'
import type { OfferDetail } from '../../types'
import { hostname } from './utils'

// Presentational section: provenance links and the split selection that moves
// some of them to a new offer. Split state and handlers stay in OfferPage.
export function OfferLinks({
  provenance,
  splitMode,
  splitIDs,
  toggleSplitID,
  splitTitle,
  setSplitTitle,
  splitLocation,
  setSplitLocation,
  splitting,
  splitSelected,
}: {
  provenance: OfferDetail['provenance']
  splitMode: boolean
  splitIDs: number[]
  toggleSplitID: (provID: number) => void
  splitTitle: string
  setSplitTitle: (title: string) => void
  splitLocation: string
  setSplitLocation: (location: string) => void
  splitting: boolean
  splitSelected: () => void
}) {
  return (
    <div className="offer-provenance-panel" id="links">
      <div className="section-head">
        <h2>Provenance</h2>
        <span className="muted">
          {provenance.length} link{provenance.length === 1 ? '' : 's'}
        </span>
      </div>
      <p className="muted small">
        Every link where this offer was seen. Open them side by side to decide whether they are really
        the same offer; otherwise split them into two offers.
      </p>
      {provenance.length === 0 ? (
        <p className="empty">No provenance rows.</p>
      ) : (
        <div className="provenance provenance-compact">
          {provenance.map((p) => (
            <div className={`prov-card${splitIDs.includes(p.id) ? ' prov-selected' : ''}`} key={p.id}>
              {splitMode && (
                <label className="prov-select">
                  <input
                    type="checkbox"
                    checked={splitIDs.includes(p.id)}
                    onChange={() => toggleSplitID(p.id)}
                  />
                  Move to a new offer
                </label>
              )}
              <div className="prov-head">
                <a href={p.url} target="_blank" rel="noreferrer">
                  {hostname(p.url)}
                </a>
              </div>
              <div className="muted small">
                {p.source_name ?? 'Manual import'}
                {p.external_uid ? ` · uid ${p.external_uid}` : ''}
              </div>
              <div className="small">
                first seen {fmtDateTime(p.first_seen_at)}
                <br />
                last seen {fmtDateTime(p.last_seen_at)}
              </div>
            </div>
          ))}
        </div>
      )}
      {splitMode && (
        <div className="split-bar">
          <div className="section-head">
            <h3>Split selected links</h3>
            <span className="muted small">
              {splitIDs.length} selected · at least one link must stay on this offer
            </span>
          </div>
          <div className="form-grid">
            <label>
              New offer title
              <input value={splitTitle} onChange={(e) => setSplitTitle(e.target.value)} />
            </label>
            <label>
              New offer location
              <input
                value={splitLocation}
                onChange={(e) => setSplitLocation(e.target.value)}
                placeholder="e.g. Lyon, France"
              />
            </label>
          </div>
          <p className="muted small">
            Events, notes and snapshots stay with this offer. Change the title or location if the new
            offer would otherwise have the same company, title and location.
          </p>
          <button
            type="button"
            className="primary"
            disabled={splitting || splitIDs.length === 0}
            onClick={() => splitSelected()}
          >
            {splitting ? 'Splitting…' : 'Create offer from selected links'}
          </button>
        </div>
      )}
    </div>
  )
}
