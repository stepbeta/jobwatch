-- 0023_drop_fts: remove the FTS5 indexes
-- (OpenSpec change offers-substring-search).
--
-- Offer search is now case-insensitive substring matching over the base
-- columns, so the external-content FTS index and its triggers are dead
-- weight. notes_fts was never queried by the application. The base tables
-- (job_offers, notes) keep every row.
--
-- Dropping a table only moves its pages to the freelist; run
-- `jobwatch vacuum` once to reclaim the space.
--
-- Rollback: restore the pre-migration backup. Recreating the FTS tables on
-- an already-migrated database would need a new migration.

DROP TRIGGER IF EXISTS job_offers_fts_ai;
DROP TRIGGER IF EXISTS job_offers_fts_ad;
DROP TRIGGER IF EXISTS job_offers_fts_au;
DROP TRIGGER IF EXISTS notes_fts_ai;
DROP TRIGGER IF EXISTS notes_fts_ad;
DROP TRIGGER IF EXISTS notes_fts_au;

DROP TABLE IF EXISTS job_offers_fts;
DROP TABLE IF EXISTS notes_fts;
