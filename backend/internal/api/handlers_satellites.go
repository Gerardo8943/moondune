package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	db "github.com/Gerardo8943/moondune/backend/db/sqlc"
	"github.com/Gerardo8943/moondune/backend/internal/propagator"
	"github.com/jackc/pgx/v5"
)

type SatellitesHandler struct {
	queries *db.Queries
	engine  *propagator.Engine
}

func NewSatellitesHandler(queries *db.Queries, engine *propagator.Engine) *SatellitesHandler {
	return &SatellitesHandler{queries: queries, engine: engine}
}

type satelliteResponse struct {
	NoradID    int32     `json:"norad_id"`
	Name       string    `json:"name"`
	ObjectType string    `json:"object_type"`
	TleLine1   string    `json:"tle_line1"`
	TleLine2   string    `json:"tle_line2"`
	EpochUTC   time.Time `json:"epoch_utc"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func toSatelliteResponse(s db.Satellite) satelliteResponse {
	return satelliteResponse{
		NoradID:    s.NoradID,
		Name:       s.Name,
		ObjectType: s.ObjectType,
		TleLine1:   s.TleLine1,
		TleLine2:   s.TleLine2,
		EpochUTC:   s.EpochUtc.Time,
		UpdatedAt:  s.UpdatedAt.Time,
	}
}

func (h *SatellitesHandler) List(w http.ResponseWriter, r *http.Request) {
	limit := int32(50)
	offset := int32(0)

	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		if parsed, err := strconv.Atoi(rawLimit); err == nil && parsed > 0 {
			if parsed > 5000 {
				parsed = 5000
			}
			limit = int32(parsed)
		}
	}

	if rawOffset := r.URL.Query().Get("offset"); rawOffset != "" {
		if parsed, err := strconv.Atoi(rawOffset); err == nil && parsed >= 0 {
			offset = int32(parsed)
		}
	}

	rows, err := h.queries.ListSatellites(r.Context(), db.ListSatellitesParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list satellites")
		return
	}

	items := make([]satelliteResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, toSatelliteResponse(row))
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"count": len(items),
	})
}

func (h *SatellitesHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	rawID := r.PathValue("noradId")
	noradID, err := strconv.Atoi(rawID)
	if err != nil || noradID <= 0 {
		writeJSONError(w, http.StatusBadRequest, "invalid noradId")
		return
	}

	sat, err := h.queries.GetSatelliteByNoradID(r.Context(), int32(noradID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "satellite not found")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "failed to load satellite")
		return
	}

	writeJSON(w, http.StatusOK, toSatelliteResponse(sat))
}

// GetOrbit predicts one full orbital trajectory for the requested NORAD satellite.
func (h *SatellitesHandler) GetOrbit(w http.ResponseWriter, r *http.Request) {
	rawID := r.PathValue("noradId")
	noradID, err := strconv.Atoi(rawID)
	if err != nil || noradID <= 0 {
		writeJSONError(w, http.StatusBadRequest, "invalid noradId")
		return
	}

	points, periodMin, ok := h.engine.PredictOrbit(int32(noradID), time.Now().UTC(), 90)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "satellite orbit not loaded in engine")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"norad_id":   noradID,
		"period_min": periodMin,
		"points":     points,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
