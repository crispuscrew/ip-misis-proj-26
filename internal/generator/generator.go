package generator

import (
	"math"
	"math/rand"
)

// Trip represents a single dump truck unloading event
type Trip struct {
	ID      int
	X       float64 // unload position on stockpile (meters)
	Y       float64
	AuGrade float64 // gold grade g/t
	Weight  float64 // tonnes
}

// Config controls the synthetic data generation
type Config struct {
	NumTrips    int
	FieldW      float64 // stockpile width (m)
	FieldH      float64 // stockpile height (m)
	MeanGrade   float64 // mean Au grade g/t
	GradeStdDev float64
	MeanWeight  float64 // mean truck payload tonnes
	Seed        int64
}

func DefaultConfig() Config {
	return Config{
		NumTrips:    200,
		FieldW:      100,
		FieldH:      60,
		MeanGrade:   3.5,
		GradeStdDev: 1.8,
		MeanWeight:  90,
		Seed:        42,
	}
}

// Generate produces synthetic truck trips with spatially correlated grades
// (simulates mining different ore zones loaded onto the stockpile)
func Generate(cfg Config) []Trip {
	r := rand.New(rand.NewSource(cfg.Seed))

	// Define 3 ore zones with different grades to simulate realistic variability
	type zone struct{ cx, cy, grade float64 }
	zones := []zone{
		{cfg.FieldW * 0.2, cfg.FieldH * 0.3, cfg.MeanGrade + 2.0},
		{cfg.FieldW * 0.7, cfg.FieldH * 0.6, cfg.MeanGrade - 1.2},
		{cfg.FieldW * 0.5, cfg.FieldH * 0.2, cfg.MeanGrade + 0.5},
	}

	trips := make([]Trip, cfg.NumTrips)
	for i := range trips {
		x := r.Float64() * cfg.FieldW
		y := r.Float64() * cfg.FieldH

		// Compute zone influence (inverse distance weighting to nearest zone)
		var totalW, weightedGrade float64
		for _, z := range zones {
			d := math.Sqrt((x-z.cx)*(x-z.cx) + (y-z.cy)*(y-z.cy))
			if d < 0.1 {
				d = 0.1
			}
			w := 1.0 / (d * d)
			totalW += w
			weightedGrade += w * z.grade
		}
		baseGrade := weightedGrade / totalW

		// Add noise
		grade := baseGrade + r.NormFloat64()*cfg.GradeStdDev*0.4
		if grade < 0.1 {
			grade = 0.1
		}

		weight := cfg.MeanWeight + r.NormFloat64()*10
		if weight < 40 {
			weight = 40
		}

		trips[i] = Trip{
			ID:      i + 1,
			X:       x,
			Y:       y,
			AuGrade: grade,
			Weight:  weight,
		}
	}
	return trips
}
