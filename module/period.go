package module

import (
	"slices"
	"time"
)

const day = 24 * time.Hour

// DefaultPeriod is how far back a page looks until the operator chooses.
const DefaultPeriod = day

// Periods are how far back the operator can look on a page with a section that
// LooksBack.
func Periods() []time.Duration {
	return []time.Duration{time.Hour, 6 * time.Hour, day, 3 * day, 14 * day}
}

// Since returns the visit with another start. It reports false for a period that is
// not one of Periods.
func (v Visit) Since(period time.Duration) (Visit, bool) {
	if !slices.Contains(Periods(), period) {
		return v, false
	}

	v.From = v.Now.Add(-period)

	return v, true
}
