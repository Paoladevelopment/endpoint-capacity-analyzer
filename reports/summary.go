package reports

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"loadtest/config"
	"loadtest/metrics"
)

const summaryFile = "summary.txt"

func writeSummary(dir string, cfg *config.Config, rps, durationSec int, runAt time.Time, m *metrics.Metrics, d *metrics.DegradationResult) error {
	content := buildSummary(cfg, rps, durationSec, runAt, m, d)
	return os.WriteFile(filepath.Join(dir, summaryFile), []byte(content), 0644)
}

func buildSummary(cfg *config.Config, rps, durationSec int, runAt time.Time, m *metrics.Metrics, d *metrics.DegradationResult) string {
	t := cfg.Thresholds
	fivexxRate := float64(0)
	if m.TotalRequests > 0 {
		fivexxRate = float64(m.Codes5xx) / float64(m.TotalRequests) * 100
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Load Test Run: %s\n", cfg.Name)
	fmt.Fprintf(&sb, "Endpoint: %s %s\n", cfg.Method, cfg.URL)
	fmt.Fprintf(&sb, "Scenario: %d RPS for %ds (%s)\n\n", rps, durationSec, runAt.Format("2006-01-02 15:04:05"))

	fmt.Fprintf(&sb, "Results:\n")
	fmt.Fprintf(&sb, "  Total requests:   %d\n", m.TotalRequests)
	fmt.Fprintf(&sb, "  Success rate:     %.2f%%  [threshold: >= %.0f%%]  %s\n",
		m.SuccessRate*100, t.MinSuccessRate*100, okLabel(m.SuccessRate >= t.MinSuccessRate))
	fmt.Fprintf(&sb, "  Throughput:       %.2f req/s\n", m.Throughput)
	fmt.Fprintf(&sb, "  p50 latency:      %.0fms\n", m.P50Ms)
	fmt.Fprintf(&sb, "  p90 latency:      %.0fms\n", m.P90Ms)
	fmt.Fprintf(&sb, "  p95 latency:      %.0fms    [threshold: <= %.0fms]  %s\n",
		m.P95Ms, t.MaxP95LatencyMs, okLabel(m.P95Ms <= t.MaxP95LatencyMs))
	fmt.Fprintf(&sb, "  p99 latency:      %.0fms\n", m.P99Ms)
	fmt.Fprintf(&sb, "  5xx rate:         %.2f%%\n", fivexxRate)
	fmt.Fprintf(&sb, "  Network errors:   %d\n\n", m.NetworkErrors)

	if !d.Degraded {
		fmt.Fprintf(&sb, "Verdict: STABLE\n")
		return sb.String()
	}

	fmt.Fprintf(&sb, "Verdict: DEGRADED\n")
	fmt.Fprintf(&sb, "Reasons:\n")
	for _, r := range d.Reasons {
		fmt.Fprintf(&sb, "  - %s\n", r)
	}
	return sb.String()
}

func okLabel(ok bool) string {
	if ok {
		return "OK"
	}
	return "FAIL"
}
