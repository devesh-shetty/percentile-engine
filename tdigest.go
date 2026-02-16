package percentile

import (
	"math"
	"sort"
)

// TDigest is a streaming quantile estimator that maintains a compressed
// representation of a distribution using centroids. It uses the k1 (arcsine)
// scale function for compression, giving higher precision at extreme quantiles.
//
// Note: totalCount and centroid weights use float64, which loses integer
// precision above 2^53 (~9 quadrillion). For streams exceeding that count,
// consider using int64 counters with separate float64 means.
type TDigest struct {
	delta      float64
	centroids  []centroid
	buffer     []float64
	bufferCap  int
	totalCount float64
	min        float64
	max        float64
	hasData    bool
}

type centroid struct {
	mean   float64
	weight float64
}

// NewTDigest creates a new t-Digest with the given compression parameter.
// Higher delta values use more centroids but give better accuracy.
func NewTDigest(delta float64) *TDigest {
	if delta < 1 {
		delta = 1
	}
	bufCap := int(delta) * 5
	if bufCap < 500 {
		bufCap = 500
	}
	return &TDigest{
		delta:     delta,
		buffer:    make([]float64, 0, bufCap),
		bufferCap: bufCap,
	}
}

func (td *TDigest) Add(v float64) {
	td.buffer = append(td.buffer, v)
	if !td.hasData {
		td.min = v
		td.max = v
		td.hasData = true
	} else {
		if v < td.min {
			td.min = v
		}
		if v > td.max {
			td.max = v
		}
	}
	if len(td.buffer) >= td.bufferCap {
		td.compress()
	}
}

// k1 scale function: k(q) = (delta / (2*pi)) * arcsin(2q - 1)
func (td *TDigest) k(q float64) float64 {
	return (td.delta / (2 * math.Pi)) * math.Asin(2*q-1)
}

func (td *TDigest) compress() {
	if len(td.buffer) == 0 {
		return
	}

	// Sort just the buffer values.
	sort.Float64s(td.buffer)

	// Merge sorted buffer into the existing sorted centroids using a
	// two-pointer merge.
	nExisting := len(td.centroids)
	nBuf := len(td.buffer)
	all := make([]centroid, 0, nExisting+nBuf)

	ei, bi := 0, 0
	for ei < nExisting && bi < nBuf {
		if td.centroids[ei].mean <= td.buffer[bi] {
			all = append(all, td.centroids[ei])
			ei++
		} else {
			all = append(all, centroid{mean: td.buffer[bi], weight: 1})
			bi++
		}
	}
	for ei < nExisting {
		all = append(all, td.centroids[ei])
		ei++
	}
	for bi < nBuf {
		all = append(all, centroid{mean: td.buffer[bi], weight: 1})
		bi++
	}

	td.buffer = td.buffer[:0]

	totalWeight := td.totalCount + float64(nBuf)
	td.totalCount = totalWeight

	// Progressive merge with running weight accumulator (O(n) total).
	merged := make([]centroid, 0, int(td.delta)*2)
	cur := all[0]
	weightSoFar := float64(0) // weight of all closed (merged) centroids

	for i := 1; i < len(all); i++ {
		proposedWeight := cur.weight + all[i].weight

		// Quantile boundaries if we were to merge.
		qLeft := weightSoFar / totalWeight
		qRight := (weightSoFar + proposedWeight) / totalWeight

		// Check k-size constraint: the merged centroid must fit within 1 k-unit.
		if td.k(qRight)-td.k(qLeft) <= 1 {
			// Merge: weighted mean update.
			cur.mean = (cur.mean*cur.weight + all[i].mean*all[i].weight) / proposedWeight
			cur.weight = proposedWeight
		} else {
			// Close current centroid and start a new one.
			merged = append(merged, cur)
			weightSoFar += cur.weight
			cur = all[i]
		}
	}
	merged = append(merged, cur)
	td.centroids = merged
}

func (td *TDigest) Quantile(q float64) float64 {
	td.compress() // flush any buffered values

	if len(td.centroids) == 0 {
		return 0
	}
	if q <= 0 {
		return td.min
	}
	if q >= 1 {
		return td.max
	}

	n := td.totalCount
	target := q * n

	// Walk centroids, accumulate weight, interpolate.
	cumWeight := float64(0)
	for i, c := range td.centroids {
		if cumWeight+c.weight > target {
			if i == 0 {
				// First centroid: interpolate between min and centroid mean.
				innerRank := target - cumWeight
				halfW := c.weight / 2
				if innerRank < halfW {
					return td.min + (c.mean-td.min)*(innerRank/halfW)
				}
				return c.mean
			}
			if i == len(td.centroids)-1 {
				// Last centroid: interpolate towards max.
				innerRank := target - cumWeight
				halfW := c.weight / 2
				if innerRank > halfW {
					return c.mean + (td.max-c.mean)*((innerRank-halfW)/halfW)
				}
				return c.mean
			}
			// Interior centroid: interpolate between neighbors.
			prev := td.centroids[i-1]
			innerRank := target - cumWeight
			halfW := c.weight / 2
			if innerRank < halfW {
				dq := c.mean - prev.mean
				frac := (halfW - innerRank) / halfW
				return c.mean - dq*frac*0.5
			}
			next := td.centroids[i+1]
			dq := next.mean - c.mean
			frac := (innerRank - halfW) / halfW
			return c.mean + dq*frac*0.5
		}
		cumWeight += c.weight
	}
	return td.max
}

func (td *TDigest) Count() int64 {
	return int64(td.totalCount) + int64(len(td.buffer))
}

// ByteSize returns the estimated memory footprint in bytes.
func (td *TDigest) ByteSize() int {
	// Each centroid is 16 bytes (two float64s), plus buffer and struct overhead.
	return len(td.centroids)*16 + cap(td.buffer)*8 + 96
}
