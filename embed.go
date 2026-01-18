// Package aquamarine
package aquamarine

import (
	_ "embed"
)

//go:embed internal/schema/schema.sql
var Schema string
