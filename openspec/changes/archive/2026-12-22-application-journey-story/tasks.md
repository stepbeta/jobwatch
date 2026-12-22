# Tasks

## 1. Story projection

- [x] 1.1 Add `web/src/pages/journey/story.ts` with the per-application derivation: first `applied` date, inbound entrance, ordered rounds, terminal outcome (`accepted`, `turned_down`, `waiting`, or a sink from the terminal negative `cause`), last stage reached, and silent days against the range end; verify with table-driven unit tests covering a rejected application, a ghosted one, a migration/manual negative, a waiting application, an accepted and a turned-down one, and an inbound application
- [x] 1.2 Add the column and band model (`Applied`, `Interview 1..N`, `Offer`, and the outcome bands) with a count per band, zero-count tail bands, and the global ribbon order (outcome group, first stop, id); verify with a unit test asserting the local picture (19 applied, 9 first rounds, 4 second rounds, 0 offer, 12 rejected, 2 ghosted, 3 unrecorded, 6 waiting) and that every zero tail band is present with count 0
- [x] 1.3 Add the fixed slot and coordinate computation plus the reveal helper that returns a ribbon's stops up to the cursor; verify that coordinates are independent of the cursor, that two ribbons never swap vertical order, and that the waiting tail is disclosed with the last dated stop while a future sink segment is not

## 2. Story rendering

- [x] 2.1 Render the SVG figure: spine gates with their labels and counts, the zero `Offer`/`Accepted`/`Turned down` lanes, the today line labelled with the range end, and the outcome bands with their labels; verify with a component test that every band prints its count with nothing focused and that the zero tail is present and greyed
- [x] 2.2 Render one stroked ribbon per application with the palette class of the stage it enters, a 12px transparent hit stroke, and the dashed inbound inlet only when the cohort has an inbound application; verify with a component test that 23 applications produce 23 ribbon links, that the inlet is absent without inbound, and that each stage and sink class consumes its `--journey-*` variable
- [x] 2.3 Add hover and keyboard focus: highlight one ribbon, dim the rest, fill the detail panel (company, title, applied or inbound date, each round date, outcome date or silent days), restore on leave/blur, and open `#/offers/:id` on activation; verify with a component test for hover, focus, blur and link activation, and that the detail is announced through a polite live region while a visually hidden summary lists the cohort and band counts

## 3. Page integration

- [x] 3.1 Rewrite `JourneyPage.tsx` to render the story as its only view: drop the Flow/Counts tablist, the `view` state and the `enumParam` import, keep the range control with `All`, the explanatory note, the cohort count, the empty state and the clock, and persist only `from`/`to` in the URL; verify with updated `JourneyPage.test.tsx` tests for the note, the URL without `view`, a stale `view` parameter being ignored, and the empty state without an SVG

## 4. Playback reveal

- [x] 4.1 Wire the existing day cursor to the reveal: draw each ribbon's prefix up to the cursor, keep the static picture as the finished picture, add the progress line only before the range end, keep band counts fixed, and leave a day with no milestones unchanged and unskipped; verify with updated `JourneyPage.playback.test.tsx` tests for replay from the finished picture, an empty day, the final step matching the static SVG, and a range change resetting to the new finished picture

## 5. Remove the abandoned views

- [x] 5.1 Delete `JourneyFlow.tsx`, `JourneyFlow.test.tsx`, `JourneyCounts.tsx`, `JourneyCounts.test.tsx`, `graph.ts` and `counts.ts`; verify no remaining import or reference to them
- [x] 5.2 Prune the map and bar rules from `styles.css` (`.journey-map*`, `.journey-edge`, `.journey-arrow`, `.journey-node*`, `.journey-counts*`, `.journey-bar*`, `.journey-view-tabs`) and add the story rules; verify the page still renders and `npm run build` passes
- [x] 5.3 Rewrite `journeyColors.test.ts` for the story: one distinct `--journey-*` value per state in both themes, the story classes consuming the applied/interview/offer/accepted/turned_down/negative/none variables, and Inbound still outside the palette; verify `npm test` passes

## 6. Documentation

- [x] 6.1 Update `docs/ARCHITECTURE.md`: replace the `pages/JourneyPage.tsx` and `pages/journey/` rows and the journey page paragraph with the story view, `story.ts`, `JourneyStory.tsx`, the fixed layout and the clip reveal; verify no sentence still describes the flow map, node ladder or stage bars
- [x] 6.2 Update `docs/MILESTONES.md`: mark the `application-journey-insights` section as superseded before archive, add the story milestone with its done criteria, and refresh the known-gaps rows that name the map and the counts (including the journey coverage row's change name); verify the table and the milestone sections agree with the shipped view
- [x] 6.3 Update `CHANGELOG.md`: add an Unreleased entry for `application-journey-story` (Added/Changed/Removed) and mark the earlier journey entry's Flow and Counts bullets as superseded so the unreleased section never presents two views; verify the entry names the removed views and the story
- [x] 6.4 Update the README feature line for **Your journey** to describe the story view; verify it no longer mentions a flow map or current-stage counts

## 7. Final verification

- [x] 7.1 Run `go build ./...`, `go vet ./...`, `go test ./...`, `npm test`, `npm run build` and `openspec validate application-journey-story --strict`; verify all pass and the story renders against a copy of the local database with the reference counts

## 8. Sorted bands and local deaths

- [x] 8.1 Order every column by outcome group, then the deepest stage reached, then first stop and id, so a group's survivors sit above its deaths and never cross one
- [x] 8.2 End a death on a short nub in its sink's colour with a cap at the last stage it reached, and keep the sink bands as totals, so no ribbon travels across the chart

## 9. Node-and-link story

- [x] 9.1 Draw the outcomes in the column after the stage they stopped at, with each stage node on top, so no ribbon travels across the chart
- [x] 9.2 Stack each node's links by the node they enter and leave, so every bundle is contiguous and no link crosses another
- [x] 9.3 Stroke a link with the stage it leaves (the sink colour for a death), so only the applied colour starts at Applied, and keep the cohort totals in the gutter

## 10. Outcome naming, cohort source and the interview cutoff

- [x] 10.1 Rename the deaths: a negative end is Rejected unless its recorded cause is a ghosting; drop Unrecorded from the nodes, the gutter, the palette and the tests
- [x] 10.2 Make the first column the cohort (`Applications N`), drop the separate Applied node, and let every application (inbound included) enter from it, so the column adds up to the cohort
- [x] 10.3 Keep an interview stage entered before the range end in the range when its interview event is dated after `to` (projection guard, with a Go test)

## 11. Verification follow-up

- [x] 11.1 Close a sink node on a solid 3px cap and leave the waiting node open, with a test for the distinction
- [x] 11.2 Count only ribbons with a revealed link in the progress line, so "drawn" matches the ink, and update the playback and reveal expectations
- [x] 11.3 Break a same-group tie by the first stop before the id, with a test whose dates do not follow the ids
- [x] 11.4 Remove the Unrecorded leftovers (stylesheet texture, palette assertion, fixture rows) and bring the docs, design and proposal to the cohort model
- [x] 11.5 Test the node heights, the scroll contract and the round cutoff at the layout level

## Workflow follow-up

- Archive the change after review; archiving creates `openspec/specs/application-journey/` from the delta and applies the carried `web-ui-shell` navigation delta.
- Confirm after archive that no `docs/SPEC.md` section needs a pointer: the journey capability was never described there.
