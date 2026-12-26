package api

import (
	"net/http"

	db "github.com/Gerardo8943/moondune/backend/db/sqlc"
	"github.com/Gerardo8943/moondune/backend/internal/propagator"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(pool *pgxpool.Pool, queries *db.Queries, engine *propagator.Engine) http.Handler {
	mux := http.NewServeMux()
	satHandler := NewSatellitesHandler(queries)

	mux.Handle("GET /api/v1/health", NewHealthHandler(pool, engine))
	mux.HandleFunc("GET /api/v1/satellites", satHandler.List)
	mux.HandleFunc("GET /api/v1/satellites/{noradId}", satHandler.GetByID)

	return mux
}
