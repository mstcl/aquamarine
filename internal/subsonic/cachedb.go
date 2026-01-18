package subsonic

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"time"

	"github.com/mstcl/aquamarine/internal/db"
	_ "modernc.org/sqlite"
)

var (
	Schema      string
	u, _        = user.Current()
	h           = u.HomeDir
	Dir, _      = filepath.Abs(filepath.Join(h, ".cache", "aquamarine"))
	filename    = filepath.Join(Dir, "cache.db")
	cacheCutoff = 7 * 24 * time.Hour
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

type CacheReader struct {
	Queries *db.Queries
	Conn    *sql.DB
}

type CacheWriter struct {
	Queries *db.Queries
	Conn    *sql.DB
}

// NewCacheWriter creates a new cache client with a writer
func NewCacheWriter() (*CacheWriter, error) {
	ctx := context.Background()

	if err := os.MkdirAll(Dir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}

	conn, err := sql.Open("sqlite", filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	conn.SetMaxOpenConns(1)
	conn.SetMaxIdleConns(1)
	conn.SetConnMaxLifetime(0)

	if _, err := conn.Exec(readPragmas); err != nil {
		conn.Close()
		return nil, err
	}

	if _, err := conn.Exec(writePragmas); err != nil {
		conn.Close()
		return nil, err
	}

	if err := conn.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to verify connectivity to the  database: %w", err)
	}

	// initialise schema
	if _, err := conn.ExecContext(ctx, Schema); err != nil {
		return nil, fmt.Errorf("failed to initialise database: %w", err)
	}

	queries := db.New(conn)

	return &CacheWriter{
		Queries: queries,
		Conn:    conn,
	}, nil
}

// NewCacheReader creates a new cache client with a reader
func NewCacheReader() (*CacheReader, error) {
	ctx := context.Background()

	if err := os.MkdirAll(Dir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}

	// reader
	conn, err := sql.Open("sqlite", filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	conn.SetMaxOpenConns(64) // high concurrency
	conn.SetMaxIdleConns(64)
	conn.SetConnMaxLifetime(0) // unlimited reuse

	if _, err := conn.Exec(readPragmas); err != nil {
		conn.Close()
		return nil, err
	}

	if err := conn.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to verify connectivity to the  database: %w", err)
	}

	queries := db.New(conn)

	return &CacheReader{
		Queries: queries,
		Conn:    conn,
	}, nil
}

// ShouldSync returns true if cached data needs syncing based on TTL
func (c *CacheReader) ShouldSync(id string) (bool, error) {
	ctx := context.Background()

	expired, err := c.Queries.IsCacheExpired(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			// If no entry exists, it means we need to sync
			return true, nil
		}
		return true, err
	}

	return expired, nil
}

// Close runs optimize then closes the database connection
func (c *CacheReader) Close() error {
	if _, err := c.Conn.Exec(`pragma optimize;`); err != nil {
		c.Conn.Close()

		return err
	}

	return c.Conn.Close()
}
