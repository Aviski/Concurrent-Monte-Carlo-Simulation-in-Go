package viz

import (
	"fmt"
	"image/color"
	"io"
	"runtime"
	"slices"
	"time"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

// BenchmarkResult captures one worker-count measurement from the benchmark sweep.
type BenchmarkResult struct {
	Workers    int
	Duration   time.Duration
	Speedup    float64
	Efficiency float64
}

// WorkerSweep returns the default worker counts capped at 2x the available CPUs.
func WorkerSweep(numCPU int) []int {
	if numCPU < 1 {
		numCPU = runtime.NumCPU()
	}
	capWorkers := max(1, numCPU*2)
	candidates := []int{1, 2, 4, 8, 16, 32}
	sweep := make([]int, 0, len(candidates))
	for _, workers := range candidates {
		if workers <= capWorkers {
			sweep = append(sweep, workers)
		}
	}
	if len(sweep) == 0 {
		return []int{1}
	}
	return sweep
}

// PrintBenchmarkTable writes a benchmark summary table to the provided writer.
func PrintBenchmarkTable(w io.Writer, results []BenchmarkResult) error {
	if len(results) == 0 {
		return fmt.Errorf("cannot print benchmark table: no results")
	}

	if _, err := fmt.Fprintln(w, "Worker Benchmark Results"); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "Efficiency = speedup / workers"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "  %-10s %-12s %-10s %-10s\n", "workers", "time/op", "speedup", "efficiency"); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "  ----------------------------------------------"); err != nil {
		return err
	}
	for _, result := range results {
		speedup := fmt.Sprintf("%.2fx", result.Speedup)
		efficiency := fmt.Sprintf("%.2f%%", result.Efficiency*100)
		if _, err := fmt.Fprintf(
			w,
			"  %-10d %-12v %-10s %-10s\n",
			result.Workers,
			result.Duration.Round(time.Microsecond),
			speedup,
			efficiency,
		); err != nil {
			return err
		}
	}
	return nil
}

// SaveBenchmarkPNG renders a speedup/efficiency line chart for the benchmark.
func SaveBenchmarkPNG(results []BenchmarkResult, filename string) error {
	if len(results) == 0 {
		return fmt.Errorf("cannot save benchmark graph: no results")
	}

	sorted := append([]BenchmarkResult(nil), results...)
	slices.SortFunc(sorted, func(a, b BenchmarkResult) int {
		return a.Workers - b.Workers
	})

	speedupLine := make(plotter.XYs, len(sorted))
	efficiencyLine := make(plotter.XYs, len(sorted))
	for i, result := range sorted {
		x := float64(result.Workers)
		speedupLine[i].X = x
		speedupLine[i].Y = result.Speedup
		efficiencyLine[i].X = x
		efficiencyLine[i].Y = result.Efficiency
	}

	p := plot.New()
	p.Title.Text = "Worker Scaling Performance"
	p.X.Label.Text = "Workers"
	p.Y.Label.Text = "Relative Performance"
	p.Y.Min = 0
	p.Add(plotter.NewGrid())

	speedupSeries, err := plotter.NewLine(speedupLine)
	if err != nil {
		return fmt.Errorf("failed to create speedup series: %w", err)
	}
	speedupSeries.Color = color.RGBA{R: 64, G: 105, B: 225, A: 255}
	speedupSeries.Width = vg.Points(2)

	efficiencySeries, err := plotter.NewLine(efficiencyLine)
	if err != nil {
		return fmt.Errorf("failed to create efficiency series: %w", err)
	}
	efficiencySeries.Color = color.RGBA{R: 46, G: 139, B: 87, A: 255}
	efficiencySeries.Width = vg.Points(2)

	speedupPoints, err := plotter.NewScatter(speedupLine)
	if err != nil {
		return fmt.Errorf("failed to create speedup points: %w", err)
	}
	speedupPoints.Color = speedupSeries.Color

	efficiencyPoints, err := plotter.NewScatter(efficiencyLine)
	if err != nil {
		return fmt.Errorf("failed to create efficiency points: %w", err)
	}
	efficiencyPoints.Color = efficiencySeries.Color

	labels := make([]string, len(sorted))
	for i, result := range sorted {
		labels[i] = fmt.Sprintf("%d", result.Workers)
	}

	p.Add(speedupSeries, efficiencySeries, speedupPoints, efficiencyPoints)
	p.Legend.Add("Speedup", speedupSeries)
	p.Legend.Add("Efficiency", efficiencySeries)
	p.NominalX(labels...)

	if err := p.Save(8*vg.Inch, 5*vg.Inch, filename); err != nil {
		return fmt.Errorf("failed to save benchmark graph: %w", err)
	}

	fmt.Printf("Benchmark graph saved to: %s\n", filename)
	return nil
}
