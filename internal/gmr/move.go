// Package gmr implements the GetMostRecent CLI: move the most recently created
// files from one directory to another directory.
package gmr

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

// Options controls one Move call.
type Options struct {
	From   string // directory to move files from
	To     string // directory to move files to
	Number int    // number of files to move; must be at least 1
	All    bool   // include hidden files (names that start with ".")
	Force  bool   // overwrite files in To that have the same name
	Show   bool   // do all checks, but move nothing
}

// createdTime returns the creation time of a file. Tests replace it to control
// the order of files without depending on filesystem timestamps.
var createdTime = birthTime

type candidate struct {
	name    string
	created time.Time
}

// Move moves the Number most recently created regular files from From to To.
// It returns the destination paths, newest first.
//
// If Show is set, Move does the same checks and returns the same errors, but
// moves nothing. It returns the source paths of the files that a call without
// Show moves, newest first.
//
// Move checks every precondition before it moves the first file. If the source
// directory holds too few files, or a destination name is taken and Force is
// not set, Move returns an error and moves nothing.
func Move(o Options) ([]string, error) {
	if o.Number < 1 {
		return nil, fmt.Errorf("number of files must be at least 1, got %d", o.Number)
	}
	fromInfo, err := statDir(o.From)
	if err != nil {
		return nil, err
	}
	toInfo, err := statDir(o.To)
	if err != nil {
		return nil, err
	}
	if os.SameFile(fromInfo, toInfo) {
		return nil, fmt.Errorf("source and destination are the same directory: %s", o.From)
	}

	candidates, err := listCandidates(o.From, o.All)
	if err != nil {
		return nil, err
	}
	if len(candidates) < o.Number {
		return nil, fmt.Errorf("%s holds %d eligible file(s), but %d requested; nothing moved",
			o.From, len(candidates), o.Number)
	}
	selected := candidates[:o.Number]

	var taken []string
	for _, c := range selected {
		info, err := os.Lstat(filepath.Join(o.To, c.name))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			continue
		case err != nil:
			return nil, err
		case info.IsDir():
			return nil, fmt.Errorf("%s is a directory in %s; nothing moved", c.name, o.To)
		case !o.Force:
			taken = append(taken, c.name)
		}
	}
	if len(taken) > 0 {
		return nil, fmt.Errorf("already exists in %s: %s; nothing moved (use --force to overwrite)",
			o.To, strings.Join(taken, ", "))
	}

	if o.Show {
		sources := make([]string, 0, len(selected))
		for _, c := range selected {
			sources = append(sources, filepath.Join(o.From, c.name))
		}
		return sources, nil
	}

	moved := make([]string, 0, len(selected))
	for _, c := range selected {
		dst := filepath.Join(o.To, c.name)
		if err := moveFile(filepath.Join(o.From, c.name), dst); err != nil {
			return moved, err
		}
		moved = append(moved, dst)
	}
	return moved, nil
}

func statDir(path string) (os.FileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", path)
	}
	return info, nil
}

// listCandidates returns the regular files in dir, newest first. It skips
// directories, symbolic links, and other non-regular entries. It skips hidden
// files unless all is set.
func listCandidates(dir string, all bool) ([]candidate, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var candidates []candidate
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		if !all && strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		info, err := entry.Info()
		if errors.Is(err, fs.ErrNotExist) {
			continue // removed after ReadDir listed it
		}
		if err != nil {
			return nil, err
		}
		created, err := createdTime(info)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Join(dir, entry.Name()), err)
		}
		candidates = append(candidates, candidate{name: entry.Name(), created: created})
	}
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if !a.created.Equal(b.created) {
			return a.created.After(b.created)
		}
		return a.name < b.name
	})
	return candidates, nil
}

// moveFile renames src to dst. If src and dst are on different filesystems, it
// copies src to dst and then removes src.
func moveFile(src, dst string) error {
	err := os.Rename(src, dst)
	if err == nil || !errors.Is(err, syscall.EXDEV) {
		return err
	}
	if err := copyFile(src, dst); err != nil {
		return err
	}
	return os.Remove(src)
}

// copyFile copies src to dst through a temporary file in the directory of dst,
// so that dst never holds a partial copy.
func copyFile(src, dst string) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(dst), ".gmr-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()

	if _, err = io.Copy(tmp, in); err != nil {
		return err
	}
	if err = tmp.Chmod(info.Mode().Perm()); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Chtimes(tmp.Name(), time.Time{}, info.ModTime()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}
