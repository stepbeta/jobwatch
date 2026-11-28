-- 0019_offer_contacts: people attached to an offer (OpenSpec change
-- offer-contacts).
--
-- Additive only: one new table and its index. job_offers and every existing
-- child table are untouched, so this migration needs no table rebuild, no
-- FTS rebuild and causes no ID churn.
--
-- offer_contacts keeps one row per person the user talks to about an offer.
-- The name is required; role and link are optional and stored as NULL when
-- empty. Links are validated by the API before they reach this table; the
-- database stores them verbatim and never fetches them.
--
-- The foreign key cascades so deleting an offer (only possible as the
-- absorbed row of an explicit merge) can never leave a contact pointing at a
-- missing offer.
--
-- Rollback: drop the table, or restore the pre-migration backup written by
-- `jobwatch backup` before 0019 was applied.

CREATE TABLE offer_contacts (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    offer_id   INTEGER NOT NULL REFERENCES job_offers(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    role       TEXT,
    link       TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX idx_offer_contacts_offer ON offer_contacts(offer_id);
