package stats

import (
	"math"
	"testing"

	"github.com/user/stockpile-sim/internal/generator"
	"github.com/user/stockpile-sim/internal/model"
)

// AnalyzeTrips: two equal-weight trips with grades 2 and 4 give a known
// weighted mean (3), std dev (1) and CV (1/3) — a closed-form check of the
// coefficient-of-variation maths the averaging metric is built on.
func TestAnalyzeTripsKnownValues(t *testing.T) {
	trips := []generator.Trip{
		{ID: 1, AuGrade: 2, Weight: 1},
		{ID: 2, AuGrade: 4, Weight: 1},
	}
	got := AnalyzeTrips(trips)

	const tol = 1e-9
	if math.Abs(got.Mean-3) > tol {
		t.Errorf("Mean = %v, want 3", got.Mean)
	}
	if math.Abs(got.StdDev-1) > tol {
		t.Errorf("StdDev = %v, want 1", got.StdDev)
	}
	if math.Abs(got.CV-1.0/3.0) > tol {
		t.Errorf("CV = %v, want %v", got.CV, 1.0/3.0)
	}
	if got.Min != 2 || got.Max != 4 {
		t.Errorf("range = [%v, %v], want [2, 4]", got.Min, got.Max)
	}
}

// Weighting must matter: a heavier high-grade trip pulls the mean toward it.
func TestAnalyzeTripsWeighted(t *testing.T) {
	trips := []generator.Trip{
		{ID: 1, AuGrade: 2, Weight: 1},
		{ID: 2, AuGrade: 4, Weight: 3},
	}
	got := AnalyzeTrips(trips) // (2*1 + 4*3) / 4 = 3.5
	if math.Abs(got.Mean-3.5) > 1e-9 {
		t.Errorf("Mean = %v, want 3.5", got.Mean)
	}
}

// Compare must report η exactly as CV_in / CV_out, and a stockpile should
// reduce variability (η > 1) on the default spatially-correlated data set.
func TestCompareEtaMatchesRatio(t *testing.T) {
	trips := generator.Generate(generator.DefaultConfig())
	bm := model.Build(trips, 100, 60, 10, 6, "idw")
	r := Compare(trips, bm)

	want := r.Input.CV / r.Output.CV
	if math.Abs(r.AveragingCoeff-want) > 1e-9 {
		t.Errorf("AveragingCoeff = %v, want %v", r.AveragingCoeff, want)
	}
	if r.AveragingCoeff <= 1 {
		t.Errorf("AveragingCoeff = %v, want > 1 (stockpile should average)", r.AveragingCoeff)
	}
}

// The Gaussian kernel is a smoother, so it must average the stockpile (η > 1)
// on the default spatially-correlated data set.
func TestGaussianAverages(t *testing.T) {
	trips := generator.Generate(generator.DefaultConfig())
	bm := model.Build(trips, 100, 60, 10, 6, "gaussian")
	r := Compare(trips, bm)
	if r.AveragingCoeff <= 1 {
		t.Errorf("gaussian AveragingCoeff = %v, want > 1", r.AveragingCoeff)
	}
}
