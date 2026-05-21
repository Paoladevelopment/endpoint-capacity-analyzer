package reports

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"loadtest/config"
	"loadtest/metrics"
	"loadtest/runner"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

const (
	dirPerm              = 0755
	vegetaTextReportFile = "vegeta_report.txt"
	vegetaJSONReportFile = "vegeta_report.json"
	vegetaHistFile       = "vegeta_hist.txt"
	vegetaHDRFile        = "vegeta_hdr.txt"
	resultsJSONFile      = "results.json"
	resultsBinFile       = "results.bin"
	runReportFile        = "run_report.json"
)

// defaultBuckets are the latency bucket boundaries used in the histogram report.
var defaultBuckets = vegeta.Buckets{
	0,
	1 * time.Millisecond,
	5 * time.Millisecond,
	10 * time.Millisecond,
	25 * time.Millisecond,
	50 * time.Millisecond,
	100 * time.Millisecond,
	250 * time.Millisecond,
	500 * time.Millisecond,
	1000 * time.Millisecond,
}

type runReport struct {
	TestName           string         `json:"test_name"`
	Endpoint           string         `json:"endpoint"`
	RunAt              time.Time      `json:"run_at"`
	AttackStart        time.Time      `json:"attack_start"`
	RPS                int            `json:"rps"`
	DurationSeconds    int            `json:"duration_seconds"`
	TotalRequests      uint64         `json:"total_requests"`
	SuccessRate        float64        `json:"success_rate"`
	Throughput         float64        `json:"throughput"`
	P50LatencyMs       float64        `json:"p50_latency_ms"`
	P90LatencyMs       float64        `json:"p90_latency_ms"`
	P95LatencyMs       float64        `json:"p95_latency_ms"`
	P99LatencyMs       float64        `json:"p99_latency_ms"`
	MaxLatencyMs       float64        `json:"max_latency_ms"`
	StatusCodes        map[string]int `json:"status_codes"`
	NetworkErrors      int            `json:"network_errors"`
	Degraded           bool           `json:"degraded"`
	DegradationReasons []string       `json:"degradation_reasons"`
}

// Write creates the output directory and generates all reports.
// Returns the path to the output directory.
func Write(cfg *config.Config, rps, durationSec int, runAt time.Time, m *metrics.Metrics, d *metrics.DegradationResult, run *runner.Result) (string, error) {
	outDir := OutputDir(cfg.Name, rps, runAt)
	rawDir := filepath.Join(outDir, "raw")

	if err := os.MkdirAll(rawDir, dirPerm); err != nil {
		return "", fmt.Errorf("cannot create output dir: %w", err)
	}

	if err := os.WriteFile(filepath.Join(rawDir, vegetaTextReportFile), []byte(run.VegetaTextReport), 0644); err != nil {
		return "", fmt.Errorf("vegeta text report: %w", err)
	}

	if err := writeVegetaJSONReport(rawDir, run); err != nil {
		return "", fmt.Errorf("vegeta json report: %w", err)
	}

	if err := writeResultsJSON(rawDir, run); err != nil {
		return "", fmt.Errorf("results json: %w", err)
	}

	if err := writeVegetaHistReport(rawDir, run); err != nil {
		return "", fmt.Errorf("vegeta hist report: %w", err)
	}

	if err := writeVegetaHDRReport(rawDir, run); err != nil {
		return "", fmt.Errorf("vegeta hdr report: %w", err)
	}

	if err := writeSummary(outDir, cfg, rps, durationSec, runAt, m, d); err != nil {
		return "", fmt.Errorf("summary: %w", err)
	}

	if err := writeMetricsCSV(outDir, rps, durationSec, runAt, m, d); err != nil {
		return "", fmt.Errorf("metrics csv: %w", err)
	}

	if err := writeTimeseries(outDir, run.Results, run.StartTime); err != nil {
		return "", fmt.Errorf("timeseries: %w", err)
	}

	if err := writeRunReport(outDir, cfg, rps, durationSec, runAt, run.StartTime, m, d); err != nil {
		return "", fmt.Errorf("run report: %w", err)
	}

	return outDir, nil
}

// writeVegetaJSONReport writes vegeta's own JSON metrics to raw/vegeta_report.json.
// Use this as a reference to verify our own metrics calculations.
func writeVegetaJSONReport(rawDir string, run *runner.Result) error {
	var vm vegeta.Metrics
	for _, r := range run.Results {
		vm.Add(r)
	}
	vm.Close()

	var buf bytes.Buffer
	if err := vegeta.NewJSONReporter(&vm)(&buf); err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(rawDir, vegetaJSONReportFile), buf.Bytes(), 0644)
}

// writeResultsJSON writes every individual request result to raw/results.json.
// Each entry includes code, latency, body, headers, and error — useful for debugging failures.
func writeResultsJSON(rawDir string, run *runner.Result) error {
	f, err := os.Create(filepath.Join(rawDir, resultsJSONFile))
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(run.Results)
}

// writeVegetaHistReport writes a bucket histogram to raw/vegeta_hist.txt.
func writeVegetaHistReport(rawDir string, run *runner.Result) error {
	hist := &vegeta.Histogram{Buckets: defaultBuckets}
	for _, r := range run.Results {
		hist.Add(r)
	}

	var buf bytes.Buffer
	if err := vegeta.NewHistogramReporter(hist)(&buf); err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(rawDir, vegetaHistFile), buf.Bytes(), 0644)
}

// writeVegetaHDRReport writes an HDR percentile plot to raw/vegeta_hdr.txt,
// plottable at https://hdrhistogram.github.io/HdrHistogram/plotFiles.html.
func writeVegetaHDRReport(rawDir string, run *runner.Result) error {
	var vm vegeta.Metrics
	for _, r := range run.Results {
		vm.Add(r)
	}
	vm.Close()

	var buf bytes.Buffer
	if err := vegeta.NewHDRHistogramPlotReporter(&vm)(&buf); err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(rawDir, vegetaHDRFile), buf.Bytes(), 0644)
}

func writeRunReport(dir string, cfg *config.Config, rps, durationSec int, runAt, attackStart time.Time, m *metrics.Metrics, d *metrics.DegradationResult) error {
	reasons := d.Reasons
	if reasons == nil {
		reasons = []string{}
	}

	report := runReport{
		TestName:           cfg.Name,
		Endpoint:           fmt.Sprintf("%s %s", cfg.Method, cfg.URL),
		RunAt:              runAt.UTC(),
		AttackStart:        attackStart.UTC(),
		RPS:                rps,
		DurationSeconds:    durationSec,
		TotalRequests:      m.TotalRequests,
		SuccessRate:        m.SuccessRate,
		Throughput:         m.Throughput,
		P50LatencyMs:       m.P50Ms,
		P90LatencyMs:       m.P90Ms,
		P95LatencyMs:       m.P95Ms,
		P99LatencyMs:       m.P99Ms,
		MaxLatencyMs:       m.MaxMs,
		StatusCodes:        m.StatusCodes,
		NetworkErrors:      m.NetworkErrors,
		Degraded:           d.Degraded,
		DegradationReasons: reasons,
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, runReportFile), data, 0644)
}

// OutputDir returns the deterministic output directory path for a run.
// Call this before runner.Run to pre-compute the rawDir path.
func OutputDir(name string, rps int, runAt time.Time) string {
	ts := runAt.Format("2006-01-02-150405")
	return filepath.Join("output", fmt.Sprintf("%s-%drps-%s", name, rps, ts))
}
