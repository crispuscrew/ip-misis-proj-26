package model

import (
	"math"
	"testing"

	"github.com/user/stockpile-sim/internal/generator"
)

// With a single trip, every distance-based estimate must collapse to that
// trip's grade across the whole grid — the single weight cancels out. This
// holds for nearest, IDW and the new Gaussian kernel (block averaging is
// cell-local by design and is exercised separately).
func TestSingleTripGlobalMethods(t *testing.T) {
	trips := []generator.Trip{{ID: 1, X: 50, Y: 30, AuGrade: 4.2, Weight: 90}}
	for _, m := range []string{"nearest", "idw", "gaussian"} {
		bm := Build(trips, 100, 60, 10, 6, m)
		for j := 0; j < bm.NY; j++ {
			for i := 0; i < bm.NX; i++ {
				if math.Abs(bm.Cells[j][i].AuGrade-4.2) > 1e-6 {
					t.Fatalf("%s: cell[%d][%d] grade = %v, want 4.2", m, j, i, bm.Cells[j][i].AuGrade)
				}
			}
		}
	}
}

// The Gaussian kernel must produce a strictly smoother field than nearest
// neighbour: every estimated cell grade should lie within the input range,
// and the spread of estimates should shrink compared with the raw nearest
// pick-up. A cheap proxy: max-min of gaussian estimates < max-min of nearest.
func TestGaussianSmootherThanNearest(t *testing.T) {
	trips := generator.Generate(generator.DefaultConfig())
	spread := func(method string) float64 {
		bm := Build(trips, 100, 60, 10, 6, method)
		lo, hi := math.MaxFloat64, -math.MaxFloat64
		for j := 0; j < bm.NY; j++ {
			for i := 0; i < bm.NX; i++ {
				g := bm.Cells[j][i].AuGrade
				lo, hi = math.Min(lo, g), math.Max(hi, g)
			}
		}
		return hi - lo
	}
	if spread("gaussian") >= spread("nearest") {
		t.Errorf("gaussian spread %.3f should be < nearest spread %.3f",
			spread("gaussian"), spread("nearest"))
	}
}
