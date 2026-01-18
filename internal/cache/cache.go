// Package cache handles any files or directories the app needs to interact with (not many)
package cache

import (
	"os"
	"os/user"
	"path/filepath"
	"time"
)

// OS file paths
var (
	u, _          = user.Current()
	h             = u.HomeDir
	CacheDir, _   = filepath.Abs(filepath.Join(h, ".cache", "aquamarine"))
	Config, _     = filepath.Abs(filepath.Join(h, ".config", "aquamarine", "config.json"))
	IndexCacheLoc = filepath.Join(CacheDir, "index.json")
)

// Cache TTL
var cacheCutoff = 7 * 24 * time.Hour // A week

func GetPath(id string) string {
	return filepath.Join(CacheDir, id+".json")
}

// ShouldSync returns true if cached data needs syncing
func ShouldSync(f string) (bool, error) {
	info, err := os.Stat(f)
	if err != nil {
		if os.IsNotExist(err) {
			return true, nil
		} else {
			return false, err
		}
	}

	now := time.Now()
	if diff := now.Sub(info.ModTime()); diff > cacheCutoff {
		return true, nil
	}

	return false, nil
}

// Cache caches content b to file loc
func Cache(b []byte, f string) error {
	if err := os.WriteFile(f, b, 0o644); err != nil {
		return err
	}
	return nil
}

