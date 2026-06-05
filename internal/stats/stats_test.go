package stats

import (
	"math"
	"testing"
)

// Describe на двух равных по массе пробах с содержаниями 2 и 4 должен дать
// известные среднее (3), стандартное отклонение (1) и CV (1/3) - замкнутая
// проверка арифметики коэффициента вариации, на которой стоит метрика
// усреднения.
func TestDescribeKnownValues(t *testing.T) {
	xs := []Sample{{Grade: 2, Weight: 1}, {Grade: 4, Weight: 1}}
	got := Describe(xs)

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

// Взвешивание по массе должно работать: более тяжёлая богатая проба тянет
// среднее к себе.
func TestDescribeWeighted(t *testing.T) {
	xs := []Sample{{Grade: 2, Weight: 1}, {Grade: 4, Weight: 3}}
	got := Describe(xs) // (2*1 + 4*3) / 4 = 3.5
	if math.Abs(got.Mean-3.5) > 1e-9 {
		t.Errorf("Mean = %v, want 3.5", got.Mean)
	}
}

// RMSE относительно цели = среднему должно совпадать со стандартным отклонением,
// а относительно произвольной цели - считаться по формуле.
func TestRMSE(t *testing.T) {
	xs := []Sample{{Grade: 2, Weight: 1}, {Grade: 4, Weight: 1}}

	if got := RMSE(xs, 3); math.Abs(got-1) > 1e-9 { // sqrt((1+1)/2) = 1
		t.Errorf("RMSE vs 3 = %v, want 1", got)
	}
	// Цель = среднее => RMSE == StdDev.
	d := Describe(xs)
	if got := RMSE(xs, d.Mean); math.Abs(got-d.StdDev) > 1e-9 {
		t.Errorf("RMSE vs mean = %v, want StdDev %v", got, d.StdDev)
	}
}

// AveragingCoeff должен возвращать ровно CV_вход / CV_выход, а при нулевой
// вариабельности выхода - 0 (делить не на что).
func TestAveragingCoeff(t *testing.T) {
	in := Stats{CV: 0.3}
	out := Stats{CV: 0.1}
	if got := AveragingCoeff(in, out); math.Abs(got-3) > 1e-9 {
		t.Errorf("η = %v, want 3", got)
	}
	if got := AveragingCoeff(in, Stats{CV: 0}); got != 0 {
		t.Errorf("η при CV_выход=0 = %v, want 0", got)
	}
}
