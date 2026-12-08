// Package duetime parses the date formats accepted by the CLI and MCP tools.
package duetime

import (
	"fmt"
	"strings"
	"time"
)

// Parse accepts RFC3339, a local date-time, or a date. A date with no time
// means 23:59 local time, matching the card drawer's end-of-day convention.
func Parse(raw string) (*time.Time, error) {
	return parse(raw, true)
}

// ParseStart is like Parse, but a date with no time means 00:00 local time.
func ParseStart(raw string) (*time.Time, error) {
	return parse(raw, false)
}

func parse(raw string, endOfDay bool) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.EqualFold(raw, "none") {
		return nil, nil
	}
	if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
		value := parsed
		return &value, nil
	}
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02 15:04"} {
		if parsed, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return &parsed, nil
		}
	}
	if parsed, err := time.ParseInLocation("2006-01-02", raw, time.Local); err == nil {
		hour, minute := 0, 0
		if endOfDay {
			hour, minute = 23, 59
		}
		value := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), hour, minute, 0, 0, time.Local)
		return &value, nil
	}
	return nil, fmt.Errorf("invalid date %q: use 2006-01-02, 2006-01-02 15:04, or RFC3339", raw)
}

// DefaultTimezone returns an IANA name for the current location when possible.
func DefaultTimezone() string {
	name := time.Local.String()
	if name == "" || name == "Local" {
		return "UTC"
	}
	return name
}
