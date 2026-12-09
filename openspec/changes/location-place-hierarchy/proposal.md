# Proposal

## Why

Location affinity is computed by summing every matching profile term over
the whole location string. Offer 4628 lists several places where the role
can be performed (`Amsterdam, Netherlands; Berlin, Germany; …; Remote -
Europe; United Kingdom`) and scores 0: +30 of positive evidence is
cancelled by −110 of city and country penalties for places the candidate
never has to be in. The defect is structural, not a tuning problem.

Measured on the current database (4,989 offers), the score *falls* as the
employer offers more alternatives:

| `;`-separated alternatives | offers | avg raw score | clamped to 0 |
|---|---|---|---|
| 0 (single) | 3,958 | +3.9 | 54% |
| 1–2 | 579 | −15.6 | 65% |
| 3–4 | 150 | −31.2 | 79% |
| 5+ | 302 | −68.0 | 87% |

58% of all offers end at location affinity 0, and the single most common
location string, `anywhere in the world` (772 offers), matches no term at
all and also scores 0. Because the configuration is a flat list of 79
weighted strings that encodes a place hierarchy implicitly, the user
cannot tell why a score is what it is, which blocks any automatic action
built on scores.

## What Changes

- Replace the flat location/description term lists with a **place
  vocabulary**: a single-parent hierarchy of globe, regions, countries,
  cities and timezones, plus aliases used for matching.
- Make the vocabulary **editable**: the seeded list is a starting point, and
  the user can add, rename and remove places and aliases, so a city or
  timezone the seed does not cover can still be scored.
- Score each **alternative** in a location string independently (split on
  `;`, `·`, `|`, `/` and parentheses, while a comma and `" - "` bind a
  qualifier), then take the best alternative instead of the sum.
- Give each place one absolute per-profile **fit value**: how plausible it
  is that an employer based there can employ the user from France. Deeper
  nodes carry stronger values; the most specific match wins; values are
  never added. Remote policy gates the offer separately and no longer
  changes the score.
- Derive the remote policy **per alternative** and keep the most
  permissive one, instead of conjoining phrases across the whole string.
- Use description text **only as a fallback** when the location yields no
  place evidence, instead of adding ±5–15 to 69% of all offers.
- **BREAKING**: the Location terms and Description tabs of the profile
  editor are replaced by a Places editor over the hierarchy; existing
  location and description term rows are migrated into place values and
  the legacy rows stop being read.
- **BREAKING**: location affinity values change for most offers, and the
  stored `remote_policy` of existing offers must be re-derived by an
  explicit command rather than silently on upgrade.
- Add explanations in the profile editor and on the offer page: what the
  value means, how it is inherited, which alternative produced the score,
  and that the score does not verify work authorization.

Out of scope: any decision model or HTTP scorer, any feedback or learning
loop, shadow-mode automatic hiding, and title-affinity changes.

## Capabilities

### New Capabilities

- `place-preferences`: the place vocabulary and hierarchy, alias
  matching with most-specific-wins, the single `fit` value per place and
  its per-profile storage, validation of the place graph, and editing
  (create, rename, delete) of places and aliases.

### Modified Capabilities

- `classification`: location affinity is computed per alternative and
  aggregated by best alternative; remote policy is derived per
  alternative and the most permissive wins; description geography is a
  fallback; score reasons carry the field, the alternative and the
  resolved place.
- `search-profiles`: profiles own place values instead of location and
  description terms; the Settings editor presents the Places hierarchy
  with explanations of what the value means and how it is used, and lets
  the user add places the seed does not cover.

## Impact

- Schema: new place vocabulary, alias and per-profile place-value tables;
  a migration that seeds the graph from the current 79 location and 15
  description terms. Additive; legacy term rows are kept and ignored.
- `internal/classify`: segmentation, per-alternative evaluation, policy
  precedence, fallback, reasons.
- `internal/model`: location segmentation shared with `LocationBucket`.
- `internal/api`: reason payload (`field`, `alternative`, resolved place),
  profile and place endpoints, and create/update/delete for places and
  aliases.
- `web/`: Settings Places editor with explanatory text; offer page badges
  group reasons by alternative.
- CLI: a re-derive command for stored remote policies, with a dry-run
  count.
- Docs: `DATA-MODEL.md`, `API.md`, `ARCHITECTURE.md`, `MILESTONES.md`,
  `CHANGELOG.md`, and the `docs/SPEC.md` §6 pointer; the opaqueness
  requirement in `classification` ("the user MUST NOT edit the detection
  phrases") is replaced.
