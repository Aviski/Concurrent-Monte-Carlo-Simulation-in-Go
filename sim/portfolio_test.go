package sim

import (
	"math/rand"
	"testing"
)

// TestSimulateTrial_Determinism verifies that the same seed produces the same result.
func TestSimulateTrial_Determinism(t *testing.T) {
	rng1 := rand.New(rand.NewSource(42))
	rng2 := rand.New(rand.NewSource(42))
	v1 := SimulateTrial(rng1)
	v2 := SimulateTrial(rng2)
	if v1 != v2 {
		t.Errorf("same seed produced different results: %f vs %f", v1, v2)
	}
}

// TestSimulateTrial_Positive verifies that the portfolio value is always positive.
func TestSimulateTrial_Positive(t *testing.T) {
	rng := rand.New(rand.NewSource(99))
	for range 1000 {
		v := SimulateTrial(rng)
		if v <= 0 {
			t.Errorf("expected positive portfolio value, got %f", v)
		}
	}
}

// TestSimulateTrial_ReasonableRange verifies mean over many trials is plausible (~100–200).
func TestSimulateTrial_ReasonableRange(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	var sum float64
	n := 10_000
	for range n {
		sum += SimulateTrial(rng)
	}
	mean := sum / float64(n)
	if mean < 100 || mean > 200 {
		t.Errorf("mean %.2f outside expected range [100, 200]", mean)
	}
}
