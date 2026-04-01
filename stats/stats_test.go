package stats

import (
	"math"
	"testing"
)

func TestCompute_Empty(t *testing.T) {
	mean, stddev, ciLow, ciHigh := Compute(nil)
	if mean != 0 || stddev != 0 || ciLow != 0 || ciHigh != 0 {
		t.Errorf("expected all zeros for empty input, got %f %f %f %f", mean, stddev, ciLow, ciHigh)
	}
}

func TestCompute_Single(t *testing.T) {
	mean, stddev, ciLow, ciHigh := Compute([]float64{42.0})
	if mean != 42.0 || stddev != 0 || ciLow != 42.0 || ciHigh != 42.0 {
		t.Errorf("unexpected single-value result: mean=%f stddev=%f ci=[%f,%f]", mean, stddev, ciLow, ciHigh)
	}
}

// TestCompute_KnownValues uses {2,4,4,4,5,5,7,9}.
// mean = 5, sum-of-sq-dev = 32, sample stddev = sqrt(32/7) (Bessel's correction).
func TestCompute_KnownValues(t *testing.T) {
	values := []float64{2, 4, 4, 4, 5, 5, 7, 9}
	mean, stddev, ciLow, ciHigh := Compute(values)

	wantMean := 5.0
	wantStddev := math.Sqrt(32.0 / 7.0) // sample stddev with Bessel's correction
	wantMargin := 1.96 * wantStddev / math.Sqrt(8)

	if !approxEqual(mean, wantMean, 1e-9) {
		t.Errorf("mean: got %f, want %f", mean, wantMean)
	}
	if !approxEqual(stddev, wantStddev, 1e-9) {
		t.Errorf("stddev: got %f, want %f", stddev, wantStddev)
	}
	if !approxEqual(ciLow, wantMean-wantMargin, 1e-9) || !approxEqual(ciHigh, wantMean+wantMargin, 1e-9) {
		t.Errorf("CI: got [%f, %f], want [%f, %f]", ciLow, ciHigh, wantMean-wantMargin, wantMean+wantMargin)
	}
}

// TestCompute_CIShrinks verifies that CI width shrinks as n grows,
// holding the distribution constant (alternating 0/1 so stddev stays fixed).
func TestCompute_CIShrinks(t *testing.T) {
	make01 := func(n int) []float64 {
		s := make([]float64, n)
		for i := range s {
			s[i] = float64(i % 2)
		}
		return s
	}
	small := make01(100)
	large := make01(10_000)

	_, _, lo1, hi1 := Compute(small)
	_, _, lo2, hi2 := Compute(large)
	widthSmall := hi1 - lo1
	widthLarge := hi2 - lo2
	if widthLarge >= widthSmall {
		t.Errorf("CI did not shrink: small width=%f, large width=%f", widthSmall, widthLarge)
	}
}

func approxEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}
