// Package seed menyimpan data seed fiktif (CSV) untuk lingkungan lokal dan tes.
package seed

import "embed"

//go:embed *.csv
var FS embed.FS
