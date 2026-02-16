package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"
	"unsafe"

	percentile "github.com/devesh-shetty/percentile-engine"
)

const sampleCount = 1_000_000

// sizer is optionally implemented by sketches that can report their memory use.
type sizer interface {
	ByteSize() int
}

func main() {
	fmt.Println("Streaming Percentile Engine - Algorithm Comparison")
	fmt.Println("===================================================")
	fmt.Printf("Samples: %d (bimodal: 70%% Normal(50,10) + 30%% Normal(500,100))\n\n", sampleCount)

	rng := rand.New(rand.NewSource(2024))
	samples := make([]float64, sampleCount)
	for i := range samples {
		var v float64
		if rng.Float64() < 0.7 {
			v = rng.NormFloat64()*10 + 50
		} else {
			v = rng.NormFloat64()*100 + 500
		}
		if v < 0.001 {
			v = 0.001
		}
		samples[i] = v
	}

	// Set up all sketches.
	naive := percentile.NewNaive()
	hdr := percentile.NewHDRHistogram(1, 3600_000_000, 3)
	td := percentile.NewTDigest(100)
	dd := percentile.NewDDSketch(0.01)

	type result struct {
		name       string
		sketch     percentile.Sketch
		insertTime time.Duration
		memBytes   int
	}

	results := []result{
		{name: "Naive (exact)", sketch: naive},
		{name: "HDR Histogram", sketch: hdr},
		{name: "t-Digest", sketch: td},
		{name: "DDSketch", sketch: dd},
	}

	// Insert samples and measure time.
	for i := range results {
		start := time.Now()
		for _, v := range samples {
			results[i].sketch.Add(v)
		}
		results[i].insertTime = time.Since(start)
	}

	// Compute memory usage after insertion.
	// Naive: stores all values as float64 slice.
	results[0].memBytes = sampleCount * int(unsafe.Sizeof(float64(0)))
	// For sketches with ByteSize(), use that; otherwise estimate.
	for i := 1; i < len(results); i++ {
		if s, ok := results[i].sketch.(sizer); ok {
			results[i].memBytes = s.ByteSize()
		}
	}

	// Query quantiles.
	quantiles := []float64{0.50, 0.95, 0.99, 0.999, 0.9999}

	// Print header.
	fmt.Println("--- Quantile Estimates ---")
	fmt.Println()
	fmt.Printf("%-16s", "Percentile")
	for _, r := range results {
		fmt.Printf("%16s", r.name)
	}
	fmt.Println()
	fmt.Println(repeatStr("-", 16+16*len(results)))

	// Print quantile rows.
	for _, q := range quantiles {
		exact := results[0].sketch.Quantile(q)
		fmt.Printf("%-16s", fmt.Sprintf("p%.2f", q*100))
		for _, r := range results {
			est := r.sketch.Quantile(q)
			fmt.Printf("%16.2f", est)
		}
		fmt.Println()

		// Error row.
		fmt.Printf("%-16s", "  error %")
		for j, r := range results {
			if j == 0 {
				fmt.Printf("%16s", "---")
				continue
			}
			est := r.sketch.Quantile(q)
			relErr := math.Abs(exact-est) / math.Max(exact, 0.001) * 100
			fmt.Printf("%15.3f%%", relErr)
		}
		fmt.Println()
	}

	// Print performance stats.
	fmt.Println()
	fmt.Println("--- Performance ---")
	fmt.Println()
	fmt.Printf("%-16s", "Metric")
	for _, r := range results {
		fmt.Printf("%16s", r.name)
	}
	fmt.Println()
	fmt.Println(repeatStr("-", 16+16*len(results)))

	fmt.Printf("%-16s", "Insert time")
	for _, r := range results {
		fmt.Printf("%16s", r.insertTime.Round(time.Millisecond))
	}
	fmt.Println()

	fmt.Printf("%-16s", "Memory")
	for _, r := range results {
		fmt.Printf("%16s", formatBytes(r.memBytes))
	}
	fmt.Println()

	fmt.Printf("%-16s", "Count")
	for _, r := range results {
		fmt.Printf("%16d", r.sketch.Count())
	}
	fmt.Println()
	fmt.Println()
}

func repeatStr(s string, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = s[0]
	}
	return string(b)
}

func formatBytes(b int) string {
	switch {
	case b >= 1024*1024:
		return fmt.Sprintf("%.1f MB", float64(b)/(1024*1024))
	case b >= 1024:
		return fmt.Sprintf("%.1f KB", float64(b)/1024)
	default:
		return fmt.Sprintf("%d B", b)
	}
}
