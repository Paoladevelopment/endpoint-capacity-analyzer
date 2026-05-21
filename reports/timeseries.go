package reports

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"loadtest/metrics"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

const (
	timeseriesCSVFile  = "timeseries.csv"
	latencyPlotFile    = "latency_plot.html"
)

// TimeseriesRow holds per-second aggregated data.
type TimeseriesRow struct {
	Second        int
	TotalRequests int
	Successes     int
	Failures      int
	AvgLatencyMs  float64
	P95LatencyMs  float64
	Codes2xx      int
	Codes3xx      int
	Codes4xx      int
	Codes5xx      int
	NetworkErrors int
}

type bucket struct {
	latencies     []time.Duration
	codes2xx      int
	codes3xx      int
	codes4xx      int
	codes5xx      int
	networkErrors int
}

const (
	http2xxMin = 200
	http3xxMin = 300
	http4xxMin = 400
	http5xxMin = 500
)

func writeTimeseries(dir string, results []*vegeta.Result, startTime time.Time) error {
	rows := buildTimeseries(results, startTime)

	if err := writeTimeseriesCSV(dir, rows); err != nil {
		return fmt.Errorf("timeseries csv: %w", err)
	}

	if err := writeHTMLChart(dir, rows); err != nil {
		return fmt.Errorf("html chart: %w", err)
	}

	return nil
}

func buildTimeseries(results []*vegeta.Result, startTime time.Time) []TimeseriesRow {
	buckets := collectBuckets(results, startTime)
	return bucketsToRows(buckets)
}

// collectBuckets groups results into per-second buckets.
func collectBuckets(results []*vegeta.Result, startTime time.Time) map[int]*bucket {
	buckets := make(map[int]*bucket)

	for _, r := range results {
		sec := int(r.Timestamp.Sub(startTime).Seconds())
		if buckets[sec] == nil {
			buckets[sec] = &bucket{}
		}

		b := buckets[sec]
		b.latencies = append(b.latencies, r.Latency)

		if metrics.IsNetworkError(r) {
			b.networkErrors++
			continue
		}

		classifyCode(b, int(r.Code))
	}

	return buckets
}

// classifyCode increments the correct status-code counter on b.
func classifyCode(b *bucket, code int) {
	switch {
	case code >= http2xxMin && code < http3xxMin:
		b.codes2xx++
	case code >= http3xxMin && code < http4xxMin:
		b.codes3xx++
	case code >= http4xxMin && code < http5xxMin:
		b.codes4xx++
	case code >= http5xxMin:
		b.codes5xx++
	}
}

// bucketsToRows converts the bucket map into a sorted slice of TimeseriesRow.
func bucketsToRows(buckets map[int]*bucket) []TimeseriesRow {
	keys := make([]int, 0, len(buckets))
	for k := range buckets {
		keys = append(keys, k)
	}

	sort.Ints(keys)

	rows := make([]TimeseriesRow, 0, len(keys))
	for _, sec := range keys {
		b := buckets[sec]
		rows = append(rows, TimeseriesRow{
			Second:        sec,
			TotalRequests: len(b.latencies),
			Successes:     b.codes2xx,
			Failures:      b.codes3xx + b.codes4xx + b.codes5xx + b.networkErrors,
			AvgLatencyMs:  avgMs(b.latencies),
			P95LatencyMs:  percentileMs(b.latencies, 0.95),
			Codes2xx:      b.codes2xx,
			Codes3xx:      b.codes3xx,
			Codes4xx:      b.codes4xx,
			Codes5xx:      b.codes5xx,
			NetworkErrors: b.networkErrors,
		})
	}

	return rows
}

func writeTimeseriesCSV(dir string, rows []TimeseriesRow) error {
	f, err := os.Create(filepath.Join(dir, timeseriesCSVFile))
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	header := []string{"second", "total_requests", "successes", "failures", "avg_latency_ms", "p95_latency_ms", "2xx", "3xx", "4xx", "5xx", "network_errors"}
	if err := w.Write(header); err != nil {
		return err
	}

	for _, row := range rows {
		record := []string{
			strconv.Itoa(row.Second),
			strconv.Itoa(row.TotalRequests),
			strconv.Itoa(row.Successes),
			strconv.Itoa(row.Failures),
			strconv.FormatFloat(row.AvgLatencyMs, 'f', 2, 64),
			strconv.FormatFloat(row.P95LatencyMs, 'f', 2, 64),
			strconv.Itoa(row.Codes2xx),
			strconv.Itoa(row.Codes3xx),
			strconv.Itoa(row.Codes4xx),
			strconv.Itoa(row.Codes5xx),
			strconv.Itoa(row.NetworkErrors),
		}
		if err := w.Write(record); err != nil {
			return err
		}
	}

	w.Flush()
	return w.Error()
}

func writeHTMLChart(dir string, rows []TimeseriesRow) error {
	labels := make([]int, len(rows))
	avgData := make([]float64, len(rows))
	p95Data := make([]float64, len(rows))
	for i, r := range rows {
		labels[i] = r.Second
		avgData[i] = r.AvgLatencyMs
		p95Data[i] = r.P95LatencyMs
	}

	labelsJSON, _ := json.Marshal(labels)
	avgJSON, _ := json.Marshal(avgData)
	p95JSON, _ := json.Marshal(p95Data)

	html := fmt.Sprintf(htmlTemplate, labelsJSON, avgJSON, p95JSON)
	return os.WriteFile(filepath.Join(dir, latencyPlotFile), []byte(html), 0644)
}

