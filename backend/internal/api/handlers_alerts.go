package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	db "github.com/Gerardo8943/moondune/backend/db/sqlc"
	"github.com/jackc/pgx/v5"
)

// AlertsHandler exposes endpoints to inspect and transition conjunction alerts.
type AlertsHandler struct {
	queries *db.Queries
}

// NewAlertsHandler constructs an AlertsHandler backed by sqlc queries.
func NewAlertsHandler(queries *db.Queries) *AlertsHandler {
	return &AlertsHandler{queries: queries}
}

type alertResponse struct {
	ID             int64      `json:"id"`
	SatANoradID    int32      `json:"sat_a_norad_id"`
	SatAName       string     `json:"sat_a_name"`
	SatBNoradID    int32      `json:"sat_b_norad_id"`
	SatBName       string     `json:"sat_b_name"`
	Status         string     `json:"status"`
	MinDistanceKm  float64    `json:"min_distance_km"`
	ThresholdKm    float64    `json:"threshold_km"`
	RelVelocityKms float64    `json:"rel_velocity_kms"`
	IsDemo         bool       `json:"is_demo"`
	FirstSeenAt    time.Time  `json:"first_seen_at"`
	LastSeenAt     time.Time  `json:"last_seen_at"`
	AckedAt        *time.Time `json:"acked_at,omitempty"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
}

type transitionAlertRequest struct {
	Status string `json:"status"`
	Actor  string `json:"actor"`
	Note   string `json:"note"`
}

type auditLogResponse struct {
	ID        int64     `json:"id"`
	AlertID   int64     `json:"alert_id"`
	Action    string    `json:"action"`
	Actor     string    `json:"actor"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

// List returns persisted conjunction alerts, optionally filtered by ?status=open|acked|resolved.
func (h *AlertsHandler) List(w http.ResponseWriter, r *http.Request) {
	statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))
	if statusFilter != "" && statusFilter != "open" && statusFilter != "acked" && statusFilter != "resolved" {
		writeJSONError(w, http.StatusBadRequest, "invalid status filter; expected open, acked, or resolved")
		return
	}

	limit := int32(50)
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		if parsed, err := strconv.Atoi(rawLimit); err == nil && parsed > 0 {
			if parsed > 200 {
				parsed = 200
			}
			limit = int32(parsed)
		}
	}

	rows, err := h.queries.ListAlerts(r.Context(), db.ListAlertsParams{
		Column1: statusFilter,
		Limit:   limit,
	})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list alerts")
		return
	}

	items := make([]alertResponse, 0, len(rows))
	for _, row := range rows {
		item := alertResponse{
			ID:             row.ID,
			SatANoradID:    row.SatANoradID,
			SatAName:       row.SatAName,
			SatBNoradID:    row.SatBNoradID,
			SatBName:       row.SatBName,
			Status:         row.Status,
			MinDistanceKm:  row.MinDistanceKm,
			ThresholdKm:    row.ThresholdKm,
			RelVelocityKms: row.RelVelocityKms,
			IsDemo:         row.IsDemo,
			FirstSeenAt:    row.FirstSeenAt.Time,
			LastSeenAt:     row.LastSeenAt.Time,
		}
		if row.AckedAt.Valid {
			t := row.AckedAt.Time
			item.AckedAt = &t
		}
		if row.ResolvedAt.Valid {
			t := row.ResolvedAt.Time
			item.ResolvedAt = &t
		}
		items = append(items, item)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"count": len(items),
	})
}

// Transition updates an alert's lifecycle status to acked or resolved and writes an audit entry.
func (h *AlertsHandler) Transition(w http.ResponseWriter, r *http.Request) {
	alertID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || alertID <= 0 {
		writeJSONError(w, http.StatusBadRequest, "invalid alert id")
		return
	}

	var req transitionAlertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	req.Status = strings.TrimSpace(req.Status)
	if req.Status != "acked" && req.Status != "resolved" {
		writeJSONError(w, http.StatusBadRequest, "status must be acked or resolved")
		return
	}

	actor := strings.TrimSpace(req.Actor)
	if actor == "" {
		actor = "operator"
	}

	updated, err := h.queries.TransitionAlertStatus(r.Context(), db.TransitionAlertStatusParams{
		ID:     alertID,
		Status: req.Status,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "alert not found")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "failed to update alert status")
		return
	}

	if err := h.queries.InsertAuditLog(r.Context(), db.InsertAuditLogParams{
		AlertID: updated.ID,
		Action:  req.Status,
		Actor:   actor,
		Note:    strings.TrimSpace(req.Note),
	}); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "alert updated, but failed to write audit log")
		return
	}

	resp := map[string]any{
		"id":     updated.ID,
		"status": updated.Status,
	}
	if updated.AckedAt.Valid {
		resp["acked_at"] = updated.AckedAt.Time
	}
	if updated.ResolvedAt.Valid {
		resp["resolved_at"] = updated.ResolvedAt.Time
	}
	writeJSON(w, http.StatusOK, resp)
}

// Audit returns the chronological audit trail for a given alert ID.
func (h *AlertsHandler) Audit(w http.ResponseWriter, r *http.Request) {
	alertID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || alertID <= 0 {
		writeJSONError(w, http.StatusBadRequest, "invalid alert id")
		return
	}

	rows, err := h.queries.ListAuditLogsByAlert(r.Context(), alertID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to load audit logs")
		return
	}

	items := make([]auditLogResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, auditLogResponse{
			ID:        row.ID,
			AlertID:   row.AlertID,
			Action:    row.Action,
			Actor:     row.Actor,
			Note:      row.Note,
			CreatedAt: row.CreatedAt.Time,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"count": len(items),
	})
}
