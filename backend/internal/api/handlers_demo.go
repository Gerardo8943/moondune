package api

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/Gerardo8943/moondune/backend/internal/config"
	"github.com/Gerardo8943/moondune/backend/internal/conjunction"
	"github.com/Gerardo8943/moondune/backend/internal/propagator"
)

// DemoHandler triggers an artificial conjunction in memory for live demonstrations.
type DemoHandler struct {
	cfg      config.Config
	engine   *propagator.Engine
	detector *conjunction.Detector
}

// NewDemoHandler constructs a protected handler for demo conjunction injection.
func NewDemoHandler(cfg config.Config, engine *propagator.Engine, detector *conjunction.Detector) *DemoHandler {
	return &DemoHandler{
		cfg:      cfg,
		engine:   engine,
		detector: detector,
	}
}

type demoConjunctionRequest struct {
	DistanceKm  float64 `json:"distance_km"`
	DurationSec int     `json:"duration_sec"`
}

// TriggerConjunction validates demo mode + X-Demo-Token and forces two active satellites into a close pass.
func (h *DemoHandler) TriggerConjunction(w http.ResponseWriter, r *http.Request) {
	if !h.cfg.EnableDemoMode {
		writeJSONError(w, http.StatusForbidden, "demo mode is disabled")
		return
	}

	providedToken := r.Header.Get("X-Demo-Token")
	if h.cfg.DemoToken == "" || subtle.ConstantTimeCompare([]byte(providedToken), []byte(h.cfg.DemoToken)) != 1 {
		writeJSONError(w, http.StatusUnauthorized, "invalid or missing X-Demo-Token")
		return
	}

	req := demoConjunctionRequest{
		DistanceKm:  3.5,
		DurationSec: 45,
	}
	if r.Body != nil {
		var body demoConjunctionRequest
		err := json.NewDecoder(r.Body).Decode(&body)
		if err != nil && !errors.Is(err, io.EOF) {
			writeJSONError(w, http.StatusBadRequest, "invalid JSON request body")
			return
		}
		if body.DistanceKm > 0 {
			req.DistanceKm = body.DistanceKm
		}
		if body.DurationSec > 0 {
			req.DurationSec = body.DurationSec
		}
	}

	snap := h.engine.Snapshot()
	if len(snap.Positions) < 2 {
		writeJSONError(w, http.StatusServiceUnavailable, "at least two propagated satellites are required")
		return
	}

	// Pick two satellites that are currently far apart (avoid picking two docked modules).
	satA := snap.Positions[0].NoradID
	satB := snap.Positions[1].NoradID
	base := snap.Positions[0]
	for _, candidate := range snap.Positions[1:] {
		dx := candidate.X - base.X
		dy := candidate.Y - base.Y
		dz := candidate.Z - base.Z
		if dx*dx+dy*dy+dz*dz > 100*100 {
			satB = candidate.NoradID
			break
		}
	}
	if satA > satB {
		satA, satB = satB, satA
	}

	expiresAt := h.detector.InjectDemo(satA, satB, req.DistanceKm, time.Duration(req.DurationSec)*time.Second)

	writeJSON(w, http.StatusCreated, map[string]any{
		"sat_a_norad_id": satA,
		"sat_b_norad_id": satB,
		"distance_km":    req.DistanceKm,
		"expires_at":     expiresAt,
	})
}
