package percentile

// Sketch is the common interface implemented by every streaming percentile algorithm.
type Sketch interface {
	// Add records a single observed value.
	Add(v float64)

	// Quantile returns the estimated value at the given quantile q in [0, 1].
	Quantile(q float64) float64

	// Count returns the total number of recorded values.
	Count() int64
}
