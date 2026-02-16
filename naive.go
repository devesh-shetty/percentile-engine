package percentile

import "sort"

// Naive stores every observed value and computes exact percentiles by sorting.
// It serves as the correctness baseline for testing approximate algorithms.
type Naive struct {
	values []float64
	sorted bool
}

func NewNaive() *Naive {
	return &Naive{}
}

func (n *Naive) Add(v float64) {
	n.values = append(n.values, v)
	n.sorted = false
}

func (n *Naive) Quantile(q float64) float64 {
	if len(n.values) == 0 {
		return 0
	}
	if !n.sorted {
		sort.Float64s(n.values)
		n.sorted = true
	}
	if q <= 0 {
		return n.values[0]
	}
	if q >= 1 {
		return n.values[len(n.values)-1]
	}
	rank := q * float64(len(n.values)-1)
	lo := int(rank)
	hi := lo + 1
	if hi >= len(n.values) {
		return n.values[lo]
	}
	frac := rank - float64(lo)
	return n.values[lo]*(1-frac) + n.values[hi]*frac
}

func (n *Naive) Count() int64 {
	return int64(len(n.values))
}
