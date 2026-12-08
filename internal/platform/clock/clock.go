// Package clock provides the system clock implementation.
package clock

import "time"

// System implements the app Clock port.
type System struct{}

// Now returns the current time in UTC, truncated to Postgres microsecond
// precision so in-memory and database-round-tripped values serialize alike.
func (System) Now() time.Time {
	return time.Now().UTC().Truncate(time.Microsecond)
}
