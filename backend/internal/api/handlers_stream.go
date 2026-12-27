package api

import (
	"net/http"

	"github.com/Gerardo8943/moondune/backend/internal/conjunction"
	"github.com/Gerardo8943/moondune/backend/internal/propagator"
	"github.com/Gerardo8943/moondune/backend/internal/sse"
)

// StreamHandler serves live 1Hz orbital positions and active conjunctions over Server-Sent Events (SSE).
type StreamHandler struct {
	hub      *sse.Hub
	engine   *propagator.Engine
	detector *conjunction.Detector
}

// NewStreamHandler constructs an SSE handler backed by the shared broadcast hub.
func NewStreamHandler(hub *sse.Hub, engine *propagator.Engine, detector *conjunction.Detector) *StreamHandler {
	return &StreamHandler{
		hub:      hub,
		engine:   engine,
		detector: detector,
	}
}

// ServeHTTP upgrades the HTTP response to an SSE stream until the client disconnects.
func (h *StreamHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSONError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch, unsubscribe := h.hub.Subscribe()
	defer unsubscribe()

	// Send the latest available snapshot immediately so clients render without waiting 1 second.
	snap := h.engine.Snapshot()
	if len(snap.Positions) > 0 {
		if frame, err := sse.BuildTickEvent(snap.Timestamp, snap.Positions, h.detector.ActivePairs()); err == nil {
			_, _ = w.Write(frame)
			flusher.Flush()
		}
	}

	for {
		select {
		case <-r.Context().Done():
			return
		case frame, open := <-ch:
			if !open {
				return
			}
			if _, err := w.Write(frame); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}
