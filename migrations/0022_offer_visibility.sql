-- 0022_offer_visibility: add an optional user visibility time
-- (OpenSpec change offers-focus).
--
-- hidden_at is NULL for a visible offer and holds the UTC time the user
-- hid it otherwise. It is independent of offer_state (listing lifecycle)
-- and application_state (application lifecycle). Existing offers are
-- visible.
--
-- Rollback: the column is inert for older code; or restore the
-- pre-migration backup written before this migration.

ALTER TABLE job_offers ADD COLUMN hidden_at TEXT;
