package percentile

import (
	"math"
	"math/rand"
	"testing"
)

// generateBimodal returns n samples from a bimodal distribution:
// 70% from Normal(50, 10), 30% from Normal(500, 100).
// Values are clamped to be positive.
func generateBimodal(rng *rand.Rand, n int) []float64 {
	samples := make([]float64, n)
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
	return samples
}

func TestHDRHistogramAccuracy(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	samples := generateBimodal(rng, 100_000)

	naive := NewNaive()
	hdr := NewHDRHistogram(1, 3600_000_000, 3) // 1us to 1h in microseconds scale

	for _, v := range samples {
		naive.Add(v)
		hdr.Add(v)
	}

	quantiles := []float64{0.50, 0.95, 0.99, 0.999}
	// HDR rounds to bucket boundaries, so tolerance depends on significant digits.
	// With 3 significant digits we expect <0.5% error for most values.
	maxRelError := 0.02 // 2% relative error tolerance

	for _, q := range quantiles {
		exact := naive.Quantile(q)
		est := hdr.Quantile(q)
		relErr := math.Abs(exact-est) / math.Max(exact, 1)
		t.Logf("HDR p%.1f: exact=%.2f estimated=%.2f relErr=%.4f", q*100, exact, est, relErr)
		if relErr > maxRelError {
			t.Errorf("HDR p%.1f: relative error %.4f exceeds %.4f", q*100, relErr, maxRelError)
		}
	}

	if hdr.Count() != naive.Count() {
		t.Errorf("HDR count mismatch: got %d, want %d", hdr.Count(), naive.Count())
	}
}

func TestTDigestAccuracy(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	samples := generateBimodal(rng, 100_000)

	naive := NewNaive()
	td := NewTDigest(100)

	for _, v := range samples {
		naive.Add(v)
		td.Add(v)
	}

	quantiles := []float64{0.50, 0.95, 0.99, 0.999}
	maxRelError := 0.02 // 2% relative error tolerance

	for _, q := range quantiles {
		exact := naive.Quantile(q)
		est := td.Quantile(q)
		relErr := math.Abs(exact-est) / math.Max(exact, 1)
		t.Logf("TDigest p%.1f: exact=%.2f estimated=%.2f relErr=%.4f", q*100, exact, est, relErr)
		if relErr > maxRelError {
			t.Errorf("TDigest p%.1f: relative error %.4f exceeds %.4f", q*100, relErr, maxRelError)
		}
	}

	if td.Count() != naive.Count() {
		t.Errorf("TDigest count mismatch: got %d, want %d", td.Count(), naive.Count())
	}
}

func TestDDSketchAccuracy(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	samples := generateBimodal(rng, 100_000)

	naive := NewNaive()
	dd := NewDDSketch(0.01) // 1% relative accuracy

	for _, v := range samples {
		naive.Add(v)
		dd.Add(v)
	}

	quantiles := []float64{0.50, 0.95, 0.99, 0.999}
	// DDSketch guarantees relative error <= alpha per value, but quantile
	// estimation has additional uncertainty, so we allow a bit more.
	maxRelError := 0.03 // 3% tolerance

	for _, q := range quantiles {
		exact := naive.Quantile(q)
		est := dd.Quantile(q)
		relErr := math.Abs(exact-est) / math.Max(exact, 1)
		t.Logf("DDSketch p%.1f: exact=%.2f estimated=%.2f relErr=%.4f", q*100, exact, est, relErr)
		if relErr > maxRelError {
			t.Errorf("DDSketch p%.1f: relative error %.4f exceeds %.4f", q*100, relErr, maxRelError)
		}
	}

	if dd.Count() != naive.Count() {
		t.Errorf("DDSketch count mismatch: got %d, want %d", dd.Count(), naive.Count())
	}
}

func TestNaiveExactValues(t *testing.T) {
	n := NewNaive()
	for i := 1; i <= 100; i++ {
		n.Add(float64(i))
	}

	tests := []struct {
		q    float64
		want float64
	}{
		{0.0, 1.0},
		{0.5, 50.5},
		{1.0, 100.0},
	}

	for _, tt := range tests {
		got := n.Quantile(tt.q)
		if math.Abs(got-tt.want) > 0.01 {
			t.Errorf("Naive.Quantile(%.2f) = %.2f, want %.2f", tt.q, got, tt.want)
		}
	}
}

func TestEmptySketches(t *testing.T) {
	sketches := []Sketch{
		NewNaive(),
		NewHDRHistogram(1, 1000000, 3),
		NewTDigest(100),
		NewDDSketch(0.01),
	}

	for _, s := range sketches {
		if s.Count() != 0 {
			t.Errorf("empty sketch Count() = %d, want 0", s.Count())
		}
		if s.Quantile(0.5) != 0 {
			t.Errorf("empty sketch Quantile(0.5) = %f, want 0", s.Quantile(0.5))
		}
	}
}

func TestSingleValue(t *testing.T) {
	sketches := []Sketch{
		NewNaive(),
		NewHDRHistogram(1, 1000000, 3),
		NewTDigest(100),
		NewDDSketch(0.01),
	}

	for _, s := range sketches {
		s.Add(42.0)
		if s.Count() != 1 {
			t.Errorf("single-value sketch Count() = %d, want 1", s.Count())
		}
		got := s.Quantile(0.5)
		if math.Abs(got-42.0) > 1.0 {
			t.Errorf("single-value sketch Quantile(0.5) = %.2f, want ~42.0", got)
		}
	}
}
