package gmr

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The tests in this file run the two user stories from `BuildLog.md` against
// real filesystem creation times. They do not replace createdTime.

// createInOrder creates the named files in dir, oldest first, with a pause so
// that each file has a later creation time than the file before it.
func createInOrder(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		writeFiles(t, dir, name)
		time.Sleep(20 * time.Millisecond)
	}
}

// User Story 1: `gmr 3` moves the 3 newest files in `~/Downloads` to the
// current working directory.
func TestUserStory1(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	downloads := filepath.Join(home, "Downloads")
	if err := os.Mkdir(downloads, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Chdir(cwd)
	createInOrder(t, downloads, "old.pdf", "one.pdf", "two.pdf", "three.pdf")

	var stdout, stderr bytes.Buffer
	if code := Run([]string{"3"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit code %d, stderr: %s", code, stderr.String())
	}
	wantNames(t, downloads, "old.pdf")
	wantNames(t, cwd, "one.pdf", "three.pdf", "two.pdf")
	if got, want := stdout.String(), "three.pdf\ntwo.pdf\none.pdf\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}

// User Story 2: `gmr -f ~/Documents -t ~/Desktop 2` moves `b.txt` and `c.txt`
// and leaves `a.txt`.
func TestUserStory2(t *testing.T) {
	documents, desktop := t.TempDir(), t.TempDir()
	createInOrder(t, documents, "a.txt", "b.txt", "c.txt")

	// A later modification must not change the order: the metric is the
	// creation time, not the modification time.
	if err := os.WriteFile(filepath.Join(documents, "a.txt"), []byte("edited"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := Run([]string{"-f", documents, "-t", desktop, "2"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit code %d, stderr: %s", code, stderr.String())
	}
	wantNames(t, documents, "a.txt")
	wantNames(t, desktop, "b.txt", "c.txt")
}
