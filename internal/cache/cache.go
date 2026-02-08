// Package cache handles any files or directories the app needs to interact with (not many)
package cache

import (
	"os/user"
	"path/filepath"
)

// OS file paths
var (
	u, _          = user.Current()
	h             = u.HomeDir
	CacheDir, _   = filepath.Abs(filepath.Join(h, ".cache", "aquamarine"))
	Config, _     = filepath.Abs(filepath.Join(h, ".config", "aquamarine", "config.json"))
	IndexCacheLoc = filepath.Join(CacheDir, "index.json")
)

func GetPath(id string) string {
	return filepath.Join(CacheDir, id+".json")
}
