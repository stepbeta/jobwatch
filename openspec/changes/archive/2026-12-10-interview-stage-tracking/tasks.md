# Tasks

## 1. Interview transition and effective time

- [x] 1.1 Add the `interview` branch to `model.NextApplicationState`: `none`, `saved`, `applied` and `negative` become `interview`; `interview`, `offer`, `accepted` and `turned_down` stay unchanged. Extend `internal/model/application_state_transition_test.go` with a table case for every source state and verify `go test ./internal/model` passes.
- [x] 1.2 Clamp the event-transition effective time in `db.InsertEventWithTransition` to `min(occurred_at, now)` while keeping the event's own `occurred_at`. Add tests in `internal/db/state_history_write_test.go` for a past, present and future `interview` event asserting `job_offers.state_changed_at`, `state_changes.occurred_at` and the stored event time; verify `go test ./internal/db` passes.
- [x] 1.3 Update the transition text in `docs/DATA-MODEL.md` (`state_changes` and the application-state section), `docs/ARCHITECTURE.md` (event transition paragraph) and `docs/USAGE.md` (application lifecycle), and the event-transition rules in `docs/API.md`. Verify the sections read consistently with the new table and that no doc still says only `cv_sent`, `rejected` and `ghosted` change the state.

## 2. Interview count in the offer list

- [x] 2.1 Add `InterviewCount int` to `db.OfferListItem`, the correlated `COUNT(*) … type = 'interview'` subquery in `db.QueryOffers`, and the matching leading column in `listScanner`. Add a test (in `internal/db/api_queries_test.go` or `queries_scan_test.go`) covering 0, 1 and 2 interview events, a future-dated event being counted, and non-interview events being excluded; verify `go test ./internal/db` passes. (Superseded by 5.1: `InterviewCount` is now derived from the grouped interview dates.)
- [x] 2.2 Expose `interview_count` in `offerJSON` from `internal/api/dto.go`, and assert it in `internal/api/offers_test.go` for an offer with and without interview events. Document the field in the offer payload section of `docs/API.md`; verify the documented JSON matches the test response. (Superseded by 5.2: list payloads also carry `interview_dates`.)

## 3. Badge in the application listings

- [x] 3.1 Add `interview_count` to the `Offer` type in `web/src/types.ts` and create `web/src/components/InterviewCountBadge.tsx`: it renders the existing `EventIcon type="interview"` plus the count, returns `null` unless the application state is `interview` and the count is positive, and carries an accessible label and `title`. Add `InterviewCountBadge.test.tsx` covering the render and both hidden cases; verify `npm test -- --run` passes.
- [x] 3.2 Render the badge in the Application cell of `web/src/components/OfferTable.tsx` and the dashboard Applications table in `web/src/pages/Dashboard.tsx`. Extend the existing component tests for the offers table and dashboard to assert the badge appears for an interviewing offer and is absent in another state; verify `npm test -- --run` and `npm run build` pass.
- [x] 3.3 Write the `CHANGELOG.md` session entry (Added/Changed bullets for the transition, the clamp, `interview_count` and the badge) and the `docs/MILESTONES.md` section describing the delivered behavior and deviations. Verify the entries name the affected docs and that the known-gaps table gains no stale gap.

## 4. Integration verification

- [x] 4.1 Run `go build ./...`, `go vet ./...`, `go test ./...`, `npm test -- --run` and `npm run build`; verify every command exits clean.
- [x] 4.2 Smoke the flow in the running app: create a future-dated `interview` event on an `applied` offer, then verify the state becomes `interview`, the badge shows on the dashboard and offers table, the State history entry is dated today, and the timeline keeps the future date. Also create a backdated second interview and verify its history entry is dated in the past.

## 5. Tally bars and interview dates

- [x] 5.1 Replace the count-only subquery in `db.QueryOffers` with a `GROUP_CONCAT` of `interview` event timestamps, parse and sort them in Go, set `OfferListItem.InterviewDates`, and derive `InterviewCount` from the slice length. Update `TestQueryOffersInterviewCount` to assert both the count and the chronological dates, including a future-dated event and non-interview events being excluded; verify `go test ./internal/db` passes.
- [x] 5.2 Add `interview_dates` to `offerJSON` and assert it in `internal/api/offers_test.go` (present and chronological on list payloads, omitted on the detail payload). Update the offer payload section of `docs/API.md`; verify the documented JSON matches the test response.
- [x] 5.3 Render the badge as tally bars (`'I'.repeat(count)`) in the app's monospace stack, keep the count-based `aria-label`, and build the `title` from `interview_dates` oldest first. Pass `dates` from `OfferTable` and `Dashboard`, add `interview_dates` to the `Offer` type, and update the component and page tests from `2` to `II` and from the old title to the dates; verify `npm test -- --run` and `npm run build` pass.
- [x] 5.4 Update the `CHANGELOG.md` interview-stage entry (tally bars, `interview_dates`, tooltip) and the `docs/MILESTONES.md` delivered-behavior and deviations rows. Verify the entries match the implemented behavior and that no doc still describes an icon plus a bare digit.
- [x] 5.5 Run `go build ./...`, `go vet ./...`, `go test ./...`, `npm test -- --run` and `npm run build`; verify every command exits clean, then smoke the hover tooltip in the running app.

## Workflow follow-up

- Archive the change after all task groups are reviewed and the project's definition of done is met.
- At archive, merge the `application-lifecycle` delta into the main capability spec; `docs/SPEC.md` already points to that capability.
