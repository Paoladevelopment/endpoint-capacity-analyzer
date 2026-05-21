package reports

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAvgMs(t *testing.T) {
	c := require.New(t)

	empty := []time.Duration{}
	c.Equal(0.0, avgMs(nil))
	c.Equal(0.0, avgMs(empty))

	single := []time.Duration{50 * time.Millisecond}
	c.Equal(50.0, avgMs(single))

	latencies := []time.Duration{10 * time.Millisecond, 20 * time.Millisecond, 30 * time.Millisecond}
	c.Equal(20.0, avgMs(latencies))
}

func TestPercentileMs(t *testing.T) {
	c := require.New(t)

	c.Equal(0.0, percentileMs(nil, 0.95))

	empty := []time.Duration{}
	c.Equal(0.0, percentileMs(empty, 0.95))

	single := []time.Duration{100 * time.Millisecond}
	c.Equal(100.0, percentileMs(single, 0.95))

	// single element always returns that element
	c.Equal(100.0, percentileMs([]time.Duration{100 * time.Millisecond}, 0.95))

	latencies := []time.Duration{
		10 * time.Millisecond,
		20 * time.Millisecond,
		30 * time.Millisecond,
		40 * time.Millisecond,
		50 * time.Millisecond,
		60 * time.Millisecond,
		70 * time.Millisecond,
		80 * time.Millisecond,
		90 * time.Millisecond,
		100 * time.Millisecond,
	}

	// p50 → idx 5 → 60ms
	c.Equal(60.0, percentileMs(latencies, 0.50))
	// p95 → idx 9 → 100ms
	c.Equal(100.0, percentileMs(latencies, 0.95))
	// p99 → idx 9 (clamped to last) → 100ms
	c.Equal(100.0, percentileMs(latencies, 0.99))
}
