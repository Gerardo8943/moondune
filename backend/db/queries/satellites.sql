-- name: UpsertSatellite :exec
INSERT INTO satellites (norad_id, name, object_type, tle_line1, tle_line2, epoch_utc, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, NOW())
ON CONFLICT (norad_id) DO UPDATE SET
    name = EXCLUDED.name,
    object_type = EXCLUDED.object_type,
    tle_line1 = EXCLUDED.tle_line1,
    tle_line2 = EXCLUDED.tle_line2,
    epoch_utc = EXCLUDED.epoch_utc,
    updated_at = NOW();

-- name: ListSatellites :many
SELECT norad_id, name, object_type, tle_line1, tle_line2, epoch_utc, updated_at
FROM satellites
ORDER BY norad_id ASC
LIMIT $1 OFFSET $2;

-- name: GetSatelliteByNoradID :one
SELECT norad_id, name, object_type, tle_line1, tle_line2, epoch_utc, updated_at
FROM satellites
WHERE norad_id = $1;