CREATE TABLE IF NOT EXISTS satellites (
    norad_id    INTEGER PRIMARY KEY,
    name        TEXT NOT NULL,
    object_type TEXT NOT NULL DEFAULT 'UNKNOWN', -- PAYLOAD | DEBRIS | ROCKET_BODY | UNKNOWN
    tle_line1   TEXT NOT NULL,
    tle_line2   TEXT NOT NULL,
    epoch_utc   TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS conjunction_alerts (
    id              BIGSERIAL PRIMARY KEY,
    sat_a_norad_id  INTEGER NOT NULL REFERENCES satellites(norad_id) ON DELETE CASCADE,
    sat_b_norad_id  INTEGER NOT NULL REFERENCES satellites(norad_id) ON DELETE CASCADE,
    status          TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'acked', 'resolved')),
    min_distance_km DOUBLE PRECISION NOT NULL,
    threshold_km    DOUBLE PRECISION NOT NULL,
    rel_velocity_kms DOUBLE PRECISION NOT NULL DEFAULT 0,
    is_demo         BOOLEAN NOT NULL DEFAULT FALSE,
    first_seen_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    acked_at        TIMESTAMPTZ,
    resolved_at     TIMESTAMPTZ,
    CONSTRAINT chk_canonical_pair CHECK (sat_a_norad_id < sat_b_norad_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_active_conjunction_pair
    ON conjunction_alerts (sat_a_norad_id, sat_b_norad_id)
    WHERE status IN ('open', 'acked');

CREATE INDEX IF NOT EXISTS idx_conjunction_alerts_status
    ON conjunction_alerts (status, last_seen_at DESC);

CREATE TABLE IF NOT EXISTS alert_audit_logs (
    id          BIGSERIAL PRIMARY KEY,
    alert_id    BIGINT NOT NULL REFERENCES conjunction_alerts(id) ON DELETE CASCADE,
    action      TEXT NOT NULL, -- created | updated_distance | acked | resolved | demo_injected
    actor       TEXT NOT NULL DEFAULT 'system',
    note        TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_alert_id
    ON alert_audit_logs (alert_id, created_at DESC);