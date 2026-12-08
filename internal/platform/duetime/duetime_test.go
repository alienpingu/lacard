package duetime_test

import (
	"testing"
	"time"

	"github.com/alienpingu/lacard/internal/platform/duetime"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "date uses end of day", input: "2026-12-31", want: "2026-12-31T23:59:00"},
		{name: "local date time", input: "2026-12-31 09:30", want: "2026-12-31T09:30:00"},
		{name: "iso local date time", input: "2026-12-31T09:30", want: "2026-12-31T09:30:00"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := duetime.Parse(test.input)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if got == nil {
				t.Fatal("Parse returned nil")
			}
			if formatted := got.Format("2006-01-02T15:04:05"); formatted != test.want {
				t.Fatalf("Parse = %s, want %s", formatted, test.want)
			}
			if got.Location() != time.Local {
				t.Fatalf("location = %v, want local", got.Location())
			}
		})
	}

	utc, err := duetime.Parse("2026-12-31T09:30:00Z")
	if err != nil {
		t.Fatalf("parse RFC3339: %v", err)
	}
	if utc == nil || !utc.Equal(time.Date(2026, 12, 31, 9, 30, 0, 0, time.UTC)) {
		t.Fatalf("RFC3339 value = %v", utc)
	}

	for _, empty := range []string{"", "none", "NONE"} {
		value, err := duetime.Parse(empty)
		if err != nil || value != nil {
			t.Fatalf("Parse(%q) = %v, %v; want nil, nil", empty, value, err)
		}
	}

	if _, err := duetime.Parse("tomorrow"); err == nil {
		t.Fatal("Parse accepted an invalid value")
	}
}

func TestParseStart(t *testing.T) {
	got, err := duetime.ParseStart("2026-12-31")
	if err != nil {
		t.Fatalf("ParseStart: %v", err)
	}
	if got == nil {
		t.Fatal("ParseStart returned nil")
	}
	if formatted := got.Format("2006-01-02T15:04:05"); formatted != "2026-12-31T00:00:00" {
		t.Fatalf("ParseStart = %s, want 2026-12-31T00:00:00", formatted)
	}

	value, err := duetime.ParseStart("none")
	if err != nil || value != nil {
		t.Fatalf("ParseStart(none) = %v, %v; want nil, nil", value, err)
	}
}
