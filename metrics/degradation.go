package metrics

import (
	"fmt"

	"loadtest/config"
)

// DegradationResult holds whether the run degraded and why.
type DegradationResult struct {
	Degraded bool
	Reasons  []string
}

// Evaluate checks metrics against thresholds and returns a degradation result.
func Evaluate(m *Metrics, t config.Thresholds) *DegradationResult {
	var reasons []string

	if m.SuccessRate < t.MinSuccessRate {
		reasons = append(reasons, fmt.Sprintf(
			"success rate dropped to %.2f%% (below %.0f%%)",
			m.SuccessRate*100, t.MinSuccessRate*100,
		))
	}

	if m.P95Ms > t.MaxP95LatencyMs {
		reasons = append(reasons, fmt.Sprintf(
			"p95 latency is %.0fms (above %.0fms)",
			m.P95Ms, t.MaxP95LatencyMs,
		))
	}

	return &DegradationResult{
		Degraded: len(reasons) > 0,
		Reasons:  reasons,
	}
}
