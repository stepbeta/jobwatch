# Design

## Context

See `proposal.md` for the measurements. The relevant current state:

- `classify.ScoreLocation` normalizes the whole location string with
  `model.NormalizeKeywords` (which turns `; , · | / ( )` into spaces) and
  sums the weights of every matching profile term. Mutually exclusive
  alternatives are therefore summed, and signed weights cancel.
- `model.LocationBucket` already knows how to split a location string,
  but keeps only the first segment and is used only to disambiguate
  offer fingerprints.
- `classify.DeriveRemotePolicy` matches fixed phrase lists across the
  whole string and returns hybrid when remote and onsite phrases both
  appear anywhere, even in different alternatives.
- Profile location and description terms live in `search_profile_terms`
  (migration 0015) and are edited in two Settings tabs.

Constraints from `AGENTS.md` that shape the design: single static
binary with no new dependencies, `internal/classify` stays pure and
deterministic, schema changes are additive, and a backup is taken before
touching the database.

## Goals / Non-Goals

Goals:

- A location string is scored as a set of alternatives, never as a sum.
- The vocabulary is a hierarchy the user can read top-down, with values
  that mean one thing on each of two axes.
- Every score is explainable as "this alternative, this place, this
  value" — no arithmetic the user cannot see.
- Behaviour is deterministic and covered by property tests.

Non-goals:

- Fixing lexical false positives in the remote phrase lists (the
  `hybrid retrieval` class). Those are a separate change: the phrase
  lists stay as they are and the detector's decisions for a single
  alternative are unchanged here.
- Any decision model, HTTP scorer, feedback loop or automatic hiding.
- Changing title affinity, offer fingerprints or company matching.

## Decisions

### D1. One shared vocabulary, values per profile

Places and aliases are global rows; values belong to a profile. A place
added by the user immediately appears in every profile, but changing a
value affects only the profile that owns it.

*Alternative considered:* a per-profile hierarchy. Rejected: it
duplicates the same 40-80 nodes per profile and makes alias matching
profile-dependent, which would make two profiles disagree about what
"Berlin" is.

### D2. Absolute values with inheritance, no addition

Each place carries at most one value per axis. The contribution of a
place is the value of the nearest place in its ancestor-or-self chain
that has an explicit value. Values are never summed along the path.

*Alternative considered:* cumulative values (`child + parent`). Rejected
because it reproduces the double-counting defect this change exists to
remove: London plus United Kingdom would charge twice.

*Consequence for authoring:* the convention is that a deeper place
carries a stronger value than its parent (Paris 50 > France 35 > Europe
20) because a more specific match is a stronger statement. The model does
not enforce the ordering; the editor shows a hint when a child is weaker
than its parent and does not block the save, because a deliberate
inversion (an unwanted country with one acceptable city) is legitimate.

### D3. Two axes selected by the alternative's policy

`live` = willingness to be based there; `window` = ability to work from
the current location. The axis is chosen per alternative by that
alternative's derived policy: remote uses `window`, onsite and hybrid use
`live`. An unknown alternative reads only the axes its place kind allows
and takes the higher value.

The kind restriction is what keeps an unknown alternative honest. An
alternative that names a city but states no policy describes where the
job is, not a remote allowance; without the restriction a city would
inherit its region's `window` value — `Berlin` would inherit
`Europe window 15` and turn −40 into +15 — which contradicts the
pre-change behaviour and hides the penalty the model exists to express. A
region, whose kind allows both axes, may still use its `window` value.

Node kinds gate the axes: cities and countries carry `live`, timezones
carry `window`, regions may carry both, the globe carries `window`.

*Alternative considered:* one value per place with node kinds deciding
eligibility. Rejected: Europe must be able to mean "as a place to live,
20" and "as a work window, 40" at the same time, and CET spans countries
with opposite `live` values, so a timezone cannot inherit a country's
value.

The ladder below is illustrative of the intended shape, not the seeded
numbers; the migration seeds today's term weights (see Data model).

```
                 lives where?          can I work from there?
                 (onsite / hybrid)      (remote)
      Europe           live 20               window 40
        France         live 35                    -
          Paris        live 50                    -
        Germany        live -20                   -
          Berlin       live -35                   -
        CET                 -                window 40
      Globe                 -                window 45
```

### D4. Matching: most specific related place, then longest token span

Aliases are matched on whole tokens after the existing normalization.
When one matched place is an ancestor of another, the deeper place wins
regardless of span, so `London, United Kingdom` resolves to London alone.
Otherwise the longest token span wins, and ties go to the deeper place. A
segment resolves to exactly one place, so `Berlin, Germany` charges Berlin
alone and never Berlin plus Germany.

*Alternative considered:* match every alias and let the values sort it
out. Rejected: it reintroduces duplicate charging and makes the reason
list ambiguous.

### D5. Segmentation has two levels, bucket behaviour unchanged

`SplitAlternatives` splits on the hard separators (`;`, `·`, `|`, `/`,
parentheses) and deliberately keeps a comma and `" - "` inside one
alternative: `Paris, France` and `Remote - Europe` must stay whole,
otherwise the city-over-country rule in D4 breaks and a remote marker loses
its place.

`SplitLocation` adds commas and `" - "` as separators. It backs
`model.LocationBucket` and the description fallback, where a comma
separates mentions rather than binding a qualifier, so `"offices in
Paris, Berlin and Rome"` offers each place rather than one.

`LocationBucket` keeps its historical first-segment output, so
fingerprints do not change.

*Risk note:* changing what `LocationBucket` returns would change offer
fingerprints and therefore deduplication. The refactor must be
behaviour-preserving and is covered by the existing fingerprint tests
plus new ones.

### D6. Aggregation is the maximum over alternatives

`location_affinity = max(alternative contribution)`, clamped to 0..100.
Policy is derived per alternative and the most permissive wins
(`remote > hybrid > onsite > unknown`).

This buys three properties that become tests rather than hopes:

| property | statement |
|---|---|
| monotone | adding an alternative never lowers the score |
| commutative | alternative order is irrelevant |
| idempotent | a duplicated alternative changes nothing |

*Alternative considered:* average or "best minus worst". Rejected: both
still let an unwanted alternative drag a good one down, which is the
reported bug.

### D7. Description geography is a fallback only

Description place mentions are scored only when the location yields no
place at all (14 offers today). Description text never contributes to
remote policy, which the current spec already requires.

*Alternative considered:* keep description terms as an additive signal.
Rejected: they match 69% of offers, are almost never the only evidence,
and add noise without discriminating.

### D8. Stored policy is re-derived by an explicit command

`remote_policy` is a stored fact, so offers scanned before the change
keep a policy computed by the old rule (~125 offers currently marked
hybrid while their location says remote). The command prints a dry-run
count by transition, then applies on a second invocation.

*Alternative considered:* re-derive inside the migration. Rejected:
migrations are schema-shaped and reversible-safe; business logic in SQL
would duplicate the detector, and a silent rewrite of thousands of facts
contradicts the no-silent-changes rule.

### D9. Legacy term rows stay, unread

`search_profile_terms` location and description rows are left in place
and ignored, exactly as the pre-0015 confidence columns were. The
migration is additive; rollback is restoring the backup.

## Data model

```
places                id, parent_id (nullable, one root), name, kind, sort_order
place_aliases         place_id, alias, alias_normalized (unique)
search_profile_places profile_id, place_id, axis, value, PRIMARY KEY(profile_id, place_id, axis)
```

`kind` ∈ `globe | region | country | city | timezone`. The migration
seeds the graph from the current terms:

- A term becomes a node. A country, region, timezone or the globe takes
  its own term weight as its value. Only a city adds its country's seeded
  value to its own weight, and never the region's: `europe` 15 →
  `france` 35 → `paris` 35 + 25 = 60. This reproduces today's sums for
  single-place and city-plus-country locations while charging one place
  per segment. Adding the region to a country would reintroduce the
  ancestor charging that this change removes, so it is not done.
- Consequence: a city named without its country is uplifted by the
  inferred country (`Paris` alone was 25 and becomes 60, `Berlin` alone
  was −20 and becomes −40). This is intended, and it is the one place
  where the seeded values are not behaviour-preserving.
- Only location terms define canonical `live` values. Description-only
  places get their description weight; where both exist the location
  value wins.
- Timezone terms (`cet`, `cest`, `central european time`, `utc 1`,
  `utc 2`, `european time zones`, `eu time zones`, `paris time`) become
  timezone nodes directly under the globe and carry their weight on
  `window` only. They never inherit a country's or region's value.
- Region terms (`europe`, `european union`, `eu`, `emea`, `apac`,
  `latam`) become region nodes and carry their weight on **both** axes.
  A region name was valid evidence under any policy before the change, so
  dropping the `live` value would make an onsite or hybrid offer located
  `Europe` score nothing.
- Globe aliases (`worldwide`, `global`, `anywhere`) resolve to the globe,
  seeded at `window` 10. `anywhere in the world` therefore moves from 0
  (matched no term at all) to 10: the seed preserves the old weight
  rather than expressing a preference, and the higher ladder is editor
  tuning.
- Terms that mean the same place become aliases of one node (`europe`,
  `european union`, `eu`; `worldwide`, `global`, `anywhere`).
- Structural regions with no term of their own (North America, Asia,
  Latin America, Oceania) are created with no explicit value. Their
  contribution follows the normal inheritance rule, not a special zero:
  North America inherits the globe's `window` 10, and Asia and Oceania
  inherit APAC's `live`/`window` −35. They add nothing of their own.

## Reason payload

```json
{
  "title": [ {"term": "sre", "weight": 60} ],
  "location": {
    "score": 15,
    "winner": {
      "alternative": "Remote - Europe",
      "place": "Europe",
      "axis": "window",
      "value": 15,
      "policy": "remote"
    },
    "alternatives": [
      {"alternative": "Berlin, Germany", "place": "Berlin", "axis": "live", "value": -40},
      {"alternative": "Remote - Europe", "place": "Europe", "axis": "window", "value": 15}
    ],
    "unmapped": ["Israel", "Prague, Czech Republic"],
    "source": "location"
  }
}
```

The numbers are the seeded ones, so this is what a fresh install returns
for 4628: the winner is chosen on the axis and by the max rule, not by a
high absolute number. The illustrative 20/35/50 ladder in D3 is editor
tuning applied after the change lands.

`source` is `location` or `description`, so the fallback is visible in the
UI rather than implied.

## UI

The Places tab shows the hierarchy as a tree with two value columns
(`live`, `window`), inherited values in a muted style with the ancestor
name, and an explanation block above it covering: what each axis
answers, which policy selects which axis, why deeper is stronger, what
inheritance means, that values affect location affinity only, and that
unmapped text scores nothing. The same explanation is available from the
offer page, where the location badge popover lists the alternatives,
marks the winner and names the axis.

## Risks / Trade-offs

| Risk | Mitigation |
|---|---|
| Affinity values change for most offers, shifting sort and filter results | Document in CHANGELOG; add golden tests for 4628, 4620 and a single-city offer; call the shift out in the milestone entry |
| Seeded values reproduce old sums only for single-place locations | Intentional; the monotone property is the new contract and is tested |
| Many real location strings match no place (`home based - emea`, `usa only`) | Report unmapped alternatives in reasons and the UI; seed the obvious aliases; tolerate gaps without inventing places |
| Stored policies stay stale until re-derive | Dry-run counts by transition, explicit second run, documented in README |
| Refactoring `LocationBucket` changes fingerprints | Shared splitter is behaviour-preserving for the bucket; existing fingerprint tests must pass unchanged |
| Tree editing becomes a large UI surface | Ship read + value editing for the seeded vocabulary first; adding places can follow without changing the model |

## Migration Plan

1. Back up the database (`jobwatch backup`, or `cp` when nothing holds
   it).
2. Apply the additive migration: three tables plus the seeded graph and
   the default profile's place values. Nothing is dropped or rewritten.
3. Run the policy re-derive dry-run; review counts; run it to apply.
4. Rollback: restore the backup. The previous binary ignores the new
   tables, and legacy term rows are untouched.

## Open Questions

- Whether users can add places and aliases from the UI, or only edit
  values of the seeded vocabulary. Deferred: the schema already supports
  it, so adding it later needs no migration.
