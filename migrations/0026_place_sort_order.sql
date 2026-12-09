-- 0026_place_sort_order: keep timezones after countries in the tree.
--
-- 0024 created the timezones under the globe with sort orders 80-83.
-- 0025 moved them under Europe without changing those orders, so they
-- interleaved with the country rows (Portugal is also 80). Data-only,
-- additive in effect: names, parents, aliases and values are unchanged.
-- Rollback is the pre-migration backup.

UPDATE places
SET sort_order = CASE id
    WHEN 300 THEN 110 -- Central European Time
    WHEN 301 THEN 120 -- UTC+1
    WHEN 302 THEN 130 -- UTC+2
    WHEN 303 THEN 140 -- European time zones
END
WHERE id IN (300, 301, 302, 303);
