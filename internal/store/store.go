// Package store TODO
package store

import (
	"os/user"
	"path/filepath"
)

var (
	Schema   string
	u, _     = user.Current()
	h        = u.HomeDir
	Dir, _   = filepath.Abs(filepath.Join(h, ".cache", "aquamarine"))
	filename = filepath.Join(Dir, "cache.db")
)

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
