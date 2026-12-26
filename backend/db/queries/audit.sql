-- name: InsertAuditLog :exec
INSERT INTO alert_audit_logs (alert_id, action, actor, note)
VALUES ($1, $2, $3, $4);

-- name: ListAuditLogsByAlert :many
SELECT id, alert_id, action, actor, note, created_at
FROM alert_audit_logs
WHERE alert_id = $1
ORDER BY created_at DESC;