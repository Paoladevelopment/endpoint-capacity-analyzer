package reports

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"loadtest/config"
	"loadtest/metrics"
)

func TestOkLabel(t *testing.T) {
	c := require.New(t)
	c.Equal("OK", okLabel(true))
	c.Equal("FAIL", okLabel(false))
}

func TestBuildSummary_Stable(t *testing.T) {
	c := require.New(t)

	cfg := &config.Config{
		Name:   "my-test",
		Method: "GET",
		URL:    "http://example.com",
		Thresholds: config.Thresholds{
			MinSuccessRate:  0.95,
			MaxP95LatencyMs: 300,
		},
	}

	m := &metrics.Metrics{
		TotalRequests: 100,
		SuccessRate:   0.99,
		P95Ms:         150,
	}

	d := &metrics.DegradationResult{
		Degraded: false,
		Reasons:  nil,
	}

	out := buildSummary(cfg, 50, 10, fixedTime(), m, d)

	c.Contains(out, "Verdict: STABLE")
	c.Contains(out, "my-test")
	c.Contains(out, "GET http://example.com")
	c.NotContains(out, "DEGRADED")
}

func TestBuildSummary_Degraded(t *testing.T) {
	c := require.New(t)

	cfg := &config.Config{
		Name:   "slow-test",
		Method: "POST",
		URL:    "http://example.com/api",
		Thresholds: config.Thresholds{
			MinSuccessRate:  0.95,
			MaxP95LatencyMs: 300,
		},
	}

	m := &metrics.Metrics{
		TotalRequests: 100,
		SuccessRate:   0.80,
		P95Ms:         500,
	}

	d := &metrics.DegradationResult{
		Degraded: true,
		Reasons:  []string{"p95 latency too high", "success rate too low"},
	}

	out := buildSummary(cfg, 50, 10, fixedTime(), m, d)

	c.Contains(out, "Verdict: DEGRADED")
	c.Contains(out, "p95 latency too high")
	c.Contains(out, "success rate too low")
	c.True(strings.Count(out, "FAIL") >= 2)
}

func TestBuildSummary_ZeroRequests(t *testing.T) {
	c := require.New(t)

	cfg := &config.Config{
		Name: "empty", Method: "GET", URL: "http://example.com",
	}

	m := &metrics.Metrics{TotalRequests: 0}
	d := &metrics.DegradationResult{}

	// Should not panic on division by zero for 5xx rate.
	out := buildSummary(cfg, 10, 5, fixedTime(), m, d)
	c.Contains(out, "Total requests:   0")
}
