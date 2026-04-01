# Concurrent Monte Carlo Simulation in Go

A concurrent Monte Carlo simulation engine for financial portfolio analysis, with lecture-style terminal histograms, PNG histogram output, and worker-scaling benchmark graphs.

Repository: [github.com/Aviski/Concurrent-Monte-Carlo-Simulation-in-Go](https://github.com/Aviski/Concurrent-Monte-Carlo-Simulation-in-Go)  
Module path: `github.com/Aviski/Concurrent-Monte-Carlo-Simulation-in-Go`

## Overview

This project simulates one year of daily portfolio returns using Go goroutines and channels. It computes summary statistics for the final portfolio values and can visualize those outcomes in two ways:

- a terminal histogram that looks like the histogram shown in lecture
- a PNG histogram generated from the exact same manual bins

It also includes a separate worker benchmark mode that reruns the simulation across multiple worker counts and reports:

- runtime
- speedup relative to 1 worker
- efficiency, defined as `speedup / workers`

## Features

- Concurrent Monte Carlo portfolio simulation using goroutines and channels
- Statistical summary output with mean, sample standard deviation, and 95% confidence interval
- Lecture-style terminal histogram with labeled bins and scaled block bars
- PNG histogram rendering built from the exact same manual bins as the terminal histogram
- Separate worker benchmark mode for comparing scaling across worker counts
- PNG worker-performance graph that plots speedup and efficiency
- Optional deterministic seeding for reproducible runs
- Optional progress reporting during normal simulation runs

## Command-Line Arguments

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `-trials` | int | Yes | Total number of simulation trials |
| `-workers` | int | Yes in normal mode | Number of goroutines for a normal simulation run |
| `-seed` | int64 | No | Optional deterministic seed |
| `-progress` | bool | No | Print progress every 10,000 trials in normal mode |
| `-histogram` | string | No | Save a PNG histogram to the given filename |
| `-print-histogram` | bool | No | Print a lecture-style histogram in the terminal |
| `-benchmark-workers` | bool | No | Run the worker benchmark mode instead of a normal simulation |
| `-benchmark-png` | string | No | Save the worker speedup/efficiency graph to the given filename |

## Normal Simulation

From the repository root:

Run the simulation once and print summary statistics:

```bash
go run ./cmd -trials 10000 -workers 8
```

Use a deterministic seed:

```bash
go run ./cmd -trials 10000 -workers 8 -seed 42
```

Show progress updates:

```bash
go run ./cmd -trials 100000 -workers 8 -progress
```

## Terminal Histogram

Print the lecture-style histogram directly in the terminal:

```bash
go run ./cmd -trials 10000 -workers 8 -print-histogram
```

The terminal histogram uses the same manual binning logic as the PNG histogram, so both visualizations line up exactly.

## PNG Histogram

Save a histogram image of the final portfolio values:

```bash
go run ./cmd -trials 10000 -workers 8 -histogram results.png
```

Print the terminal histogram and save the PNG in the same run:

```bash
go run ./cmd -trials 10000 -workers 8 -print-histogram -histogram results.png
```

After saving the PNG, the program prints:

- the output file path
- the data range
- the median
- the number of bins

## Worker Benchmark Mode

Benchmark mode is separate from the normal simulation path because it reruns the simulation across multiple worker counts. The default sweep is:

`1, 2, 4, 8, 16, 32`

It automatically caps the sweep at `2 * NumCPU`.

Run the benchmark table:

```bash
go run ./cmd -trials 100000 -benchmark-workers -seed 42
```

Run the benchmark and save a speedup/efficiency graph:

```bash
go run ./cmd -trials 100000 -benchmark-workers -seed 42 -benchmark-png efficiency.png
```

The benchmark graph plots:

- speedup
- efficiency

Runtime stays in the terminal table so the graph remains easy to read.

This mode is useful for showing how well the Monte Carlo engine scales as more workers are added. It is intentionally separate from the normal simulation path so that everyday runs stay simple and fast.

## Example Output

```text
Monte Carlo Simulation Results
Trials: 10000
Workers: 8
Time to run: 0.0721 seconds
Mean outcome: 128.94
Std dev: 21.11
95% CI: [128.52, 129.35]
```

```text
Histogram
  [  76.5,  85.1) │██░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░│ 47
  [  85.1,  93.6) │███████░░░░░░░░░░░░░░░░░░░░░░░░░░░│ 121
  ...
```

```text
Worker Benchmark Results
Efficiency = speedup / workers
  workers    time/op      speedup    efficiency
  ----------------------------------------------
  1          210ms        1.00x      100.00%
  2          118ms        1.78x      88.98%
  4          67ms         3.13x      78.30%
```

## Visualization Notes

The terminal histogram and PNG histogram are generated from the same manual histogram data structure. That means:

- the same bin edges are used in both outputs
- the same counts appear in both outputs
- the PNG is a rendered version of the same distribution shown in the terminal

This keeps the lecture-style visualization and the saved graph consistent with each other.

## Testing

Run the full test suite with:

```bash
go test ./...
```

The visualization tests cover:

- manual histogram binning
- terminal histogram formatting
- PNG histogram generation
- worker sweep selection
- benchmark graph generation

## Repository Structure

```text
cmd/     CLI entry point
mc/      concurrent simulation engine
sim/     single-trial portfolio model
stats/   statistical aggregation
viz/     histogram analysis, terminal rendering, PNG plots, benchmark graphs
```
