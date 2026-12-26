-- name: UpsertActiveConjunctionAlert :one
INSERT INTO conjunction_alerts (
    sat_a_norad_id, sat_b_norad_id, status, min_distance_km, threshold_km, rel_velocity_kms, is_demo
)
VALUES ($1, $2, 'open', $3, $4, $5, $6)
ON CONFLICT (sat_a_norad_id, sat_b_norad_id) WHERE status IN ('open', 'acked')
DO UPDATE SET
    min_distance_km  = LEAST(conjunction_alerts.min_distance_km, EXCLUDED.min_distance_km),
    rel_velocity_kms = EXCLUDED.rel_velocity_kms,
    last_seen_at     = NOW()
RETURNING id, sat_a_norad_id, sat_b_norad_id, status, min_distance_km, threshold_km,
          rel_velocity_kms, is_demo, first_seen_at, last_seen_at, (xmax = 0) AS inserted;

-- name: ListAlerts :many
SELECT
    a.id, a.sat_a_norad_id, sa.name AS sat_a_name,
    a.sat_b_norad_id, sb.name AS sat_b_name,
    a.status, a.min_distance_km, a.threshold_km, a.rel_velocity_kms,
    a.is_demo, a.first_seen_at, a.last_seen_at, a.acked_at, a.resolved_at
FROM conjunction_alerts a
JOIN satellites sa ON sa.norad_id = a.sat_a_norad_id
JOIN satellites sb ON sb.norad_id = a.sat_b_norad_id
WHERE ($1::text = '' OR a.status = $1)
ORDER BY a.last_seen_at DESC
LIMIT $2;

-- name: TransitionAlertStatus :one
UPDATE conjunction_alerts
SET
    status = $2,
    acked_at = CASE WHEN $2 = 'acked' THEN COALESCE(acked_at, NOW()) ELSE acked_at END,
    resolved_at = CASE WHEN $2 = 'resolved' THEN NOW() ELSE resolved_at END
WHERE id = $1
RETURNING id, status, acked_at, resolved_at;