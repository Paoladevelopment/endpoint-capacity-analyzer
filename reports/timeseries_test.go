package reports

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	vegeta "github.com/tsenart/vegeta/v12/lib"
)

func TestClassifyCode(t *testing.T) {
	tests := []struct {
		code string
		want func(b *bucket) int
	}{
		{"2xx", func(b *bucket) int { return b.codes2xx }},
		{"3xx", func(b *bucket) int { return b.codes3xx }},
		{"4xx", func(b *bucket) int { return b.codes4xx }},
		{"5xx", func(b *bucket) int { return b.codes5xx }},
	}

	codes := map[string]int{
		"2xx": 200,
		"3xx": 301,
		"4xx": 404,
		"5xx": 503,
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			c := require.New(t)
			b := &bucket{}

			classifyCode(b, codes[tt.code])
			c.Equal(1, tt.want(b))
		})
	}
}

func TestClassifyCode_Unknown(t *testing.T) {
	c := require.New(t)
	b := &bucket{}

	classifyCode(b, 100) // 1xx — not classified
	c.Equal(0, b.codes2xx+b.codes3xx+b.codes4xx+b.codes5xx)
}

func TestBuildTimeseries_GroupsBySecond(t *testing.T) {
	c := require.New(t)
	start := time.Unix(0, 0)

	results := []*vegeta.Result{
		{Timestamp: start.Add(100 * time.Millisecond), Latency: 10 * time.Millisecond, Code: 200},
		{Timestamp: start.Add(200 * time.Millisecond), Latency: 20 * time.Millisecond, Code: 200},
		{Timestamp: start.Add(1100 * time.Millisecond), Latency: 30 * time.Millisecond, Code: 404},
	}

	rows := buildTimeseries(results, start)

	c.Len(rows, 2)

	// second 0: two 2xx requests
	c.Equal(0, rows[0].Second)
	c.Equal(2, rows[0].TotalRequests)
	c.Equal(2, rows[0].Codes2xx)
	c.Equal(2, rows[0].Successes)
	c.Equal(0, rows[0].Failures)

	// second 1: one 4xx request
	c.Equal(1, rows[1].Second)
	c.Equal(1, rows[1].TotalRequests)
	c.Equal(1, rows[1].Codes4xx)
	c.Equal(0, rows[1].Successes)
	c.Equal(1, rows[1].Failures)
}

func TestBuildTimeseries_NetworkErrors(t *testing.T) {
	c := require.New(t)
	start := time.Unix(0, 0)

	results := []*vegeta.Result{
		{Timestamp: start.Add(100 * time.Millisecond), Latency: 5 * time.Millisecond, Code: 0, Error: "connection refused"},
	}

	rows := buildTimeseries(results, start)

	c.Len(rows, 1)
	c.Equal(1, rows[0].NetworkErrors)
	c.Equal(1, rows[0].Failures)
	c.Equal(0, rows[0].Codes2xx)
	c.Equal(0, rows[0].Codes5xx)
}

func TestBuildTimeseries_HTTP5xxWithError(t *testing.T) {
	c := require.New(t)
	start := time.Unix(0, 0)

	results := []*vegeta.Result{
		{
			Timestamp: start.Add(100 * time.Millisecond),
			Latency:   10 * time.Millisecond,
			Code:      500,
			Error:     "500 Internal Server Error",
		},
	}

	rows := buildTimeseries(results, start)

	c.Len(rows, 1)
	c.Equal(0, rows[0].NetworkErrors)
	c.Equal(1, rows[0].Codes5xx)
	c.Equal(1, rows[0].Failures)
}

func TestBuildTimeseries_SortedBySecond(t *testing.T) {
	c := require.New(t)
	start := time.Unix(0, 0)

	// Insert in reverse order to confirm sorting.
	results := []*vegeta.Result{
		{Timestamp: start.Add(2100 * time.Millisecond), Latency: 10 * time.Millisecond, Code: 200},
		{Timestamp: start.Add(100 * time.Millisecond), Latency: 10 * time.Millisecond, Code: 200},
		{Timestamp: start.Add(1100 * time.Millisecond), Latency: 10 * time.Millisecond, Code: 200},
	}

	rows := buildTimeseries(results, start)

	c.Len(rows, 3)
	c.Equal(0, rows[0].Second)
	c.Equal(1, rows[1].Second)
	c.Equal(2, rows[2].Second)
}

func TestBuildTimeseries_Empty(t *testing.T) {
	c := require.New(t)
	rows := buildTimeseries(nil, time.Now())
	c.Empty(rows)
}
