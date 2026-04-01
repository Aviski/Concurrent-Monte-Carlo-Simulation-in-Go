// Package sim implements the single-trial portfolio simulation.
package sim

import "math/rand"

const (
	initialValue = 100.0
	tradingDays  = 252
	dailyMean    = 0.001
	dailyStdDev  = 0.02
)

// SimulateTrial runs one year (252 trading days) of portfolio simulation.
// It accepts a caller-owned *rand.Rand so there is no shared global RNG state.
// Returns the final portfolio value.
func SimulateTrial(rng *rand.Rand) float64 {
	value := initialValue
	for range tradingDays {
		r := dailyMean + dailyStdDev*rng.NormFloat64()
		value *= (1 + r)
	}
	return value
}
