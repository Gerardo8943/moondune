package api

import (
	"net/http"

	db "github.com/Gerardo8943/moondune/backend/db/sqlc"
	"github.com/Gerardo8943/moondune/backend/internal/config"
	"github.com/Gerardo8943/moondune/backend/internal/conjunction"
	"github.com/Gerardo8943/moondune/backend/internal/propagator"
	"github.com/Gerardo8943/moondune/backend/internal/sse"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewRouter wires all HTTP REST and SSE routes with local development CORS headers.
func NewRouter(
	cfg config.Config,
	pool *pgxpool.Pool,
	queries *db.Queries,
	engine *propagator.Engine,
	detector *conjunction.Detector,
	hub *sse.Hub,
) http.Handler {
	mux := http.NewServeMux()
	satHandler := NewSatellitesHandler(queries, engine)
	alertsHandler := NewAlertsHandler(queries)
	demoHandler := NewDemoHandler(cfg, engine, detector)
	streamHandler := NewStreamHandler(hub, engine, detector)

	mux.Handle("GET /api/v1/health", NewHealthHandler(pool, engine))
	mux.HandleFunc("GET /api/v1/satellites", satHandler.List)
	mux.HandleFunc("GET /api/v1/satellites/{noradId}", satHandler.GetByID)
	mux.HandleFunc("GET /api/v1/satellites/{noradId}/orbit", satHandler.GetOrbit)

	mux.HandleFunc("GET /api/v1/alerts", alertsHandler.List)
	mux.HandleFunc("PATCH /api/v1/alerts/{id}", alertsHandler.Transition)
	mux.HandleFunc("GET /api/v1/alerts/{id}/audit", alertsHandler.Audit)

	mux.HandleFunc("POST /api/v1/demo/conjunction", demoHandler.TriggerConjunction)
	mux.Handle("GET /api/v1/stream", streamHandler)

	return withCORS(mux)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Demo-Token")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
