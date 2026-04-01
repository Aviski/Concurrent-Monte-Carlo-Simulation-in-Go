package mc

import (
	"slices"
	"testing"
)

// TestRun_ResultCount verifies exactly trials results are returned.
func TestRun_ResultCount(t *testing.T) {
	for _, tc := range []struct{ trials, workers int }{
		{100, 1},
		{100, 4},
		{100, 7},  // remainder case: 100 % 7 != 0
		{1, 1},
		{1000, 8},
	} {
		got := Run(tc.trials, tc.workers, 42)
		if len(got) != tc.trials {
			t.Errorf("trials=%d workers=%d: got %d results, want %d",
				tc.trials, tc.workers, len(got), tc.trials)
		}
	}
}

// TestRun_Determinism verifies the same seed produces the same multiset of values.
// Goroutine scheduling is non-deterministic so arrival order may vary; we sort
// both slices before comparing to check that the same values were generated.
func TestRun_Determinism(t *testing.T) {
	r1 := Run(200, 4, 12345)
	r2 := Run(200, 4, 12345)
	slices.Sort(r1)
	slices.Sort(r2)
	for i := range r1 {
		if r1[i] != r2[i] {
			t.Errorf("index %d: same seed produced different value %f vs %f", i, r1[i], r2[i])
		}
	}
}
