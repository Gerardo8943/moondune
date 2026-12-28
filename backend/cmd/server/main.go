package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	db "github.com/Gerardo8943/moondune/backend/db/sqlc"
	"github.com/Gerardo8943/moondune/backend/internal/api"
	"github.com/Gerardo8943/moondune/backend/internal/config"
	"github.com/Gerardo8943/moondune/backend/internal/conjunction"
	"github.com/Gerardo8943/moondune/backend/internal/propagator"
	"github.com/Gerardo8943/moondune/backend/internal/sse"
	"github.com/Gerardo8943/moondune/backend/internal/tle"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to create db pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	queries := db.New(pool)

	items, source, err := tle.FetchManyOrFallback(ctx, cfg.TLEURLs, cfg.TLESeedPath)
	if err != nil {
		log.Fatalf("failed to load TLE catalog: %v", err)
	}
	if err := tle.SyncToDB(ctx, pool, queries, items); err != nil {
		log.Fatalf("failed to sync TLE catalog to db: %v", err)
	}
	log.Printf("loaded %d orbital objects from %s", len(items), source)

	hub := sse.NewHub()
	detector := conjunction.NewDetector(queries, 10.0, 25.0)
	if err := detector.HydrateActive(ctx); err != nil {
		log.Printf("warning: failed to hydrate open alerts: %v", err)
	}
	engine := propagator.NewEngine(items, time.Second)
	engine.SetOnTick(func(snap propagator.Snapshot) {
		tickCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()

		res, evalErr := detector.EvaluateTick(tickCtx, snap)
		if evalErr != nil {
			log.Printf("conjunction check error: %v", evalErr)
			return
		}
		if res.NewAlerts > 0 {
			log.Printf("NEW conjunction alert(s): %d (active=%d, docked_ignored=%d)", res.NewAlerts, len(res.Active), res.DockedIgnored)
		}

		frame, frameErr := sse.BuildTickEvent(snap.Timestamp, res.Positions, res.Active)
		if frameErr != nil {
			log.Printf("SSE frame build error: %v", frameErr)
			return
		}
		hub.Broadcast(frame)
	})
	engine.Start(ctx)

	tle.StartPeriodicRefresh(ctx, 6*time.Hour, cfg.TLEURLs, cfg.TLESeedPath, pool, queries, func(updated []tle.LoadedTLE, src string, syncErr error) {
		if syncErr != nil {
			log.Printf("periodic TLE refresh failed: %v", syncErr)
			return
		}
		engine.UpdateCatalog(updated)
		log.Printf("refreshed %d satellites from %s", len(updated), src)
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.NewRouter(cfg, pool, queries, engine, detector, hub),
		ReadHeaderTimeout: 5 * time.Second,
		// WriteTimeout is intentionally omitted so long-lived SSE streams stay open.
	}

	go func() {
		log.Printf("moondune backend listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
