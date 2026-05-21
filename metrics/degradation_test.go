package metrics

import (
	"testing"

	"github.com/stretchr/testify/require"

	"loadtest/config"
)

func TestEvaluate_Stable(t *testing.T) {
	c := require.New(t)

	m := &Metrics{
		SuccessRate: 0.99,
		P95Ms:       150,
	}

	thresholds := config.Thresholds{
		MinSuccessRate:  0.95,
		MaxP95LatencyMs: 300,
	}

	d := Evaluate(m, thresholds)

	c.False(d.Degraded)
	c.Empty(d.Reasons)
}

func TestEvaluate_LowSuccessRate(t *testing.T) {
	c := require.New(t)

	m := &Metrics{
		SuccessRate: 0.80,
		P95Ms:       150,
	}

	thresholds := config.Thresholds{
		MinSuccessRate:  0.95,
		MaxP95LatencyMs: 300,
	}

	d := Evaluate(m, thresholds)

	c.True(d.Degraded)
	c.Len(d.Reasons, 1)
	c.Contains(d.Reasons[0], "success rate")
}

func TestEvaluate_HighP95Latency(t *testing.T) {
	c := require.New(t)

	m := &Metrics{
		SuccessRate: 0.99,
		P95Ms:       500,
	}

	thresholds := config.Thresholds{
		MinSuccessRate:  0.95,
		MaxP95LatencyMs: 300,
	}

	d := Evaluate(m, thresholds)

	c.True(d.Degraded)
	c.Len(d.Reasons, 1)
	c.Contains(d.Reasons[0], "p95 latency")
}

func TestEvaluate_BothThresholdsBreached(t *testing.T) {
	c := require.New(t)

	m := &Metrics{
		SuccessRate: 0.70,
		P95Ms:       800,
	}

	thresholds := config.Thresholds{
		MinSuccessRate:  0.95,
		MaxP95LatencyMs: 300,
	}

	d := Evaluate(m, thresholds)

	c.True(d.Degraded)
	c.Len(d.Reasons, 2)
}

func TestEvaluate_ZeroP95Threshold_AlwaysDegrades(t *testing.T) {
	c := require.New(t)

	// MaxP95LatencyMs = 0 means "0ms limit", so any positive latency triggers degradation.
	m := &Metrics{
		SuccessRate: 0.99,
		P95Ms:       1,
	}

	thresholds := config.Thresholds{
		MinSuccessRate:  0.95,
		MaxP95LatencyMs: 0,
	}

	d := Evaluate(m, thresholds)

	c.True(d.Degraded)
	c.Contains(d.Reasons[0], "p95 latency")
}
