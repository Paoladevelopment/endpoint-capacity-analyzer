package reports

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	vegeta "github.com/tsenart/vegeta/v12/lib"
)

func TestRegenerateTimeseries_FromJSONWithAttackStart(t *testing.T) {
	c := require.New(t)
	dir := t.TempDir()
	rawDir := filepath.Join(dir, "raw")
	c.NoError(os.MkdirAll(rawDir, 0755))

	attackStart := time.Unix(1_700_000_000, 0).UTC()
	results := []*vegeta.Result{
		{Timestamp: attackStart.Add(100 * time.Millisecond), Latency: 10 * time.Millisecond, Code: 500, Error: "500 Internal Server Error"},
		{Timestamp: attackStart.Add(time.Second), Latency: 5 * time.Millisecond, Code: 0, Error: "connection refused"},
	}

	data, err := json.Marshal(results)
	c.NoError(err)
	c.NoError(os.WriteFile(filepath.Join(rawDir, resultsJSONFile), data, 0644))
	c.NoError(writeRunReportMeta(dir, attackStart))

	c.NoError(RegenerateTimeseries(dir))

	csvBytes, err := os.ReadFile(filepath.Join(dir, timeseriesCSVFile))
	c.NoError(err)
	c.Contains(string(csvBytes), "5xx")
	c.Contains(string(csvBytes), "1,1,0,1")
}

func TestRegenerateTimeseries_PrefersBinAndMatchesOriginal(t *testing.T) {
	c := require.New(t)
	dir := t.TempDir()
	rawDir := filepath.Join(dir, "raw")
	c.NoError(os.MkdirAll(rawDir, 0755))

	attackStart := time.Unix(1_700_000_000, 0).UTC()
	results := []*vegeta.Result{
		{Timestamp: attackStart.Add(500 * time.Millisecond), Latency: 10 * time.Millisecond, Code: 201},
		{Timestamp: attackStart.Add(1500 * time.Millisecond), Latency: 20 * time.Millisecond, Code: 201},
	}

	var binBuf bytes.Buffer
	enc := vegeta.NewEncoder(&binBuf)
	for _, r := range results {
		c.NoError(enc.Encode(r))
	}
	c.NoError(os.WriteFile(filepath.Join(rawDir, resultsBinFile), binBuf.Bytes(), 0644))

	// JSON with a different count must be ignored when .bin exists.
	wrongJSON := []*vegeta.Result{
		{Timestamp: attackStart, Latency: 1 * time.Millisecond, Code: 500},
	}
	wrongData, err := json.Marshal(wrongJSON)
	c.NoError(err)
	c.NoError(os.WriteFile(filepath.Join(rawDir, resultsJSONFile), wrongData, 0644))

	c.NoError(writeRunReportMeta(dir, attackStart))

	expected := buildTimeseries(results, attackStart)
	c.NoError(writeTimeseriesCSV(dir, expected))
	wantCSV, err := os.ReadFile(filepath.Join(dir, timeseriesCSVFile))
	c.NoError(err)

	c.NoError(RegenerateTimeseries(dir))

	gotCSV, err := os.ReadFile(filepath.Join(dir, timeseriesCSVFile))
	c.NoError(err)
	c.Equal(string(wantCSV), string(gotCSV))
}

func TestRegenerateTimeseries_MatchesBuildTimeseries(t *testing.T) {
	c := require.New(t)
	dir := t.TempDir()
	rawDir := filepath.Join(dir, "raw")
	c.NoError(os.MkdirAll(rawDir, 0755))

	attackStart := time.Unix(1_700_000_000, 0).UTC()
	results := []*vegeta.Result{
		{Timestamp: attackStart.Add(100 * time.Millisecond), Latency: 10 * time.Millisecond, Code: 500, Error: "500 Internal Server Error"},
		{Timestamp: attackStart.Add(1100 * time.Millisecond), Latency: 15 * time.Millisecond, Code: 201},
	}

	data, err := json.Marshal(results)
	c.NoError(err)
	c.NoError(os.WriteFile(filepath.Join(rawDir, resultsJSONFile), data, 0644))
	c.NoError(writeRunReportMeta(dir, attackStart))

	expected := buildTimeseries(results, attackStart)
	c.NoError(writeTimeseriesCSV(dir, expected))

	c.NoError(RegenerateTimeseries(dir))

	gotBytes, err := os.ReadFile(filepath.Join(dir, timeseriesCSVFile))
	c.NoError(err)

	c.NoError(writeTimeseriesCSV(dir, expected))
	wantBytes, err := os.ReadFile(filepath.Join(dir, timeseriesCSVFile))
	c.NoError(err)
	c.Equal(string(wantBytes), string(gotBytes))
}

func TestLoadResults_MissingBoth(t *testing.T) {
	c := require.New(t)
	dir := t.TempDir()
	c.NoError(os.MkdirAll(filepath.Join(dir, "raw"), 0755))

	_, _, err := loadResults(dir)
	c.Error(err)
	c.Contains(err.Error(), resultsBinFile)
	c.Contains(err.Error(), resultsJSONFile)
}

func writeRunReportMeta(dir string, attackStart time.Time) error {
	meta := struct {
		AttackStart time.Time `json:"attack_start"`
	}{
		AttackStart: attackStart.UTC(),
	}
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, runReportFile), data, 0644)
}
