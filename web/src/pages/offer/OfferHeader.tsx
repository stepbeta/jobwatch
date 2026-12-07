import type { FormEvent } from 'react'
import { ActionIcon } from '../../components/icons'
import { RemoteBadge, ScoreBadge } from '../../components/ScoreBadge'
import { StalenessBadge } from '../../components/StalenessBadge'
import { APP_STATES, OFFER_STATES, appLabel, fmtDateTime, remoteLabel } from '../../format'
import type { ApplicationState, OfferDetail, OfferState } from '../../types'

// Presentational section: the offer identity, the state form and the secondary
// header actions. Form state and handlers stay in OfferPage.
export function OfferHeader({
  offer,
  snapshotCount,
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
          <button
            type="button"
            className="icon-button"
            aria-label="Unhide offer"
            title="Unhide offer"
            onClick={() => setHidden(false)}
          >
            <ActionIcon name="show" />
          </button>
        ) : (
          <button
            type="button"
            className="icon-button"
            aria-label="Hide offer"
            title="Hide offer"
            onClick={() => setHidden(true)}
          >
            <ActionIcon name="hide" />
          </button>
        )}
        <button
          type="button"
          className="icon-button"
          aria-label="Merge into another offer…"
          title="Merge into another offer…"
          onClick={() => openMerge()}
          disabled={mergeLoading}
        >
          <ActionIcon name="merge" />
        </button>
        {canSplit &&
          (splitMode ? (
            <button
              type="button"
              className="icon-button"
              aria-label="Cancel split"
              title="Cancel split"
              onClick={cancelSplit}
            >
              <ActionIcon name="dismiss" />
            </button>
          ) : (
            <button
              type="button"
              className="icon-button"
              aria-label="Split offer…"
              title="Split offer…"
              onClick={startSplit}
            >
              <ActionIcon name="split" />
            </button>
          ))}
      </div>
    </div>
  )
}
