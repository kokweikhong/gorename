package main

import (
	"os"
	"syscall"
	"time"
)

// creationTime returns the real macOS creation (birth) time.
func creationTime(info os.FileInfo) time.Time {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return time.Unix(st.Birthtimespec.Sec, st.Birthtimespec.Nsec)
	}
	return info.ModTime()
}
