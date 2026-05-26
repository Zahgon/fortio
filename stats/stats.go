// Copyright 2017 Fortio Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package stats // import "fortio.org/fortio/stats"

import (
	"io"

	"fortio.org/log"
)

// Counter is a type whose instances record values
// and calculate stats (count, average, min, max, and stddev).
type Counter struct {
	Count        int64
	Min          float64
	Max          float64
	Sum          float64
	sumOfSquares float64
}

// Record records a data point.
func (c *Counter) Record(v float64) {
	_ = "STUB: not implemented"

	// RecordN efficiently records the same value N times.
	return
}

func (c *Counter) RecordN(v float64, n int) { _ = "STUB: not implemented"; return }

// Avg returns the average.
func (c *Counter) Avg() float64 { _ = "STUB: not implemented"; return 0 }

// StdDev returns the standard deviation.
func (c *Counter) StdDev() float64 { _ = "STUB: not implemented"; return 0 }

// should never happen but it does

// Print prints stats.
func (c *Counter) Print(out io.Writer, msg string) { _ = "STUB: not implemented"; return }

// Log outputs the stats to the logger.
func (c *Counter) Log(msg string) { _ = "STUB: not implemented"; return }

// Reset clears the counter to reset it to original 'no data' state.
func (c *Counter) Reset() { _ = "STUB: not implemented"; return }

// Transfer merges the data from src into this Counter and clears src.
func (c *Counter) Transfer(src *Counter) { _ = "STUB: not implemented"; return }

// nothing to do

// copy everything at once

// Histogram - written in go with inspiration from https://github.com/facebook/wdt/blob/master/util/Stats.h

// The intervals are [prev, current] so for "90" (previous is 80) the values in that bucket are >80 and <=90
// that way a cumulative % up to that bucket means X% of the data <= 90 (or 100-X% > 90), works well for max too
// There are 2 special buckets - the first one is from min to and including 0,
// one after the last for value > last and up to max.
var (
	histogramBucketValues = []int32{
		0, 1, 2, 3, 4, 5, 6,
		7, 8, 9, 10, 11, // initially increment buckets by 1, my amp goes to 11 !
		12, 14, 16, 18, 20, // then by 2
		25, 30, 35, 40, 45, 50, // then by 5
		60, 70, 80, 90, 100, // then by 10
		120, 140, 160, 180, 200, // line3 *10
		250, 300, 350, 400, 450, 500, // line4 *10
		600, 700, 800, 900, 1000, // line5 *10
		2000, 3000, 4000, 5000, 7500, 10000, // another order of magnitude coarsly covered
		20000, 30000, 40000, 50000, 75000, 100000, // ditto, the end
	}
	numValues  = len(histogramBucketValues)
	numBuckets = numValues + 1 // 1 special first bucket is <= 0; and 1 extra last bucket is > 100000
	firstValue = float64(histogramBucketValues[0])
	lastValue  = float64(histogramBucketValues[numValues-1])
	val2Bucket []int // ends at 1000. Remaining values will not be received in constant time.

	maxArrayValue      = int32(1000) // Last value looked up as O(1) array, the rest is linear search
	maxArrayValueIndex = -1          // Index of maxArrayValue
)

// Histogram extends Counter and adds a histogram.
// Must be created using NewHistogram or anotherHistogram.Clone()
// and not directly.
type Histogram struct {
	Counter
	Offset  float64 // offset applied to data before fitting into buckets
	Divider float64 // divider applied to data before fitting into buckets
	// Don't access directly (outside of this package):
	Hdata []int32 // numValues buckets (one more than values, for last one)
}

// For export of the data:

// Interval is a range from start to end.
// Interval are left closed, open right expect the last one which includes Max.
// i.e., [Start, End] with the next one being [PrevEnd, NextEnd].
type Interval struct {
	Start float64
	End   float64
}

// Bucket is the data for 1 bucket: an Interval and the occurrence Count for
// that interval.
type Bucket struct {
	Interval
	Percent float64 // Cumulative percentile
	Count   int64   // How many in this bucket
}

// Percentile value for the percentile.
type Percentile struct {
	Percentile float64 // For this Percentile
	Value      float64 // value at that Percentile
}

// HistogramData is the exported Histogram data, a sorted list of intervals
// covering [Min, Max]. Pure data, so Counter for instance is flattened.
type HistogramData struct {
	Count       int64
	Min         float64
	Max         float64
	Sum         float64
	Avg         float64
	StdDev      float64
	Data        []Bucket
	Percentiles []Percentile `json:"Percentiles,omitempty"`
}

// NewHistogram creates a new histogram (sets up the buckets).
// Divider value can not be zero, otherwise returns zero.
func NewHistogram(offset float64, divider float64) *Histogram {
	_ = "STUB: not implemented"
	return nil
}

// Val2Bucket values are kept in two different structure
// val2Bucket allows you reach between 0 and 1000 in constant time.
//
//nolint:gochecknoinits // we need to init these.
func init() {
	val2Bucket = make([]int, maxArrayValue)
	maxArrayValueIndex = -1
	for i, value := range histogramBucketValues {
		if value == maxArrayValue {
			maxArrayValueIndex = i
			break
		}
	}
	if maxArrayValueIndex == -1 {
		log.Fatalf("Bug boundary maxArrayValue=%d not found in bucket list %v", maxArrayValue, histogramBucketValues)
	}
	idx := 0
	for i := range maxArrayValue {
		if i >= histogramBucketValues[idx] {
			idx++
		}
		val2Bucket[i] = idx
	}
	// coding bug detection (aka impossible if it works once) until 1000
	if idx != maxArrayValueIndex {
		log.Fatalf("Bug in creating histogram index idx %d vs index %d up to %d", idx, int(maxArrayValue), maxArrayValue)
	}
}

// lookUpIdx looks for scaledValue's index in histogramBucketValues
// TODO: change linear time to O(log(N)) with binary search.
func lookUpIdx(scaledValue int) int { _ = "STUB: not implemented"; return 0 }

//nolint:gosec // we limit ourselves to 32 bits counts.
// constant

// Record records a data point.
func (h *Histogram) Record(v float64) {
	_ = "STUB: not implemented"

	// RecordN efficiently records a data point N times.
	return
}

func (h *Histogram) RecordN(v float64, n int) { _ = "STUB: not implemented"; return }

// Records v value to count times.
func (h *Histogram) record(v float64, count int) {
	_ = "STUB: not implemented"
	// Scaled value to bucketize - we used to subtract epsilon because the interval
	// is open to the left ] start, end ] so when exactly on start it has
	// to fall on the previous bucket: which is more correctly done using
	// math.Ceil()-1 but that doesn't work... so back to epsilon distance.
	return
}

// last bucket is for > last value

// else we look it up (with the open interval adjustment)

//nolint:gosec // we limit ourselves to 32 bits counts.

// CalcPercentile returns the value for an input percentile
// e.g., for 90. as input returns an estimate of the original value threshold
// where 90.0% of the data is below said threshold.
// with 3 data points 10, 20, 30; p0-p33.33 == 10, p 66.666 = 20, p100 = 30
// p33.333 - p66.666 = linear between 10 and 20; so p50 = 15
// TODO: consider spreading the count of the bucket evenly from start to end
// so the % grows by at least to 1/N on start of range, and for last range
// when start == end we should get to that % faster.
func (e *HistogramData) CalcPercentile(percentile float64) float64 {
	_ = "STUB: not implemented"
	return 0
}

// We assume Min is at least a single point so at least covers 1/Count %
// previous percentile

// not reached

// Export translate the internal representation of the histogram data in
// an externally usable one. Calculates the request Percentiles.
func (h *Histogram) Export() *HistogramData { _ = "STUB: not implemented"; return nil }

// calculate the last bucket index

// previous bucket value:

// export the data of each bucket of the histogram

// empty bucket: skip it, but update prev which is needed for next iteration

// First entry, start is min

// Last Entry

// CalcPercentiles calculates the requested percentile and adds them to the
// HistogramData. Potential TODO: sort or assume sorting and calculate all
// the percentiles in 1 pass (greater and greater values).
func (e *HistogramData) CalcPercentiles(percentiles []float64) *HistogramData {
	_ = "STUB: not implemented"
	return nil
}

// Print dumps the histogram (and counter) to the provided writer.
// Also calculates the percentile.
func (e *HistogramData) Print(out io.Writer, msg string) { _ = "STUB: not implemented"; return }

// the base counterpart:

// last interval is inclusive (of max value)

// print the information of target percentiles

// Print dumps the histogram (and counter) to the provided writer.
// Also calculates the percentiles. Use Export() once and Print if you
// are going to need the Export results too.
func (h *Histogram) Print(out io.Writer, msg string, percentiles []float64) {
	_ = "STUB: not implemented"
	return
}

// Log Logs the histogram to the counter.
func (h *Histogram) Log(msg string, percentiles []float64) { _ = "STUB: not implemented"; return }

// Reset clears the data. Reset it to NewHistogram state.
func (h *Histogram) Reset() {
	_ = "STUB: not implemented"

	// Leave Offset and Divider alone
	return
}

// Clone returns a copy of the histogram.
func (h *Histogram) Clone() *Histogram { _ = "STUB: not implemented"; return nil }

// CopyFrom sets the content of this object to a copy of the src.
func (h *Histogram) CopyFrom(src *Histogram) { _ = "STUB: not implemented"; return }

// copyHDataFrom appends histogram data values to this object from the src.
// Src histogram data values will be appended according to this object's
// offset and divider.
func (h *Histogram) copyHDataFrom(src *Histogram) { _ = "STUB: not implemented"; return }

// Merge two different histogram with different scale parameters
// Lowest offset and highest divider value will be selected on new Histogram as scale parameters.
func Merge(h1 *Histogram, h2 *Histogram) *Histogram { _ = "STUB: not implemented"; return nil }

// Transfer merges the data from src into this Histogram and clears src.
func (h *Histogram) Transfer(src *Histogram) { _ = "STUB: not implemented"; return }

// ParsePercentiles extracts the percentiles from string (flag).
func ParsePercentiles(percentiles string) ([]float64, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// will make a size 1 array for empty input!

// RoundToDigits rounds the input to digits number of digits after decimal point.
// Note this incorrectly rounds the last digit of negative numbers.
func RoundToDigits(v float64, digits int) float64 { _ = "STUB: not implemented"; return 0 }

// Round rounds to 4 digits after the decimal point.
func Round(v float64) float64 { _ = "STUB: not implemented"; return 0 }

// Occurrence is a type that stores the occurrences of the keys.
// Could be directly an alias for map[string]int but keeping the
// outer struct for parity with Counter and Histogram and to keep
// 1.38's API.
type Occurrence struct {
	m map[string]int
}

// NewOccurrence create a new occurrence (map).
func NewOccurrence() *Occurrence { _ = "STUB: not implemented"; return nil }

// Record records a new occurrence of the key.
func (o *Occurrence) Record(key string) {
	_ = "STUB: not implemented"

	// AggregateAndToString aggregates the data from the object into the passed in totals map
	// and returns a string suitable for printing usage counts per key of the incoming object.
	return
}

func (o *Occurrence) AggregateAndToString(totals map[string]int) string {
	_ = "STUB: not implemented"
	return ""
}

// Special case for single entry in the map, no [] form
// and the count is omitted (already printed in runner IP count case).
