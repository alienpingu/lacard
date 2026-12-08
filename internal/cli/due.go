package cli

import (
	"time"

	"github.com/alienpingu/lacard/internal/platform/duetime"
)

func parseDue(raw string) (*time.Time, error) {
	return duetime.Parse(raw)
}

func parseStart(raw string) (*time.Time, error) {
	return duetime.ParseStart(raw)
}

func defaultTimezone() string {
	return duetime.DefaultTimezone()
}
