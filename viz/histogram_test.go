package viz

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAutoBinCountBounds(t *testing.T) {
	t.Parallel()

	if got := AutoBinCount(0); got != 10 {
		t.Fatalf("AutoBinCount(0) = %d, want 10", got)
	}
	if got := AutoBinCount(2); got != 10 {
		t.Fatalf("AutoBinCount(2) = %d, want 10", got)
	}
	if got := AutoBinCount(1_000_000); got < 10 || got > 100 {
		t.Fatalf("AutoBinCount(1000000) = %d, want between 10 and 100", got)
	}
}

func TestBuildHistogramKnownCounts(t *testing.T) {
	t.Parallel()

	histogram, err := BuildHistogram([]float64{0, 1, 2, 3, 4}, 4)
	if err != nil {
		t.Fatalf("BuildHistogram failed: %v", err)
	}

	want := []int{1, 1, 1, 2}
	if len(histogram.Counts) != len(want) {
		t.Fatalf("got %d bins, want %d", len(histogram.Counts), len(want))
	}
	for i := range want {
		if histogram.Counts[i] != want[i] {
			t.Fatalf("bin %d count = %d, want %d", i, histogram.Counts[i], want[i])
		}
	}
	if histogram.Checksum() != 5 {
		t.Fatalf("checksum = %d, want 5", histogram.Checksum())
	}
}

func TestBuildHistogramSingleValue(t *testing.T) {
	t.Parallel()

	histogram, err := BuildHistogram([]float64{100}, 10)
	if err != nil {
		t.Fatalf("BuildHistogram failed: %v", err)
	}
	if histogram.BinWidth <= 0 {
		t.Fatalf("BinWidth = %f, want > 0", histogram.BinWidth)
	}
	if histogram.Checksum() != 1 {
		t.Fatalf("checksum = %d, want 1", histogram.Checksum())
	}
}

func TestBuildHistogramNegativeAndWideRange(t *testing.T) {
	t.Parallel()

	values := []float64{-100, -50, 0, 50, 100, 5000, 10000}
	histogram, err := BuildHistogram(values, 10)
	if err != nil {
		t.Fatalf("BuildHistogram failed: %v", err)
	}
	if histogram.Checksum() != len(values) {
		t.Fatalf("checksum = %d, want %d", histogram.Checksum(), len(values))
	}
	for _, count := range histogram.Counts {
		if count < 0 {
			t.Fatal("histogram contains negative count")
		}
	}
}

func TestBuildHistogramEmptyData(t *testing.T) {
	t.Parallel()

	if _, err := BuildHistogram(nil, 10); err == nil {
		t.Fatal("expected error for empty input, got nil")
	}
}

func TestPrintHistogramFormat(t *testing.T) {
	t.Parallel()

	histogram, err := BuildHistogram([]float64{85, 90, 95, 100, 105, 110}, 4)
	if err != nil {
		t.Fatalf("BuildHistogram failed: %v", err)
	}

	var buf bytes.Buffer
	if err := PrintHistogram(&buf, histogram); err != nil {
		t.Fatalf("PrintHistogram failed: %v", err)
	}

	output := buf.String()
	if output == "" {
		t.Fatal("PrintHistogram produced empty output")
	}
	if !strings.Contains(output, "│") {
		t.Fatal("PrintHistogram output missing lecture-style bar separator")
	}
	if !strings.Contains(output, "[") || !strings.Contains(output, ")") {
		t.Fatal("PrintHistogram output missing bin labels")
	}
}

func TestHistogramPNGOutput(t *testing.T) {
	t.Parallel()

	values := make([]float64, 1000)
	for i := range values {
		values[i] = 100 + math.Sin(float64(i)/100)*15 + float64(i%7)
	}
	tmpFile := filepath.Join(t.TempDir(), "histogram.png")

	if err := Histogram(values, tmpFile); err != nil {
		t.Fatalf("Histogram failed: %v", err)
	}

	assertValidPNG(t, tmpFile)
}

func TestSaveHistogramPNGFromSharedBins(t *testing.T) {
	t.Parallel()

	histogram, err := BuildHistogram([]float64{
		85.2, 92.1, 103.5, 110.2, 98.7, 115.3, 122.8, 89.4, 107.6, 118.9,
		95.3, 109.2, 126.7, 88.1, 113.5, 121.2, 102.3, 97.8, 130.1, 105.4,
	}, AutoBinCount(20))
	if err != nil {
		t.Fatalf("BuildHistogram failed: %v", err)
	}

	tmpFile := filepath.Join(t.TempDir(), "shared_bins.png")
	if err := SaveHistogramPNG(histogram, tmpFile); err != nil {
		t.Fatalf("SaveHistogramPNG failed: %v", err)
	}

	assertValidPNG(t, tmpFile)
}

func TestHistogramInvalidPath(t *testing.T) {
	t.Parallel()

	values := []float64{100, 110, 120}
	tmpFile := filepath.Join(string(os.PathSeparator), "nonexistent", "directory", "histogram.png")
	if err := Histogram(values, tmpFile); err == nil {
		t.Fatal("expected error for invalid path, got nil")
	}
}

func assertValidPNG(t *testing.T, path string) {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("output file not created: %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("output file is empty")
	}

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("failed to open output file: %v", err)
	}
	defer file.Close()

	header := make([]byte, 4)
	if _, err := file.Read(header); err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}
	if header[0] != 0x89 || header[1] != 0x50 || header[2] != 0x4E || header[3] != 0x47 {
		t.Fatal("output file is not a valid PNG")
	}
}
