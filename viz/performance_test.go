package viz

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWorkerSweepRespectsCPUCap(t *testing.T) {
	t.Parallel()

	got := WorkerSweep(4)
	want := []int{1, 2, 4, 8}
	if len(got) != len(want) {
		t.Fatalf("WorkerSweep length = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("WorkerSweep[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestPrintBenchmarkTableFormat(t *testing.T) {
	t.Parallel()

	results := []BenchmarkResult{
		{Workers: 1, Duration: 2 * time.Second, Speedup: 1.0, Efficiency: 1.0},
		{Workers: 2, Duration: time.Second, Speedup: 2.0, Efficiency: 1.0},
	}

	var buf bytes.Buffer
	if err := PrintBenchmarkTable(&buf, results); err != nil {
		t.Fatalf("PrintBenchmarkTable failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "workers") || !strings.Contains(output, "efficiency") {
		t.Fatal("benchmark table missing expected headings")
	}
	if !strings.Contains(output, "2.00") {
		t.Fatal("benchmark table missing speedup value")
	}
}

func TestSaveBenchmarkPNG(t *testing.T) {
	t.Parallel()

	results := []BenchmarkResult{
		{Workers: 1, Duration: 2 * time.Second, Speedup: 1.0, Efficiency: 1.0},
		{Workers: 2, Duration: 1200 * time.Millisecond, Speedup: 1.67, Efficiency: 0.835},
		{Workers: 4, Duration: 700 * time.Millisecond, Speedup: 2.86, Efficiency: 0.715},
	}

	tmpFile := filepath.Join(t.TempDir(), "benchmark.png")
	if err := SaveBenchmarkPNG(results, tmpFile); err != nil {
		t.Fatalf("SaveBenchmarkPNG failed: %v", err)
	}

	assertValidPNG(t, tmpFile)
}
