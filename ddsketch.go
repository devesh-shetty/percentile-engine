package percentile

import (
	"math"
	"sort"
)

// DDSketch is a streaming quantile sketch that provides relative-error
// guarantees. For any quantile query, the returned value v^ satisfies:
//
//	|v - v^| / v <= alpha
//
// where alpha is the relative accuracy parameter.
//
// Note: bucket counts and totalCount use float64, which loses integer
// precision above 2^53 (~9 quadrillion). For streams exceeding that count,
// consider using int64 counters.
type DDSketch struct {
	alpha      float64
	gamma      float64
	logGamma   float64
	buckets    map[int]float64
	totalCount float64
	minValue   float64
	maxValue   float64
	hasData    bool
}

// NewDDSketch creates a DDSketch with the given relative accuracy alpha.
// For example, alpha=0.01 guarantees that estimated values are within 1% of
// the true value.
func NewDDSketch(alpha float64) *DDSketch {
	gamma := (1 + alpha) / (1 - alpha)
	return &DDSketch{
		alpha:    alpha,
		gamma:    gamma,
		logGamma: math.Log(gamma),
		buckets:  make(map[int]float64),
	}
}

func (d *DDSketch) bucketIndex(v float64) int {
	if v <= 0 {
		return 0 // should not happen for latencies, but safety
	}
	return int(math.Ceil(math.Log(v) / d.logGamma))
}

func (d *DDSketch) bucketLowerBound(idx int) float64 {
	return math.Pow(d.gamma, float64(idx-1))
}

func (d *DDSketch) bucketUpperBound(idx int) float64 {
	return math.Pow(d.gamma, float64(idx))
}

func (d *DDSketch) Add(v float64) {
	if v <= 0 {
		v = math.SmallestNonzeroFloat64
	}
	idx := d.bucketIndex(v)
	d.buckets[idx]++
	d.totalCount++

	if !d.hasData {
		d.minValue = v
		d.maxValue = v
		d.hasData = true
	} else {
		if v < d.minValue {
			d.minValue = v
		}
		if v > d.maxValue {
			d.maxValue = v
		}
	}
}

func (d *DDSketch) Quantile(q float64) float64 {
	if d.totalCount == 0 {
		return 0
	}
	if q <= 0 {
		return d.minValue
	}
	if q >= 1 {
		return d.maxValue
	}

	// Collect and sort bucket indices.
	indices := make([]int, 0, len(d.buckets))
	for idx := range d.buckets {
		indices = append(indices, idx)
	}
	sort.Ints(indices)

	target := q * d.totalCount
	var cumCount float64
	for _, idx := range indices {
		cumCount += d.buckets[idx]
		if cumCount >= target {
			// Return the midpoint of the bucket (geometric mean of bounds)
			// in log space for better accuracy.
			lo := d.bucketLowerBound(idx)
			hi := d.bucketUpperBound(idx)
			return math.Sqrt(lo * hi) // geometric mean
		}
	}
	return d.maxValue
}

func (d *DDSketch) Count() int64 {
	return int64(d.totalCount)
}

// ByteSize returns the estimated memory footprint in bytes.
func (d *DDSketch) ByteSize() int {
	// Each map entry: ~8 bytes key + 8 bytes value + ~24 bytes overhead.
	return len(d.buckets)*40 + 80
}
