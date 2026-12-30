// Package store caches the Subsonic library in a local sqlite database.
package store

import (
	"github.com/mstcl/aquamarine/v2/internal/paths"
)

// Schema is the database schema, injected at startup (sqlc generated).
var Schema string

// filepath returns the path of the sqlite cache database.
func filepath() (string, error) {
	return paths.CachePath("cache.db")
}

// DB tuning as per https://phiresky.github.io/blog/2020/sqlite-performance-tuning/

const readPragmas = `
pragma journal_mode = wal;
pragma synchronous = normal;
pragma temp_store = memory;
pragma mmap_size = 30000000000;
pragma page_size = 32768;
`

const writePragmas = `
pragma auto_vacuum = incremental;   -- run once when the db file is created
pragma incremental_vacuum;          -- run periodically (e.g. nightly) to reclaim pages
pragma locking_mode = immediate;
pragma busy_timeout = 5000;
`
