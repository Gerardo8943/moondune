package sse

import (
	"strings"
	"testing"
	"time"

	"github.com/Gerardo8943/moondune/backend/internal/conjunction"
	"github.com/Gerardo8943/moondune/backend/internal/propagator"
)

func TestHubSubscribeBroadcastAndUnsubscribe(t *testing.T) {
	hub := NewHub()

	ch, unsubscribe := hub.Subscribe()
	if hub.ClientCount() != 1 {
		t.Fatalf("expected 1 client, got %d", hub.ClientCount())
	}

	frame, err := BuildTickEvent(
		time.Unix(1735000000, 0).UTC(),
		[]propagator.SatPosition{
			{NoradID: 25544, ObjectType: "PAYLOAD", X: 6800.1234, Y: -120.567, Z: 400.1},
		},
		[]conjunction.ActivePair{
			{AlertID: 1, SatA: 25544, SatB: 48274, DistanceKm: 3.5, IsDemo: true},
		},
	)
	if err != nil {
		t.Fatalf("BuildTickEvent failed: %v", err)
	}

	text := string(frame)
	if !strings.Contains(text, "event: tick\n") || !strings.Contains(text, `"satellites":[[25544,6800.12,-120.57,400.1,0]]`) {
		t.Fatalf("unexpected SSE frame format: %s", text)
	}

	hub.Broadcast(frame)

	select {
	case got := <-ch:
		if string(got) != text {
			t.Fatalf("received frame mismatch: %s", string(got))
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for broadcast frame")
	}

	// Fill buffer beyond capacity to verify non-blocking drop for slow consumers.
	for i := 0; i < 10; i++ {
		hub.Broadcast(frame)
	}

	unsubscribe()
	if hub.ClientCount() != 0 {
		t.Fatalf("expected 0 clients after unsubscribe, got %d", hub.ClientCount())
	}
}
