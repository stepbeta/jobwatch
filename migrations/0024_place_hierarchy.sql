-- 0024_place_hierarchy: the place vocabulary for location affinity.
--
-- Replaces the flat location/description term lists with a single-parent
-- hierarchy of globe, regions, countries, cities and timezones, matched
-- through aliases, and per-profile absolute values on the `live` and
-- `window` axes. See internal/places (a later change step) and the
-- `place-preferences` capability spec.
--
-- Additive: three new tables, no existing table, column or row is
-- changed. The legacy location and description rows in
-- search_profile_terms stay in place; the classifier stops reading them
-- in the classification step of this change. Rollback is restoring the
-- pre-migration backup; the previous binary ignores the new tables.
--
-- Seed derivation from the 0015 terms:
--
--   * Only location terms define canonical values (description-only
--     places would take their description weight; every description
--     term also exists in location, so the location value wins).
--   * Countries, regions, timezones and the globe carry their location
--     term weight as an absolute value.
--   * A city carries its parent country's seeded value plus the city's
--     own weight, so a "City, Country" alternative reproduces the old
--     flat sum while charging the city alone:
--       paris        = france 35 + 25 = 60
--       berlin       = germany -20 + -20 = -40
--       new york     = united states -35 + -35 = -70
--   * Cities and countries carry `live`; timezones, the globe and the
--     work regions EMEA/APAC/LATAM carry `window`; Europe carries both
--     because it names a place to live and a work window. Structural
--     regions with no term of their own (North America, Asia, Oceania)
--     carry no value.
--   * Terms that mean the same place share one node: europe / european
--     union / eu, worldwide / global / anywhere, latam / south america,
--     cet / cest / central european time, and the European time-zone
--     phrases.

CREATE TABLE places (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    parent_id  INTEGER REFERENCES places(id),
    name       TEXT NOT NULL,
    kind       TEXT NOT NULL CHECK (kind IN ('globe', 'region', 'country', 'city', 'timezone')),
    sort_order INTEGER NOT NULL DEFAULT 0
);

-- Exactly one root: a partial unique index on the root marker.
CREATE UNIQUE INDEX idx_places_single_root
    ON places((parent_id IS NULL)) WHERE parent_id IS NULL;

CREATE INDEX idx_places_parent
    ON places(parent_id, sort_order);

CREATE TABLE place_aliases (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    place_id         INTEGER NOT NULL REFERENCES places(id) ON DELETE CASCADE,
    alias            TEXT NOT NULL,
    alias_normalized TEXT NOT NULL UNIQUE
);

CREATE INDEX idx_place_aliases_place
    ON place_aliases(place_id);

CREATE TABLE search_profile_places (
    profile_id INTEGER NOT NULL REFERENCES search_profiles(id) ON DELETE CASCADE,
    place_id   INTEGER NOT NULL REFERENCES places(id) ON DELETE CASCADE,
    axis       TEXT NOT NULL CHECK (axis IN ('live', 'window')),
    value      INTEGER NOT NULL CHECK (value BETWEEN -100 AND 100),
    PRIMARY KEY (profile_id, place_id, axis)
);

INSERT INTO places(id, parent_id, name, kind, sort_order) VALUES
    (1,  NULL, 'Globe',                 'globe',    0),
    (2,  1,    'Europe',                'region',   10),
    (3,  1,    'EMEA',                  'region',   20),
    (4,  1,    'APAC',                  'region',   30),
    (5,  1,    'LATAM',                 'region',   40),
    (6,  1,    'North America',         'region',   50),
    (7,  4,    'Asia',                  'region',   60),
    (8,  4,    'Oceania',               'region',   70),
    (10, 2,    'France',                'country',  10),
    (11, 2,    'United Kingdom',        'country',  20),
    (12, 2,    'Germany',               'country',  30),
    (13, 2,    'Spain',                 'country',  40),
    (14, 2,    'Netherlands',           'country',  50),
    (15, 2,    'Belgium',               'country',  60),
    (16, 2,    'Italy',                 'country',  70),
    (17, 2,    'Portugal',              'country',  80),
    (18, 2,    'Poland',                'country',  90),
    (19, 2,    'Switzerland',           'country',  100),
    (20, 6,    'United States',         'country',  10),
    (21, 6,    'Canada',                'country',  20),
    (22, 7,    'India',                 'country',  10),
    (23, 7,    'Japan',                 'country',  20),
    (24, 7,    'China',                 'country',  30),
    (25, 7,    'Singapore',             'country',  40),
    (26, 8,    'Australia',             'country',  10),
    (27, 5,    'Brazil',                'country',  10),
    (28, 5,    'Mexico',                'country',  20),
    (100, 10,  'Paris',                 'city',     10),
    (101, 10,  'Lyon',                  'city',     20),
    (102, 10,  'Nantes',                'city',     30),
    (103, 10,  'Bordeaux',              'city',     40),
    (104, 10,  'Lille',                 'city',     50),
    (105, 10,  'Toulouse',              'city',     60),
    (106, 10,  'Marseille',             'city',     70),
    (107, 10,  'Rennes',                'city',     80),
    (108, 10,  'Grenoble',              'city',     90),
    (109, 10,  'Montpellier',           'city',     100),
    (110, 10,  'Strasbourg',            'city',     110),
    (111, 10,  'Nice',                  'city',     120),
    (112, 10,  'Sophia Antipolis',      'city',     130),
    (120, 11,  'London',                'city',     10),
    (130, 12,  'Berlin',                'city',     10),
    (131, 12,  'Munich',                'city',     20),
    (140, 13,  'Madrid',                'city',     10),
    (141, 13,  'Barcelona',             'city',     20),
    (150, 14,  'Amsterdam',             'city',     10),
    (160, 15,  'Brussels',              'city',     10),
    (170, 16,  'Milan',                 'city',     10),
    (180, 17,  'Lisbon',                'city',     10),
    (190, 18,  'Warsaw',                'city',     10),
    (200, 19,  'Zurich',                'city',     10),
    (210, 20,  'New York',              'city',     10),
    (211, 20,  'San Francisco',         'city',     20),
    (212, 20,  'Seattle',               'city',     30),
    (213, 20,  'Austin',                'city',     40),
    (214, 20,  'Boston',                'city',     50),
    (215, 20,  'Los Angeles',           'city',     60),
    (216, 20,  'Chicago',               'city',     70),
    (217, 20,  'Denver',                'city',     80),
    (220, 21,  'Toronto',               'city',     10),
    (221, 21,  'Vancouver',             'city',     20),
    (222, 21,  'Montreal',              'city',     30),
    (230, 22,  'Bangalore',             'city',     10),
    (231, 22,  'Bengaluru',             'city',     20),
    (240, 23,  'Tokyo',                 'city',     10),
    (250, 26,  'Sydney',                'city',     10),
    (251, 26,  'Melbourne',             'city',     20),
    (300, 1,   'Central European Time', 'timezone', 80),
    (301, 1,   'UTC+1',                 'timezone', 81),
    (302, 1,   'UTC+2',                 'timezone', 82),
    (303, 1,   'European time zones',   'timezone', 83);

INSERT INTO place_aliases(place_id, alias, alias_normalized) VALUES
    (1,   'worldwide',              'worldwide'),
    (1,   'global',                 'global'),
    (1,   'anywhere',               'anywhere'),
    (2,   'europe',                 'europe'),
    (2,   'european union',         'european union'),
    (2,   'eu',                     'eu'),
    (3,   'emea',                   'emea'),
    (4,   'apac',                   'apac'),
    (5,   'latam',                  'latam'),
    (5,   'south america',          'south america'),
    (6,   'north america',          'north america'),
    (7,   'asia',                   'asia'),
    (8,   'oceania',                'oceania'),
    (10,  'france',                 'france'),
    (11,  'united kingdom',         'united kingdom'),
    (11,  'uk',                     'uk'),
    (12,  'germany',                'germany'),
    (13,  'spain',                  'spain'),
    (14,  'netherlands',            'netherlands'),
    (15,  'belgium',                'belgium'),
    (16,  'italy',                  'italy'),
    (17,  'portugal',               'portugal'),
    (18,  'poland',                 'poland'),
    (19,  'switzerland',            'switzerland'),
    (20,  'united states',          'united states'),
    (20,  'usa',                    'usa'),
    (20,  'us',                     'us'),
    (21,  'canada',                 'canada'),
    (22,  'india',                  'india'),
    (23,  'japan',                  'japan'),
    (24,  'china',                  'china'),
    (25,  'singapore',              'singapore'),
    (26,  'australia',              'australia'),
    (27,  'brazil',                 'brazil'),
    (28,  'mexico',                 'mexico'),
    (100, 'paris',                  'paris'),
    (101, 'lyon',                   'lyon'),
    (102, 'nantes',                 'nantes'),
    (103, 'bordeaux',               'bordeaux'),
    (104, 'lille',                  'lille'),
    (105, 'toulouse',               'toulouse'),
    (106, 'marseille',              'marseille'),
    (107, 'rennes',                 'rennes'),
    (108, 'grenoble',               'grenoble'),
    (109, 'montpellier',            'montpellier'),
    (110, 'strasbourg',             'strasbourg'),
    (111, 'nice',                   'nice'),
    (112, 'sophia antipolis',       'sophia antipolis'),
    (120, 'london',                 'london'),
    (130, 'berlin',                 'berlin'),
    (131, 'munich',                 'munich'),
    (140, 'madrid',                 'madrid'),
    (141, 'barcelona',              'barcelona'),
    (150, 'amsterdam',              'amsterdam'),
    (160, 'brussels',               'brussels'),
    (170, 'milan',                  'milan'),
    (180, 'lisbon',                 'lisbon'),
    (190, 'warsaw',                 'warsaw'),
    (200, 'zurich',                 'zurich'),
    (210, 'new york',               'new york'),
    (211, 'san francisco',          'san francisco'),
    (212, 'seattle',                'seattle'),
    (213, 'austin',                 'austin'),
    (214, 'boston',                 'boston'),
    (215, 'los angeles',            'los angeles'),
    (216, 'chicago',                'chicago'),
    (217, 'denver',                 'denver'),
    (220, 'toronto',                'toronto'),
    (221, 'vancouver',              'vancouver'),
    (222, 'montreal',               'montreal'),
    (230, 'bangalore',              'bangalore'),
    (231, 'bengaluru',              'bengaluru'),
    (240, 'tokyo',                  'tokyo'),
    (250, 'sydney',                 'sydney'),
    (251, 'melbourne',              'melbourne'),
    (300, 'central european time',  'central european time'),
    (300, 'cet',                    'cet'),
    (300, 'cest',                   'cest'),
    (301, 'utc 1',                  'utc 1'),
    (302, 'utc 2',                  'utc 2'),
    (303, 'european time zones',    'european time zones'),
    (303, 'eu time zones',          'eu time zones'),
    (303, 'paris time',             'paris time');

WITH seed(place_id, axis, value) AS (
    VALUES
        (1,   'window', 10),
        (2,   'live',   15),
        (2,   'window', 15),
        (3,   'live',   20),
        (3,   'window', 20),
        (4,   'live',   -35),
        (4,   'window', -35),
        (5,   'live',   -35),
        (5,   'window', -35),
        (10,  'live',   35),
        (11,  'live',   -20),
        (12,  'live',   -20),
        (13,  'live',   -15),
        (14,  'live',   -15),
        (15,  'live',   -15),
        (16,  'live',   -15),
        (17,  'live',   -15),
        (18,  'live',   -15),
        (19,  'live',   -15),
        (20,  'live',   -35),
        (21,  'live',   -35),
        (22,  'live',   -35),
        (23,  'live',   -35),
        (24,  'live',   -35),
        (25,  'live',   -35),
        (26,  'live',   -35),
        (27,  'live',   -35),
        (28,  'live',   -35),
        (100, 'live',   60),
        (101, 'live',   60),
        (102, 'live',   60),
        (103, 'live',   60),
        (104, 'live',   60),
        (105, 'live',   60),
        (106, 'live',   60),
        (107, 'live',   60),
        (108, 'live',   60),
        (109, 'live',   60),
        (110, 'live',   60),
        (111, 'live',   60),
        (112, 'live',   60),
        (120, 'live',   -40),
        (130, 'live',   -40),
        (131, 'live',   -40),
        (140, 'live',   -30),
        (141, 'live',   -30),
        (150, 'live',   -30),
        (160, 'live',   -30),
        (170, 'live',   -30),
        (180, 'live',   -30),
        (190, 'live',   -30),
        (200, 'live',   -30),
        (210, 'live',   -70),
        (211, 'live',   -70),
        (212, 'live',   -70),
        (213, 'live',   -70),
        (214, 'live',   -70),
        (215, 'live',   -70),
        (216, 'live',   -70),
        (217, 'live',   -70),
        (220, 'live',   -70),
        (221, 'live',   -70),
        (222, 'live',   -70),
        (230, 'live',   -70),
        (231, 'live',   -70),
        (240, 'live',   -70),
        (250, 'live',   -70),
        (251, 'live',   -70),
        (300, 'window', 10),
        (301, 'window', 10),
        (302, 'window', 10),
        (303, 'window', 10)
)
INSERT INTO search_profile_places(profile_id, place_id, axis, value)
SELECT p.id, seed.place_id, seed.axis, seed.value
FROM seed, search_profiles p
WHERE p.is_default = 1;
