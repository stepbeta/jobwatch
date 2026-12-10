# Design

## Context

See `proposal.md` for motivation and the spec delta for the required behavior.

Current building blocks this design relies on:

- `events` already stores `interview` rows with an arbitrary `occurred_at`;
  future dates are accepted and used as appointments.
- `db.InsertEventWithTransition` (`internal/db/activity.go`) reads the current
  application state, calls `model.NextApplicationState`, inserts the event and,
  when the state changes, calls `recordStateChange` with `e.OccurredAt` as the
  effective time. `recordStateChange` also writes `job_offers.state_changed_at`.
- `db.QueryOffers` (`internal/db/offers_query.go`) already computes
  `MAX(e.occurred_at)` per offer with a correlated subquery and scans it as a
  leading column before the offer columns.
- `OfferTable` is shared by the offers list, the company page and the dashboard
  Saved section. The dashboard Applications table has its own markup in
  `web/src/pages/Dashboard.tsx`.

## Goals / Non-Goals

**Goals:**

- One transition rule change, one effective-time guard, one derived count and
  date list.
- Keep `events` as the single source of truth; no new table or column.
- Keep the count and the transition consistent with each other and with the
  state pill.

**Non-Goals:**

- No first-class interview entity, calendar page, duration, meeting link,
  status (`scheduled`/`cancelled`), reminders or ICS export.
- No badge in the offer detail header; the timeline already lists interviews.
- No backfill and no change to existing event edit/delete behavior.
- No new endpoint: the count rides on the existing offer list payload.

## Decisions

### Interview transition in `NextApplicationState`

Add an `EventInterview` branch:

| Current state | Next state |
|---|---|
| `none`, `saved`, `applied`, `negative` | `interview` |
| `interview`, `offer`, `accepted`, `turned_down` | unchanged |

Rationale: `negative -> interview` supports the case where a rejection is
reversed by a hiring manager, and matches the existing `negative -> applied`
ability of `cv_sent`. `offer`, `accepted` and `turned_down` are later funnel
stages, so a late interview event must not downgrade them.

The existing machinery already handles `saved_at` (cleared whenever the next
state is not `saved`), the state-history row and the event link.

Alternative considered: trigger only on the *first* interview event. Rejected
because "first" is not a property of the event row; the current-state check is
self-limiting (only `none`/`saved`/`applied`/`negative` advance), so a second
event on an `interview` offer is already a no-op.

### Effective time: clamp future events to the recording time

In `InsertEventWithTransition`, compute:

```go
effective := e.OccurredAt
if effective.After(now) {
    effective = now
}
```

and pass `effective` to `recordStateChange`. The event keeps its original
`occurred_at`.

Rationale:

- `state_changed_at` and `state_changes.occurred_at` must never be in the
  future, or the State history panel shows a transition that has not happened.
- Backdated interviews keep their real date, which is the point of the change.
- The interview staleness rule uses the activity clock. Its anchor is
  `MAX(occurred_at)`, so a future appointment already parks the age at `ok`
  until the date passes (`model.ComputeStaleness` returns `ok` when the anchor
  is after `now`). Clamping the entry time does not resurrect stale warnings.

Alternatives considered:

- Always use `now`: loses honest dates for backdated interviews.
- Leave the effective time in the future: keeps a future history row and an
  inconsistent "state now, transition next week" pair.
- Skip the transition on future events: contradicts the user's booking flow,
  where scheduling an interview means the offer is in the interview stage.

The clamp is applied to every event-driven transition, not only interviews: it
is a simple invariant and cannot change past or normal same-day events.

### Interview count and dates in the offer list

Extend the `QueryOffers` select list with one correlated aggregate:

```sql
COALESCE((SELECT GROUP_CONCAT(e.occurred_at, '|') FROM events e
          WHERE e.offer_id = o.id AND e.type = 'interview'), '')
```

The scan splits the string, parses each RFC3339 timestamp, sorts ascending and
sets `OfferListItem.InterviewDates []time.Time`; `InterviewCount` is the slice
length. `listScanner` scans the dates string instead of a separate count
column. `offerJSON` exposes `interview_count` (always present on list payloads)
and `interview_dates` (omitted when empty).

Alternatives considered:

- A second batched query over the page IDs: deterministic ordering, but an
  extra round trip and an IN-list size limit; sorting the aggregate in Go is
  simpler.
- Separate `GET /api/offers/:id/interviews` per row: N+1 requests.
- Denormalized counter and dates on `job_offers`: needs triggers or
  bookkeeping and can drift from `events`.

Cost: one correlated aggregate per row. Pages are 20 rows (offers, dashboard)
up to 200 (refresh scope); the `events (offer_id, occurred_at)` index bounds
the lookup to one offer's rows. Sorting the handful of values per offer in Go
removes any dependence on SQLite's `GROUP_CONCAT` order.

### Badge component and render rule

Add a small `InterviewCountBadge` component with the guard inside it:

```tsx
if (state !== 'interview' || count === 0) return null
```

It renders the count as tally bars (`'I'.repeat(count)`) in the app's monospace
stack, with an `aria-label` naming the number and a `title` listing the dates
oldest first. The bars are `aria-hidden` so screen readers get the label, not a
sequence of capital I's. The tooltip falls back to the count label when dates
are missing. Placing the guard in the component keeps `OfferTable` and the
Dashboard table from duplicating the rule.

Render it in the Application cell after `StatePill`, before `StalenessBadge`,
in both `web/src/components/OfferTable.tsx` and
`web/src/pages/Dashboard.tsx`.

Alternatives considered:

- A bold digit or an ordinal: more compact and exact, but the user prefers the
  visual length of the process; tally bars make a single interview stand out
  among twos and show progress at a glance.
- A separate interview entity or calendar: explicitly out of scope; the count
  and dates derive from existing `events`.

The badge uses its own `.interview-count` class, so the local `font-family`
change never touches the rest of the app's `system-ui` rendering.

## Risks / Trade-offs

- **Counts events, not rounds** -> a loop logged as three events shows 3.
  Accepted: the event description carries the label; no round entity is
  introduced.
- **A backdated interview reopens a negative offer even when a later rejection
  exists** -> same current-state precedent as `cv_sent`; the state is manually
  correctable. Documented in the spec scenarios.
- **Deleting a scheduled interview leaves the state at `interview`** ->
  existing "event edits and deletions do not recompute state" rule; the user
  corrects the state manually. No new recomputation.
- **Future event with a clamped entry time** -> `state_changed_at` is `now`
  while `last_event_at` is in the future. The activity clock already treats a
  future anchor as `ok`, so no negative or stale age is reported.
- **Tally bars grow with the count** -> ten interviews render ten bars and a
  wide badge. Accepted: the user chose the visual length of the process; the
  exact count remains countable and the tooltip carries the dates. No cap is
  applied.
- **`GROUP_CONCAT` order is unspecified** -> the parsed timestamps are sorted
  in Go, so the tooltip is always chronological.
- **Bars could be announced as a sequence of letter I's** -> the bars are
  `aria-hidden` and the badge carries an `aria-label` with the count.
- **One more correlated aggregate per list row** -> bounded by the existing
  index and small page sizes; no N+1 HTTP requests.
- **Merge moves events, so the count and dates follow automatically** -> no
  extra work. A split leaves events with the original offer, matching existing
  behavior.

## Migration Plan

No schema migration. Deploying the binary changes only the behavior of future
event creation and the shape of the offers response.

- Rollback is a code revert. States written by the new transition are ordinary
  application states the previous binary reads without issue.
- Existing offers are not backfilled, so no stored row changes until the user
  creates an event or edits a state.
- Take the usual `jobwatch backup` before the first open after deploying if the
  database is shared with a running instance; the change itself does not rewrite
  the file.

## Open Questions

None.
