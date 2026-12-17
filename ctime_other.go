//go:build !darwin && !windows

package main

import (
	"os"
	"time"
)

// creationTime falls back to modification time on other systems.
func creationTime(info os.FileInfo) time.Time {
	return info.ModTime()
}
