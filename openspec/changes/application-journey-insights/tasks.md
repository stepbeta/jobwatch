# Tasks

## 1. Journey projection in the database layer

- [x] 1.1 Add a row loader that returns, for a cohort, each offer's identity plus its events and `state_changes` rows grouped by offer; select only complete offers with application evidence (`state_changes.to_state` in the applied-or-later set, or an event of type `cv_sent`/`interview`/`offer`/`rejected`/`ghosted`), and verify with table-driven tests that saved-only, none-only and incomplete offers are excluded and hidden ones are kept
- [x] 1.2 Implement `journey(offer)` as a pure function: merge rows by `(occurred_at, id)`, map rows to milestones (stages from history, rounds from `interview` events, `cv_sent`/`rejected`/`ghosted`/`offer` events included, contact events ignored), collapse repeated adjacent stages, and prefix `Inbound` for contact-first offers without an `applied` milestone; verify with table-driven tests over hand-built sequences, including backdated ordering, two rounds, reopening continuing the round count and a manual interview without events being round 1
- [x] 1.3 Verify `go build ./... && go vet ./... && go test ./internal/db` passes, and add a test asserting the projection writes nothing (no row counts change across a read)

## 2. Journey endpoint

- [x] 2.1 Add `GET /api/stats/journey` returning `{cohort, offers:[{id,title,company,milestones:[{at,kind,round?,cause?}]}]}` with `from`/`to` parsing (`YYYY-MM-DD`, `to` defaults to now, `from` unset means no cohort filter), rejecting malformed dates and `from > to` with `400 validation_failed`, and verify with handler tests for the empty cohort, an invalid `from`, an inverted range and a range that excludes an application
- [x] 2.2 Verify that a scheduled round dated after `to` is absent from the response, with a handler test using a future-dated `interview` event
- [x] 2.3 Document the endpoint in `docs/API.md` (method, params, response shape, error codes) and add the session entry to `CHANGELOG.md`, verifying the documented shapes match the handler tests

## 3. Route, navigation entry and client plumbing

- [x] 3.1 Add the `journey` route (`#/journey`), the `Your journey` sidebar entry between Interview prep and Settings, the `Section` mapping, the document title, the API client method and the TypeScript types; verify with `router.test.ts`, `title.test.ts` and `Shell.test.tsx` additions
- [x] 3.2 Render the page shell with the range control, the explanatory note shown only when a start date is set, the view tablist and URL persistence of `view`, `from` and `to`; verify with component tests for the note visibility, the All option clearing `from`, and a deep link to `?view=counts`
- [x] 3.3 Add the empty state for a cohort with no applications and verify it renders without a graph or bars

## 4. Flow map

- [x] 4.1 Implement the fixed-layout SVG map: node coordinates derived from the range's round count, every state node always present, `Interview 1..N` per reached round, `Negative` sink, `Offer`/`Accepted`/`Turned down` on the right and the smaller dashed `Inbound` node only when the cohort has an inbound offer
- [x] 4.2 Implement hop aggregation and edge rendering with width from hop count, including bypass edges (for example `None` to `Applied`) and no edge for an unseen transition; verify with component tests over a fixture cohort that assert the drawn edges and the greyed set
- [x] 4.3 Verify accessibility: each node exposes its label and reaching count as text, and the map has a textual summary; test with the component test library

## 5. Counts view

- [x] 5.1 Implement the bar view: one bar per state and round node in the current set, no `None` bar, shared scale, greyed until the stage first holds an offer, caption reporting started applications
- [x] 5.2 Verify with component tests that a rejection moves one offer between bars, that the caption counts started applications and that the empty cursor shows empty bars

## 6. Playback

- [x] 6.1 Implement the shared clock (day steps, 1 s per day at 1×, 1×/2×/4×, play/pause/replay/scrub, stops at `to`, no autoplay, reduced-motion safe) driving both views from the same day
- [x] 6.2 Verify with fake-timer component tests that Play resets to the first day, that the final step equals the static picture, that switching views keeps the day and that a range change stops playback

## 7. Sidebar icons

- [x] 7.1 Add one decorative inline SVG per sidebar entry in `icons.tsx` (`aria-hidden`, `currentColor`), render it beside each label with the count badge after the label, and adjust the sidebar CSS so the collapsed row layout still fits
- [x] 7.2 Verify with `Shell.test.tsx` that every entry shows an icon, that the accessible name is the label alone and that `Your journey` sits between Interview prep and Settings

## 8. Integration check

- [x] 8.1 Run the full gate (`go build ./...`, `go vet ./...`, `go test ./...`, frontend tests and build) and open `#/journey` against the local database to confirm the map matches the recorded applications
- [x] 8.2 Update `docs/ARCHITECTURE.md` (projection and page), `docs/DATA-MODEL.md` (milestones are derived, no schema change), `README.md` if commands changed and `docs/MILESTONES.md` status; verify no doc still describes the page as absent

## 9. Journey view corrections

- [x] 9.1 Fix the projection's ordering: the entrance is the origin state of the journey's first transition (any of the eight states, `None` when no state change exists), and a stage transition is accepted only when its starting state equals the journey's current stage, otherwise it is skipped; verify with table cases for the two real inverted shapes (saved at 14:57, `cv_sent` backdated to 14:35), a first transition starting at `negative`, and every existing journey test still passing (`go test ./internal/db -run Journey`)
- [x] 9.2 Give every state its own colour through per-state CSS custom properties in both themes (`none` slate, `saved` violet, `applied` blue, `interview` amber for all rounds, `offer` teal, `accepted` green, `turned_down` stone, `negative` red; `Inbound` keeps the muted dashed style) and consume them in graph nodes, edge strokes and bar fills; verify with a stylesheet test that no two state kinds share a colour and a `JourneyFlow`/`JourneyCounts` test that maps each kind to its own property
- [x] 9.3 Scale every bar against the cohort size of the range instead of the largest bar at the cursor; verify a test where a 23-application cohort with 12 negative bars the `Negative` fill at roughly 52% and playback leaves the other bars' widths unchanged
- [x] 9.4 Rebuild and compare both views with the local database: the ending counts must read `Saved 0`, `Applied 6`, `Interview 1 5`, `Negative 12` for the 23-application cohort, and `Interview 2` must be present and greyed with a cursor before the scheduled rounds; verify by running `serve` and checking the numbers against a read-only SQL count
- [x] 9.5 Add the session entry to `CHANGELOG.md` describing the ordering fix, the per-state colours and the fixed bar scale; verify the entry names no behaviour the specs do not state

## Workflow follow-up

- Replace the matching `docs/SPEC.md` sections with pointers once the change is archived, and archive the change after review.
