package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/user/stockpile-sim/internal/generator"
	"github.com/user/stockpile-sim/internal/model"
	"github.com/user/stockpile-sim/internal/stats"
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
	fmt.Printf("%s%sstockpile-sim%s — симулятор усреднительного склада\n\n", colorBold, colorCyan, colorReset)
	fmt.Println("Команды:")
	fmt.Printf("  %srun%s     Сгенерировать данные и сравнить алгоритмы\n", colorGreen, colorReset)
	fmt.Printf("  %sexport%s  Экспортировать рейсы и блочную модель в CSV\n", colorGreen, colorReset)
	fmt.Println()
	fmt.Println("Пример:")
	fmt.Printf("  %s./stockpile-sim run%s\n", colorGray, colorReset)
	fmt.Printf("  %s./stockpile-sim export output/%s\n", colorGray, colorReset)
}

func cmdRun() {
	cfg := generator.DefaultConfig()
	trips := generator.Generate(cfg)

	fmt.Printf("\n%s%s=== Усреднительный склад: симуляция ===%s\n\n", colorBold, colorCyan, colorReset)
	fmt.Printf("  Площадка:   %.0f × %.0f м\n", cfg.FieldW, cfg.FieldH)
	fmt.Printf("  Рейсов:     %d\n", len(trips))
	fmt.Printf("  Сетка:      10 × 6 блоков (10×10 м)\n\n")

	// Input stats
	inStats := stats.AnalyzeTrips(trips)
	fmt.Printf("%s--- Входные данные (рейсы самосвалов) ---%s\n", colorYellow, colorReset)
	fmt.Printf("  Au среднее:  %s%.3f г/т%s\n", colorBold, inStats.Mean, colorReset)
	fmt.Printf("  Std Dev:     %.3f г/т\n", inStats.StdDev)
	fmt.Printf("  CV:          %.4f  (%.1f%%)\n", inStats.CV, inStats.CV*100)
	fmt.Printf("  Диапазон:    %.3f – %.3f г/т\n\n", inStats.Min, inStats.Max)

	methods := []string{"nearest", "idw", "block", "gaussian"}
	methodNames := map[string]string{
		"nearest":  "Nearest Neighbour",
		"idw":      "IDW (p=2)        ",
		"block":    "Block Averaging  ",
		"gaussian": "Gaussian Kernel  ",
	}

	fmt.Printf("%s--- Сравнение алгоритмов интерполяции ---%s\n\n", colorYellow, colorReset)
	fmt.Printf("  %-22s  %8s  %8s  %8s  %10s\n",
		"Метод", "Au ср.", "StdDev", "CV", "η (коэф)")
	fmt.Printf("  %s\n", strings.Repeat("─", 65))

	var best stats.Result
	for _, m := range methods {
		bm := model.Build(trips, cfg.FieldW, cfg.FieldH, 10, 6, m)
		r := stats.Compare(trips, bm)

		eta := r.AveragingCoeff
		etaColor := colorGreen
		if eta < 1.5 {
			etaColor = colorRed
		} else if eta < 2.5 {
			etaColor = colorYellow
		}

		fmt.Printf("  %-22s  %7.3f г/т  %7.3f  %7.4f  %s%8.3f%s\n",
			methodNames[m],
			r.Output.Mean, r.Output.StdDev, r.Output.CV,
			etaColor, eta, colorReset)

		if eta > best.AveragingCoeff {
			best = r
		}
	}

	fmt.Printf("\n%s  Лучший алгоритм: %s%s (η = %.3f)%s\n",
		colorGray, colorBold, methodNames[best.Method], best.AveragingCoeff, colorReset)

	fmt.Printf("\n%sПояснение:%s η = CV_вход / CV_выход. Чем выше — тем лучше усреднение.\n\n",
		colorGray, colorReset)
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
	trips := generator.Generate(cfg)

	// Export trips
	tripsPath := outDir + "/trips.csv"
	exportTrips(trips, tripsPath)
	fmt.Printf("%s✓%s Рейсы экспортированы: %s\n", colorGreen, colorReset, tripsPath)

	// Export block models
	methods := []string{"nearest", "idw", "block", "gaussian"}
	for _, m := range methods {
		bm := model.Build(trips, cfg.FieldW, cfg.FieldH, 10, 6, m)
		path := outDir + "/blockmodel_" + m + ".csv"
		exportModel(bm, path)
		fmt.Printf("%s✓%s Блочная модель [%s]: %s\n", colorGreen, colorReset, m, path)
	}
	fmt.Println()
}

func exportTrips(trips []generator.Trip, path string) {
	f, _ := os.Create(path)
	defer f.Close()
	w := csv.NewWriter(f)
	w.Write([]string{"id", "x_m", "y_m", "au_grade_gt", "weight_t"})
	for _, t := range trips {
		w.Write([]string{
			strconv.Itoa(t.ID),
			fmt.Sprintf("%.2f", t.X),
			fmt.Sprintf("%.2f", t.Y),
			fmt.Sprintf("%.4f", t.AuGrade),
			fmt.Sprintf("%.1f", t.Weight),
		})
	}
	w.Flush()
}

func exportModel(bm model.BlockModel, path string) {
	f, _ := os.Create(path)
	defer f.Close()
	w := csv.NewWriter(f)
	w.Write([]string{"cell_i", "cell_j", "cx_m", "cy_m", "au_grade_gt", "weight_t"})
	for j := 0; j < bm.NY; j++ {
		for i := 0; i < bm.NX; i++ {
			c := bm.Cells[j][i]
			w.Write([]string{
				strconv.Itoa(i), strconv.Itoa(j),
				fmt.Sprintf("%.1f", c.CX),
				fmt.Sprintf("%.1f", c.CY),
				fmt.Sprintf("%.4f", c.AuGrade),
				fmt.Sprintf("%.1f", c.Weight),
			})
		}
	}
	w.Flush()
}
