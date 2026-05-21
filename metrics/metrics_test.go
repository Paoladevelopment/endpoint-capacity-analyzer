package metrics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	vegeta "github.com/tsenart/vegeta/v12/lib"
)

func TestCompute_BasicCounts(t *testing.T) {
	c := require.New(t)

	results := []*vegeta.Result{
		{Code: 200, Latency: 10 * time.Millisecond},
		{Code: 201, Latency: 20 * time.Millisecond},
		{Code: 404, Latency: 30 * time.Millisecond},
		{Code: 500, Latency: 40 * time.Millisecond},
	}

	m := Compute(results)

	c.Equal(uint64(4), m.TotalRequests)
	c.Equal(2, m.Codes2xx)
	c.Equal(0, m.Codes3xx)
	c.Equal(1, m.Codes4xx)
	c.Equal(1, m.Codes5xx)
	c.Equal(0, m.NetworkErrors)
}

func TestCompute_HTTP5xxWithError(t *testing.T) {
	c := require.New(t)

	results := []*vegeta.Result{
		{Code: 500, Latency: 10 * time.Millisecond, Error: "500 Internal Server Error"},
	}

	m := Compute(results)

	c.Equal(uint64(1), m.TotalRequests)
	c.Equal(1, m.Codes5xx)
	c.Equal(0, m.NetworkErrors)
}

func TestCompute_NetworkErrors(t *testing.T) {
	c := require.New(t)

	results := []*vegeta.Result{
		{Code: 200, Latency: 10 * time.Millisecond},
		{Code: 0, Latency: 5 * time.Millisecond, Error: "connection refused"},
		{Code: 0, Latency: 5 * time.Millisecond, Error: "timeout"},
	}

	m := Compute(results)

	c.Equal(uint64(3), m.TotalRequests)
	c.Equal(2, m.NetworkErrors)
}

func TestCompute_SuccessRate(t *testing.T) {
	c := require.New(t)

	results := []*vegeta.Result{
		{Code: 200, Latency: 10 * time.Millisecond},
		{Code: 200, Latency: 10 * time.Millisecond},
		{Code: 200, Latency: 10 * time.Millisecond},
		{Code: 500, Latency: 10 * time.Millisecond},
	}

	m := Compute(results)

	// vegeta counts 2xx as success
	c.InDelta(0.75, m.SuccessRate, 0.01)
}

func TestCompute_Empty(t *testing.T) {
	c := require.New(t)

	m := Compute(nil)

	c.Equal(uint64(0), m.TotalRequests)
	c.Equal(0.0, m.SuccessRate)
	c.Equal(0, m.NetworkErrors)
}
