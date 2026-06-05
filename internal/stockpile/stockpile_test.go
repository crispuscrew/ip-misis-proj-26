package stockpile

import (
	"math"
	"testing"

	"github.com/user/stockpile-sim/internal/generator"
	"github.com/user/stockpile-sim/internal/stats"
)

// feedSamples переводит поток рейсов во взвешенные пробы для статистик.
func feedSamples(feed []generator.Trip) []stats.Sample {
	xs := make([]stats.Sample, len(feed))
	for i, t := range feed {
		xs[i] = stats.Sample{Grade: t.AuGrade, Weight: t.Weight}
	}
	return xs
}

func sliceSamples(sl []Slice) []stats.Sample {
	xs := make([]stats.Sample, len(sl))
	for i, s := range sl {
		xs[i] = stats.Sample{Grade: s.Grade, Weight: s.Weight}
	}
	return xs
}

// eta считает коэффициент усреднения для заданных укладки и направления отбора.
func eta(feed []generator.Trip, nPos, nLayers int, stack, reclaim string) float64 {
	in := stats.Describe(feedSamples(feed))
	out := stats.Describe(sliceSamples(Stack(feed, nPos, nLayers, stack).Reclaim(reclaim)))
	return stats.AveragingCoeff(in, out)
}

// Укладка и отбор линейны по содержанию: веса ячеек и срезов зависят только от
// масс и геометрии, но не от самих содержаний. Значит, если разбить содержание
// каждого рейса на две части (g = a + b), то срез по полному содержанию равен
// сумме срезов по частям. На этой линейности держится разложение «снос + шум».
func TestReclaimLinearInGrade(t *testing.T) {
	feed := generator.Generate(generator.DefaultConfig())
	feedA := make([]generator.Trip, len(feed))
	feedB := make([]generator.Trip, len(feed))
	for i, tr := range feed {
		feedA[i] = tr
		feedA[i].AuGrade = 0.7 * tr.AuGrade // произвольное разбиение g = a + b
		feedB[i] = tr
		feedB[i].AuGrade = tr.AuGrade - feedA[i].AuGrade
	}

	full := Stack(feed, 40, 16, Chevron).Reclaim(ReclaimAcross)
	a := Stack(feedA, 40, 16, Chevron).Reclaim(ReclaimAcross)
	b := Stack(feedB, 40, 16, Chevron).Reclaim(ReclaimAcross)
	if len(full) != len(a) || len(full) != len(b) {
		t.Fatalf("разная длина выхода: %d, %d, %d", len(full), len(a), len(b))
	}
	for i := range full {
		if math.Abs(full[i].Grade-(a[i].Grade+b[i].Grade)) > 1e-9 {
			t.Errorf("срез %d: %.9f != %.9f + %.9f", i, full[i].Grade, a[i].Grade, b[i].Grade)
		}
	}
}

// Отбор лишь перегруппировывает те же тонны: при любом сочетании укладки и
// направления отбора и суммарная масса, и взвешенное среднее содержание на
// выходе должны совпадать со входом (закон сохранения).
func TestMassConservation(t *testing.T) {
	feed := generator.Generate(generator.DefaultConfig())
	in := stats.Describe(feedSamples(feed))
	wantW := stats.TotalWeight(feedSamples(feed))

	for _, st := range []string{ConePly, Chevron} {
		for _, rc := range []string{ReclaimAcross, ReclaimPeel} {
			recl := Stack(feed, 40, 16, st).Reclaim(rc)
			out := stats.Describe(sliceSamples(recl))
			if math.Abs(out.Mean-in.Mean) > 1e-6 {
				t.Errorf("[%s/%s] среднее на выходе %.9f != на входе %.9f", st, rc, out.Mean, in.Mean)
			}
			if gotW := stats.TotalWeight(sliceSamples(recl)); math.Abs(gotW-wantW) > 1e-6 {
				t.Errorf("[%s/%s] масса на выходе %.3f != на входе %.3f", st, rc, gotW, wantW)
			}
		}
	}
}

// Дуальность укладки и отбора: усреднение возникает только при согласовании
// направлений. Шеврон усредняется резом поперёк слоёв (но не снятием), а
// конусная - снятием слоёв (но не резом поперёк). Несогласованная пара
// забирает непрерывный по времени участок и почти не усредняет.
func TestReclaimDuality(t *testing.T) {
	feed := generator.Generate(generator.DefaultConfig())

	chevAcross := eta(feed, 40, 16, Chevron, ReclaimAcross)
	chevPeel := eta(feed, 40, 16, Chevron, ReclaimPeel)
	coneAcross := eta(feed, 40, 16, ConePly, ReclaimAcross)
	conePeel := eta(feed, 40, 16, ConePly, ReclaimPeel)

	// Согласованные пары усредняют заметно.
	if chevAcross <= 2 {
		t.Errorf("шеврон+поперёк η = %.3f, ожидалось сильное усреднение (> 2)", chevAcross)
	}
	if conePeel <= 2 {
		t.Errorf("конусная+снятие η = %.3f, ожидалось сильное усреднение (> 2)", conePeel)
	}
	// Несогласованные пары почти не усредняют.
	if chevPeel > 1.5 {
		t.Errorf("шеврон+снятие η = %.3f, ожидалось около 1", chevPeel)
	}
	if coneAcross > 1.5 {
		t.Errorf("конусная+поперёк η = %.3f, ожидалось около 1", coneAcross)
	}
	// Для каждой укладки согласованное направление лучше несогласованного.
	if chevAcross <= chevPeel {
		t.Errorf("шеврон: поперёк (%.3f) должно быть лучше снятия (%.3f)", chevAcross, chevPeel)
	}
	if conePeel <= coneAcross {
		t.Errorf("конусная: снятие (%.3f) должно быть лучше поперёк (%.3f)", conePeel, coneAcross)
	}
}

// Чем больше слоёв режет один срез отбора, тем сильнее усреднение: η при 16
// слоях должно превышать η при 2 слоях (шеврон, рез поперёк).
func TestMoreLayersMoreAveraging(t *testing.T) {
	feed := generator.Generate(generator.DefaultConfig())
	few := eta(feed, 40, 2, Chevron, ReclaimAcross)
	many := eta(feed, 40, 16, Chevron, ReclaimAcross)
	if many <= few {
		t.Errorf("η(16 слоёв) = %.3f должно быть больше η(2 слоя) = %.3f", many, few)
	}
}

// На однородном входе (всё содержание одинаковое) выход тоже однороден:
// вариабельность на выходе равна нулю, нечего усреднять.
func TestUniformFeedNoOutputVariation(t *testing.T) {
	feed := make([]generator.Trip, 100)
	for i := range feed {
		feed[i] = generator.Trip{ID: i + 1, Seq: i, AuGrade: 4.0, Weight: 90}
	}
	out := stats.Describe(sliceSamples(Stack(feed, 20, 8, Chevron).Reclaim(ReclaimAcross)))
	if out.CV > 1e-9 {
		t.Errorf("CV на выходе = %v, ожидался 0 для однородного входа", out.CV)
	}
}

// При одном слое шеврон и конусная укладка совпадают: порядок наполнения
// одинаков, значит и отобранные резом поперёк срезы должны совпасть.
func TestSingleLayerChevronEqualsConePly(t *testing.T) {
	feed := generator.Generate(generator.DefaultConfig())
	a := Stack(feed, 30, 1, Chevron).Reclaim(ReclaimAcross)
	b := Stack(feed, 30, 1, ConePly).Reclaim(ReclaimAcross)
	if len(a) != len(b) {
		t.Fatalf("разная длина выхода: %d и %d", len(a), len(b))
	}
	for i := range a {
		if math.Abs(a[i].Grade-b[i].Grade) > 1e-9 {
			t.Errorf("срез %d: шеврон %.6f != конусная %.6f", i, a[i].Grade, b[i].Grade)
		}
	}
}
