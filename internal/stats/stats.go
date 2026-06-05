package stats

import (
	"math"

	"github.com/user/stockpile-sim/internal/generator"
	"github.com/user/stockpile-sim/internal/model"
)

// TripStats holds statistics over raw trip data (before stockpile)
type TripStats struct {
	Mean   float64
	StdDev float64
	CV     float64 // coefficient of variation
	Min    float64
	Max    float64
}

// ModelStats holds statistics over block model (after stockpile)
type ModelStats struct {
	Mean   float64
	StdDev float64
	CV     float64
	Min    float64
	Max    float64
}

// Result holds the comparison; AveragingCoeff is the key metric: CV_input / CV_output.
// Higher = better averaging performance.
type Result struct {
	Input          TripStats
	Output         ModelStats
	AveragingCoeff float64 // η = CV_in / CV_out
	Method         string
}

func AnalyzeTrips(trips []generator.Trip) TripStats {
	var sum, sumW float64
	for _, t := range trips {
		sum += t.AuGrade * t.Weight
		sumW += t.Weight
	}
	mean := sum / sumW

	var variance float64
	for _, t := range trips {
		d := t.AuGrade - mean
		variance += t.Weight * d * d
	}
	variance /= sumW
	std := math.Sqrt(variance)

	min, max := trips[0].AuGrade, trips[0].AuGrade
	for _, t := range trips {
		if t.AuGrade < min {
			min = t.AuGrade
		}
		if t.AuGrade > max {
			max = t.AuGrade
		}
	}

	cv := 0.0
	if mean > 0 {
		cv = std / mean
	}
	return TripStats{Mean: mean, StdDev: std, CV: cv, Min: min, Max: max}
}

func AnalyzeModel(bm model.BlockModel) ModelStats {
	var sumWG, sumW float64
	minG, maxG := math.MaxFloat64, -math.MaxFloat64

	for j := 0; j < bm.NY; j++ {
		for i := 0; i < bm.NX; i++ {
			c := bm.Cells[j][i]
			if c.Weight <= 0 {
				continue
			}
			sumWG += c.AuGrade * c.Weight
			sumW += c.Weight
			if c.AuGrade < minG {
				minG = c.AuGrade
			}
			if c.AuGrade > maxG {
				maxG = c.AuGrade
			}
		}
	}

	if sumW == 0 {
		return ModelStats{}
	}
	mean := sumWG / sumW

	var variance float64
	for j := 0; j < bm.NY; j++ {
		for i := 0; i < bm.NX; i++ {
			c := bm.Cells[j][i]
			if c.Weight <= 0 {
				continue
			}
			d := c.AuGrade - mean
			variance += c.Weight * d * d
		}
	}
	variance /= sumW
	std := math.Sqrt(variance)

	cv := 0.0
	if mean > 0 {
		cv = std / mean
	}
	return ModelStats{Mean: mean, StdDev: std, CV: cv, Min: minG, Max: maxG}
}

func Compare(trips []generator.Trip, bm model.BlockModel) Result {
	in := AnalyzeTrips(trips)
	out := AnalyzeModel(bm)

	eta := 0.0
	if out.CV > 0 {
		eta = in.CV / out.CV
	}
	return Result{
		Input:          in,
		Output:         out,
		AveragingCoeff: eta,
		Method:         bm.Method,
	}
}
