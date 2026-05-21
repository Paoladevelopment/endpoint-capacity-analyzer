package runner

import (
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	vegeta "github.com/tsenart/vegeta/v12/lib"

	"loadtest/config"
)

func TestResolveTimeout_Default(t *testing.T) {
	c := require.New(t)
	c.Equal(30*time.Second, resolveTimeout(0))
}

func TestResolveTimeout_Custom(t *testing.T) {
	c := require.New(t)

	c.Equal(10*time.Second, resolveTimeout(10))
	c.Equal(60*time.Second, resolveTimeout(60))
}

func TestBuildTarget_Basic(t *testing.T) {
	c := require.New(t)

	cfg := &config.Config{
		Method: "GET",
		URL:    "http://example.com",
	}

	target := buildTarget(cfg)

	c.Equal("GET", target.Method)
	c.Equal("http://example.com", target.URL)
	c.Nil(target.Body)
}

func TestBuildTarget_WithHeadersAndBody(t *testing.T) {
	c := require.New(t)

	cfg := &config.Config{
		Method:  "POST",
		URL:     "http://example.com/api",
		Headers: map[string]string{"Content-Type": "application/json", "X-Token": "abc"},
		Body:    `{"key":"value"}`,
	}

	target := buildTarget(cfg)

	c.Equal("POST", target.Method)
	c.Equal([]byte(`{"key":"value"}`), target.Body)
	c.Equal(http.Header{"Content-Type": []string{"application/json"}, "X-Token": []string{"abc"}}, target.Header)
}

func TestBuildTarget_EmptyBodyStaysNil(t *testing.T) {
	c := require.New(t)

	cfg := &config.Config{
		Method: "GET",
		URL:    "http://example.com",
		Body:   "",
	}
	target := buildTarget(cfg)

	c.Nil(target.Body)
}

func TestCreateRawResultsFile_Default(t *testing.T) {
	c := require.New(t)

	dir := t.TempDir()
	f, err := createRawResultsFile(dir)
	c.NoError(err)
	f.Close()

	_, statErr := os.Stat(f.Name())
	c.NoError(statErr)
	c.Contains(f.Name(), defaultResultsFile)
}

func TestCreateRawResultsFile_EnvOverride(t *testing.T) {
	c := require.New(t)

	t.Setenv("LOADTEST_RESULTS_FILE", "custom.bin")

	dir := t.TempDir()
	f, err := createRawResultsFile(dir)
	c.NoError(err)
	f.Close()

	c.Contains(f.Name(), "custom.bin")
}

func TestGenerateTextReport_Empty(t *testing.T) {
	c := require.New(t)

	text, err := generateTextReport(nil)

	c.NoError(err)
	c.Contains(text, "Requests")
	c.Contains(text, "Latencies")
}

func TestGenerateTextReport_WithResults(t *testing.T) {
	c := require.New(t)

	results := []*vegeta.Result{
		{Code: 200, Latency: 10 * time.Millisecond},
		{Code: 200, Latency: 20 * time.Millisecond},
		{Code: 500, Latency: 50 * time.Millisecond},
	}

	text, err := generateTextReport(results)

	c.NoError(err)
	c.Contains(text, "Requests")
	c.Contains(text, "Success")
	c.Contains(text, "Status Codes")
}
