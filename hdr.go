package percentile

import (
	"math"
	"math/bits"
)

// HDRHistogram is a fixed-memory histogram that uses logarithmically spaced
// buckets with linear sub-buckets to achieve configurable precision across a
// wide dynamic range. Inspired by Gil Tene's HdrHistogram.
type HDRHistogram struct {
	lowestDiscernible  int64
	highestTrackable   int64
	significantDigits  int
	subBucketCount     int
	subBucketHalfCount int
	subBucketMask      int64
	subBucketHalfBits  int
	bucketCount        int
	countsLen          int
	counts             []int64
	totalCount         int64
	minValue           int64
	maxValue           int64
}

// NewHDRHistogram creates a new HDR Histogram.
//   - lowestDiscernible: the smallest value that can be distinguished from 0
//   - highestTrackable:  the largest value to be recorded
//   - significantDigits: number of significant decimal digits of precision (1-5)
func NewHDRHistogram(lowestDiscernible, highestTrackable int64, significantDigits int) *HDRHistogram {
	if lowestDiscernible < 1 {
		lowestDiscernible = 1
	}
	if significantDigits < 1 {
		significantDigits = 1
	}
	if significantDigits > 5 {
		significantDigits = 5
	}

	largestExact := 2 * math.Pow(10, float64(significantDigits))
	subBucketCountMagnitude := int(math.Ceil(math.Log2(largestExact)))
	subBucketCount := 1 << subBucketCountMagnitude
	subBucketHalfCount := subBucketCount / 2
	subBucketHalfBits := subBucketCountMagnitude - 1
	subBucketMask := int64(subBucketCount-1) << int(bits.Len64(uint64(lowestDiscernible))-1)

	// Determine the number of buckets needed to cover highestTrackable.
	smallestUntrackable := int64(subBucketCount) << int(bits.Len64(uint64(lowestDiscernible))-1)
	bucketCount := 1
	for smallestUntrackable <= highestTrackable {
		smallestUntrackable <<= 1
		bucketCount++
	}

	countsLen := (bucketCount + 1) * subBucketHalfCount
	h := &HDRHistogram{
		lowestDiscernible:  lowestDiscernible,
		highestTrackable:   highestTrackable,
		significantDigits:  significantDigits,
		subBucketCount:     subBucketCount,
		subBucketHalfCount: subBucketHalfCount,
		subBucketMask:      subBucketMask,
		subBucketHalfBits:  subBucketHalfBits,
		bucketCount:        bucketCount,
		countsLen:          countsLen,
		counts:             make([]int64, countsLen),
		minValue:           math.MaxInt64,
		maxValue:           0,
	}
	return h
}

func (h *HDRHistogram) Add(v float64) {
	iv := int64(v)
	if iv < h.lowestDiscernible {
		iv = h.lowestDiscernible
	}
	idx := h.countsIndex(iv)
	if idx < 0 || idx >= h.countsLen {
		return // value outside trackable range, silently drop
	}
	h.counts[idx]++
	h.totalCount++
	if iv < h.minValue {
		h.minValue = iv
	}
	if iv > h.maxValue {
		h.maxValue = iv
	}
}

func (h *HDRHistogram) countsIndex(v int64) int {
	bucket := h.bucketFor(v)
	sub := h.subBucketFor(v, bucket)
	return h.countsArrayIndex(bucket, sub)
}

func (h *HDRHistogram) bucketFor(v int64) int {
	pow2Ceiling := bits.Len64(uint64(v | h.subBucketMask))
	return int(pow2Ceiling) - h.subBucketHalfBits - int(bits.Len64(uint64(h.lowestDiscernible)))
}

func (h *HDRHistogram) subBucketFor(v int64, bucket int) int {
	return int(v >> uint(bucket+int(bits.Len64(uint64(h.lowestDiscernible)))-1))
}

func (h *HDRHistogram) countsArrayIndex(bucket, sub int) int {
	return sub + (bucket+1)*(h.subBucketHalfCount) - h.subBucketHalfCount
}

func (h *HDRHistogram) Quantile(q float64) float64 {
	if h.totalCount == 0 {
		return 0
	}
	if q <= 0 {
		return float64(h.minValue)
	}
	if q >= 1 {
		return float64(h.maxValue)
	}

	targetCount := int64(q*float64(h.totalCount) + 0.5)
	if targetCount < 1 {
		targetCount = 1
	}

	var runningCount int64
	for i := 0; i < h.countsLen; i++ {
		runningCount += h.counts[i]
		if runningCount >= targetCount {
			return float64(h.valueFromIndex(i))
		}
	}
	return float64(h.maxValue)
}

func (h *HDRHistogram) valueFromIndex(idx int) int64 {
	bucket := idx/h.subBucketHalfCount - 1
	sub := idx%h.subBucketHalfCount + h.subBucketHalfCount
	if bucket < 0 {
		bucket = 0
		sub -= h.subBucketHalfCount
	}
	return int64(sub) << uint(bucket+int(bits.Len64(uint64(h.lowestDiscernible)))-1)
}

func (h *HDRHistogram) Count() int64 {
	return h.totalCount
}

// ByteSize returns the estimated memory footprint of the histogram in bytes.
func (h *HDRHistogram) ByteSize() int {
	// Each count is int64 (8 bytes) plus the struct overhead.
	return len(h.counts)*8 + 128
}
