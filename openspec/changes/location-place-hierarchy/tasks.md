# Tasks

## 1. Place vocabulary schema and seed

- [x] 1.1 Add the numbered migration creating `places`, `place_aliases` and `search_profile_places` (single root, `kind` check, unique normalized alias, unique profile/place/axis); verify with `go test ./internal/db -run Migration` that a fresh database applies it and reports the new tables
- [x] 1.2 Seed the hierarchy from the 0015 location and description terms (countries, regions, timezones and the globe keep their own term weight; only a city adds its country's seeded value, never the region's) and create the valueless structural regions; verify with a table-driven test asserting the seeded `france`, `paris`, `berlin`, `cet` and `globe` values and that `europe` carries both `live` and `window`
- [x] 1.3 Map equivalent terms to aliases of one node (`europe` / `european union` / `eu`, `worldwide` / `global` / `anywhere`) and verify the alias uniqueness constraint holds on the seeded graph
- [x] 1.4 Seed the default profile's place values from the same terms, location winning over description, and verify a test asserts `live` values for countries and cities, `window` for timezones and the globe, and both axes for the four region nodes
- [x] 1.5 Document the three tables, the `kind` and axis rules and the seeded values in `docs/DATA-MODEL.md`; verify every column in the migration appears in the doc

## 2. Place resolution package

- [x] 2.1 Create `internal/places` with the vocabulary types, alias normalization and a loader for the graph; verify a test loads the seeded graph and rejects a two-parent place and a cycle
- [x] 2.2 Implement segment resolution (longest token span, deeper place on ties, exactly one place per segment) and verify with table-driven tests covering `Berlin, Germany`, `united kingdom`, `eu` and an unmapped segment
- [x] 2.3 Implement nearest-ancestor-or-self value lookup per axis and verify tests for explicit override, inherited value, no-value-anywhere and a cleared value falling back to the parent
- [x] 2.4 Add a builder/loader test that the resolver is pure (no I/O after load) and returns the same result for the same graph and text
- [x] 2.5 Add `internal/places` to the repository layout table in `AGENTS.md` and describe its role in `docs/ARCHITECTURE.md`; verify both files name the package and its responsibilities

## 3. Shared location segmentation

- [x] 3.1 Extract the split grammar (`;` `,` `·` `|` `/` parentheses and ` - `) into one exported helper returning ordered segments, and verify unit tests cover each separator and a segment with no separator
- [x] 3.2 Rewire `model.LocationBucket` to use the helper without changing its output; verify the existing fingerprint tests pass unchanged and a new test pins the first-segment behaviour for ten representative locations
- [x] 3.3 Verify no fingerprint value changes by running the existing offer-identity tests and a golden list of seeded fingerprints

## 4. Classifier: alternatives, axes, policy precedence

- [x] 4.1 Score each alternative independently, select the axis from that alternative's derived policy and return the maximum contribution clamped to 0..100; verify a table-driven test for a remote alternative (`window`), an onsite alternative (`live`) and an unknown alternative, including the case where an unknown city has no `live` value and therefore contributes nothing instead of borrowing its region's `window` value
- [x] 4.2 Add property tests: adding an alternative never lowers the score, reordering alternatives preserves it, and a duplicated alternative changes nothing
- [x] 4.3 Derive remote policy per alternative with ordering `remote > hybrid > onsite > unknown` and keep one alternative's remote and onsite phrases from making a different alternative hybrid; verify scenarios from the `classification` delta as tests
- [x] 4.4 Use description places only when the location resolves no place, and never for policy; verify tests for location-with-place, location-with-nothing and description-only policy isolation
- [x] 4.5 Add golden tests for offers 4628 (expected winner `Remote - Europe` on the `window` axis), 4620 (single London alternative) and `anywhere in the world` (resolves to the globe at `window` 10) using fixtures rather than the live database
- [x] 4.6 Stop reading location and description rows from `search_profile_terms` in the scoring and profile-loading paths; verify a test loads a profile whose legacy location rows are ignored
- [x] 4.7 Update the classification section of `docs/ARCHITECTURE.md` with the alternative/axis/aggregation model; verify it no longer describes summing location terms
- [x] 4.8 Point the 4628 golden fixture at the seeded value (`Europe` `window` 15) instead of the illustrative 40, so the test also pins what a fresh install returns; verify the golden test asserts a score of 15 and still picks `Remote - Europe` as the winner

## 5. Stored policy re-derivation

- [x] 5.1 Add a CLI command that re-derives `remote_policy` for all offers, printing transition counts (`hybrid -> remote`, etc.) on a dry run and applying on `--apply`; verify against a fixture database that the dry run writes nothing
- [x] 5.2 Verify the command is idempotent: a second `--apply` reports zero transitions
- [x] 5.3 Document the command and the dry-run step in `README.md` and add the CHANGELOG entry under Unreleased

## 6. API: places, profile values, reasons

- [x] 6.1 Add the places tree endpoint and the profile place-value fields (read and write), rejecting an axis a kind does not allow and values outside −100..100; verify handler tests for a valid update and both rejections
- [x] 6.2 Replace the location part of the offer reason payload with the winner, the per-alternative list, the unmapped list and the `source` field; verify a handler test asserts the shape for 4628's fixture
- [x] 6.3 Remove location and description term fields from the profile payload, or mark them deprecated and unread; verify a handler test that a client sending them does not change scoring
- [x] 6.4 Document the new endpoints and payloads in `docs/API.md`; verify every route registered in `internal/api/api.go` appears there

## 7. UI: Places editor and offer explanation

- [x] 7.1 Build the Places tab as a tree with `live` and `window` columns, inherited values shown muted with their ancestor and explicit values editable and clearable; verify component tests for browse, override, clear and axis gating
- [x] 7.2 Add the explanation block required by the `search-profiles` delta: what each axis answers, which policy selects which axis, why deeper is stronger, inheritance, "affects location affinity only", and "unmapped scores nothing"; verify a component test asserts each of the five statements is rendered
- [x] 7.3 Remove the Location terms and Description tabs and route the old tab ids to Places; verify a test that a `tab=description` URL opens Places
- [x] 7.4 Show a hint when a child value is weaker than its parent without blocking the save; verify a component test for the hint and for a successful save
- [x] 7.5 Group the offer page location reasons by alternative, marking the winner, its axis, the value and the fallback `source`; verify component tests for a multi-alternative offer and an unmapped segment
- [x] 7.6 Update the UI component table in `docs/ARCHITECTURE.md` for the Places tab and the reason popover; verify the table names both changes

## 8. Integration

- [x] 8.1 Run a full-corpus dry run on a copy of the database, record the affinity and policy shifts, and confirm no offer loses its company or provenance
- [x] 8.2 Verify `go build ./...`, `go vet ./...`, `go test ./...` and the web build and tests all pass together
- [x] 8.3 Update `docs/MILESTONES.md` with what the change closed (location affinity monotonicity, `anywhere in the world` scoring, the flat location config) and the remaining `hybrid retrieval` gap

## 9. Collapse to a single fit axis

Supersedes the axis parts of groups 1, 2, 4, 6 and 7: the two-axis model they
built is replaced by one value per place, and the seed is re-derived because
the value's meaning changed.

- [x] 9.1 Add migration 0025 recreating `search_profile_places` as `(profile_id, place_id, value)` and reseeding the default profile from the fit ladder (France 50, Europe and EMEA 35, UK and Switzerland 25, globe 20, APAC/LATAM/North America/Asia/Oceania/US/Canada 0); verify a migration test asserts the new columns and values, and that cities and timezones store no rows
- [x] 9.2 Simplify `internal/places` to one value per place, dropping the axis parameter from the value lookup; verify the resolution and inheritance tests pass against the single-value API
- [x] 9.3 Remove policy→axis selection from `classify.ScoreLocation`, keeping the policy only as a gate and the score as the max place value; verify tests that a remote and an onsite offer in the same place score identically and that 4628 scores 35
- [x] 9.4 Update the API: profile place values carry one `value`, location reasons drop `axis`; verify handler tests assert the new payload shape
- [x] 9.5 Update the Places editor to a single value column and rewrite the explanation (what fit means, inheritance, location-only, unmapped, eligibility caveat); verify component tests assert each statement and that no axis control or label remains
- [x] 9.6 Update `docs/DATA-MODEL.md`, `docs/ARCHITECTURE.md` and the `docs/SPEC.md` §6 pointer to the single value and the ladder; verify no project doc still describes `live`/`window` or a kind gate
- [x] 9.7 Update the 4628 and `anywhere in the world` golden tests to the new seed (4628 scores 35, the globe is 20, ties keep the earlier alternative); verify the golden suite is green
- [x] 9.8 Re-run the corpus dry run on a copy, record the new affinity distribution, and verify no offer loses its company or provenance and that `go build`, `go vet`, `go test` and the web build all pass
- [x] 9.9 Add "the score cannot verify work authorization or in-country-only hiring" to the known gaps in `docs/MILESTONES.md`; verify the entry exists

## 10. Editable vocabulary

- [x] 10.1 Add create, rename, alias-edit and delete endpoints for places, validating the parent, the kind allowed by the parent, a cycle-free graph and alias uniqueness; verify handler tests for each rejection and for a successful create
- [x] 10.2 Make delete transactional: refuse while the place has children, otherwise remove its aliases and profile values; verify a test that the refusal leaves everything unchanged and one that a leaf delete leaves no dangling values
- [x] 10.3 Add the add/rename/delete/alias controls to the Places tab, with the confirmation and the children refusal from the spec; verify component tests for each scenario
- [x] 10.4 Verify that deleting a place changes no offer row: a test that an offer referencing the deleted place reports it as unmapped on the next read
- [x] 10.5 Document the new endpoints in `docs/API.md`, the editing rules in `docs/DATA-MODEL.md` and `docs/ARCHITECTURE.md`, and add the CHANGELOG entry; verify the routes listed in `internal/api/api.go` all appear in the API doc

## 11. Places tree polish

- [ ] 11.1 Replace the Rename, Aliases, Delete and Clear text buttons with icon buttons from `components/icons.tsx`, each keeping an accessible name that includes the place; verify component tests still find them by accessible name and cover an icon-only render
- [ ] 11.2 Add a caret to globe, region and country rows that collapses and expands their subtree, persisting the collapsed set in `localStorage`; verify tests for collapse, expand, nested collapse and state restored from storage
- [ ] 11.3 Filter the `Add under` menu to places whose kind accepts a child, so cities and timezones are absent; verify a component test that the menu contains no city or timezone and that the kind select still follows the chosen parent

## Workflow follow-up

- Archive the change once the review requirements are satisfied.
- After archiving, replace the `docs/SPEC.md` §6 classification pointer text if the capability split changed the wording.
- Tuning is a user action, not a migration: after the change lands, adjust the
  ladder in the Places editor if the seeded values feel wrong for a place.
  Changing the shipped defaults for new installs would be a separate seeding
  change.
