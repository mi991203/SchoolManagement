// Package migrations contains the immutable, versioned SQL migration sources.
package migrations

import "embed"

//go:embed *.sql
var Files embed.FS
