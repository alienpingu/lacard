// Package migrations embeds SQL migrations into the binary so the distroless
// container can run them without shipping a directory.
package migrations

import "embed"

// FS contains the goose migration files.
//
//go:embed *.sql
var FS embed.FS
