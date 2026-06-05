package model

import (
	"math"

	"github.com/user/stockpile-sim/internal/generator"
)

// Cell is a single block in the grid model
type Cell struct {
	CX, CY  float64 // cell center coordinates
	AuGrade float64 // estimated Au grade g/t
	Weight  float64 // total ore weight in cell (tonnes)
}

// BlockModel is a 2D grid over the stockpile area
type BlockModel struct {
	Cells  [][]Cell
	NX, NY int
	CellW  float64
	CellH  float64
	FieldW float64
	FieldH float64
	Method string
}

// Build creates a block model from trips using the chosen method:
//
//	"nearest"  - Nearest Neighbour
//	"idw"      - Inverse Distance Weighting (p=2)
//	"block"    - Block Averaging (weighted mean within cell)
//	"gaussian" - Gaussian Kernel Smoothing (RBF, bandwidth ≈ one cell)
func Build(trips []generator.Trip, fieldW, fieldH float64, nx, ny int, method string) BlockModel {
	cellW := fieldW / float64(nx)
	cellH := fieldH / float64(ny)

	cells := make([][]Cell, ny)
	for j := 0; j < ny; j++ {
		cells[j] = make([]Cell, nx)
		for i := 0; i < nx; i++ {
			cells[j][i] = Cell{
				CX: (float64(i) + 0.5) * cellW,
				CY: (float64(j) + 0.5) * cellH,
			}
		}
	}

	bm := BlockModel{Cells: cells, NX: nx, NY: ny, CellW: cellW, CellH: cellH,
		FieldW: fieldW, FieldH: fieldH, Method: method}

	switch method {
	case "nearest":
		bm.buildNearest(trips)
	case "idw":
		bm.buildIDW(trips, 2.0)
	case "block":
		bm.buildBlock(trips)
	case "gaussian":
		bm.buildGaussian(trips, (cellW+cellH)/2)
	}

	return bm
}

// Nearest Neighbour: each cell gets the grade of the closest trip point
func (bm *BlockModel) buildNearest(trips []generator.Trip) {
	for j := 0; j < bm.NY; j++ {
		for i := 0; i < bm.NX; i++ {
			cx := bm.Cells[j][i].CX
			cy := bm.Cells[j][i].CY

			bestDist := math.MaxFloat64
			var bestGrade, bestWeight float64
			for _, t := range trips {
				d := dist(cx, cy, t.X, t.Y)
				if d < bestDist {
					bestDist = d
					bestGrade = t.AuGrade
					bestWeight = t.Weight
				}
			}
			bm.Cells[j][i].AuGrade = bestGrade
			bm.Cells[j][i].Weight = bestWeight
		}
	}
}

// IDW: Inverse Distance Weighting with power p
func (bm *BlockModel) buildIDW(trips []generator.Trip, p float64) {
	for j := 0; j < bm.NY; j++ {
		for i := 0; i < bm.NX; i++ {
			cx := bm.Cells[j][i].CX
			cy := bm.Cells[j][i].CY

			var sumW, sumWG, sumWWt float64
			for _, t := range trips {
				d := dist(cx, cy, t.X, t.Y)
				if d < 0.01 {
					d = 0.01
				}
				w := 1.0 / math.Pow(d, p)
				sumW += w
				sumWG += w * t.AuGrade
				sumWWt += w * t.Weight
			}
			if sumW > 0 {
				bm.Cells[j][i].AuGrade = sumWG / sumW
				bm.Cells[j][i].Weight = sumWWt / sumW
			}
		}
	}
}

// Block Averaging: weighted mean of all trips that fall inside each cell
func (bm *BlockModel) buildBlock(trips []generator.Trip) {
	for _, t := range trips {
		i := int(t.X / bm.CellW)
		j := int(t.Y / bm.CellH)
		if i >= bm.NX {
			i = bm.NX - 1
		}
		if j >= bm.NY {
			j = bm.NY - 1
		}
		cell := &bm.Cells[j][i]
		// Weighted accumulation
		totalW := cell.Weight + t.Weight
		if totalW > 0 {
			cell.AuGrade = (cell.AuGrade*cell.Weight + t.AuGrade*t.Weight) / totalW
		}
		cell.Weight += t.Weight
	}

	// Cells with no data get 0 (unsampled)
}

// Gaussian Kernel Smoothing (RBF): each cell is a Gaussian-weighted mean of
// all trips, weight = exp(-d^2 / (2*sigma^2)). The bandwidth sigma sets how
// strongly the stockpile is smoothed — wider sigma blends more trips together.
// Unlike IDW the weight stays bounded near sample points, so the field is
// smooth everywhere, which is exactly the averaging a real stockpile performs.
func (bm *BlockModel) buildGaussian(trips []generator.Trip, sigma float64) {
	twoSigma2 := 2 * sigma * sigma
	for j := 0; j < bm.NY; j++ {
		for i := 0; i < bm.NX; i++ {
			cx := bm.Cells[j][i].CX
			cy := bm.Cells[j][i].CY

			var sumW, sumWG, sumWWt float64
			for _, t := range trips {
				d := dist(cx, cy, t.X, t.Y)
				w := math.Exp(-(d * d) / twoSigma2)
				sumW += w
				sumWG += w * t.AuGrade
				sumWWt += w * t.Weight
			}
			if sumW > 0 {
				bm.Cells[j][i].AuGrade = sumWG / sumW
				bm.Cells[j][i].Weight = sumWWt / sumW
			}
		}
	}
}

// MeanGrade returns the tonnage-weighted mean Au grade across the whole model
func (bm *BlockModel) MeanGrade() float64 {
	var sumWG, sumW float64
	for j := 0; j < bm.NY; j++ {
		for i := 0; i < bm.NX; i++ {
			c := bm.Cells[j][i]
			if c.Weight > 0 {
				sumWG += c.AuGrade * c.Weight
				sumW += c.Weight
			}
		}
	}
	if sumW == 0 {
		return 0
	}
	return sumWG / sumW
}

func dist(x1, y1, x2, y2 float64) float64 {
	dx := x1 - x2
	dy := y1 - y2
	return math.Sqrt(dx*dx + dy*dy)
}
