import { Link } from '../../components/Link'
import { ActionIcon } from '../../components/icons'
import { appLabel, fmtDateTime } from '../../format'
import type { OfferDetail } from '../../types'
import { hostname, sourceSummary } from './utils'

// Presentational section: provenance links, possible duplicate offers and the
// split selection, together in one collapsed panel. Dismissal, split state and
// merge handlers stay in OfferPage.
export function OfferLinks({
  provenance,
  duplicates,
  mergeLoading,
  openMerge,
  dismissDuplicate,
  dismissAllDuplicates,
  splitMode,
  splitIDs,
  toggleSplitID,
  splitTitle,
  setSplitTitle,
  splitLocation,
  setSplitLocation,
  splitting,
  splitSelected,
  collapsed,
}: {
  provenance: OfferDetail['provenance']
  duplicates: OfferDetail['possible_duplicates']
  mergeLoading: boolean
  openMerge: (preferredID?: number) => void
  dismissDuplicate: (candidateID: number) => void
  dismissAllDuplicates: (candidates: OfferDetail['possible_duplicates']) => void
  splitMode: boolean
  splitIDs: number[]
  toggleSplitID: (provID: number) => void
  splitTitle: string
  setSplitTitle: (title: string) => void
  splitLocation: string
  setSplitLocation: (location: string) => void
  splitting: boolean
  splitSelected: () => void
  collapsed: boolean
}) {
  return (
    <details className="panel links-duplicates span-12" id="links" open={collapsed ? undefined : true}>
      <summary>
        <span className="links-summary">
          <span className="links-summary-title">Links &amp; duplicates</span>
          <span className="muted links-summary-counts">
            {provenance.length} link{provenance.length === 1 ? '' : 's'}
            {duplicates.length > 0 && (
              <>
                {' · '}
                {duplicates.length} possible duplicate{duplicates.length === 1 ? '' : 's'}
              </>
            )}
          </span>
        </span>
      </summary>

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

      {duplicates.length > 0 && (
        <div className="duplicates" role="status">
          <div className="section-head">
            <h2>Possible duplicate offers</h2>
            <div className="actions">
              <span className="muted small">Merging is never automatic</span>
              <button
                type="button"
                className="icon-button"
                aria-label="Dismiss all duplicates"
                title="Dismiss all duplicates"
                onClick={() => dismissAllDuplicates(duplicates)}
              >
                <ActionIcon name="dismiss" />
              </button>
            </div>
          </div>
          <p className="muted small">
            Same company and normalized title, but a different offer. Review the sources and choose a
            target; the merge still asks for confirmation. Dismissing only hides the suggestion in this
            browser and changes neither offer.
          </p>
          {duplicates.map((candidate) => (
            <div className="merge-row" key={candidate.id}>
              <div>
                <strong>{candidate.title}</strong>{' '}
                <span className="muted small">
                  {candidate.location ?? 'No location'} · {appLabel(candidate.application_state)} · seen{' '}
                  {fmtDateTime(candidate.last_seen_at)}
                </span>
                <div className="muted small">{sourceSummary(candidate.sources)}</div>
              </div>
              <div className="actions">
                <Link
                  to={`/offers/${candidate.id}`}
                  className="icon-button"
                  ariaLabel={`Open ${candidate.title}`}
                  title={`Open ${candidate.title}`}
                >
                  <ActionIcon name="external" />
                </Link>
                <button
                  type="button"
                  className="icon-button"
                  aria-label={`Merge ${candidate.title}`}
                  title={`Merge ${candidate.title}`}
                  onClick={() => openMerge(candidate.id)}
                  disabled={mergeLoading}
                >
                  <ActionIcon name="merge" />
                </button>
                <button
                  type="button"
                  className="icon-button"
                  aria-label={`Dismiss ${candidate.title}`}
                  title={`Dismiss ${candidate.title}`}
                  onClick={() => dismissDuplicate(candidate.id)}
                >
                  <ActionIcon name="dismiss" />
                </button>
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
    </details>
  )
}
