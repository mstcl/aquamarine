package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/mstcl/aquamarine/internal/db"
	_ "modernc.org/sqlite"
)

type Reader struct {
	Queries *db.Queries
	Conn    *sql.DB
}

// NewReader creates a new cache client with a reader.
func NewReader() (*Reader, error) {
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

	return &Reader{
		Queries: queries,
		Conn:    conn,
	}, nil
}

// Close runs optimize then closes the database connection.
func (r *Reader) Close() error {
	if _, err := r.Conn.Exec(`pragma optimize;`); err != nil {
		r.Conn.Close()

		return err
	}

	return r.Conn.Close()
}
