package generator

import (
	"math"
	"math/rand"
)

// Trip - один рейс самосвала, выгруженный на склад, во временном порядке
// поступления. Seq - позиция рейса на временной оси потока: это ось, вдоль
// которой карьер отрабатывает разную руду, поэтому именно она несёт ту
// вариабельность, которую склад призван сгладить.
type Trip struct {
	ID      int
	Seq     int     // порядок поступления (с нуля) - «временная» ось потока
	AuGrade float64 // содержание золота, г/т
	Weight  float64 // масса рейса, т
}

// Config задаёт параметры генерации синтетического потока.
type Config struct {
	NumTrips    int
	MeanGrade   float64 // среднее содержание Au, г/т
	GradeStdDev float64 // масштаб кратковременного (от рейса к рейсу) шума содержания
	MeanWeight  float64 // средняя масса рейса, т
	Seed        int64
}

func DefaultConfig() Config {
	return Config{
		NumTrips:    400,
		MeanGrade:   3.5,
		GradeStdDev: 1.8,
		MeanWeight:  90,
		Seed:        42,
	}
}

// Generate формирует поток рейсов во временном порядке. Содержание медленно
// дрейфует по мере того, как карьер отрабатывает три рудные зоны за время
// формирования штабеля (богатую, затем бедную, затем среднюю), а поверх дрейфа
// накладывается шум от рейса к рейсу. Именно этот дрейф вместе с шумом и есть
// входная вариабельность, которую гасит склад.
func Generate(cfg Config) []Trip {
	r := rand.New(rand.NewSource(cfg.Seed))

	trips := make([]Trip, cfg.NumTrips)
	for i := range trips {
		// t в [0,1): насколько продвинулось формирование штабеля.
		t := 0.0
		if cfg.NumTrips > 1 {
			t = float64(i) / float64(cfg.NumTrips-1)
		}

		base := zoneGradeAt(t, cfg.MeanGrade)
		grade := base + r.NormFloat64()*cfg.GradeStdDev*0.4
		if grade < 0.1 {
			grade = 0.1
		}

		weight := cfg.MeanWeight + r.NormFloat64()*10
		if weight < 40 {
			weight = 40
		}

		trips[i] = Trip{
			ID:      i + 1,
			Seq:     i,
			AuGrade: grade,
			Weight:  weight,
		}
	}
	return trips
}

// BaseGrades возвращает систематическую (дрейфовую) составляющую содержания для
// каждого рейса - то базовое содержание зон, без шума от рейса к рейсу. Шум
// тогда равен AuGrade - BaseGrades. Это разложение позволяет отдельно оценить,
// сколько во входе систематического сноса, а сколько случайного шума.
func BaseGrades(cfg Config) []float64 {
	base := make([]float64, cfg.NumTrips)
	for i := range base {
		t := 0.0
		if cfg.NumTrips > 1 {
			t = float64(i) / float64(cfg.NumTrips-1)
		}
		base[i] = zoneGradeAt(t, cfg.MeanGrade)
	}
	return base
}

// zoneGradeAt возвращает медленно дрейфующее базовое содержание при прогрессе
// формирования t в [0,1] по мере прохождения карьером трёх рудных зон по
// очереди. Соседние зоны сшиваются плавным (косинусным) переходом, поэтому
// базовое содержание автокоррелировано во времени - близкие рейсы имеют похожее
// содержание, далёкие нет, - что и делает пространственное смешение на складе
// осмысленным.
func zoneGradeAt(t, mean float64) float64 {
	// Характерные содержания трёх зон в порядке отработки.
	anchors := []float64{mean + 2.0, mean - 1.2, mean + 0.5}

	x := t * float64(len(anchors)-1)
	i := int(x)
	if i >= len(anchors)-1 {
		return anchors[len(anchors)-1]
	}
	f := x - float64(i)
	s := 0.5 - 0.5*math.Cos(f*math.Pi) // плавный переход 0->1
	return anchors[i]*(1-s) + anchors[i+1]*s
}
