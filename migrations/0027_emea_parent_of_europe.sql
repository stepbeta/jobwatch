-- 0027_emea_parent_of_europe: put Europe under EMEA and reorder the
-- globe's children.
--
-- EMEA is the broader region (Europe, Middle East, Africa), so Europe
-- belongs under it rather than beside it. EMEA and Europe both carry the
-- same explicit fit (35), so inherited values do not change: France stays
-- 50, Berlin 35, CET 35. Data-only on `places`; names, aliases, values and
-- offers are untouched. Rollback is the pre-migration backup.

UPDATE places SET parent_id = 3, sort_order = 10 WHERE id = 2;  -- Europe under EMEA
UPDATE places SET sort_order = 10 WHERE id = 3;                -- EMEA
UPDATE places SET sort_order = 20 WHERE id = 4;                -- APAC
UPDATE places SET sort_order = 30 WHERE id = 5;                -- LATAM
UPDATE places SET sort_order = 40 WHERE id = 6;                -- North America
