// Package mc provides the Monte Carlo execution engine.
package mc

import (
	"math/rand"
	"sync"
	"time"

	"github.com/Aviski/Concurrent-Monte-Carlo-Simulation-in-Go/sim"
)

// Run executes exactly trials simulations across workers goroutines and returns
// all outcomes. Each worker owns its own RNG so there is no shared mutable state.
// If seed != 0 workers are seeded deterministically as seed+workerID; otherwise
// time.Now().UnixNano()+workerID is used so each run is unique.
func Run(trials, workers int, seed int64) []float64 {
	return run(trials, workers, seed, nil)
}

// RunWithProgress behaves identically to Run but sends a count of 1 to the
// provided progress channel after each completed trial. The caller is
// responsible for closing the channel after this function returns.
// progress must be non-nil.
func RunWithProgress(trials, workers int, seed int64, progress chan<- int) []float64 {
	return run(trials, workers, seed, progress)
}

// run is the shared implementation. When progress is nil no progress sends occur.
func run(trials, workers int, seed int64, progress chan<- int) []float64 {
	baseTime := time.Now().UnixNano()
	results := make([]float64, trials)

	base := trials / workers
	remainder := trials % workers

	var wg sync.WaitGroup
	writeStart := 0
	for i := range workers {
		workerTrials := base
		if i < remainder {
			workerTrials++
		}
		start := writeStart
		end := start + workerTrials
		writeStart = end

		var workerSeed int64
		if seed != 0 {
			workerSeed = seed + int64(i)
		} else {
			workerSeed = baseTime + int64(i)
		}

		wg.Add(1)
		go func(start, end int, s int64) {
			defer wg.Done()
			rng := rand.New(rand.NewSource(s))
			var local int
			for idx := start; idx < end; idx++ {
				results[idx] = sim.SimulateTrial(rng)
				if progress != nil {
					local++
					if local%10000 == 0 {
						progress <- 10000
					}
				}
			}
			// Send any trials not yet reported (final remainder < 10000).
			if progress != nil {
				if rem := local % 10000; rem > 0 {
					progress <- rem
				}
			}
		}(start, end, workerSeed)
	}
	wg.Wait()
	return results
}
