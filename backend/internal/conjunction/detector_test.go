package conjunction

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/Gerardo8943/moondune/backend/internal/propagator"
)

func TestFindClosePairsMatchesBruteForce(t *testing.T) {
	positions := make([]propagator.SatPosition, 0, 502)

	// Spread 500 satellites far apart across a shell.
	for i := 0; i < 500; i++ {
		angle := float64(i) * 0.13
		positions = append(positions, propagator.SatPosition{
			NoradID: int32(1000 + i),
			X:       7000 * math.Cos(angle),
			Y:       7000 * math.Sin(angle),
			Z:       float64(i%50) * 100,
		})
	}

	// Add an explicit close pair 3 km apart.
	positions = append(positions,
		propagator.SatPosition{NoradID: 9001, X: 6800, Y: 0, Z: 0, VX: 7.5},
		propagator.SatPosition{NoradID: 9002, X: 6803, Y: 0, Z: 0, VX: -7.5},
	)

	thresholdKm := 10.0
	gridPairs := FindClosePairs(positions, thresholdKm, 25.0)

	// Brute-force O(N^2) reference check.
	var bruteCount int
	for i := 0; i < len(positions); i++ {
		for j := i + 1; j < len(positions); j++ {
			dx := positions[i].X - positions[j].X
			dy := positions[i].Y - positions[j].Y
			dz := positions[i].Z - positions[j].Z
			if math.Sqrt(dx*dx+dy*dy+dz*dz) <= thresholdKm {
				bruteCount++
			}
		}
	}

	if len(gridPairs) != bruteCount {
		t.Fatalf("grid found %d pairs, brute force found %d", len(gridPairs), bruteCount)
	}
	if len(gridPairs) == 0 {
		t.Fatal("expected at least the close pair (9001, 9002) to be detected")
	}
}

func TestDockedModulesAreIgnored(t *testing.T) {
	detector := NewDetector(nil, 10.0, 25.0)
	snap := propagator.Snapshot{
		Timestamp: time.Now().UTC(),
		Positions: []propagator.SatPosition{
			// Two docked modules of the same station: ~0.02 km apart, identical velocity.
			{NoradID: 25544, Name: "ISS (ZARYA)", X: 6800.00, Y: 0, Z: 0, VX: 7.66, VY: 0, VZ: 0},
			{NoradID: 49044, Name: "ISS (NAUKA)", X: 6800.02, Y: 0, Z: 0, VX: 7.66, VY: 0, VZ: 0},
		},
	}

	res, err := detector.EvaluateTick(context.Background(), snap)
	if err != nil {
		t.Fatalf("EvaluateTick failed: %v", err)
	}
	if len(res.Active) != 0 || res.DockedIgnored != 1 {
		t.Fatalf("expected docked pair to be ignored, got active=%d dockedIgnored=%d", len(res.Active), res.DockedIgnored)
	}
}

func TestDemoOverrideTriggersAndExpires(t *testing.T) {
	detector := NewDetector(nil, 10.0, 25.0)
	now := time.Now().UTC()

	snap := propagator.Snapshot{
		Timestamp: now,
		Positions: []propagator.SatPosition{
			{NoradID: 25544, Name: "ISS", X: 6800, Y: 0, Z: 0},
			{NoradID: 48274, Name: "CSS", X: -6800, Y: 0, Z: 0},
		},
	}

	// Before demo injection: far apart -> 0 pairs.
	res, err := detector.EvaluateTick(context.Background(), snap)
	if err != nil {
		t.Fatalf("EvaluateTick failed: %v", err)
	}
	if len(res.Active) != 0 {
		t.Fatalf("expected 0 active pairs before demo, got %d", len(res.Active))
	}

	// Inject demo for 30s at 3.5 km distance.
	detector.InjectDemo(25544, 48274, 3.5, 30*time.Second)
	res, err = detector.EvaluateTick(context.Background(), snap)
	if err != nil {
		t.Fatalf("EvaluateTick failed: %v", err)
	}
	if len(res.Active) != 1 || !res.Active[0].IsDemo || math.Abs(res.Active[0].DistanceKm-3.5) > 0.01 {
		t.Fatalf("unexpected active pairs during demo: %+v", res.Active)
	}

	// Simulate tick after expiration -> 0 pairs again.
	snapExpired := snap
	snapExpired.Timestamp = now.Add(35 * time.Second)
	res, err = detector.EvaluateTick(context.Background(), snapExpired)
	if err != nil {
		t.Fatalf("EvaluateTick failed: %v", err)
	}
	if len(res.Active) != 0 {
		t.Fatalf("expected 0 active pairs after demo expiration, got %d", len(res.Active))
	}
}
