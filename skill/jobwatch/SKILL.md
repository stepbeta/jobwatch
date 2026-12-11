---
name: jobwatch
description: Set up, run and use JobWatch (github.com/stepbeta/jobwatch), a local self-hosted job-search tracker, to log job applications and their events (CV sent, recruiter reply, interview, rejection, ghosted), contacts, PDF documents (CV, cover letter), the interview-prep FAQ, job sources (add, edit, remove, scan) and search settings (title terms, places, remote policy, staleness). Use whenever the user mentions jobwatch, tracking or logging an application, "I applied to X", a recruiter or interviewer reply, an interview, a rejection, attaching a CV, a pipeline overview, interview questions or STAR answers, adding or scanning ATS boards (Lever, Ashby, Greenhouse, Welcome to the Jungle), or tuning which titles or locations match, even without saying "jobwatch". Also installs the binary (pinned, checksum-verified), runs it in the background and offers updates.
license: Apache-2.0
compatibility: Requires Python 3 (standard library only) to run scripts/jobwatch_ctl.py, network access to GitHub releases to download the JobWatch binary, and the ability to run that binary on Linux, macOS or Windows. On hosts without Python 3, follow references/manual-install.md.
---

# JobWatch

JobWatch is a single Go binary: web UI + REST API + one SQLite file, all on localhost. It scans job boards by itself, but it has **no connection to where applications are actually submitted** (Lever, Ashby, WTTJ, email...). Whatever happens after the user clicks "apply" only exists in JobWatch because the user tells you. Your job is to turn what they say ("applied to Qonto yesterday through Lever, recruiter is Marie") into correct records, and to keep the picture current.

Helper script: `scripts/jobwatch_ctl.py` (in this skill's directory). It prints JSON and handles locating, installing, starting and update checks, so you don't improvise those steps.

## 1. Bootstrap (every time the skill activates)

1. Choose a Python 3 interpreter: try `python3 --version`, then `python --version`, then `py -3 --version`, and keep the first candidate that reports Python 3. Commands below write `<python>` - substitute the interpreter you found (`py -3` on Windows). If no candidate reports Python 3, use the [manual install fallback](references/manual-install.md) instead of the helper.
2. `<python> scripts/jobwatch_ctl.py locate` - looks in the current folder first, then PATH.
3. **Not found** → offer to install. Look up the latest tag with `check-update --force` (or `gh release list -R stepbeta/jobwatch -L 1`), tell the user the exact version, and install only after they agree:
   `<python> scripts/jobwatch_ctl.py install --version vX.Y.Z --dest <dir>`
   The version is always an explicit tag, never `latest`, so the install is reproducible; the script verifies the sha256 from the release's `sha256sums.txt` and refuses on mismatch. Default `--dest` is the current folder; ask if they'd rather have it somewhere on PATH.
4. **Found** → `<python> scripts/jobwatch_ctl.py start` (idempotent: if the server already answers on :8080 it just reports that). It runs `jobwatch serve` detached and waits for `/api/health`.
   - The database is a single file, and a bare `jobwatch serve` creates `./jobwatch.db` relative to wherever it runs, so launching from another folder silently gives an empty tracker. `start` therefore always passes an explicit `--db` (order: `--db` flag, the path remembered from last time, `./jobwatch.db`). **Tell the user which db path is in use**, and if `./jobwatch.db` exists and differs from the remembered one, ask which they mean.
   - Give them the UI URL (`http://127.0.0.1:8080`) once it's up.
   - Port busy but not JobWatch → pass `--port`.
5. **Update check, throttled**: `<python> scripts/jobwatch_ctl.py check-update` (cached 24h; offline failures are non-fatal). If `offer` is true, say "vX is available (you have vY)" with the release's one-line changelog (`gh release view vX -R stepbeta/jobwatch`) and ask. Do this at a natural pause, not mid-task.
   - **Accept** → the safe sequence matters because migrations are forward-only: `stop` the server → `jobwatch backup <db-dir>/jobwatch-YYYY-MM-DD.bkp` (destination must not exist) → `install --version vX --dest <folder of the current binary>` → `start`. Confirm with `status`.
   - **Decline** → `decline --version vX` so you don't ask again until a newer release exists.
   - Binary lives on PATH in a root-owned folder → install elsewhere and tell the user, don't sudo.

Don't ask the user permission for read-only steps (locate, check-update, status). Do ask before downloading, upgrading, or stopping a server.

Only the helper needs Python. If the host runs the JobWatch binary but has no Python 3, fall back to [manual install](references/manual-install.md) for the download, checksum and server start; it is not the default path.

## 2. Talking to the app

Use the REST API with `curl` (`http://127.0.0.1:8080/api`, JSON in/out, always send `Content-Type: application/json` on JSON bodies). Read `references/api.md` for the endpoint cheat sheet before your first write; the full upstream docs are `docs/API.md` and `docs/DATA-MODEL.md` in the repo if something isn't covered. Errors come back as `{"error":{"code","message"}}` - read the message, it usually names the fix.

Prefer the API over the CLI for tracking; the CLI (`jobwatch scan`, `list`, `import`, `add-source`) is for discovery, and requires stopping nothing, but `vacuum` needs the server stopped.

## 3. Tracking applications

An application is an **offer** plus its **timeline events**. The state is driven mostly by events, so record what happened rather than setting the state directly:

| User says | Do |
|---|---|
| "I applied to X" / "sent my CV" | find or create the offer, then event `cv_sent` (→ state `applied`) |
| "recruiter wrote me" / "they replied" | `message_received` |
| "I followed up" | `message_sent` |
| "interview on Thursday" / "had my screen" | `interview` (→ state `interview`; future dates are fine) |
| "they rejected me" | `rejected` (→ `negative`) |
| "never heard back" | `ghosted` (→ `negative`, only from applied/interview) |
| got an offer / accepted / declined it | `offer` event, then PATCH `application_state` to `accepted` or `turned_down` (events don't move those) |
| bookmarking, not applied yet | PATCH `application_state: "saved"` |

Steps for a new application:

1. **Find the offer first**: `GET /offers?q=<title words>&include_hidden=true` and/or `GET /companies?q=<name>`. Scanned offers may already exist; reusing them keeps history and avoids duplicates. Ask if several match.
2. **Otherwise import**: `POST /offers/import` with the posting URL (JobWatch extracts company/title itself) or explicit `company`+`title`(+`location`, `url`, `description`). On `422 metadata_incomplete/unavailable`, ask the user for the missing fields and retry with them.
3. **Record the event with the real date.** Users report things after the fact, so pass `occurred_at` (`YYYY-MM-DD` or RFC3339) converted from "yesterday"/"last Tuesday"; today's date is in your context. Put the channel in `description` ("via Lever", "recruiter screen with Marie, 30 min"). The source system isn't a field - the posting URL and event descriptions are where it lives.
4. **Echo back** what you recorded in one line (offer, event, resulting state) so mistakes are caught.

Event edits/deletes never recompute state; if you correct a wrong event, also check the state and fix it with PATCH if needed.

Don't invent facts. If the user didn't give a date, company, or outcome, ask or default `occurred_at` to now only when "just now" is plausible.

Destructive or irreversible calls (`DELETE`, offer/company `merge`, `split`, detaching a document) need the user's explicit yes first, naming the exact record. Never merge "duplicates" on your own; `possible_duplicates` is advisory.

## 4. Contacts and documents

- **Contacts** hang off an offer: `POST /offers/:id/contacts` with `name` (required), `role`, `link` (must be `mailto:`, `tel:` or http(s)). Pull names/emails out of messages the user pastes, and confirm before saving. Contacts never change state.
- **Documents** are PDFs (max 2 MiB, content must start with `%PDF-`) attached with a multipart upload and `kind` = `cv` | `cover_letter` | `other`. Ask which file and which kind if unclear; the same bytes can be attached to many offers (stored once). If a file is too large or isn't a PDF, say so and suggest compressing/exporting rather than renaming. Attaching creates no event, so log `cv_sent` separately if it was actually sent.
- To see what's attached where: `GET /documents`.

## 5. Interview prep

A personal FAQ of questions with the user's own answer in markdown (`/interview-entries`, optional free-form `category`). STAR (Situation, Task, Action, Result) is encouraged, not required. Read `references/interview-prep.md` before coaching or drafting.

The one hard rule: answers must come from the user's real experience. Ask for the story, then structure and tighten it into STAR; never fabricate incidents, metrics or outcomes to fill gaps. Mark gaps visibly (e.g. `_Result: ?_`) so they can complete them.

## 6. Looking things up

Answer questions about what's already tracked from the API; don't guess from memory of the conversation.

- **"Did I send a CV to company X?"** `GET /companies?q=X`. If several companies match (names aren't unique, and a company can be known under aliases, e.g. "Acme" vs "Acme SAS" vs "Acme France"), list them with their offer counts and ask which one; don't merge them mentally. Then `GET /offers?company_id=N&include_hidden=true` and read each offer's detail. Report two separate facts: **sent** = a `cv_sent` event (with its date and description) and **attached** = a PDF in `attachments` (with `kind`). They are independent: attaching a file creates no event, so a CV can be attached without ever being marked sent, and `cv_sent` can exist with no file. Say which of the two you found rather than collapsing them.
- **"Did I use this CV in any application?"** (user gives a PDF path) Compute its SHA-256 (`shasum -a 256 file.pdf`) and look for it in `GET /documents`, which lists every stored file once with all offers/companies using it and the `kind` used. An exact hash match = the same bytes. If there is none, don't conclude "never used": a re-exported CV differs by a single byte. Compare against stored documents by `pdf.title`, `pdf.page_count`, `pdf.creation_date` and filename, and if `pdftotext` is available, compare the text of candidates (download via `download_url`). Report matches as "identical file" vs "probably the same CV, different export" with the evidence, and let the user decide.
- **Contacts and notes can't be searched across offers**: the tool exposes them per offer only, so "which company does Marie work for?" has no direct query. Say so plainly. A best-effort answer is possible by reading the offer details of the user's active applications (`GET /offers?has_application=true&include_hidden=true`, plus `application_state=saved`) and matching names there; tell the user that this covers only those offers and that a miss is not proof of absence. Don't read the database file directly.

## 7. Reviewing the search

When asked "where do I stand" / "what needs follow-up":
- `GET /offers?has_application=true&sort=recent_event` for the pipeline; group by `application_state`.
- Each offer carries `staleness` (`ok`/`warn`/`stale`) and `interview_dates`; surface stale applications and upcoming interviews first, and suggest a concrete next step (follow-up message, ghosted event, prep entry for that company's likely questions).
- New discoveries: `jobwatch scan` (CLI, scans all enabled sources) then `GET /offers?sort=first_seen&order=desc&limit=20` - filter on `title_affinity`/`remote_accepted` as the user's profile dictates.

## 8. Sources and search settings

Sources (what gets scanned) and the search profile (which titles, places and remote policies score well) are stored in the database, so both are fully manageable through the API; only UI cosmetics (theme, columns, page size) live in the browser and can't be changed from here. Read `references/sources-and-settings.md` before the first call. Traps it covers, because each one silently loses data:
- `PATCH /sources/:id` **replaces** `config`; `PUT /search-profiles/:id` **replaces** all terms. Always GET, modify, send back the full object.
- Check what exists before adding. The `409` only catches an identical URL, so for a request like "add linear as an ashby source" match existing sources by name/slug first, build the canonical board URL from the type, and treat a scan with `fetched: 0` or an error as "wrong slug", not success (see "Loose requests" in the reference). Duplicate terms or aliases give `400`; resolve place names to ids via `GET /places` rather than guessing.
- Scans are polite and slow by design; run them in the background, report new/disappeared/**ghosted** counts (ghosting closes applications), and never work around a `blocked` source.
- Prefer disabling a source over deleting it; deleting a source, place or profile value needs an explicit yes.
- Show the effect of a profile change (affinities before/after on a few offers) so the user can judge it.

## 9. Housekeeping

Keep the data clean when the user asks, or when you hit the symptom while doing something else. Details and calls are in `references/api.md` ("Housekeeping"). Anything that merges, splits, deletes or rewrites needs the user's explicit yes, naming the records.
- **Incomplete offers** (a scan found no company or title; hidden from normal lists): `GET /offers?incomplete=true`, ask the user for the missing company/title, then `POST /offers/:id/repair`.
- **Hide / unhide** an offer the user isn't interested in: `PATCH {"hidden": true}`. It changes nothing else (no event, no state).
- **Duplicates**: offer detail lists advisory `possible_duplicates`; show them, never merge on your own.
- **"Did the posting change?"**: `snapshots` and `snapshot_diff` on the offer detail, or `/offers/:id/snapshot-diff?from=&to=`.
- **Company notes** (things about the employer rather than one application): `POST /notes` with `entity_type: "company"`. Company rename and merge also exist.
- **Backup / export**: `jobwatch --db <db> backup <dest>` writes a validated copy including all PDFs; the destination must not exist, so use a dated name. This is also the only export; there is no CSV endpoint, so produce a summary from the API if they want one.

## 10. Boundaries

- Everything is local; never send the user's application data, contacts or documents to any external service. Network use is limited to GitHub for releases.
- The server has no authentication and must stay on loopback; never use `--unsafe-bind` or `--addr 0.0.0.0` unless the user explicitly insists, and warn them first.
- Don't read the SQLite file directly or edit it; go through the API/CLI so state history stays consistent.
- Summaries stay concise; the UI is there for browsing, so link it rather than dumping long tables.
