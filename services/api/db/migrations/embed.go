// Package migrations embeds the goose SQL migrations into the API binary,
// so production needs no separate migration tool.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
