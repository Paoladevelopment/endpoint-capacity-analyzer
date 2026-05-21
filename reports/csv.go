package reports

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"loadtest/metrics"
)

const metricsCSVFile = "metrics.csv"

var csvHeader = []string{
	"run_id", "rps", "duration_seconds", "total_requests",
	"success_rate", "throughput", "p50_ms", "p90_ms", "p95_ms", "p99_ms", "max_ms",
	"2xx", "3xx", "4xx", "5xx", "network_errors", "degraded", "degradation_reasons",
}

func writeMetricsCSV(dir string, rps, durationSec int, runAt time.Time, m *metrics.Metrics, d *metrics.DegradationResult) error {
	f, err := os.Create(filepath.Join(dir, metricsCSVFile))
	if err != nil {
		return err
	}

	defer f.Close()

	w := csv.NewWriter(f)
	if err := w.Write(csvHeader); err != nil {
		return err
	}

	row := buildRow(rps, durationSec, runAt, m, d)
	if err := w.Write(row); err != nil {
		return err
	}

	w.Flush()
	return w.Error()
}

func buildRow(rps, durationSec int, runAt time.Time, m *metrics.Metrics, d *metrics.DegradationResult) []string {
	return []string{
		runAt.Format("20060102-150405"),
		strconv.Itoa(rps),
		strconv.Itoa(durationSec),
		strconv.FormatUint(m.TotalRequests, 10),
		strconv.FormatFloat(m.SuccessRate, 'f', 4, 64),
		strconv.FormatFloat(m.Throughput, 'f', 2, 64),
		strconv.FormatFloat(m.P50Ms, 'f', 0, 64),
		strconv.FormatFloat(m.P90Ms, 'f', 0, 64),
		strconv.FormatFloat(m.P95Ms, 'f', 0, 64),
		strconv.FormatFloat(m.P99Ms, 'f', 0, 64),
		strconv.FormatFloat(m.MaxMs, 'f', 0, 64),
		strconv.Itoa(m.Codes2xx),
		strconv.Itoa(m.Codes3xx),
		strconv.Itoa(m.Codes4xx),
		strconv.Itoa(m.Codes5xx),
		strconv.Itoa(m.NetworkErrors),
		strconv.FormatBool(d.Degraded),
		strings.Join(d.Reasons, "; "),
	}
}
