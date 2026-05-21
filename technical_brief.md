# Feature: Configurable Load Test Runner with Degradation Reports

## Goal

Implement a Go-based load testing tool using Vegeta to answer:

> At what traffic level does an endpoint start failing or degrading?

The tool runs **one scenario per invocation**. After each run, the user reviews the reports and decides whether to run the next scenario. This keeps the feedback loop manual and deliberate.

## Main use case

Run a load test against a staging endpoint, for example `create-identity`, at a chosen RPS level. Review the results. If the endpoint is stable, run again at a higher RPS. Repeat until degradation is detected.

The output helps identify the maximum stable RPS supported by the endpoint.

## Design decision: one scenario per run

The tool does **not** chain scenarios automatically. There is no `scenarios` array and no `stop_on_degradation` flag.

Each invocation:
1. Reads endpoint config from `config.json`.
2. Accepts the scenario (RPS and duration) via CLI flags.
3. Runs the test.
4. Generates all reports.
5. Exits.

The user compares reports across runs manually and decides when degradation has occurred.

## Project layout

```
load-tester/
  main.go
  go.mod
  config/
    config.go
  runner/
    runner.go
  metrics/
    metrics.go
    degradation.go
  reports/
    writer.go
    summary.go
    csv.go
    timeseries.go
  examples/
    config.example.json
  output/          ← gitignored, created at runtime
```

## Requirements

### 1. Configurable input

Each user copies `examples/config.example.json` to `config.json` and fills in their values directly. `config.json` is gitignored so credentials never reach the repository.

```json
{
  "name": "create-identity-load-test",
  "method": "POST",
  "url": "https://api.identity.truorastaging.com/v1/processes/",
  "headers": {
    "Content-Type": "application/x-www-form-urlencoded",
    "Truora-Api-Key": "your-api-key-here"
  },
  "body": "country=CO&document_type=national-id",
  "timeout_seconds": 10,
  "thresholds": {
    "min_success_rate": 0.99,
    "max_p95_latency_ms": 1000
  }
}
```

The scenario is passed via CLI flags at run time:

```
go run . --rps 100 --duration 300
```

No environment variable interpolation. Credentials go directly in `config.json`.

### 2. Load test execution

For the single scenario:

- Run Vegeta at the configured RPS and duration.
- Collect results in memory and stream raw Vegeta binary results to disk simultaneously.
- Calculate aggregated metrics from the collected results.
- Evaluate degradation thresholds.
- Print a progress line to stdout every 30 seconds during the attack.

A run is marked **degraded** when any threshold is exceeded:

- Success rate below `min_success_rate`
- p95 latency above `max_p95_latency_ms`

All other metrics (p99, 5xx count, network errors) are always reported as informational data but do not trigger degradation on their own.

### 3. Reports to generate

Each run creates a timestamped output folder:

```
output/create-identity-load-test-100rps-2026-05-14-172700/
```

The folder name includes the RPS level so multiple runs are easy to compare.

Inside it, generate:

#### A. Raw Vegeta binary results

```
raw/results.bin
```

The raw Vegeta binary file. Source of truth. Can be replayed with `vegeta report` or `vegeta plot` if the CLI is installed.

#### B. Vegeta native text report

```
raw/vegeta_report.txt
```

Generated using the Vegeta Go library (`vegeta.NewTextReporter`). Same output as `vegeta report`:

```
Requests      [total, rate, throughput]  30000, 100.00, 99.97
Duration      [total, attack, wait]      5m0s, 5m0s, 12.345ms
Latencies     [min, mean, 50, 90, 95, 99, max]  ...
Bytes In      [total, mean]  ...
Bytes Out     [total, mean]  ...
Success       [ratio]        100.00%
Status Codes  [code:count]   200:30000
```

#### C. HTML latency chart

```
raw/latency_plot.html
```

A self-contained HTML page using Chart.js (CDN) that plots avg and p95 latency per second from the timeseries data. No external CLI required.

#### D. Summary TXT report

Human-readable report: `summary.txt`

```
Load Test Run: create-identity-load-test
Endpoint: POST https://api.identity.truorastaging.com/v1/processes/
Scenario: 100 RPS for 5m (2026-05-14 17:27:00)

Results:
  Total requests:   30000
  Success rate:     100.00%  [threshold: >= 99%]  OK
  Throughput:       99.97 req/s
  p50 latency:      45ms
  p90 latency:      120ms
  p95 latency:      200ms    [threshold: <= 1000ms]  OK
  p99 latency:      400ms
  5xx rate:         0.00%
  Network errors:   0

Verdict: STABLE
```

If degraded, also include:

```
Verdict: DEGRADED
Reasons:
  - success rate dropped to 97.50% (below 99%)
  - p95 latency is 1340ms (above 1000ms)
```

#### E. Scenario CSV row

File: `metrics.csv`

```
run_id,rps,duration_seconds,total_requests,success_rate,throughput,p50_ms,p90_ms,p95_ms,p99_ms,max_ms,2xx,3xx,4xx,5xx,network_errors,degraded,degradation_reasons
```

One row per run. Easy to copy into a comparison spreadsheet across multiple runs.

#### F. Time-series CSV

File: `timeseries.csv`

```
second,total_requests,successes,failures,avg_latency_ms,p95_latency_ms,2xx,3xx,4xx,5xx,network_errors
```

Purpose: identify whether failures appeared immediately, after several minutes, or progressively as the service saturated.

#### G. Machine-readable run report

File: `run_report.json`

```json
{
  "test_name": "create-identity-load-test",
  "endpoint": "POST https://api.identity.truorastaging.com/v1/processes/",
  "run_at": "2026-05-14T17:27:00Z",
  "rps": 100,
  "duration_seconds": 300,
  "total_requests": 30000,
  "success_rate": 1.0,
  "throughput": 99.97,
  "p50_latency_ms": 45,
  "p90_latency_ms": 120,
  "p95_latency_ms": 200,
  "p99_latency_ms": 400,
  "max_latency_ms": 900,
  "status_codes": { "200": 30000 },
  "network_errors": 0,
  "degraded": false,
  "degradation_reasons": []
}
```

### 4. Implementation notes

- `config.json` is gitignored. Users copy `examples/config.example.json` and fill in credentials directly. No env var interpolation.
- Use `os.ReadFile` / `os.WriteFile`; avoid deprecated `ioutil`.
- Collect results in memory and write binary file concurrently during the attack.
- Include a configurable request timeout via `timeout_seconds`.
- Print a one-line progress indicator every 30 seconds during the attack.
- Use clear, short error messages for: missing config, invalid JSON, invalid URL.
- The HTML chart is generated from the in-memory timeseries data using a Chart.js template. No `vegeta` CLI binary required.

## CLI usage

```
# Run a single scenario
go run . --rps 100 --duration 300

# Use a different config file
go run . --config staging.json --rps 500 --duration 60
```

## Definition of done

The feature is complete when the tool can:

- [ ] Read endpoint config, credentials, timeout, and thresholds from `config.json`.
- [ ] Accept `--rps` and `--duration` as CLI flags.
- [ ] Run a single load test scenario with Vegeta.
- [ ] Write raw binary results to disk during the attack.
- [ ] Generate Vegeta's native text report (`vegeta_report.txt`) via the Go library.
- [ ] Generate an HTML latency chart (`latency_plot.html`) from timeseries data.
- [ ] Generate a human-readable `summary.txt` with threshold evaluation.
- [ ] Generate a `metrics.csv` row for cross-run comparison.
- [ ] Generate a `timeseries.csv` for per-second breakdown.
- [ ] Generate a `run_report.json` for machine-readable results.
- [ ] Detect and report degradation based on thresholds.
- [ ] Print progress every 30 seconds during the attack.
- [ ] Fail fast with clear errors for bad config or missing file.
