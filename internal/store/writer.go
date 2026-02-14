package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/mstcl/aquamarine/internal/db"
	_ "modernc.org/sqlite"
)

type Writer struct {
	Queries *db.Queries
	Conn    *sql.DB
}

// NewWriter creates a new cache client with a writer.
func NewWriter() (*Writer, error) {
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

	return &Writer{
		Queries: queries,
		Conn:    conn,
	}, nil
}

// Close runs optimize then closes the database connection.
func (w *Writer) Close() error {
	if _, err := w.Conn.Exec(`pragma optimize;`); err != nil {
		w.Conn.Close()

		return err
	}

	return w.Conn.Close()
}
