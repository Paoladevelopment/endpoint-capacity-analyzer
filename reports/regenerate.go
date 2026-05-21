package reports

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

// RegenerateTimeseries rebuilds timeseries.csv and latency_plot.html from a prior run.
// It prefers raw/results.bin, falls back to raw/results.json, and uses attack_start
// from run_report.json so per-second buckets match the original run.
func RegenerateTimeseries(outDir string) error {
	results, source, err := loadResults(outDir)
	if err != nil {
		return err
	}

	if len(results) == 0 {
		return fmt.Errorf("no results in %s", source)
	}

	startTime, err := resolveAttackStart(outDir, results)
	if err != nil {
		return err
	}

	return writeTimeseries(outDir, results, startTime)
}

type resultsSource struct {
	name string
	load func(path string) ([]*vegeta.Result, error)
}

// resultSources is ordered: first match wins (bin before json).
var resultSources = []resultsSource{
	{name: resultsBinFile, load: LoadResultsBIN},
	{name: resultsJSONFile, load: LoadResultsJSON},
}

func loadResults(outDir string) ([]*vegeta.Result, string, error) {
	rawDir := filepath.Join(outDir, "raw")

	for _, src := range resultSources {
		path := filepath.Join(rawDir, src.name)

		results, err := src.load(path)
		if err == nil {
			return results, src.name, nil
		}

		if isNotExist(err) {
			continue
		}

		return nil, "", fmt.Errorf("%s: %w", src.name, err)
	}

	return nil, "", fmt.Errorf("no %s or %s under %s", resultsBinFile, resultsJSONFile, rawDir)
}

func isNotExist(err error) bool {
	return errors.Is(err, os.ErrNotExist)
}

// LoadResultsBIN reads vegeta's gob-encoded attack results.
func LoadResultsBIN(path string) ([]*vegeta.Result, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	dec := vegeta.NewDecoder(f)
	var results []*vegeta.Result
	for {
		var r vegeta.Result
		if err := dec.Decode(&r); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("decode results: %w", err)
		}
		results = append(results, &r)
	}

	return results, nil
}

// LoadResultsJSON reads vegeta results exported as JSON.
func LoadResultsJSON(path string) ([]*vegeta.Result, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var results []*vegeta.Result
	if err := json.NewDecoder(f).Decode(&results); err != nil {
		return nil, fmt.Errorf("decode results: %w", err)
	}

	return results, nil
}

func resolveAttackStart(outDir string, results []*vegeta.Result) (time.Time, error) {
	path := filepath.Join(outDir, runReportFile)
	data, err := os.ReadFile(path)
	if err == nil {
		var meta struct {
			AttackStart time.Time `json:"attack_start"`
		}
		if json.Unmarshal(data, &meta) == nil && !meta.AttackStart.IsZero() {
			return meta.AttackStart, nil
		}
	}

	if len(results) == 0 {
		return time.Time{}, fmt.Errorf("cannot resolve attack start: no results")
	}

	return earliestTimestamp(results), nil
}

func earliestTimestamp(results []*vegeta.Result) time.Time {
	start := results[0].Timestamp
	for _, r := range results {
		if r.Timestamp.Before(start) {
			start = r.Timestamp
		}
	}

	return start
}
