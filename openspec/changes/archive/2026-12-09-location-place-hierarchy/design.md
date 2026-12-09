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
- The vocabulary is a hierarchy the user can read top-down, with one
  employment-fit value per place.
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

Each place carries at most one value. The contribution of a
place is the value of the nearest place in its ancestor-or-self chain
that has an explicit value. Values are never summed along the path.

*Alternative considered:* cumulative values (`child + parent`). Rejected
because it reproduces the double-counting defect this change exists to
remove: London plus United Kingdom would charge twice.

*Consequence for authoring:* a deeper place normally carries a value at
least as strong as its parent, because a more specific match is a stronger
statement. The seed follows that shape across levels (Europe 35 → France 50)
and leaves cities to inherit. The model does not enforce the ordering; the
editor shows a hint when a child is weaker than its parent and does not block
the save, because a deliberate inversion (an unwanted country with one
acceptable city) is legitimate.

### D3. One fit value; policy is a separate gate

A place carries a single value answering one question: how plausible is it
that an employer based there can employ the user, who lives in France and
wants a remote role. Two axes were built first and removed here; the reasons
are worth recording because it is the second design of this model.

With the profile accepting `remote` and `unknown` and rejecting
`hybrid`/`onsite`, a two-axis model spends two values per place to express a
distinction the policy filter throws away. The user's rule is sharper: a
hybrid or onsite job in Berlin is simply out, a remote job at a Berlin
employer is potentially in because an EOR may let them hire from France. The
score therefore measures employability, not relocation, and it is identical
for every policy.

```
      Globe / worldwide  20     plausible, entity and timezone unknown
      Europe             35     CET overlap, EOR common
        France           50     no timezone gap, simplest entity
        UK / Switzerland 25     timezone fine, entity friction
      Americas / Asia / Oceania 0   collaboration window impractical
```

*Alternative rejected:* deriving a country's value from its timezone.
Countries span several timezones — the United States and Australia each have
at least three — so the mapping is not a function.

*Known limit:* a remote role that hires only in its own country is
indistinguishable from the posting text, so the value is an upper bound on
eligibility and the Places editor says so.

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
search_profile_places profile_id, place_id, value, PRIMARY KEY(profile_id, place_id)
```

0025 rebuilds `search_profile_places` without the `axis` column: one value
per profile and place. That migration leaves `places` and `place_aliases`
unchanged; the later data-only 0026/0027 reorder the tree (timezones after
countries, then Europe under EMEA and the globe's children ordered). The
rebuild is a copy-free recreate plus reseed; the backup restores the
two-axis table.

`kind` ∈ `globe | region | country | city | timezone`. The graph still comes
from the 0015 terms, but the values do not: `live` was a residence penalty,
and copying it would make a remote German employer score negative, which is
the opposite of the intent.

- Equivalent terms merge into one node (`europe` / `european union` / `eu`;
  `worldwide` / `global` / `anywhere`), and timezone terms become timezone
  nodes under the region they belong to (`cet`, `cest`, `utc`, `utc 1`,
  `utc 2`, `european time zones`, `paris time`).
- The default profile stores explicit values only where the ladder differs
  from inheritance: `France` 50, `Europe` 35, `EMEA` 35, `United Kingdom`
  25, `Switzerland` 25, the globe 20, and `APAC`, `LATAM`, `North America`,
  `Asia`, `Oceania`, `United States`, `Canada` at 0.
- Cities, timezones and every other country store nothing and inherit:
  `Paris` is 50 through France, `Berlin` is 35 through Europe, and `CET` is
  35 through Europe.
- Structural regions therefore no longer rely on the globe's value by
  accident: the Americas, Asia and Oceania are set to 0 explicitly, which is
  what stops every unknown country from inheriting "worldwide is fine".

## Reason payload

```json
{
  "title": [ {"term": "sre", "weight": 60} ],
  "location": {
    "score": 35,
    "winner": {
      "alternative": "Amsterdam, Netherlands",
      "place": "Amsterdam",
      "value": 35,
      "policy": "unknown"
    },
    "alternatives": [
      {"alternative": "Amsterdam, Netherlands", "place": "Amsterdam", "value": 35, "policy": "unknown"},
      {"alternative": "Berlin, Germany", "place": "Berlin", "value": 35, "policy": "unknown"},
      {"alternative": "London, United Kingdom", "place": "London", "value": 25, "policy": "unknown"},
      {"alternative": "Remote - Europe", "place": "Europe", "value": 35, "policy": "remote"}
    ],
    "unmapped": ["Israel", "Prague, Czech Republic"],
    "source": "location"
  }
}
```

The numbers are the seeded ones. Note that with one axis the winner is the
first alternative at the maximum, so 4628 reports `Amsterdam` and not
`Remote - Europe`: both are 35, and ties keep the earlier alternative. The
policy stays in each alternative entry for display, but it no longer affects
a score.

`source` is `location` or `description`, so the fallback is visible in the
UI rather than implied.

## UI

The Places tab shows the hierarchy as a tree with one value column,
inherited values in a muted style with the ancestor name, and an
explanation block above it covering: what the value means (how plausible it
is that an employer based there can employ you), why deeper is stronger,
what inheritance means, that it affects location affinity only and never
the remote policy, that unmapped text scores nothing, and that the value
does not verify work authorization or whether the employer hires abroad.
The same explanation is available from the offer page, where the location
badge popover lists the alternatives and marks the best one.

Tree affordances: rename, aliases, delete and clear are icon buttons
reusing `components/icons.tsx`, each with an accessible name that includes
the place; a caret on globe, region and country rows collapses their
subtree, and the collapsed set is kept in `localStorage` like the page
layouts. The `Add under` menu offers only places whose kind accepts a
child (`Kind.AllowsChild`), so cities and timezones never appear as
parents; the API rejects them regardless, so the filtered menu and the
validation cannot drift.

## Risks / Trade-offs

| Risk | Mitigation |
|---|---|
| The score cannot verify work authorization or in-country-only hiring | Stated in the Places explanation and in the milestone known gaps; the score is an upper bound, never a promise |
| Affinity values change for every offer again, shifting sort and filter results | Document in CHANGELOG; golden tests for 4628, 4620 and a single-city offer; call the shift out in the milestone entry |
| Seeded values are a new default, not a copy of the old weights | Intentional: the axis meaning changed, so fidelity is impossible; the ladder is small, readable and editable |
| Many real location strings match no place (`home based - emea`, `usa only`) | Report unmapped alternatives in reasons and the UI; seed the obvious aliases; tolerate gaps without inventing places |
| Stored policies stay stale until re-derive | Dry-run counts by transition, explicit second run, documented in README |
| Refactoring `LocationBucket` changes fingerprints | Shared splitter is behaviour-preserving for the bucket; existing fingerprint tests must pass unchanged |
| Tree editing becomes a large UI surface | Ship value editing plus add/rename/delete for the seeded vocabulary; bulk import or place merging stays out |

## Migration Plan

1. Back up the database (`jobwatch backup`, or `cp` when nothing holds
   it).
2. Apply 0024 as already built (graph, aliases, first value table).
3. Apply 0025: recreate `search_profile_places` with one value per place
   and reseed the default profile from the ladder. This step leaves the
   graph and aliases untouched.
4. Apply the data-only tree fixes: 0026 puts Europe's timezone rows after
   its countries, and 0027 moves Europe under EMEA and orders the globe's
   children (EMEA, APAC, LATAM, North America). Names, aliases, values and
   offers are untouched.
5. Run the policy re-derive dry-run; review counts; run it to apply.
6. Rollback: restore the backup. The previous binary ignores the new
   tables, and legacy term rows are untouched.

### D10. The vocabulary is editable; the seed is a starting point

Places and aliases are created, renamed and deleted through the API and the
Places tab. A new place needs an existing parent and a kind the parent
allows; aliases are unique across the vocabulary; a delete is refused while
the place has children, and otherwise removes its aliases and profile
values.

Offers are untouched: they store location text, not place identifiers, so a
delete only changes future scoring and makes those offers report an unmapped
alternative. That keeps the operation inside the data-safety rule — nothing
an automated scan produced is modified.

*Alternative rejected:* a closed vocabulary. The seed carries 13 French
cities; a user living anywhere else could not score a single offer without
editing the source.

## Open Questions

None. Editing the vocabulary is part of this change (D10), so the only
remaining unknowns are implementation choices that do not alter the spec.
