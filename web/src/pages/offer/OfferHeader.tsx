import type { FormEvent } from 'react'
import { Link } from '../../components/Link'
import { RemoteBadge, ScoreBadge } from '../../components/ScoreBadge'
import { StalenessBadge } from '../../components/StalenessBadge'
import { APP_STATES, OFFER_STATES, appLabel, fmtDateTime, remoteLabel } from '../../format'
import type { ApplicationState, OfferDetail, OfferState } from '../../types'
import { sourceSummary } from './utils'

// Presentational section: the offer identity, the state form, the secondary
// header actions and the possible-duplicate prompt. Form state and handlers
// stay in OfferPage.
export function OfferHeader({
  offer,
  snapshotCount,
  possibleDuplicates,
  appState,
  setAppState,
  offerState,
  setOfferState,
  location,
  setLocation,
  saving,
  saveStates,
  setHidden,
  openMerge,
  mergeLoading,
  canSplit,
  splitMode,
  startSplit,
  cancelSplit,
}: {
  offer: OfferDetail['offer']
  snapshotCount: number
  possibleDuplicates: OfferDetail['possible_duplicates']
  appState: ApplicationState
  setAppState: (state: ApplicationState) => void
  offerState: OfferState
  setOfferState: (state: OfferState) => void
  location: string
  setLocation: (location: string) => void
  saving: boolean
  saveStates: (e: FormEvent) => void
  setHidden: (hidden: boolean) => void
  openMerge: (preferredID?: number) => void
  mergeLoading: boolean
  canSplit: boolean
  splitMode: boolean
  startSplit: () => void
  cancelSplit: () => void
}) {
  return (
    <div className="offer-identity">
      <div className="offer-title-row">
        <h1>{offer.title || 'Untitled offer'}</h1>
        <div className="badges">
          <ScoreBadge
            label="Title"
            value={offer.title_affinity}
            reasons={offer.match_reasons}
            kind="title"
          />
          <ScoreBadge
            label="Location"
            value={offer.location_affinity}
            reasons={offer.match_reasons}
            kind="location"
          />
          <RemoteBadge
            policy={offer.remote_policy}
            accepted={offer.remote_policy_accepted}
          />
          <StalenessBadge
            staleness={offer.staleness}
            state={offer.application_state}
          />
        </div>
      </div>
      <div className="muted offer-meta">
        {offer.location ?? 'No location'} · {remoteLabel(offer.remote_policy)} · first seen{' '}
        {fmtDateTime(offer.first_seen_at)} · {snapshotCount} description{' '}
        version{snapshotCount === 1 ? '' : 's'}
        {offer.hidden_at && (
          <> · <span className="hidden-flag">Hidden since {fmtDateTime(offer.hidden_at)}</span></>
        )}
      </div>
      <form className="state-controls" onSubmit={(e) => saveStates(e)}>
        <label>
          Application
          <select value={appState} onChange={(e) => setAppState(e.target.value as ApplicationState)}>
            {APP_STATES.map((s) => (
              <option key={s} value={s}>
                {appLabel(s)}
              </option>
            ))}
          </select>
        </label>
        <label>
          Offer
          <select value={offerState} onChange={(e) => setOfferState(e.target.value as OfferState)}>
            {OFFER_STATES.map((s) => (
              <option key={s} value={s}>
                {s}
              </option>
            ))}
          </select>
        </label>
        <label>
          Location
          <input
            value={location}
            onChange={(e) => setLocation(e.target.value)}
            placeholder="correct the location"
          />
        </label>
        <button type="submit" className="primary" disabled={saving}>
          {saving ? 'Saving…' : 'Save'}
        </button>
      </form>
      <div className="actions">
        {offer.hidden_at ? (
          <button type="button" onClick={() => setHidden(false)}>
            Unhide offer
          </button>
        ) : (
          <button type="button" onClick={() => setHidden(true)}>
            Hide offer
          </button>
        )}
        <button type="button" onClick={() => openMerge()} disabled={mergeLoading}>
          Merge into another offer…
        </button>
        {canSplit &&
          (splitMode ? (
            <button type="button" onClick={cancelSplit}>
              Cancel split
            </button>
          ) : (
            <button type="button" onClick={startSplit}>
              Split offer…
            </button>
          ))}
      </div>
      {possibleDuplicates.length > 0 && (
        <div className="panel merge-prompt" role="status">
          <div className="section-head">
            <h2>Possible duplicate offers</h2>
            <span className="muted small">Merging is never automatic</span>
          </div>
          <p className="muted small">
            Same company and normalized title, but a different offer. Review the sources and choose a
            target; the merge still asks for confirmation.
          </p>
          {possibleDuplicates.map((candidate) => (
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
                <Link to={`/offers/${candidate.id}`}>Open</Link>
                <button
                  type="button"
                  onClick={() => openMerge(candidate.id)}
                  disabled={mergeLoading}
                >
                  Merge…
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
