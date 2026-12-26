package propagator

import (
	"context"
	"math"
	"sync"
	"testing"
	"time"

	"github.com/Gerardo8943/moondune/backend/internal/tle"
)

func TestEnginePropagatesAndIsRaceFree(t *testing.T) {
	items, err := tle.LoadFromFile("../../data/seed_tle.txt", "PAYLOAD")
	if err != nil {
		t.Fatalf("failed to load seed TLEs: %v", err)
	}
	if len(items) == 0 {
		t.Fatal("expected non-empty seed catalog")
	}

	engine := NewEngine(items, 20*time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	// Simulate concurrent readers while the engine ticks at high frequency under -race.
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 25; j++ {
				_ = engine.Snapshot()
				time.Sleep(5 * time.Millisecond)
			}
		}()
	}

	engine.Start(ctx)
	time.Sleep(80 * time.Millisecond)
	cancel()
	wg.Wait()

	snap := engine.Snapshot()
	if len(snap.Positions) == 0 {
		t.Fatal("expected propagated satellite positions in snapshot")
	}

	first := snap.Positions[0]
	radiusKm := math.Sqrt(first.X*first.X + first.Y*first.Y + first.Z*first.Z)
	// LEO satellites orbit roughly between 6500 km and 8500 km from Earth's center.
	if radiusKm < 6400 || radiusKm > 45000 {
		t.Fatalf("unexpected orbital radius for %s: %.2f km", first.Name, radiusKm)
	}
}
