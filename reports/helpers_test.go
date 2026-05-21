package reports

import "time"

// fixedTime returns a deterministic timestamp for use in tests.
func fixedTime() time.Time {
	return time.Date(2000, 1, 2, 3, 4, 5, 0, time.UTC)
}
