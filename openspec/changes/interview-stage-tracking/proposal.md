# Proposal

## Why

Interview events are already the app's scheduling primitive — they accept any
`occurred_at`, including future dates, and the dashboard shows them as "in 3
days". But recording one does not advance the application stage, so the user
must keep the state in sync by hand, and the application state pill gives no hint
of which interview an offer is at. The bottleneck is that an `interview` event
is the only evidence the app has of interview progress, and it currently changes
nothing.

## What Changes

- Creating an `interview` event SHALL set the application state to `interview`
  when the current state is `none`, `saved`, `applied` or `negative`, and SHALL
  leave `interview`, `offer`, `accepted` and `turned_down` unchanged. Leaving
  `saved` clears `saved_at`, as every other transition already does.
- Event-driven state transitions SHALL never take effect in the future. The
  effective time becomes `min(event.occurred_at, recorded_at)`: a backdated
  interview keeps its date, while an interview scheduled ahead takes effect when
  it is recorded. This removes the current possibility of a future-dated
  `state_changes` row.
- Existing offers SHALL NOT be backfilled. An offer that already has interview
  events but a different state keeps that state until the user changes it.
- `GET /api/offers` responses SHALL include `interview_count` and
  `interview_dates`, the number and chronological occurrence dates of the
  offer's `interview` events, including future-dated ones.
- The offers table, the company offers table and the dashboard Applications
  table SHALL show the count as tally bars (`I`, `II`, `III`, …) next to the
  application state pill only while the state is `interview`, with the dates in
  the badge tooltip. The badge is absent in every other state.
- Event edits and deletions SHALL keep their existing behavior: changing an
  event's type to `interview` does not advance the state, and deleting an
  interview event does not move the state back. Manual state editing remains
  free-form.

No schema migration and no new table: the count is derived from the existing
`events` rows.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `application-lifecycle`: event-driven transitions gain `interview` (including
  reopening `negative`); the applications listings gain the interview-count
  badge; the effective-time rule for event transitions becomes "never in the
  future".

## Impact

- `internal/model/application_state.go`: `NextApplicationState` interview branch.
- `internal/db/activity.go`: clamp the recorded state-change time to the event
  occurrence or the recording time, whichever is earlier.
- `internal/db/offers_query.go`: the interview count and dates in
  `OfferListItem` and the list query.
- `internal/api/dto.go`: `interview_count` and `interview_dates` in
  `offerJSON`.
- `web/src/types.ts`, `web/src/components/OfferTable.tsx`,
  `web/src/pages/Dashboard.tsx`, a small interview-count badge component.
- Tests: transition table, effective-time clamp, count query, API payload,
  badge render.
- Docs: `docs/API.md`, `CHANGELOG.md`, and the matching `application-lifecycle`
  spec delta.
- No migration, no new dependency, no change to the event vocabulary.
