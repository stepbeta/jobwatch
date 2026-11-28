# Design

## Context

See `proposal.md` - Why. The offer page already loads notes, events, documents
and attachments in one `GET /api/offers/{id}` payload, each with its own table
and nested write endpoints. `db.MergeOffers` moves every child row in one
transaction before deleting the absorbed offer. There is no people entity
today; names live in free-text notes.

## Goals / Non-Goals

**Goals:**

- A small, queryable people list per offer that survives merge/split.
- Server-side validation, so a stored link is always safe to render.
- No change to scanning, offer identity or application state.

**Non-Goals:**

- Company-level contact directories or sharing one person across offers.
- Contact history, reminders, or integration with timeline events.
- Fetching links, avatars or email metadata.
- De-duplicating contacts when offers merge.

## Decisions

### A separate table, not JSON on the offer

`offer_contacts` (id, offer_id, name, role, link, created_at, updated_at) keeps
the offer row stable, lets merge move rows with a single `UPDATE`, and makes
"who works at this company" queryable later. A JSON column would need a full
document rewrite on every edit and would not survive merge without parsing.

Alternatives considered: reusing `notes` with a type marker (loses structure and
mixes prose with people); a `contacts` table with company scope (premature — the
user asked per offer, and a person can appear on several offers).

### Name is required, role and link are optional

The name is the identity the user needs; role and link are useful but often
unknown. Empty strings are normalized to NULL, so a blank role never renders as
an empty element.

### Link schemes are validated on write

The handler parses the link with `net/url`, requires an absolute URI and accepts
only `http`, `https`, `mailto` and `tel`. Unknown schemes and relative values
are rejected with `400 validation_failed`. The UI renders a stored link as an
anchor with `rel="noreferrer"` and never fetches it. This keeps a pasted
`javascript:` value from becoming a clickable script in a local page.

Alternatives considered: storing free text (the user cannot click it); allowing
any URL (opens `javascript:` and `data:` links).

### Read in the offer detail, write through nested endpoints

`GET /api/offers/{id}` adds a `contacts` array, matching events and notes, so
the page needs no extra round trip. Writes use
`POST/PATCH/DELETE /api/offers/{id}/contacts[/{contactID}]`, mirroring
attachments. Every write re-reads the contact to return the stored shape.

### Merge moves rows, split does not

`db.MergeOffers` runs `UPDATE offer_contacts SET offer_id = intoID WHERE
offer_id = fromID` inside the existing transaction, alongside events and notes.
No de-duplication: two rows for the same person on the same offer are allowed
and visible, because guessing identity from a name is unreliable. Split creates
a new offer with no contacts and leaves the original untouched.

### Creation order is the display order

Rows are ordered by `created_at, id`. There is no drag-and-drop or manual order
in this change; the list is short and the order is stable across reloads.

## Risks / Trade-offs

- **Duplicate people after a merge.** Two offers may describe the same recruiter
  → the kept offer shows both. Mitigation: the user can delete one; automatic
  matching by name would be wrong for common names.
- **A bad link can still be pasted as text.** Only the `link` field is
  validated; a user can put a URL in the role. Mitigation: role is plain text,
  never rendered as a link.
- **No audit trail.** Editing or deleting a contact leaves no history.
  Mitigation: contacts are reference data, not application history; the
  timeline remains the audit surface for what happened.

## Migration Plan

Additive migration `0019_offer_contacts.sql` creates the table and an index on
`offer_id`. Existing offers get an empty list. Before applying it, take a
`jobwatch backup jobwatch.db.<timestamp>.bkp` of the live database; the CLI's
`BackupBeforeMigrate` additionally writes a validated pre-migration copy.
Rollback is a code revert; the extra table is inert and may be dropped manually.
