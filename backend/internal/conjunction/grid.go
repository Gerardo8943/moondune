package conjunction

import (
	"math"

	"github.com/Gerardo8943/moondune/backend/internal/propagator"
)

// CellKey identifies a 3D cube in the spatial hash grid.
type CellKey struct {
	X, Y, Z int
}

// CandidatePair represents two satellites within the conjunction distance threshold.
type CandidatePair struct {
	IndexA         int
	IndexB         int
	DistanceKm     float64
	RelVelocityKms float64
}

func cellFor(pos propagator.SatPosition, cellSizeKm float64) CellKey {
	return CellKey{
		X: int(math.Floor(pos.X / cellSizeKm)),
		Y: int(math.Floor(pos.Y / cellSizeKm)),
		Z: int(math.Floor(pos.Z / cellSizeKm)),
	}
}

// FindClosePairs uses a 3D spatial hash grid to find pairs within thresholdKm in ~O(N) time
// instead of checking all N*(N-1)/2 pairs.
func FindClosePairs(positions []propagator.SatPosition, thresholdKm, cellSizeKm float64) []CandidatePair {
	if len(positions) < 2 || thresholdKm <= 0 {
		return nil
	}
	if cellSizeKm < thresholdKm {
		cellSizeKm = thresholdKm
	}

	grid := make(map[CellKey][]int, len(positions))
	for i, pos := range positions {
		key := cellFor(pos, cellSizeKm)
		grid[key] = append(grid[key], i)
	}

	thresholdSq := thresholdKm * thresholdKm
	var pairs []CandidatePair

	for i, a := range positions {
		base := cellFor(a, cellSizeKm)
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				for dz := -1; dz <= 1; dz++ {
					neighbor := CellKey{X: base.X + dx, Y: base.Y + dy, Z: base.Z + dz}
					for _, j := range grid[neighbor] {
						// Only check j > i so each pair is evaluated at most once.
						if j <= i {
							continue
						}
						b := positions[j]
						rx := a.X - b.X
						ry := a.Y - b.Y
						rz := a.Z - b.Z
						distSq := rx*rx + ry*ry + rz*rz
						if distSq > thresholdSq {
							continue
						}

						dvx := a.VX - b.VX
						dvy := a.VY - b.VY
						dvz := a.VZ - b.VZ
						pairs = append(pairs, CandidatePair{
							IndexA:         i,
							IndexB:         j,
							DistanceKm:     math.Sqrt(distSq),
							RelVelocityKms: math.Sqrt(dvx*dvx + dvy*dvy + dvz*dvz),
						})
					}
				}
			}
		}
	}

	return pairs
}
