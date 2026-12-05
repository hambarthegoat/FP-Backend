// Package migrations menyimpan skrip SQL berurutan yang dijalankan saat startup.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
