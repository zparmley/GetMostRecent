//go:build !darwin

package gmr

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"time"
)

// birthTime is not implemented for this platform yet. Each platform needs its
// own implementation in a `birthtime_<goos>.go` file (for example, `statx` on
// Linux and `Win32FileAttributeData.CreationTime` on Windows).
func birthTime(os.FileInfo) (time.Time, error) {
	return time.Time{}, fmt.Errorf("creation time on %s: %w", runtime.GOOS, errors.ErrUnsupported)
}
