-- 0020_application_timeline: add an append-only application-state history,
-- a denormalized stage-entry time on the offer, and per-state age rules
-- (openspec change application-timeline).
--
-- state_changes records every real application-state transition. It is
-- written by the same transaction that changes job_offers.application_state;
-- a write that leaves the state unchanged records nothing. Deleting the
-- causing event keeps the history row (event_id becomes NULL). Deleting an
-- offer removes its history.
--
-- job_offers.state_changed_at is the effective time of the current stage.
-- It is written in the same transaction as the matching history row. The
-- one-time Go backfill in internal/db fills it for existing data.
--
-- application_age_rules holds one row per application state. `clock` is
-- `state` (time in the current state) or `activity` (time since the later of
-- entering the state and the last event). Zero thresholds disable that
-- level. The seed matches docs/USAGE.md:
--   applied     14 / 30 days in state
--   interview    7 / 14 days since last activity
--   offer        5 / 10 days in state
--   saved, none and terminal states disabled.
--
-- Rollback: every object is additive and ignored by the previous binary;
-- restoring the pre-migration backup removes the tables and column.

ALTER TABLE job_offers ADD COLUMN state_changed_at TEXT;

CREATE TABLE state_changes (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    offer_id     INTEGER NOT NULL REFERENCES job_offers(id) ON DELETE CASCADE,
    from_state   TEXT NOT NULL,
    to_state     TEXT NOT NULL,
    occurred_at  TEXT NOT NULL,
    recorded_at  TEXT NOT NULL,
    source       TEXT NOT NULL CHECK (source IN ('manual', 'event', 'scan', 'merge', 'migration')),
    event_id     INTEGER REFERENCES events(id) ON DELETE SET NULL
);

CREATE INDEX idx_state_changes_offer
    ON state_changes(offer_id, occurred_at, id);

CREATE TABLE application_age_rules (
    state            TEXT PRIMARY KEY,
    clock            TEXT NOT NULL CHECK (clock IN ('state', 'activity')),
    warn_after_days  INTEGER NOT NULL DEFAULT 0 CHECK (warn_after_days >= 0),
    stale_after_days INTEGER NOT NULL DEFAULT 0 CHECK (stale_after_days >= 0),
    updated_at       TEXT NOT NULL
);

INSERT INTO application_age_rules(state, clock, warn_after_days, stale_after_days, updated_at)
VALUES
    ('none',       'state',    0,  0, strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    ('saved',      'state',    0,  0, strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    ('applied',    'state',   14, 30, strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    ('interview',  'activity', 7, 14, strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    ('offer',      'state',    5, 10, strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    ('accepted',   'state',    0,  0, strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    ('turned_down','state',    0,  0, strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    ('negative',   'state',    0,  0, strftime('%Y-%m-%dT%H:%M:%SZ', 'now'));
