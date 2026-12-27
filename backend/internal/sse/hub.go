package sse

import (
	"encoding/json"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/Gerardo8943/moondune/backend/internal/conjunction"
	"github.com/Gerardo8943/moondune/backend/internal/propagator"
)

// Hub manages active SSE subscriber channels and fans out 1Hz orbital tick frames.
type Hub struct {
	mu      sync.RWMutex
	clients map[chan []byte]struct{}
}

// NewHub initializes an empty SSE broadcast hub.
func NewHub() *Hub {
	return &Hub{
		clients: make(map[chan []byte]struct{}),
	}
}

// Subscribe registers a new client channel and returns an unsubscribe cleanup function.
func (h *Hub) Subscribe() (<-chan []byte, func()) {
	// Small buffer absorbs transient network jitter without stalling the 1Hz producer.
	ch := make(chan []byte, 4)

	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()

	unsubscribe := func() {
		h.mu.Lock()
		if _, ok := h.clients[ch]; ok {
			delete(h.clients, ch)
			close(ch)
		}
		h.mu.Unlock()
	}

	return ch, unsubscribe
}

// Broadcast sends a formatted SSE frame to all connected clients without blocking slow consumers.
func (h *Hub) Broadcast(frame []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for ch := range h.clients {
		select {
		case ch <- frame:
		default:
			// Drop frame for slow client so other clients and the 1Hz loop never stall.
		}
	}
}

// ClientCount returns the number of currently subscribed SSE clients.
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

type tickPayload struct {
	TS          string                   `json:"ts"`
	Count       int                      `json:"count"`
	Satellites  [][5]any                 `json:"satellites"`
	ActivePairs []conjunction.ActivePair `json:"active_pairs"`
}

// BuildTickEvent serializes a compact SSE "tick" frame with tuples [norad_id, x_km, y_km, z_km, type_code].
func BuildTickEvent(ts time.Time, positions []propagator.SatPosition, active []conjunction.ActivePair) ([]byte, error) {
	sats := make([][5]any, 0, len(positions))
	for _, p := range positions {
		sats = append(sats, [5]any{
			p.NoradID,
			round2(p.X),
			round2(p.Y),
			round2(p.Z),
			typeCode(p.ObjectType),
		})
	}

	if active == nil {
		active = []conjunction.ActivePair{}
	}

	payload := tickPayload{
		TS:          ts.UTC().Format(time.RFC3339),
		Count:       len(sats),
		Satellites:  sats,
		ActivePairs: active,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal SSE tick payload: %w", err)
	}

	frame := fmt.Sprintf("event: tick\nid: %d\ndata: %s\n\n", ts.UTC().UnixMilli(), data)
	return []byte(frame), nil
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func typeCode(objectType string) int {
	switch objectType {
	case "PAYLOAD":
		return 0
	case "DEBRIS":
		return 1
	case "ROCKET_BODY":
		return 2
	default:
		return 3
	}
}
