// Package paths resolves aquamarine's filesystem locations.
package paths

import (
	"fmt"
	"os"
	"path/filepath"
)

// CacheDir returns the aquamarine cache directory ($XDG_CACHE_HOME or
// ~/.cache when unset), creating it if it doesn't exist.
func CacheDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("resolving cache directory: %w", err)
	}

	dir := filepath.Join(base, "aquamarine")

	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", fmt.Errorf("creating cache directory: %w", err)
	}

	return dir, nil
}

// CachePath returns the path of name inside the cache directory, creating
// the directory if it doesn't exist.
func CachePath(name string) (string, error) {
	dir, err := CacheDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, name), nil
}
