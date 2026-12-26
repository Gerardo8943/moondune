package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Gerardo8943/moondune/backend/internal/propagator"
	"github.com/jackc/pgx/v5/pgxpool"
)

type HealthHandler struct {
	pool   *pgxpool.Pool
	engine *propagator.Engine
}

func NewHealthHandler(pool *pgxpool.Pool, engine *propagator.Engine) *HealthHandler {
	return &HealthHandler{pool: pool, engine: engine}
}

func (h *HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	dbStatus := "up"
	statusCode := http.StatusOK
	overallStatus := "ok"

	if err := h.pool.Ping(ctx); err != nil {
		dbStatus = "down"
		overallStatus = "degraded"
		statusCode = http.StatusServiceUnavailable
	}

	snap := h.engine.Snapshot()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":            overallStatus,
		"db":                dbStatus,
		"satellites_loaded": h.engine.Count(),
		"last_tick":         snap.Timestamp,
	})
}
