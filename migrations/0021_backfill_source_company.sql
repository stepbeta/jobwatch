-- 0021_backfill_source_company: declare the company on existing
-- single-employer sources (OpenSpec change source-company-attribution).
--
-- A source that already has a company declaration is left alone. A source
-- without one gains config.company only when every usable offer attached to
-- it resolves to exactly one company; the value is that company's current
-- display name. Sources with no offers, only incomplete offers or offers from
-- several companies keep their config unchanged and rely on the source-form
-- warning.
--
-- The update is data-only and idempotent: json_valid guards malformed config,
-- the json_extract IS NULL predicate skips an existing declaration, and a
-- second run matches no row. Every other config key is preserved.
--
-- Rollback: remove the added config.company key, or restore the pre-migration
-- backup written before this migration.

UPDATE sources
SET config_json = json_set(
    config_json,
    '$.company',
    (
        SELECT MIN(c.name)
        FROM job_offer_provenance p
        JOIN job_offers o ON o.id = p.offer_id
        JOIN companies c ON c.id = o.company_id
        WHERE p.source_id = sources.id
        GROUP BY p.source_id
        HAVING COUNT(DISTINCT o.company_id) = 1
    )
)
WHERE json_valid(config_json)
  AND json_extract(config_json, '$.company') IS NULL
  AND (
      SELECT COUNT(DISTINCT o.company_id)
      FROM job_offer_provenance p
      JOIN job_offers o ON o.id = p.offer_id
      WHERE p.source_id = sources.id AND o.company_id IS NOT NULL
  ) = 1;
