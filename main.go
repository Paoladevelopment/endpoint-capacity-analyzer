package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"loadtest/config"
	"loadtest/metrics"
	"loadtest/reports"
	"loadtest/runner"
)

func main() {
	configFile := flag.String("config", "config.json", "path to config file")
	rps := flag.Int("rps", 0, "requests per second")
	duration := flag.Int("duration", 0, "duration in seconds")
	regenerate := flag.String("regenerate", "", "rebuild timeseries.csv from raw/results.bin (or results.json) using attack_start in run_report.json")
	flag.Parse()

	if *regenerate != "" {
		if err := reports.RegenerateTimeseries(*regenerate); err != nil {
			fmt.Fprintf(os.Stderr, "error regenerating timeseries: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Regenerated timeseries in: %s\n", *regenerate)
		return
	}

	if *rps <= 0 || *duration <= 0 {
		fmt.Fprintln(os.Stderr, "error: --rps and --duration are required and must be positive")
		os.Exit(1)
	}

	cfg, err := config.Load(*configFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	runAt := time.Now()

	// Pre-compute paths so the runner can write the binary to the right place.
	outDir := reports.OutputDir(cfg.Name, *rps, runAt)
	rawDir := filepath.Join(outDir, "raw")

	run, err := runner.Run(cfg, *rps, *duration, rawDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error running test: %v\n", err)
		os.Exit(1)
	}

	m := metrics.Compute(run.Results)
	d := metrics.Evaluate(m, cfg.Thresholds)

	if _, err = reports.Write(cfg, *rps, *duration, runAt, m, d, run); err != nil {
		fmt.Fprintf(os.Stderr, "error writing reports: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nReports written to: %s\n", outDir)

	if d.Degraded {
		fmt.Println("Verdict: DEGRADED")
		os.Exit(1)
	}

	fmt.Println("Verdict: STABLE")
}
