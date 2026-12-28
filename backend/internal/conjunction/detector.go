package conjunction

import (
	"context"
	"fmt"
	"sync"
	"time"

	db "github.com/Gerardo8943/moondune/backend/db/sqlc"
	"github.com/Gerardo8943/moondune/backend/internal/propagator"
)

const (
	dockedMaxDistanceKm    = 2.0
	dockedMaxRelVelocityKm = 0.05
	dbHeartbeatInterval    = 10 * time.Second
)

// ActivePair describes an active close approach detected on the latest tick.
type ActivePair struct {
	AlertID        int64   `json:"alert_id"`
	SatA           int32   `json:"sat_a"`
	SatB           int32   `json:"sat_b"`
	DistanceKm     float64 `json:"distance_km"`
	RelVelocityKms float64 `json:"rel_velocity_kms"`
	IsDemo         bool    `json:"is_demo"`
}

// EvaluateResult summarizes one 1Hz conjunction check tick.
type EvaluateResult struct {
	Positions     []propagator.SatPosition
	Active        []ActivePair
	NewAlerts     int
	DockedIgnored int
}

type demoOverride struct {
	SatA       int32
	SatB       int32
	DistanceKm float64
	ExpiresAt  time.Time
}

type cachedAlert struct {
	AlertID       int64
	MinDistanceKm float64
	LastSyncedAt  time.Time
}

// Detector evaluates each propagation snapshot for close approaches and persists alerts.
type Detector struct {
	queries     *db.Queries
	thresholdKm float64
	cellSizeKm  float64

	mu           sync.RWMutex
	demo         *demoOverride
	activePairs  []ActivePair
	activeByPair map[[2]int32]cachedAlert
}

// NewDetector creates a conjunction detector with the given distance threshold and grid cell size.
func NewDetector(queries *db.Queries, thresholdKm, cellSizeKm float64) *Detector {
	if thresholdKm <= 0 {
		thresholdKm = 10.0
	}
	if cellSizeKm < thresholdKm {
		cellSizeKm = 25.0
	}
	return &Detector{
		queries:      queries,
		thresholdKm:  thresholdKm,
		cellSizeKm:   cellSizeKm,
		activeByPair: make(map[[2]int32]cachedAlert),
	}
}

// HydrateActive loads existing open alerts from PostgreSQL so stale alerts auto-resolve if separated.
func (d *Detector) HydrateActive(ctx context.Context) error {
	if d.queries == nil {
		return nil
	}
	rows, err := d.queries.ListAlerts(ctx, db.ListAlertsParams{
		Column1: "open",
		Limit:   200,
	})
	if err != nil {
		return err
	}

	d.mu.Lock()
	for _, r := range rows {
		d.activeByPair[[2]int32{r.SatANoradID, r.SatBNoradID}] = cachedAlert{
			AlertID:       r.ID,
			MinDistanceKm: r.MinDistanceKm,
			LastSyncedAt:  r.LastSeenAt.Time,
		}
	}
	d.mu.Unlock()
	return nil
}

// InjectDemo temporarily places two satellites within distanceKm of each other so the real detector triggers.
func (d *Detector) InjectDemo(satA, satB int32, distanceKm float64, duration time.Duration) time.Time {
	if satA > satB {
		satA, satB = satB, satA
	}
	if distanceKm <= 0 {
		distanceKm = 3.5
	}
	if duration <= 0 {
		duration = 45 * time.Second
	}

	expiresAt := time.Now().UTC().Add(duration)
	d.mu.Lock()
	d.demo = &demoOverride{
		SatA:       satA,
		SatB:       satB,
		DistanceKm: distanceKm,
		ExpiresAt:  expiresAt,
	}
	d.mu.Unlock()
	return expiresAt
}

// isDockedPair returns true when two objects are co-located (<100m apart) with virtually zero
// relative velocity, which indicates docked modules of the same spacecraft (e.g., ISS + Nauka/Poisk).
func isDockedPair(distanceKm, relVelocityKms float64) bool {
	return distanceKm < dockedMaxDistanceKm && relVelocityKms < dockedMaxRelVelocityKm
}

// EvaluateTick runs the spatial grid on a snapshot, persists new/ongoing alerts, and ignores docked modules.
func (d *Detector) EvaluateTick(ctx context.Context, snap propagator.Snapshot) (EvaluateResult, error) {
	positions, demoPairs := d.applyDemoOverride(snap.Positions, snap.Timestamp)
	candidates := FindClosePairs(positions, d.thresholdKm, d.cellSizeKm)

	active := make([]ActivePair, 0, len(candidates))
	newAlerts := 0
	dockedIgnored := 0

	for _, cand := range candidates {
		a := positions[cand.IndexA]
		b := positions[cand.IndexB]
		if a.NoradID == b.NoradID {
			continue
		}

		satA, satB := a.NoradID, b.NoradID
		if satA > satB {
			satA, satB = satB, satA
		}
		isDemo := demoPairs[[2]int32{satA, satB}]

		if !isDemo && isDockedPair(cand.DistanceKm, cand.RelVelocityKms) {
			dockedIgnored++
			continue
		}

		var alertID int64
		if d.queries != nil {
			pairKey := [2]int32{satA, satB}
			d.mu.RLock()
			cached, exists := d.activeByPair[pairKey]
			d.mu.RUnlock()

			needsDBSync := !exists ||
				cand.DistanceKm < cached.MinDistanceKm-0.05 ||
				snap.Timestamp.Sub(cached.LastSyncedAt) >= dbHeartbeatInterval

			if needsDBSync {
				row, err := d.queries.UpsertActiveConjunctionAlert(ctx, db.UpsertActiveConjunctionAlertParams{
					SatANoradID:    satA,
					SatBNoradID:    satB,
					MinDistanceKm:  cand.DistanceKm,
					ThresholdKm:    d.thresholdKm,
					RelVelocityKms: cand.RelVelocityKms,
					IsDemo:         isDemo,
				})
				if err != nil {
					return EvaluateResult{Positions: positions}, fmt.Errorf("upsert conjunction alert (%d, %d): %w", satA, satB, err)
				}
				alertID = row.ID

				d.mu.Lock()
				d.activeByPair[pairKey] = cachedAlert{
					AlertID:       row.ID,
					MinDistanceKm: row.MinDistanceKm,
					LastSyncedAt:  snap.Timestamp,
				}
				d.mu.Unlock()

				if row.Inserted {
					newAlerts++
					action := "created"
					note := fmt.Sprintf("Initial distance %.2f km (threshold %.2f km)", cand.DistanceKm, d.thresholdKm)
					if isDemo {
						action = "demo_injected"
					}
					_ = d.queries.InsertAuditLog(ctx, db.InsertAuditLogParams{
						AlertID: alertID,
						Action:  action,
						Actor:   "system",
						Note:    note,
					})
				}
			} else {
				alertID = cached.AlertID
			}
		}

		active = append(active, ActivePair{
			AlertID:        alertID,
			SatA:           satA,
			SatB:           satB,
			DistanceKm:     cand.DistanceKm,
			RelVelocityKms: cand.RelVelocityKms,
			IsDemo:         isDemo,
		})
	}

	seen := make(map[[2]int32]struct{}, len(active))
	for _, ap := range active {
		seen[[2]int32{ap.SatA, ap.SatB}] = struct{}{}
	}

	var separated []cachedAlert
	d.mu.Lock()
	for k, cached := range d.activeByPair {
		if _, ok := seen[k]; !ok {
			separated = append(separated, cached)
			delete(d.activeByPair, k)
		}
	}
	d.activePairs = active
	d.mu.Unlock()

	if d.queries != nil {
		for _, sep := range separated {
			if _, err := d.queries.TransitionAlertStatus(ctx, db.TransitionAlertStatusParams{
				ID:     sep.AlertID,
				Status: "resolved",
			}); err == nil {
				_ = d.queries.InsertAuditLog(ctx, db.InsertAuditLogParams{
					AlertID: sep.AlertID,
					Action:  "auto_resolved",
					Actor:   "system",
					Note:    "Objects separated beyond conjunction threshold",
				})
			}
		}
	}

	return EvaluateResult{
		Positions:     positions,
		Active:        active,
		NewAlerts:     newAlerts,
		DockedIgnored: dockedIgnored,
	}, nil
}

// ActivePairs returns the close pairs detected in the most recent tick.
func (d *Detector) ActivePairs() []ActivePair {
	d.mu.RLock()
	defer d.mu.RUnlock()

	out := make([]ActivePair, len(d.activePairs))
	copy(out, d.activePairs)
	return out
}

func (d *Detector) applyDemoOverride(positions []propagator.SatPosition, now time.Time) ([]propagator.SatPosition, map[[2]int32]bool) {
	d.mu.Lock()
	demo := d.demo
	if demo != nil && !now.Before(demo.ExpiresAt) {
		d.demo = nil
		demo = nil
	}
	d.mu.Unlock()

	if demo == nil || len(positions) < 2 {
		return positions, nil
	}

	idxA, idxB := -1, -1
	for i, p := range positions {
		if p.NoradID == demo.SatA {
			idxA = i
		} else if p.NoradID == demo.SatB {
			idxB = i
		}
	}
	if idxA == -1 || idxB == -1 {
		return positions, nil
	}

	// Copy the slice so we never mutate the propagator's shared snapshot.
	adjusted := make([]propagator.SatPosition, len(positions))
	copy(adjusted, positions)
	adjusted[idxB].X = adjusted[idxA].X + demo.DistanceKm
	adjusted[idxB].Y = adjusted[idxA].Y
	adjusted[idxB].Z = adjusted[idxA].Z

	demoPairs := map[[2]int32]bool{
		{demo.SatA, demo.SatB}: true,
	}
	return adjusted, demoPairs
}
