package reports

import (
	"testing"

	"github.com/stretchr/testify/require"

	"loadtest/metrics"
)

func TestBuildRow(t *testing.T) {
	c := require.New(t)

	m := &metrics.Metrics{
		TotalRequests: 500,
		SuccessRate:   0.98,
		Throughput:    49.5,
		P50Ms:         30,
		P90Ms:         80,
		P95Ms:         120,
		P99Ms:         200,
		MaxMs:         350,
		Codes2xx:      490,
		Codes3xx:      5,
		Codes4xx:      3,
		Codes5xx:      2,
		NetworkErrors: 1,
	}

	d := &metrics.DegradationResult{
		Degraded: false,
		Reasons:  nil,
	}

	row := buildRow(10, 30, fixedTime(), m, d)

	c.Len(row, len(csvHeader))
	c.Equal("500", row[3])    // total_requests
	c.Equal("0.9800", row[4]) // success_rate
	c.Equal("49.50", row[5])  // throughput
	c.Equal("30", row[6])     // p50_ms
	c.Equal("120", row[8])    // p95_ms
	c.Equal("490", row[11])   // 2xx
	c.Equal("false", row[16]) // degraded
	c.Equal("", row[17])      // degradation_reasons (empty)
}

func TestBuildRow_Degraded(t *testing.T) {
	c := require.New(t)

	m := &metrics.Metrics{TotalRequests: 100, SuccessRate: 0.70}
	d := &metrics.DegradationResult{
		Degraded: true,
		Reasons:  []string{"success rate too low", "p95 latency too high"},
	}

	row := buildRow(5, 10, fixedTime(), m, d)

	c.Equal("true", row[16])
	c.Equal("success rate too low; p95 latency too high", row[17])
}
