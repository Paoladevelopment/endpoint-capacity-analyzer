package reports

import (
	"slices"
	"time"
)

// avgMs returns the average latency in milliseconds.
func avgMs(latencies []time.Duration) float64 {
	if len(latencies) == 0 {
		return 0
	}

	var total time.Duration
	for _, l := range latencies {
		total += l
	}

	return float64(total.Milliseconds()) / float64(len(latencies))
}

// percentileMs returns the latency at the given percentile (e.g. 0.95, 0.99) in milliseconds.
func percentileMs(latencies []time.Duration, p float64) float64 {
	if len(latencies) == 0 {
		return 0
	}

	sorted := make([]time.Duration, len(latencies))
	copy(sorted, latencies)
	slices.Sort(sorted)

	idx := int(float64(len(sorted)) * p)
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}

	return float64(sorted[idx].Milliseconds())
}
