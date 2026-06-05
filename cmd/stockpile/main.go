package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/user/stockpile-sim/internal/generator"
	"github.com/user/stockpile-sim/internal/stats"
	"github.com/user/stockpile-sim/internal/stockpile"
)

const (
	colorReset  = "\033[0m"
	colorBold   = "\033[1m"
	colorCyan   = "\033[36m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
	colorGray   = "\033[90m"
)

// Геометрия штабеля по умолчанию: длинный и тонкий (много позиций вдоль длины,
// немного слоёв в сечении). NPos срезов отбора вдоль длины, NLayers в укладке.
const (
	defaultNPos    = 40
	defaultNLayers = 16
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(0)
	}

	switch os.Args[1] {
	case "run":
		cmdRun()
	case "export":
		cmdExport()
	default:
		printHelp()
	}
}

func printHelp() {
	fmt.Printf("%s%sstockpile-sim%s - симулятор усреднительного склада\n\n", colorBold, colorCyan, colorReset)
	fmt.Println("Команды:")
	fmt.Printf("  %srun%s     Смоделировать укладку и отбор, сравнить стратегии\n", colorGreen, colorReset)
	fmt.Printf("  %sexport%s  Экспортировать потоки и штабель в CSV\n", colorGreen, colorReset)
	fmt.Println()
	fmt.Println("Пример:")
	fmt.Printf("  %s./stockpile-sim run%s\n", colorGray, colorReset)
	fmt.Printf("  %s./stockpile-sim export output/%s\n", colorGray, colorReset)
}

// feedSamples переводит входной поток рейсов во взвешенные пробы.
func feedSamples(trips []generator.Trip) []stats.Sample {
	xs := make([]stats.Sample, len(trips))
	for i, t := range trips {
		xs[i] = stats.Sample{Grade: t.AuGrade, Weight: t.Weight}
	}
	return xs
}

// sliceSamples переводит выходной поток отбора во взвешенные пробы.
func sliceSamples(slices []stockpile.Slice) []stats.Sample {
	xs := make([]stats.Sample, len(slices))
	for i, s := range slices {
		xs[i] = stats.Sample{Grade: s.Grade, Weight: s.Weight}
	}
	return xs
}

// weightedVar - взвешенная по массе дисперсия содержания в потоке проб.
func weightedVar(xs []stats.Sample) float64 {
	s := stats.Describe(xs)
	return s.StdDev * s.StdDev
}

// chevAcrossSigma прогоняет поток через шевронную укладку и отбор поперёк слоёв
// при заданном числе слоёв и возвращает стандартное отклонение выходных срезов.
func chevAcrossSigma(feed []generator.Trip, nPos, nLayers int) float64 {
	sl := stockpile.Stack(feed, nPos, nLayers, stockpile.Chevron).Reclaim(stockpile.ReclaimAcross)
	return math.Sqrt(weightedVar(sliceSamples(sl)))
}

func cmdRun() {
	cfg := generator.DefaultConfig()
	feed := generator.Generate(cfg)
	in := stats.Describe(feedSamples(feed))
	target := in.Mean // постоянное содержание, которое хотела бы получать фабрика

	fmt.Printf("\n%s%s=== Усреднительный склад: укладка и отбор ===%s\n\n", colorBold, colorCyan, colorReset)
	fmt.Printf("  Геометрия:  длина %d позиций × %d слоёв (длина >> высота)\n", defaultNPos, defaultNLayers)
	fmt.Printf("  Вход:       %d рейсов во временном порядке\n", len(feed))
	fmt.Printf("  Отбор:      рез поперёк слоёв или снятие слоёв\n\n")

	fmt.Printf("%s--- Входной поток (рейсы по времени) ---%s\n", colorYellow, colorReset)
	fmt.Printf("  Au среднее:  %s%.3f г/т%s\n", colorBold, in.Mean, colorReset)
	fmt.Printf("  Std Dev:     %.3f г/т\n", in.StdDev)
	fmt.Printf("  CV:          %.4f  (%.1f%%)\n", in.CV, in.CV*100)
	fmt.Printf("  Диапазон:    %.3f-%.3f г/т\n\n", in.Min, in.Max)

	// --- Матрица: укладка × направление отбора ------------------------------
	// Усреднение возникает, только когда рез идёт поперёк направления, вдоль
	// которого штабель набирался во времени. Поэтому η сильное на «диагонали»
	// согласованных пар и около 1 на несогласованных.
	stackings := []struct{ key, name string }{
		{stockpile.ConePly, "Конусная (cone-ply)"},
		{stockpile.Chevron, "Шеврон (chevron)"},
	}
	reclaims := []struct{ key, name string }{
		{stockpile.ReclaimAcross, "поперёк слоёв"},
		{stockpile.ReclaimPeel, "снятие слоёв"},
	}

	fmt.Printf("%s--- Коэффициент усреднения η: укладка × отбор ---%s\n\n", colorYellow, colorReset)
	fmt.Printf("  %-22s  %14s  %14s\n", "укладка \\ отбор", reclaims[0].name, reclaims[1].name)
	fmt.Printf("  %s\n", strings.Repeat("─", 56))
	for _, st := range stackings {
		p := stockpile.Stack(feed, defaultNPos, defaultNLayers, st.key)
		fmt.Printf("  %-22s", st.name)
		for _, rc := range reclaims {
			out := stats.Describe(sliceSamples(p.Reclaim(rc.key)))
			eta := stats.AveragingCoeff(in, out)
			fmt.Printf("  %s%13.2f%s ", etaColorFor(eta), eta, colorReset)
		}
		fmt.Println()
	}

	fmt.Printf("\n  %sСильное усреднение - только при согласовании направлений:%s\n", colorGray, colorReset)
	fmt.Printf("  %sшеврон режут поперёк слоёв, конусную - снятием слоёв. При%s\n", colorGray, colorReset)
	fmt.Printf("  %sнесовпадении срез забирает непрерывный по времени участок,%s\n", colorGray, colorReset)
	fmt.Printf("  %sи усреднения нет даже при аккуратной укладке (η ≈ 1).%s\n", colorGray, colorReset)

	// Баланс массы: отбор лишь перегруппировывает те же тонны, поэтому среднее
	// на выходе обязано равняться среднему на входе.
	chevPile := stockpile.Stack(feed, defaultNPos, defaultNLayers, stockpile.Chevron)
	chevOut := stats.Describe(sliceSamples(chevPile.Reclaim(stockpile.ReclaimAcross)))
	balanced := math.Abs(chevOut.Mean-in.Mean) < 1e-6
	mark := colorGreen + "✓" + colorReset
	if !balanced {
		mark = colorRed + "✗" + colorReset
	}
	fmt.Printf("\n  %sБаланс массы%s: среднее на входе %.3f = на выходе %.3f  %s\n",
		colorGray, colorReset, in.Mean, chevOut.Mean, mark)

	// --- Развёртка по числу слоёв (шеврон, рез поперёк) ---------------------
	fmt.Printf("\n%s--- Влияние числа слоёв (шеврон, рез поперёк) ---%s\n\n", colorYellow, colorReset)
	fmt.Printf("  Чем больше слоёв режет один срез отбора, тем сильнее усреднение\n")
	fmt.Printf("  (примерно как 1/√N).\n\n")
	fmt.Printf("  %8s  %8s  %10s  %10s\n", "Слоёв N", "CV_вых", "η", "RMSE г/т")
	fmt.Printf("  %s\n", strings.Repeat("─", 44))
	for _, n := range []int{1, 2, 4, 8, 16, 32} {
		p := stockpile.Stack(feed, defaultNPos, n, stockpile.Chevron)
		recl := sliceSamples(p.Reclaim(stockpile.ReclaimAcross))
		out := stats.Describe(recl)
		eta := stats.AveragingCoeff(in, out)
		rmse := stats.RMSE(recl, target)
		fmt.Printf("  %8d  %8.4f  %10.3f  %10.3f\n", n, out.CV, eta, rmse)
	}

	// --- Разложение: снос (зоны) против шума (рейсы) ------------------------
	// Вход = систематический снос (плавные переходы между рудными зонами) плюс
	// случайный шум (от рейса к рейсу). Вся цепочка укладки и отбора линейна по
	// содержанию, поэтому снос и шум можно провести через неё по отдельности и
	// увидеть, что именно убирают слои.
	base := generator.BaseGrades(cfg)
	feedBase := make([]generator.Trip, len(feed))
	feedNoise := make([]generator.Trip, len(feed))
	for i, t := range feed {
		feedBase[i] = t
		feedBase[i].AuGrade = base[i]
		feedNoise[i] = t
		feedNoise[i].AuGrade = t.AuGrade - base[i]
	}
	vIn := weightedVar(feedSamples(feed))
	vDrift := weightedVar(feedSamples(feedBase))
	vNoise := weightedVar(feedSamples(feedNoise))

	fmt.Printf("\n%s--- Что убирает усреднение: снос (зоны) и шум (рейсы) ---%s\n\n", colorYellow, colorReset)
	fmt.Printf("  Вход: дисперсия %.3f = снос %.3f (%.0f%%) + шум %.3f (%.0f%%)\n\n",
		vIn, vDrift, 100*vDrift/vIn, vNoise, 100*vNoise/vIn)
	fmt.Printf("  %8s  %10s  %10s  %10s\n", "Слоёв N", "σ_вых", "ост.снос", "ост.шум")
	fmt.Printf("  %s\n", strings.Repeat("─", 46))
	for _, n := range []int{1, 2, 4, 8, 16, 32} {
		sOut := chevAcrossSigma(feed, defaultNPos, n)
		sDrift := chevAcrossSigma(feedBase, defaultNPos, n)
		sNoise := chevAcrossSigma(feedNoise, defaultNPos, n)
		fmt.Printf("  %8d  %10.4f  %10.4f  %10.4f\n", n, sOut, sDrift, sNoise)
	}
	fmt.Printf("\n  %sСлои быстро убирают снос (систематические переходы зон),%s\n", colorGray, colorReset)
	fmt.Printf("  %sа в остатке - в основном шум, его слои гасят медленно.%s\n", colorGray, colorReset)

	// --- ASCII-разрез вдоль длины -------------------------------------------
	fmt.Printf("\n%s--- Продольный разрез штабеля (шеврон) ---%s\n", colorYellow, colorReset)
	fmt.Printf("  %sцвет = содержание Au; видно чередование слоёв%s\n\n", colorGray, colorReset)
	printSection(chevPile, in.Min, in.Max)
	fmt.Println()
}

// printSection рисует продольный разрез штабеля как ASCII-карту: NLayers строк
// (верхний слой первым) × NPos столбцов. Каждый вертикальный столбец - один
// срез отбора; читая столбец сверху вниз, видно слои, которые смешивает срез.
func printSection(p stockpile.Pile, lo, hi float64) {
	ramp := []rune(" .:-=+*o#%@")
	for k := p.NLayers - 1; k >= 0; k-- {
		var sb strings.Builder
		for j := 0; j < p.NPos; j++ {
			sb.WriteRune(rampChar(p.Slots[j][k].Grade, lo, hi, ramp))
		}
		fmt.Printf("  %s\n", sb.String())
	}
	fmt.Printf("  %s\n", strings.Repeat("─", p.NPos))
	fmt.Printf("  %s← отбор идёт вдоль длины →   каждый столбец = один срез%s\n", colorGray, colorReset)
	fmt.Printf("  %sшкала: '%c' %.1f г/т  …  '%c' %.1f г/т%s\n",
		colorGray, ramp[0], lo, ramp[len(ramp)-1], hi, colorReset)
}

// etaColorFor подбирает цвет для значения η: зелёный - сильное усреднение,
// жёлтый - умеренное, красный - его почти нет.
func etaColorFor(eta float64) string {
	switch {
	case eta >= 3:
		return colorGreen
	case eta >= 1.5:
		return colorYellow
	default:
		return colorRed
	}
}

func rampChar(g, lo, hi float64, ramp []rune) rune {
	if hi <= lo {
		return ramp[0]
	}
	f := (g - lo) / (hi - lo)
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	idx := int(f*float64(len(ramp)-1) + 0.5)
	return ramp[idx]
}

func cmdExport() {
	outDir := "output"
	if len(os.Args) >= 3 {
		outDir = os.Args[2]
	}
	if err := os.MkdirAll(outDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "ошибка создания директории: %v\n", err)
		os.Exit(1)
	}

	cfg := generator.DefaultConfig()
	feed := generator.Generate(cfg)

	feedPath := outDir + "/feed_in.csv"
	exportFeed(feed, feedPath)
	fmt.Printf("%s✓%s Входной поток: %s\n", colorGreen, colorReset, feedPath)

	reclaims := []string{stockpile.ReclaimAcross, stockpile.ReclaimPeel}
	for _, st := range []string{stockpile.ConePly, stockpile.Chevron} {
		p := stockpile.Stack(feed, defaultNPos, defaultNLayers, st)

		pilePath := outDir + "/pile_" + st + ".csv"
		exportPile(p, pilePath)
		fmt.Printf("%s✓%s Штабель [%s]: %s\n", colorGreen, colorReset, st, pilePath)

		for _, rc := range reclaims {
			outPath := outDir + "/feed_out_" + st + "_" + rc + ".csv"
			exportSlices(p.Reclaim(rc), outPath)
			fmt.Printf("%s✓%s Выходной поток [%s, %s]: %s\n", colorGreen, colorReset, st, rc, outPath)
		}
	}
	fmt.Println()
}

func exportFeed(trips []generator.Trip, path string) {
	f, _ := os.Create(path)
	defer f.Close()
	w := csv.NewWriter(f)
	w.Write([]string{"id", "seq", "au_grade_gt", "weight_t"})
	for _, t := range trips {
		w.Write([]string{
			strconv.Itoa(t.ID),
			strconv.Itoa(t.Seq),
			fmt.Sprintf("%.4f", t.AuGrade),
			fmt.Sprintf("%.1f", t.Weight),
		})
	}
	w.Flush()
}

func exportPile(p stockpile.Pile, path string) {
	f, _ := os.Create(path)
	defer f.Close()
	w := csv.NewWriter(f)
	w.Write([]string{"pos", "layer", "au_grade_gt", "weight_t"})
	for j := 0; j < p.NPos; j++ {
		for k := 0; k < p.NLayers; k++ {
			s := p.Slots[j][k]
			w.Write([]string{
				strconv.Itoa(j), strconv.Itoa(k),
				fmt.Sprintf("%.4f", s.Grade),
				fmt.Sprintf("%.2f", s.Weight),
			})
		}
	}
	w.Flush()
}

func exportSlices(slices []stockpile.Slice, path string) {
	f, _ := os.Create(path)
	defer f.Close()
	w := csv.NewWriter(f)
	w.Write([]string{"pos", "au_grade_gt", "weight_t"})
	for _, s := range slices {
		w.Write([]string{
			strconv.Itoa(s.Pos),
			fmt.Sprintf("%.4f", s.Grade),
			fmt.Sprintf("%.1f", s.Weight),
		})
	}
	w.Flush()
}
