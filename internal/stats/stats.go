// Пакет stats считает метрики вариабельности, по которым оценивается склад:
// коэффициент вариации потока, коэффициент усреднения η = CV_вход / CV_выход и
// отклонение потока от планового (целевого) содержания.
//
// Всё работает с обобщённым []Sample (содержание + масса), поэтому один и тот
// же код измеряет и входной поток (рейсы самосвалов), и выходной поток
// (срезы отбора).
package stats

import "math"

// Sample - одна несущая содержание порция руды с массой.
type Sample struct {
	Grade  float64
	Weight float64
}

// Stats - взвешенные по массе описательные статистики потока.
type Stats struct {
	N      int
	Mean   float64
	StdDev float64
	CV     float64 // коэффициент вариации = StdDev / Mean
	Min    float64
	Max    float64
}

// Describe считает взвешенные по массе статистики потока.
func Describe(xs []Sample) Stats {
	if len(xs) == 0 {
		return Stats{}
	}

	var sumWG, sumW float64
	for _, s := range xs {
		sumWG += s.Grade * s.Weight
		sumW += s.Weight
	}
	if sumW == 0 {
		return Stats{N: len(xs)}
	}
	mean := sumWG / sumW

	var variance float64
	min, max := xs[0].Grade, xs[0].Grade
	for _, s := range xs {
		d := s.Grade - mean
		variance += s.Weight * d * d
		if s.Grade < min {
			min = s.Grade
		}
		if s.Grade > max {
			max = s.Grade
		}
	}
	variance /= sumW
	std := math.Sqrt(variance)

	cv := 0.0
	if mean > 0 {
		cv = std / mean
	}
	return Stats{N: len(xs), Mean: mean, StdDev: std, CV: cv, Min: min, Max: max}
}

// AveragingCoeff возвращает η = CV_вход / CV_выход. η > 1 означает, что склад
// снизил относительную вариабельность; η <= 1 - что не снизил. Возвращает 0,
// если на выходе нет вариабельности, относительно которой можно мерить.
func AveragingCoeff(in, out Stats) float64 {
	if out.CV == 0 {
		return 0
	}
	return in.CV / out.CV
}

// RMSE возвращает взвешенное по массе среднеквадратичное отклонение потока от
// целевого содержания (того постоянного значения, которое хотела бы получать
// фабрика). Для входного потока с целью, равной его собственному среднему, это
// равно StdDev; для выходного потока оно показывает, на сколько г/т отбираемый
// материал уходит от плана.
func RMSE(xs []Sample, target float64) float64 {
	var num, sumW float64
	for _, s := range xs {
		d := s.Grade - target
		num += s.Weight * d * d
		sumW += s.Weight
	}
	if sumW == 0 {
		return 0
	}
	return math.Sqrt(num / sumW)
}

// TotalWeight суммирует массу потока.
func TotalWeight(xs []Sample) float64 {
	var w float64
	for _, s := range xs {
		w += s.Weight
	}
	return w
}
