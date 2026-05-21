package runner

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"loadtest/config"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

const (
	dirPerm            = 0755
	defaultResultsFile = "results.bin"
)

var (
	ErrCreateRawDir      = errors.New("cannot create raw dir")
	ErrCreateResultsFile = errors.New("cannot create results file")
	ErrGenerateReport    = errors.New("cannot generate text report")
)

// Result holds everything collected during a single attack run.
type Result struct {
	Results          []*vegeta.Result
	StartTime        time.Time
	VegetaTextReport string
}

// Run executes the load test and writes raw binary results to rawDir.
func Run(cfg *config.Config, rps, durationSec int, rawDir string) (*Result, error) {
	if err := os.MkdirAll(rawDir, dirPerm); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCreateRawDir, err)
	}

	f, err := createRawResultsFile(rawDir)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	timeout := resolveTimeout(cfg.TimeoutSeconds)
	attacker := vegeta.NewAttacker(vegeta.Timeout(timeout))
	rate := vegeta.Rate{
		Freq: rps,
		Per:  time.Second,
	}
	duration := time.Duration(durationSec) * time.Second

	results, start := runAttack(cfg, attacker, rate, duration, vegeta.NewEncoder(f), rps, durationSec)

	text, err := generateTextReport(results)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrGenerateReport, err)
	}

	return &Result{
		Results:          results,
		StartTime:        start,
		VegetaTextReport: text,
	}, nil
}

// resolveTimeout returns the configured timeout,
// defaulting to 30s if unset.
func resolveTimeout(timeoutSec int) time.Duration {
	if timeoutSec == 0 {
		return 30 * time.Second
	}

	return time.Duration(timeoutSec) * time.Second
}

// createRawResultsFile creates the raw results binary file inside rawDir.
func createRawResultsFile(rawDir string) (*os.File, error) {
	name := os.Getenv("LOADTEST_RESULTS_FILE")
	if name == "" {
		name = defaultResultsFile
	}

	f, err := os.Create(filepath.Join(rawDir, name))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCreateResultsFile, err)
	}

	return f, nil
}

// runAttack runs the Vegeta attack and returns collected results and start time.
func runAttack(cfg *config.Config, attacker *vegeta.Attacker, rate vegeta.Rate, duration time.Duration, enc vegeta.Encoder, rps, durationSec int) ([]*vegeta.Result, time.Time) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	start := time.Now()
	var results []*vegeta.Result

	fmt.Printf("Running %d RPS for %ds...\n", rps, durationSec)

	target := buildTarget(cfg)
	for res := range attacker.Attack(vegeta.NewStaticTargeter(target), rate, duration, cfg.Name) {
		results = append(results, res)
		if encErr := enc.Encode(res); encErr != nil {
			fmt.Printf("warning: failed to encode result: %v\n", encErr)
		}

		select {
		case <-ticker.C:
			elapsed := time.Since(start).Round(time.Second)
			fmt.Printf("[%s] %d requests sent\n", elapsed, len(results))
		default:
		}
	}

	return results, start
}

func buildTarget(cfg *config.Config) vegeta.Target {
	header := make(http.Header)
	for k, v := range cfg.Headers {
		header.Set(k, v)
	}

	var body []byte
	if cfg.Body != "" {
		body = []byte(cfg.Body)
	}

	return vegeta.Target{
		Method: cfg.Method,
		URL:    cfg.URL,
		Header: header,
		Body:   body,
	}
}

func generateTextReport(results []*vegeta.Result) (string, error) {
	var vm vegeta.Metrics
	for _, r := range results {
		vm.Add(r)
	}
	vm.Close()

	reporter := vegeta.NewTextReporter(&vm)
	var buf bytes.Buffer
	if err := reporter.Report(&buf); err != nil {
		return "", err
	}

	return buf.String(), nil
}
