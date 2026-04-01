package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/Aviski/Concurrent-Monte-Carlo-Simulation-in-Go/mc"
	"github.com/Aviski/Concurrent-Monte-Carlo-Simulation-in-Go/stats"
	"github.com/Aviski/Concurrent-Monte-Carlo-Simulation-in-Go/viz"
)

func main() {
	trials := flag.Int("trials", 0, "total number of simulation trials (required, > 0)")
	workers := flag.Int("workers", 0, "number of goroutines for a normal simulation run (required outside benchmark mode)")
	seed := flag.Int64("seed", 0, "random seed (optional; omit for non-deterministic run)")
	showProgress := flag.Bool("progress", false, "print progress every 10000 trials")
	histogram := flag.String("histogram", "", "output filename for histogram PNG (optional; omit to skip)")
	printHistogram := flag.Bool("print-histogram", false, "print a lecture-style histogram in the terminal")
	benchmarkWorkers := flag.Bool("benchmark-workers", false, "run a worker scaling benchmark instead of a normal simulation")
	benchmarkPNG := flag.String("benchmark-png", "", "output filename for worker benchmark graph PNG")
	flag.Parse()

	seedSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "seed" {
			seedSet = true
		}
	})

	options := runOptions{
		trials:           *trials,
		workers:          *workers,
		showProgress:     *showProgress,
		histogram:        *histogram,
		printHistogram:   *printHistogram,
		benchmarkWorkers: *benchmarkWorkers,
		benchmarkPNG:     *benchmarkPNG,
	}
	if err := validateRunOptions(options); err != nil {
		exitWithError(err.Error())
	}

	if *benchmarkWorkers {
		runBenchmarkMode(*trials, *seed, seedSet, *benchmarkPNG)
		return
	}

	results, elapsed := runSimulation(*trials, *workers, *seed, *showProgress)
	mean, stddev, ciLow, ciHigh := stats.Compute(results)

	fmt.Println("Monte Carlo Simulation Results")
	fmt.Printf("Trials: %d\n", *trials)
	fmt.Printf("Workers: %d\n", *workers)
	if seedSet {
		fmt.Printf("Seed: %d\n", *seed)
	}

	histogramData, err := viz.BuildHistogram(results, viz.AutoBinCount(len(results)))
	if err != nil {
		exitWithError(fmt.Sprintf("error: failed to analyze histogram data: %v", err))
	}

	printSimulationSummary(elapsed, mean, stddev, ciLow, ciHigh)

	if *printHistogram {
		fmt.Println()
		fmt.Println("Histogram")
		if err := viz.PrintHistogram(os.Stdout, histogramData); err != nil {
			exitWithError(fmt.Sprintf("error: failed to print histogram: %v", err))
		}
	}

	if *histogram != "" {
		fmt.Println()
		if err := viz.SaveHistogramPNG(histogramData, *histogram); err != nil {
			exitWithError(fmt.Sprintf("error: failed to generate histogram: %v", err))
		}
	}
}

func runSimulation(trials, workers int, seed int64, showProgress bool) ([]float64, time.Duration) {
	start := time.Now()
	var results []float64

	if showProgress {
		progCh := make(chan int, 1000)
		done := make(chan struct{})
		go consumeProgress(trials, progCh, done)
		results = mc.RunWithProgress(trials, workers, seed, progCh)
		close(progCh)
		<-done
	} else {
		results = mc.Run(trials, workers, seed)
	}

	return results, time.Since(start)
}

func printSimulationSummary(elapsed time.Duration, mean, stddev, ciLow, ciHigh float64) {
	fmt.Printf("Time to run: %.4f seconds\n", elapsed.Seconds())
	fmt.Printf("Mean outcome: %.2f\n", mean)
	fmt.Printf("Std dev: %.2f\n", stddev)
	fmt.Printf("95%% CI: [%.2f, %.2f]\n", ciLow, ciHigh)
}

func runBenchmarkMode(trials int, seed int64, seedSet bool, benchmarkPNG string) {
	sweep := viz.WorkerSweep(runtime.NumCPU())
	results := make([]viz.BenchmarkResult, 0, len(sweep))

	for _, workers := range sweep {
		start := time.Now()
		_ = mc.Run(trials, workers, seed)
		duration := time.Since(start)
		results = append(results, viz.BenchmarkResult{
			Workers:  workers,
			Duration: duration,
		})
	}

	baseline := results[0].Duration.Seconds()
	for i := range results {
		results[i].Speedup = baseline / results[i].Duration.Seconds()
		results[i].Efficiency = results[i].Speedup / float64(results[i].Workers)
	}

	fmt.Println("Monte Carlo Worker Benchmark")
	fmt.Printf("Trials per run: %d\n", trials)
	if seedSet {
		fmt.Printf("Seed: %d\n", seed)
	}
	fmt.Printf("CPU count: %d\n\n", runtime.NumCPU())

	if err := viz.PrintBenchmarkTable(os.Stdout, results); err != nil {
		exitWithError(fmt.Sprintf("error: failed to print benchmark table: %v", err))
	}

	if benchmarkPNG != "" {
		fmt.Println()
		if err := viz.SaveBenchmarkPNG(results, benchmarkPNG); err != nil {
			exitWithError(fmt.Sprintf("error: failed to generate benchmark graph: %v", err))
		}
	}
}

func consumeProgress(trials int, progCh <-chan int, done chan<- struct{}) {
	defer close(done)
	var completed int
	nextMilestone := 10000
	for n := range progCh {
		completed += n
		for completed >= nextMilestone {
			fmt.Printf("Progress: %d / %d trials completed (%.1f%%)\n",
				nextMilestone, trials, float64(nextMilestone)/float64(trials)*100)
			nextMilestone += 10000
		}
	}
	if nextMilestone-10000 != trials {
		fmt.Printf("Progress: %d / %d trials completed (100.0%%)\n", completed, trials)
	}
}

func exitWithError(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}

type runOptions struct {
	trials           int
	workers          int
	showProgress     bool
	histogram        string
	printHistogram   bool
	benchmarkWorkers bool
	benchmarkPNG     string
}

func validateRunOptions(options runOptions) error {
	if options.trials <= 0 {
		return fmt.Errorf("error: -trials must be a positive integer")
	}
	if options.benchmarkPNG != "" && !options.benchmarkWorkers {
		return fmt.Errorf("error: -benchmark-png requires -benchmark-workers")
	}
	if options.benchmarkWorkers {
		if options.histogram != "" {
			return fmt.Errorf("error: -histogram is only valid for normal simulation mode")
		}
		if options.printHistogram {
			return fmt.Errorf("error: -print-histogram is only valid for normal simulation mode")
		}
		if options.showProgress {
			return fmt.Errorf("error: -progress is only valid for normal simulation mode")
		}
		return nil
	}
	if options.workers <= 0 {
		return fmt.Errorf("error: -workers must be a positive integer")
	}
	return nil
}
