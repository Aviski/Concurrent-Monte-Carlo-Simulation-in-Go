// Package viz provides visualization utilities for simulation results.
package viz

import (
	"fmt"
	"image/color"
	"io"
	"math"
	"slices"
	"sort"
	"strings"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"
)

const defaultBarWidth = 36

// HistogramData is the reusable manual-binning representation shared by the
// terminal and PNG histogram renderers.
type HistogramData struct {
	Counts   []int
	Min      float64
	Max      float64
	BinWidth float64
	Median   float64
}

// BinCount returns the number of bins in the histogram.
func (h HistogramData) BinCount() int {
	return len(h.Counts)
}

// BinRange returns the inclusive lower bound and exclusive upper bound for a bin.
func (h HistogramData) BinRange(i int) (float64, float64) {
	lo := h.Min + float64(i)*h.BinWidth
	hi := lo + h.BinWidth
	if i == len(h.Counts)-1 {
		hi = h.Max
	}
	return lo, hi
}

// MaxCount returns the largest bucket count.
func (h HistogramData) MaxCount() int {
	if len(h.Counts) == 0 {
		return 0
	}
	return slices.Max(h.Counts)
}

// Checksum returns the total number of observations represented by the histogram.
func (h HistogramData) Checksum() int {
	sum := 0
	for _, count := range h.Counts {
		sum += count
	}
	return sum
}

// AutoBinCount chooses a bin count using Sturges' rule and clamps it to a
// practical range for both terminal and PNG rendering.
func AutoBinCount(n int) int {
	if n <= 1 {
		return 10
	}
	bins := int(math.Ceil(math.Log2(float64(n)) + 1))
	if bins < 10 {
		return 10
	}
	if bins > 100 {
		return 100
	}
	return bins
}

// BuildHistogram constructs a manual histogram using lecture-style clamped bins.
func BuildHistogram(values []float64, bins int) (HistogramData, error) {
	if len(values) == 0 {
		return HistogramData{}, fmt.Errorf("cannot build histogram: no data points")
	}
	if bins <= 0 {
		return HistogramData{}, fmt.Errorf("cannot build histogram: bins must be positive")
	}

	sorted := make([]float64, len(values))
	copy(sorted, values)
	sort.Float64s(sorted)

	minValue := sorted[0]
	maxValue := sorted[len(sorted)-1]
	if minValue == maxValue {
		minValue -= 0.5
		maxValue += 0.5
	}

	binWidth := (maxValue - minValue) / float64(bins)
	counts := make([]int, bins)
	for _, value := range values {
		index := int((value - minValue) / binWidth)
		if index < 0 {
			index = 0
		}
		if index >= bins {
			index = bins - 1
		}
		counts[index]++
	}

	return HistogramData{
		Counts:   counts,
		Min:      minValue,
		Max:      maxValue,
		BinWidth: binWidth,
		Median:   median(sorted),
	}, nil
}

// PrintHistogram writes a lecture-style text histogram to the provided writer.
func PrintHistogram(w io.Writer, histogram HistogramData) error {
	if histogram.BinCount() == 0 {
		return fmt.Errorf("cannot print histogram: no bins")
	}

	maxCount := histogram.MaxCount()
	for i, count := range histogram.Counts {
		lo, hi := histogram.BinRange(i)
		filled := 0
		if maxCount > 0 {
			filled = defaultBarWidth * count / maxCount
		}
		bar := strings.Repeat("█", filled) + strings.Repeat("░", defaultBarWidth-filled)
		if _, err := fmt.Fprintf(w, "  [%6.1f,%6.1f) │%s│ %d\n", lo, hi, bar, count); err != nil {
			return fmt.Errorf("failed to print histogram: %w", err)
		}
	}
	return nil
}

// SaveHistogramPNG renders a PNG chart from the manual histogram bins.
func SaveHistogramPNG(histogram HistogramData, filename string) error {
	if histogram.BinCount() == 0 {
		return fmt.Errorf("cannot save histogram: no bins")
	}

	p := plot.New()
	p.Title.Text = "Portfolio Final Values Distribution"
	p.X.Label.Text = "Final Portfolio Value"
	p.Y.Label.Text = "Frequency"
	p.Y.Min = 0
	p.Add(plotter.NewGrid())

	values := make(plotter.Values, len(histogram.Counts))
	labels := make([]string, len(histogram.Counts))
	for i, count := range histogram.Counts {
		values[i] = float64(count)
		lo, hi := histogram.BinRange(i)
		labels[i] = fmt.Sprintf("%.0f-%.0f", lo, hi)
	}

	width := vg.Points(18)
	if len(histogram.Counts) > 25 {
		width = vg.Points(12)
	}
	if len(histogram.Counts) > 50 {
		width = vg.Points(8)
	}

	barChart, err := plotter.NewBarChart(values, width)
	if err != nil {
		return fmt.Errorf("failed to create histogram bars: %w", err)
	}
	barChart.LineStyle.Width = vg.Length(0)
	barChart.Color = color.RGBA{R: 64, G: 105, B: 225, A: 255}
	p.Add(barChart)
	p.NominalX(labels...)
	p.X.Tick.Label.Rotation = math.Pi / 3
	p.X.Tick.Label.YAlign = draw.YTop

	if err := p.Save(10*vg.Inch, 5*vg.Inch, filename); err != nil {
		return fmt.Errorf("failed to save histogram: %w", err)
	}

	fmt.Printf("Histogram saved to: %s\n", filename)
	fmt.Printf("Data range: [%.2f, %.2f]\n", histogram.Min, histogram.Max)
	fmt.Printf("Median: %.2f\n", histogram.Median)
	fmt.Printf("Number of bins: %d\n", histogram.BinCount())
	return nil
}

// Histogram builds and saves a histogram PNG using automatic bin sizing.
func Histogram(values []float64, filename string) error {
	histogram, err := BuildHistogram(values, AutoBinCount(len(values)))
	if err != nil {
		return err
	}
	return SaveHistogramPNG(histogram, filename)
}

func median(sorted []float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	mid := n / 2
	if n%2 == 1 {
		return sorted[mid]
	}
	return (sorted[mid-1] + sorted[mid]) / 2
}
