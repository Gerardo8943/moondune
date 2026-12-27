package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Gerardo8943/moondune/backend/internal/config"
	"github.com/Gerardo8943/moondune/backend/internal/conjunction"
	"github.com/Gerardo8943/moondune/backend/internal/propagator"
	"github.com/Gerardo8943/moondune/backend/internal/tle"
)

func TestDemoHandlerAuthAndInjection(t *testing.T) {
	items, err := tle.LoadFromFile("../../data/seed_tle.txt", "PAYLOAD")
	if err != nil {
		t.Fatalf("failed to load seed TLEs: %v", err)
	}

	engine := propagator.NewEngine(items, time.Second)
	engine.StepAt(time.Now().UTC())
	detector := conjunction.NewDetector(nil, 10.0, 25.0)

	// 1. Disabled demo mode -> 403 Forbidden.
	disabledHandler := NewDemoHandler(config.Config{EnableDemoMode: false, DemoToken: "secret"}, engine, detector)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/demo/conjunction", nil)
	rec := httptest.NewRecorder()
	disabledHandler.TriggerConjunction(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when demo mode disabled, got %d", rec.Code)
	}

	// 2. Missing/wrong token -> 401 Unauthorized.
	enabledHandler := NewDemoHandler(config.Config{EnableDemoMode: true, DemoToken: "secret"}, engine, detector)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/demo/conjunction", nil)
	rec = httptest.NewRecorder()
	enabledHandler.TriggerConjunction(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when token missing, got %d", rec.Code)
	}

	// 3. Valid token -> 201 Created.
	body := bytes.NewBufferString(`{"distance_km":2.5,"duration_sec":30}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/demo/conjunction", body)
	req.Header.Set("X-Demo-Token", "secret")
	rec = httptest.NewRecorder()
	enabledHandler.TriggerConjunction(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 with valid token, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	if resp["distance_km"] != 2.5 {
		t.Fatalf("expected distance_km=2.5, got %v", resp["distance_km"])
	}
}
