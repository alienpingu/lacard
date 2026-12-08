// Package buildinfo exposes version metadata injected at build time.
package buildinfo

import (
	"fmt"
	"runtime"
)

// These values are overridden with -ldflags at build time.
var (
	Version = "dev"
	Commit  = "unknown"
	Date    = "unknown"
)

// String returns a human-readable build description.
func String() string {
	return fmt.Sprintf("lacard %s (commit %s, built %s, %s)", Version, Commit, Date, runtime.Version())
}
