# JobWatch API cheat sheet

Base `http://127.0.0.1:8080/api` (adjust port). JSON bodies need `Content-Type: application/json`; unknown fields are rejected (`400 invalid_json`). Timestamps are RFC3339 UTC. IDs are integers. Verified against v0.3.1; full upstream docs: `docs/API.md`, `docs/DATA-MODEL.md`.

```sh
B=http://127.0.0.1:8080/api; J='Content-Type: application/json'
```

## Enums

- `application_state`: `none` `saved` `applied` `interview` `offer` `accepted` `turned_down` `negative`
- event `type`: `cv_sent` `message_received` `message_sent` `interview` `offer` `rejected` `ghosted` `other`
- attachment `kind`: `cv` `cover_letter` `other`
- `offer_state` (scan-driven): `active` `disappeared`

## Event → state transitions (applied atomically on event creation)

| Event | Effect |
|---|---|
| `cv_sent` | `none`/`saved`/`negative` → `applied` |
| `interview` | `none`/`saved`/`applied`/`negative` → `interview`; never downgrades `interview`/`offer`/`accepted`/`turned_down` |
| `rejected` | any → `negative` |
| `ghosted` | `applied`/`interview` → `negative` |
| `message_*`, `offer`, `other` | no change |

`offer` does not move the state to `offer`, and nothing moves it to `accepted`/`turned_down`: PATCH those manually. A scan also ghosts an `applied`/`interview` offer automatically when its listing disappears.

## Offers

```sh
# search (all params optional; limit max 200)
curl -s "$B/offers?q=site+reliability&include_hidden=true"
curl -s "$B/offers?has_application=true&sort=recent_event&order=desc"
curl -s "$B/offers?application_state=applied,interview&company_id=2"
# detail: events, state_changes, notes, contacts, attachments, provenance
curl -s $B/offers/7

# import (URL alone → metadata extracted; or explicit fields)
curl -s -X POST $B/offers/import -H "$J" -d '{"url":"https://jobs.lever.co/acme/123"}'
curl -s -X POST $B/offers/import -H "$J" -d '{"company":"Acme","title":"SRE","location":"Paris","url":"https://..."}'
# → 201 {"offer_id":3,"created":true}; 200 created:false if URL already known
# 422 metadata_incomplete|metadata_unavailable → response has "metadata"; ask the user, retry with fields

# manual state / fields (state change is recorded in state_changes, no event)
curl -s -X PATCH $B/offers/7 -H "$J" -d '{"application_state":"accepted"}'
curl -s -X PATCH $B/offers/7 -H "$J" -d '{"hidden":true}'
```

List items include `company_name`, `application_state`, `staleness{level,days}`, `interview_count`, `interview_dates`, `last_event_at`, `title_affinity`, `remote_policy`.

## Events (timeline)

```sh
curl -s -X POST $B/offers/7/events -H "$J" \
  -d '{"type":"cv_sent","description":"via Lever","occurred_at":"2026-12-09"}'
# → {"event":{...},"application_state":"applied","state_changed":true}
curl -s -X PATCH  $B/offers/7/events/12 -H "$J" -d '{"description":"fixed"}'   # never recomputes state
curl -s -X DELETE $B/offers/7/events/12                                        # never recomputes state
```

`occurred_at` accepts `YYYY-MM-DD`, `YYYY-MM-DDTHH:MM`, RFC3339; omitted = now; may be backdated or future.

## Notes

```sh
curl -s -X POST $B/notes -H "$J" -d '{"entity_type":"offer","entity_id":7,"body":"call back Monday","pinned_event_id":4}'
curl -s "$B/notes?entity_type=company&entity_id=2"
```

`entity_type`: `offer` | `company`. `pinned_event_id` optional.

## Contacts

```sh
curl -s -X POST $B/offers/7/contacts -H "$J" -d '{"name":"Marie Dupont","role":"Recruiter","link":"mailto:marie@acme.example"}'
curl -s -X PATCH $B/offers/7/contacts/4 -H "$J" -d '{"role":"Hiring manager","link":null}'
curl -s -X DELETE $B/offers/7/contacts/4
```

`name` required; `link` must be absolute `http`, `https`, `mailto` or `tel`; `null`/empty clears role/link.

## Documents (PDF only, ≤ 2 MiB)

```sh
curl -s -X POST $B/offers/7/attachments -F file=@/path/cv-2026.pdf -F kind=cv
curl -s $B/documents                                   # every distinct file + which offers use it
curl -s -o out.pdf $B/offers/7/attachments/3/file      # download
curl -s -X DELETE $B/offers/7/attachments/3            # detach (needs user's yes)
```

Errors: `400 unsupported_file_type` (no `%PDF-` header), `413 file_too_large`, `409 already_attached` (same bytes already on this offer).

## Companies

`GET /companies?q=acme`, `GET /companies/:id` (offers, notes, possible duplicates), `POST /companies {"name","website"}`, `PATCH /companies/:id`. Merge (`POST /companies/:id/merge {"into_id"}`) and delete only after explicit user confirmation.

## Interview prep

```sh
curl -s $B/interview-entries                             # grouped by category
curl -s -X POST $B/interview-entries -H "$J" \
  -d '{"question":"Tell me about a production incident.","category":"Behavioural","answer":"**Situation**\n..."}'
curl -s -X PATCH $B/interview-entries/3 -H "$J" -d '{"answer":"...","category":null}'
curl -s -X DELETE $B/interview-entries/3                 # needs user's yes
```

`question` required and non-blank; `answer` is markdown (stored as text, `""` clears); `category` free-form, trimmed, non-blank string or `null`; `display_order` integer or `null`. `answer_format` can't be patched.

## Housekeeping

```sh
curl -s "$B/offers?incomplete=true"                                   # offers missing company/title (incomplete_reason set)
curl -s -X POST $B/offers/7/repair -H "$J" -d '{"company_id":2,"title":"Site Reliability Engineer","location":"Paris"}'
curl -s "$B/offers?hidden_only=true"                                  # list hidden; default lists exclude them
curl -s -X PATCH $B/offers/7 -H "$J" -d '{"hidden":false}'
curl -s "$B/offers/7/snapshot-diff?from=7&to=9"                       # line diff between two description versions (ids from offer detail `snapshots`)
curl -s -X POST $B/offers/7/merge -H "$J" -d '{"into_id":12}'        # only after explicit user confirmation
curl -s -X POST $B/offers/7/split -H "$J" -d '{"provenance_ids":[4,5],"title":"SRE - Payments"}'
curl -s -X POST $B/companies/9/merge -H "$J" -d '{"into_id":2}'       # only after explicit user confirmation
curl -s -X POST $B/notes -H "$J" -d '{"entity_type":"company","entity_id":2,"body":"values remote-first"}'
```

`repair` needs `company_id` (find via `GET /companies?q=`, or `POST /companies`) and `title`; it is rejected for offers that aren't incomplete. Merge moves events, notes, documents, contacts and state history into the kept offer and deletes the absorbed row, so confirm direction (`:id` is absorbed into `into_id`). Backup: `jobwatch --db <db> backup <dest>` (CLI, destination must not exist).

## Errors

`{"error":{"code","message"}}`. Common: `validation_failed` (400), `invalid_json` (400, unknown field), `not_found` (404), `unsupported_media_type` (415, missing JSON content type), `forbidden_host` (403, request not addressed to localhost).

## CLI companions

`jobwatch --db <path> scan` · `list [--app-state S] [--offer-state S]` · `import <url|json|file>` · `add-source <url> --name N` · `backup <dest>` (dest must not exist) · `vacuum` (server stopped). `--db` is a global flag; use the same path the server uses.
