# Sources, search profile and settings

All of this is stored server-side (SQLite behind the REST API), so it is fully manageable from here. Only UI cosmetics live in the browser's `localStorage` (theme, column choices, page sizes, order of interview-prep sections) and can't be touched from here; say so if asked. Verified against v0.3.1.

```sh
B=http://127.0.0.1:8080/api; J='Content-Type: application/json'
```

## Sources

A fresh database seeds 71 sources (39 enabled, 32 disabled with a `config.note` saying why). Never re-add what exists: `GET /sources` first and match on URL/name.

```sh
curl -s $B/sources                                   # id, name, url, source_type, config, enabled, last_scan_status, resolved_company
curl -s -X POST $B/sources -H "$J" -d '{"name":"Acme","url":"https://jobs.lever.co/acme","config":{"company":"Acme SAS"}}'
curl -s -X PATCH $B/sources/72 -H "$J" -d '{"enabled":false}'
curl -s -X DELETE $B/sources/72                      # 204; offers are kept, they just lose their source link
curl -s -X POST $B/sources/72/scan                   # synchronous; one source
```

- **Add**: `name` required. `source_type` is auto-detected for Greenhouse/Lever/Ashby/Personio/Workable/BambooHR/WTTJ board URLs; any other URL needs an explicit `source_type` (`rss`, `html`, ...) or you get `400 validation_failed`. Same URL twice → `409 duplicate_source` (message names the existing id): offer to edit that one instead.
- **Company**: a single-employer source should declare `config.company` unless the adapter reports one (Greenhouse, Workable, WTTJ). Without it offers are stored as incomplete (hidden from lists until repaired). Aggregator feeds (RSS/HTML listing many employers) leave it out and use an `employer` rule. Ask the user which case applies if unclear.
- **Edit is a replace for `config`**: `PATCH {"config": {...}}` overwrites the whole object (verified: a patch with only `rate_limit_ms` dropped `company`). Always GET the source, change the key, send the full merged object. Other fields (`name`, `url`, `enabled`, `source_type`) are partial as usual.
- **Disable instead of delete** when the user just wants to stop scanning; delete only on explicit yes (and say offers stay).
- **Scan**: per-source API returns `{"result":{status,fetched,new,seen,disappeared,ghosted,incomplete,error},"source":{...}}`. HTTP 200 even on failure; read `result.status` (`ok`, `error`, `blocked` = robots.txt/anti-bot, `skipped` = no adapter). Report: new offers, disappeared, and **ghosted** (an applied/interview offer whose listing vanished is auto-closed as `negative` with a `ghosted` event: tell the user, it affects their pipeline). `incomplete` > 0 means offers missing company/title need repair.
  - Scan everything: CLI `jobwatch --db <db> scan` (enabled sources only; exits non-zero if any source failed). One source via API also runs a disabled one, so don't loop over disabled sources.
  - Scans are polite (robots.txt, ~1 req/2 s per host, HTML never faster than 5 s), so a full scan of ~40 sources takes minutes; run it in the background and report when done, don't hammer the sources or lower `rate_limit_ms` to speed it up. Never try to bypass a `blocked` status; suggest manual import for that site.
  - After a scan: `GET /offers?sort=first_seen&order=desc&limit=20` for what's new.
- **Bulk**: `jobwatch --db <db> add-sources <file>` registers every recognized board URL from a file (reports added / already registered / not detected). Useful when the user pastes a list of career-page URLs: write them to a temp file in the sandbox/scratch dir.
- **Config keys** worth knowing (full list in upstream `docs/USAGE.md#config-keys`): `company`, `rate_limit_ms` (default 2000), `note`, board overrides (`board_token`, `site`+`region:"eu"`, `org`, `tenant`, `account`, `subdomain`), RSS mapping (`item`, `title_field`, `link_field`, `location_field`, `company_field`, `employer`), HTML selectors (`item_selector` + `title_selector` required, `link_selector`, `location_selector`, `uid_selector`, `detail_description_selector`). HTML/RSS configs usually need a trial: create the source, scan it, inspect `result.fetched`/`incomplete`, adjust selectors, rescan.

## Loose requests ("add linear as an ashby source")

Users often give a company and a type, not a URL. Turn it into a source in this order:

1. **Look for an existing source first**, because the API only rejects an *exact* URL match and the same board appears under several URL shapes (seeded rows use `job-boards.greenhouse.io/x`, `...?workplaceType=Remote`, `.../GitBook` with capitals). `GET /sources` and match, case-insensitively, the name **or** the board slug in the URL path/host against the user's word, within the same `source_type`. A hit means the work is "scan/edit that source" (tell the user it already exists, with its id and enabled state; if it is disabled, ask before enabling). Never add a second URL variant for a board you already track.
2. **Build the canonical board URL from the type**, with the slug lowercase and without spaces (board slugs often differ from brand names, e.g. Grafana Labs = `grafanalabs`, Pulumi = `pulumicorporation`):

   | type | URL |
   |---|---|
   | ashby | `https://jobs.ashbyhq.com/<org>` |
   | lever | `https://jobs.lever.co/<site>` (EU tenants also need `config.region: "eu"`) |
   | greenhouse | `https://job-boards.greenhouse.io/<token>` |
   | personio | `https://<tenant>.jobs.personio.de` |
   | workable | `https://apply.workable.com/<account>` |
   | bamboohr | `https://<subdomain>.bamboohr.com/careers` |
   | wttj | `https://www.welcometothejungle.com/en/companies/<slug>/jobs` |

   With no type given (`add acme`), don't guess across vendors: ask for the type or the careers URL. If the user gave a careers-page URL, use it as is.
3. **Create it with `name`** (the proper company name as the user wrote it) and `config.company` when the board belongs to one employer, then **scan once and judge the result, not the 201**. The board is real only if the scan returns `status: ok` with `fetched > 0`. `error`, `fetched: 0` or a 404-style message means the slug is probably wrong.
4. **Wrong slug**: try at most two or three sensible variants (hyphenated, brand + "careers"/"hq"), one scan each (they're real requests to someone else's server), restoring the source's original URL afterwards. If none works, **disable** the source you just created (`PATCH {"enabled": false}`) so full scans stop erroring on it, then stop and tell the user plainly: no board was found, the source exists but is disabled with status `error`, and ask for the real careers URL (or the right vendor). Disabling is reversible and covers a source you created this turn; **deleting** still needs the user's yes, so ask. Don't report success, and state the type exactly as the user gave it.
5. Report as in the normal scan flow, plus the exact URL you settled on so the user can correct it.

## Search profile (title terms, places, remote policy)

The profile drives `title_affinity`, `location_affinity` and `remote_policy_accepted` on every offer. Computed at read time: a change shows up on the next `GET /offers` with no rescan. The seeded profile is id 1 ("Default", 35 title terms, 13 places, five-bucket scale).

```sh
curl -s $B/search-profiles/1        # terms, places [{place_id,value}], remote [{policy,accepted}], bucket_scale
curl -s -X PUT $B/search-profiles/1 -H "$J" -d @profile.json
```

- **`PUT` is a full replace** of name, labels, scale, `terms` and `remote` (and `places` only when the key is present: omitted keeps, `[]` clears). Do read-modify-write: GET, edit the JSON in a file, PUT it back. A body with only the new term would wipe the other 35. The GET object can be sent back as-is (read-only fields are ignored).
- **Title terms**: `{"affinity":"title","bucket":B,"term":"devops","weight":W}`. Buckets depend on `bucket_scale`: `five` = `strong_positive` `mild_positive` `neutral` `mild_negative` `strong_negative`; `three` = `positive` `neutral` `negative`. Rules: `neutral` must have weight 0, any other bucket non-zero, weights tell you the scale in use (seeded: strong+ 60, mild+ 15-25, mild- -20, strong- -120). Look at existing terms and mirror their weights for the bucket. Terms are matched as case-insensitive substrings of the offer title; duplicates (after normalization) are rejected, so check before adding, and to change a weight, edit the existing term.
- **Places**: `places[]` holds an absolute fit value per place id, `-100..100`, inherited by children from the nearest ancestor (never summed; best alternative wins, clamped to 0-100). Resolve names to ids with `GET /places` (tree: globe → region → country → city/timezone); don't guess ids. Seeded ids: France 10, Europe 2, EMEA 3, Paris 100, Globe 1. A place can be given once per profile.
- **Remote policy**: `remote` list of `{policy, accepted}` for `remote` `hybrid` `onsite` `unknown`; it only filters (`remote_accepted`), it never changes the score.
- Validation failures leave the stored profile unchanged and the message names the problem (duplicate term, bucket outside scale, neutral with weight, unknown place, value out of range).
- After a change, show the effect: re-run the relevant `GET /offers?min_title_affinity=...` or list a few offers' affinities before/after, so the user sees whether the tweak did what they wanted.
- Remote-policy of already-scanned offers is a stored fact; if the user changes how it's detected (rare), `jobwatch rederive-policy` (dry run) then `--apply`, after a `backup`.

## Shared place vocabulary

Places and aliases are shared by all profiles, saved immediately.

```sh
curl -s -X POST $B/places -H "$J" -d '{"parent_id":10,"name":"Lyon","kind":"city"}'   # kind: region|country|city|timezone (parent must allow it)
curl -s -X PATCH $B/places/200 -H "$J" -d '{"name":"Lyon Centre"}'
curl -s -X POST $B/places/10/aliases -H "$J" -d '{"alias":"république française"}'
curl -s -X DELETE $B/places/200                      # leaf only; removes its aliases and profile values (confirm first)
```

Search `GET /places` for the name (and aliases) before creating: many cities already exist (adding "Lyon" fails with `alias "lyon" already belongs to place N`, which tells you the existing id: use it in the profile). An alias already owned by another place is rejected. Offers store location text, so after a vocabulary change they re-resolve on the next read.

## Staleness thresholds ("application age")

```sh
curl -s $B/settings/application-age
curl -s -X PUT $B/settings/application-age -H "$J" -d '{"rules":[{"state":"applied","clock":"state","warn_after_days":10,"stale_after_days":30}]}'
```

One rule per application state; `clock` = `state` (days since entering the state) or `activity` (since the last event). Seeded: applied 14/30 on state, interview 7/14 on activity, offer 5/10 on state; `0` disables a level. Warn must not exceed a non-zero stale. Only the rules you send change. This feeds the `staleness` field used for follow-up suggestions.
