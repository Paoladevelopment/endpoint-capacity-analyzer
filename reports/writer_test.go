package reports

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOutputDir(t *testing.T) {
	c := require.New(t)

	dir := OutputDir("api-test", 100, fixedTime())

	expectedPrefix := filepath.Join("output", "api-test-100rps-")
	c.True(strings.HasPrefix(dir, expectedPrefix))
	// Timestamp format: 2006-01-02-150405
	c.Contains(dir, "2000-01-02-030405")
}

func TestOutputDir_NameAndRPSInPath(t *testing.T) {
	c := require.New(t)

	dir := OutputDir("checkout", 500, fixedTime())
	c.Contains(dir, "checkout")
	c.Contains(dir, "500rps")
}
