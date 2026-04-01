// Package stats provides statistical aggregation for Monte Carlo results.
package stats

import "math"

// Compute returns the mean, sample standard deviation, and 95% confidence
// interval bounds for the provided sample using Welford's online algorithm.
//
// Edge cases:
//   - len(values) == 0 → all zeros
//   - len(values) == 1 → mean = values[0], stddev = 0, ciLow = ciHigh = mean
func Compute(values []float64) (mean, stddev, ciLow, ciHigh float64) {
	n := len(values)
	if n == 0 {
		return 0, 0, 0, 0
	}
	if n == 1 {
		return values[0], 0, values[0], values[0]
	}

	// Welford's online algorithm for numerically stable mean and variance.
	var m, s float64
	for i, x := range values {
		delta := x - m
		m += delta / float64(i+1)
		s += delta * (x - m) // running sum of squared deviations
	}

	mean = m
	stddev = math.Sqrt(s / float64(n-1)) // sample standard deviation (Bessel's correction)
	margin := 1.96 * stddev / math.Sqrt(float64(n))
	ciLow = mean - margin
	ciHigh = mean + margin
	return mean, stddev, ciLow, ciHigh
}
