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

	start := time.Now().UTC()
	snapAtStart := engine.StepAt(start)
	var expectedStart SatPosition
	for _, p := range snapAtStart.Positions {
		if p.NoradID == first.NoradID {
			expectedStart = p
			break
		}
	}

	points, periodMin, ok := engine.PredictOrbit(first.NoradID, start, 90)
	if !ok || len(points) != 91 || periodMin < 85 {
		t.Fatalf("PredictOrbit failed: ok=%v len=%d period=%.2f", ok, len(points), periodMin)
	}

	// Point 0 must match the live SGP4 position at start within 1 meter (0.001 km).
	dStart := math.Sqrt(
		math.Pow(points[0][0]-expectedStart.X, 2) +
			math.Pow(points[0][1]-expectedStart.Y, 2) +
			math.Pow(points[0][2]-expectedStart.Z, 2),
	)
	if dStart > 0.001 {
		t.Fatalf("orbit point[0] diverged from live position by %.6f km", dStart)
	}

	// After 1 full orbital period, the trajectory should close near point[0] (Earth rotation stays in ECI).
	end := points[len(points)-1]
	dClosure := math.Sqrt(
		math.Pow(end[0]-points[0][0], 2) +
			math.Pow(end[1]-points[0][1], 2) +
			math.Pow(end[2]-points[0][2], 2),
	)
	if dClosure > 150 {
		t.Fatalf("orbit did not close after 1 period (%.2f min): gap=%.2f km", periodMin, dClosure)
	}
	t.Logf("verified %s: period=%.2f min, start_err=%.6f km, 1-orbit closure_gap=%.2f km", first.Name, periodMin, dStart, dClosure)
}
