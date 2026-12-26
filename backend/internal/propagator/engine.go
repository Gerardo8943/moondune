package propagator

import (
	"context"
	"sync"
	"time"

	"github.com/Gerardo8943/moondune/backend/internal/tle"
)

// SatPosition holds the propagated ECI state of a satellite at a given instant.
type SatPosition struct {
	NoradID    int32   `json:"norad_id"`
	Name       string  `json:"name"`
	ObjectType string  `json:"object_type"`
	X          float64 `json:"x_km"`
	Y          float64 `json:"y_km"`
	Z          float64 `json:"z_km"`
	VX         float64 `json:"vx_kms"`
	VY         float64 `json:"vy_kms"`
	VZ         float64 `json:"vz_kms"`
	AltKm      float64 `json:"alt_km"`
}

// Snapshot represents an immutable propagation frame for all tracked objects.
type Snapshot struct {
	Timestamp time.Time
	Positions []SatPosition
}

// Engine propagates TLE orbital states in memory on a fixed interval using SGP4.
type Engine struct {
	mu       sync.RWMutex
	catalog  []tle.LoadedTLE
	snapshot Snapshot
	interval time.Duration
	onTick   func(Snapshot)
}

// NewEngine creates a propagator engine initialized with the given TLE catalog.
func NewEngine(initial []tle.LoadedTLE, interval time.Duration) *Engine {
	if interval <= 0 {
		interval = time.Second
	}
	copied := make([]tle.LoadedTLE, len(initial))
	copy(copied, initial)

	return &Engine{
		catalog:  copied,
		interval: interval,
	}
}

// SetOnTick registers an optional callback invoked after each propagation step.
func (e *Engine) SetOnTick(fn func(Snapshot)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.onTick = fn
}

// UpdateCatalog replaces the active TLE list safely (used by periodic TLE refreshes).
func (e *Engine) UpdateCatalog(items []tle.LoadedTLE) {
	copied := make([]tle.LoadedTLE, len(items))
	copy(copied, items)

	e.mu.Lock()
	e.catalog = copied
	e.mu.Unlock()
}

// Start runs an immediate propagation step and then ticks at the configured interval until ctx is canceled.
func (e *Engine) Start(ctx context.Context) {
	snap := e.StepAt(time.Now().UTC())
	e.notify(snap)

	ticker := time.NewTicker(e.interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case tickTime := <-ticker.C:
				snap := e.StepAt(tickTime.UTC())
				e.notify(snap)
			}
		}
	}()
}

func (e *Engine) notify(snap Snapshot) {
	e.mu.RLock()
	fn := e.onTick
	e.mu.RUnlock()

	if fn != nil {
		fn(snap)
	}
}

// StepAt propagates every object in the catalog to timestamp t and swaps the active snapshot.
// Computation happens outside the write lock (double buffering) so readers never stall.
func (e *Engine) StepAt(t time.Time) Snapshot {
	e.mu.RLock()
	catalog := e.catalog
	e.mu.RUnlock()

	nextPositions := make([]SatPosition, 0, len(catalog))
	for _, item := range catalog {
		eci, err := item.TLE.FindPositionAtTime(t)
		if err != nil {
			// Skip decayed or numerically unstable TLEs instead of aborting the whole tick.
			continue
		}
		_, _, altKm := eci.ToGeodetic()
		nextPositions = append(nextPositions, SatPosition{
			NoradID:    int32(item.TLE.SatelliteNumber),
			Name:       item.TLE.Name,
			ObjectType: item.ObjectType,
			X:          eci.Position.X,
			Y:          eci.Position.Y,
			Z:          eci.Position.Z,
			VX:         eci.Velocity.X,
			VY:         eci.Velocity.Y,
			VZ:         eci.Velocity.Z,
			AltKm:      altKm,
		})
	}

	nextSnap := Snapshot{
		Timestamp: t,
		Positions: nextPositions,
	}

	e.mu.Lock()
	e.snapshot = nextSnap
	e.mu.Unlock()

	return nextSnap
}

// Snapshot returns the latest propagated frame safely for concurrent readers.
func (e *Engine) Snapshot() Snapshot {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.snapshot
}

// Count returns the number of TLE objects currently loaded in the engine.
func (e *Engine) Count() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return len(e.catalog)
}
