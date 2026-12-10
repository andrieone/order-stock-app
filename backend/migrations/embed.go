// Package migrations embeds the SQL migration files into the binary so the
// server can migrate the database on startup without extra files on disk.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
