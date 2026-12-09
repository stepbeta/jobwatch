-- 0025_single_fit_value: collapse place values to one employment-fit value.
--
-- The two-axis model built by 0024 (live = would I be based there,
-- window = can I work from there) is superseded: the profile accepts or
-- rejects the detected remote policy separately, so the score only needs
-- one answer, "how plausible is it that an employer based in this place
-- can employ me?". Recreate search_profile_places without the axis
-- column and reseed the default profile from the fit ladder.
--
-- The graph and aliases are untouched. Old axis values are deliberately
-- not copied: `live` was a residence penalty, and copying it would make a
-- remote German employer score negative, the opposite of the intent.
-- Cities, timezones and most countries store no row and inherit.
--
-- Rollback: restore the pre-migration backup; the previous binary owns
-- the two-axis table.
--
-- Ladder: France 50; Europe/EMEA 35; UK/Switzerland 25; globe 20;
-- APAC/LATAM/North America/Asia/Oceania/US/Canada 0. `Paris` inherits
-- France 50, `Berlin` inherits Europe 35, `CET` inherits Europe 35.

DROP TABLE search_profile_places;

-- Timezones belong under the region they describe, so their fit inherits
-- the region (CET is Europe's 35) instead of the globe's 20.
UPDATE places SET parent_id = 2
WHERE id IN (300, 301, 302, 303);

CREATE TABLE search_profile_places (
    profile_id INTEGER NOT NULL REFERENCES search_profiles(id) ON DELETE CASCADE,
    place_id   INTEGER NOT NULL REFERENCES places(id) ON DELETE CASCADE,
    value      INTEGER NOT NULL CHECK (value BETWEEN -100 AND 100),
    PRIMARY KEY (profile_id, place_id)
);

CREATE INDEX idx_search_profile_places_place
    ON search_profile_places(place_id);

WITH seed(place_id, value) AS (
    VALUES
        (10, 50),  -- France
        (2,  35),  -- Europe
        (3,  35),  -- EMEA
        (11, 25),  -- United Kingdom
        (19, 25),  -- Switzerland
        (1,  20),  -- Globe
        (4,  0),   -- APAC
        (5,  0),   -- LATAM
        (6,  0),   -- North America
        (7,  0),   -- Asia
        (8,  0),   -- Oceania
        (20, 0),   -- United States
        (21, 0)    -- Canada
)
INSERT INTO search_profile_places(profile_id, place_id, value)
SELECT p.id, seed.place_id, seed.value
FROM seed, search_profiles p
WHERE p.is_default = 1;
