package percentile

import (
	"math/rand"
	"testing"
)

func BenchmarkNaiveAdd(b *testing.B) {
	n := NewNaive()
	rng := rand.New(rand.NewSource(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n.Add(rng.Float64() * 1000)
	}
}

func BenchmarkHDRAdd(b *testing.B) {
	h := NewHDRHistogram(1, 3600_000_000, 3)
	rng := rand.New(rand.NewSource(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.Add(rng.Float64() * 1000)
	}
}

func BenchmarkTDigestAdd(b *testing.B) {
	td := NewTDigest(100)
	rng := rand.New(rand.NewSource(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		td.Add(rng.Float64() * 1000)
	}
}

func BenchmarkDDSketchAdd(b *testing.B) {
	dd := NewDDSketch(0.01)
	rng := rand.New(rand.NewSource(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dd.Add(rng.Float64() * 1000)
	}
}

func BenchmarkNaiveQuantile(b *testing.B) {
	n := NewNaive()
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 100_000; i++ {
		n.Add(rng.Float64() * 1000)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n.Quantile(0.99)
	}
}

func BenchmarkHDRQuantile(b *testing.B) {
	h := NewHDRHistogram(1, 3600_000_000, 3)
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 100_000; i++ {
		h.Add(rng.Float64() * 1000)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.Quantile(0.99)
	}
}

func BenchmarkTDigestQuantile(b *testing.B) {
	td := NewTDigest(100)
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 100_000; i++ {
		td.Add(rng.Float64() * 1000)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		td.Quantile(0.99)
	}
}

func BenchmarkDDSketchQuantile(b *testing.B) {
	dd := NewDDSketch(0.01)
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 100_000; i++ {
		dd.Add(rng.Float64() * 1000)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dd.Quantile(0.99)
	}
}
