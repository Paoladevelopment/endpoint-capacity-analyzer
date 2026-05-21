package metrics

import (
	"strconv"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

const (
	minCode2xx = 200
	minCode3xx = 300
	minCode4xx = 400
	minCode5xx = 500
)

// Metrics holds the aggregated results of a single load test run.
type Metrics struct {
	TotalRequests uint64
	SuccessRate   float64
	Throughput    float64
	P50Ms         float64
	P90Ms         float64
	P95Ms         float64
	P99Ms         float64
	MaxMs         float64
	StatusCodes   map[string]int
	NetworkErrors int
	Codes2xx      int
	Codes3xx      int
	Codes4xx      int
	Codes5xx      int
}

// Compute aggregates metrics from raw vegeta results.
func Compute(results []*vegeta.Result) *Metrics {
	var vm vegeta.Metrics
	for _, r := range results {
		vm.Add(r)
	}
	vm.Close()

	m := &Metrics{
		TotalRequests: vm.Requests,
		SuccessRate:   vm.Success,
		Throughput:    vm.Throughput,
		P50Ms:         toMs(vm.Latencies.P50),
		P90Ms:         toMs(vm.Latencies.P90),
		P95Ms:         toMs(vm.Latencies.P95),
		P99Ms:         toMs(vm.Latencies.P99),
		MaxMs:         toMs(vm.Latencies.Max),
		StatusCodes:   vm.StatusCodes,
	}

	for codeStr, count := range m.StatusCodes {
		categorize(m, codeStr, count)
	}

	for _, r := range results {
		if IsNetworkError(r) {
			m.NetworkErrors++
		}
	}

	return m
}

// IsNetworkError is true when the request failed before a valid HTTP status (timeouts, connection errors).
// Vegeta also sets Error on HTTP failures (e.g. "500 Internal Server Error"); those are not network errors.
func IsNetworkError(r *vegeta.Result) bool {
	if r.Error == "" {
		return false
	}

	return r.Code < minCode2xx
}

func categorize(m *Metrics, codeStr string, count int) {
	code, err := strconv.Atoi(codeStr)
	if err != nil {
		return
	}

	switch {
	case code >= minCode2xx && code < minCode3xx:
		m.Codes2xx += count
	case code >= minCode3xx && code < minCode4xx:
		m.Codes3xx += count
	case code >= minCode4xx && code < minCode5xx:
		m.Codes4xx += count
	case code >= minCode5xx:
		m.Codes5xx += count
	}
}

func toMs(d time.Duration) float64 {
	return float64(d.Milliseconds())
}
