package gmr

import (
	"errors"
	"os"
	"syscall"
	"time"
)

// birthTime returns the creation time ("birth time") that macOS records for a
// file.
func birthTime(info os.FileInfo) (time.Time, error) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return time.Time{}, errors.New("creation time is not available")
	}
	return time.Unix(stat.Birthtimespec.Sec, stat.Birthtimespec.Nsec), nil
}
