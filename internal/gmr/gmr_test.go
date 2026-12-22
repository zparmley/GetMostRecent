package gmr

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

// writeFiles creates the named files in dir. Each file holds its own name.
func writeFiles(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// fakeCreated replaces createdTime for one test. Files are ordered by the
// position of their name in oldestFirst.
func fakeCreated(t *testing.T, oldestFirst ...string) {
	t.Helper()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	order := map[string]time.Time{}
	for i, name := range oldestFirst {
		order[name] = base.Add(time.Duration(i) * time.Minute)
	}
	original := createdTime
	createdTime = func(info os.FileInfo) (time.Time, error) {
		created, ok := order[info.Name()]
		if !ok {
			t.Errorf("no fake creation time for %q", info.Name())
		}
		return created, nil
	}
	t.Cleanup(func() { createdTime = original })
}

// names returns the sorted names of the entries in dir.
func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, entry := range entries {
		out = append(out, entry.Name())
	}
	sort.Strings(out)
	return out
}

func wantNames(t *testing.T, dir string, want ...string) {
	t.Helper()
	if want == nil {
		want = []string{}
	}
	if got := names(t, dir); !reflect.DeepEqual(got, want) {
		t.Errorf("%s holds %v, want %v", filepath.Base(dir), got, want)
	}
}

func TestParseArgs(t *testing.T) {
	t.Setenv("HOME", "/home/u")
	downloads := filepath.Join("/home/u", "Downloads")

	tests := []struct {
		args []string
		want Options
	}{
		{nil, Options{From: downloads, To: ".", Number: 1}},
		{[]string{"3"}, Options{From: downloads, To: ".", Number: 3}},
		{[]string{"-t", "../", "5"}, Options{From: downloads, To: "../", Number: 5}},
		{[]string{"5", "-t", "../"}, Options{From: downloads, To: "../", Number: 5}},
		{[]string{"-f", "a", "2", "--to", "b"}, Options{From: "a", To: "b", Number: 2}},
		{[]string{"--from=a", "--to=b"}, Options{From: "a", To: "b", Number: 1}},
		{[]string{"-a", "2", "--force"}, Options{From: downloads, To: ".", Number: 2, All: true, Force: true}},
		{[]string{"--all"}, Options{From: downloads, To: ".", Number: 1, All: true}},
		{[]string{"3", "--show"}, Options{From: downloads, To: ".", Number: 3, Show: true}},
	}
	for _, tt := range tests {
		got, err := parseArgs(tt.args)
		if err != nil {
			t.Errorf("parseArgs(%q): unexpected error: %v", tt.args, err)
			continue
		}
		if got != tt.want {
			t.Errorf("parseArgs(%q) = %+v, want %+v", tt.args, got, tt.want)
		}
	}
}

func TestParseArgsErrors(t *testing.T) {
	for _, args := range [][]string{
		{"0"},
		{"-3"},
		{"abc"},
		{"1.5"},
		{"2", "3"},
		{"--number", "3"},
		{"-t"},
	} {
		if _, err := parseArgs(args); err == nil {
			t.Errorf("parseArgs(%q): expected an error", args)
		}
	}
}

func TestMoveNewestFiles(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	writeFiles(t, from, "a.txt", "b.txt", "c.txt")
	fakeCreated(t, "a.txt", "b.txt", "c.txt")

	moved, err := Move(Options{From: from, To: to, Number: 2})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(to, "c.txt"), filepath.Join(to, "b.txt")}
	if !reflect.DeepEqual(moved, want) {
		t.Errorf("moved %v, want %v (newest first)", moved, want)
	}
	wantNames(t, from, "a.txt")
	wantNames(t, to, "b.txt", "c.txt")
}

func TestShowMovesNothing(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	writeFiles(t, from, "a.txt", "b.txt", "c.txt")
	fakeCreated(t, "a.txt", "b.txt", "c.txt")

	// Show returns the source paths of the files that a move selects.
	shown, err := Move(Options{From: from, To: to, Number: 2, Show: true})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(from, "c.txt"), filepath.Join(from, "b.txt")}
	if !reflect.DeepEqual(shown, want) {
		t.Errorf("shown %v, want %v (newest first)", shown, want)
	}
	wantNames(t, from, "a.txt", "b.txt", "c.txt")
	wantNames(t, to)

	// Show fails where the move fails: too few files, and a name collision.
	if _, err := Move(Options{From: from, To: to, Number: 4, Show: true}); err == nil {
		t.Error("too few files: expected an error")
	}
	writeFiles(t, to, "c.txt")
	if _, err := Move(Options{From: from, To: to, Number: 1, Show: true}); err == nil {
		t.Error("collision: expected an error")
	}
	if _, err := Move(Options{From: from, To: to, Number: 1, Show: true, Force: true}); err != nil {
		t.Errorf("collision with Force: unexpected error: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(to, "c.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "c.txt" || len(names(t, from)) != 3 {
		t.Error("Show with Force changed files")
	}
}

func TestMoveSkipsDirectoriesAndSymlinks(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	writeFiles(t, from, "old.txt")
	if err := os.Mkdir(filepath.Join(from, "newdir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("old.txt", filepath.Join(from, "link")); err != nil {
		t.Fatal(err)
	}
	fakeCreated(t, "old.txt")

	if _, err := Move(Options{From: from, To: to, Number: 1}); err != nil {
		t.Fatal(err)
	}
	wantNames(t, from, "link", "newdir")
	wantNames(t, to, "old.txt")
}

func TestMoveHiddenFiles(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	writeFiles(t, from, "visible.txt", ".hidden")
	fakeCreated(t, "visible.txt", ".hidden")

	if _, err := Move(Options{From: from, To: to, Number: 1}); err != nil {
		t.Fatal(err)
	}
	wantNames(t, to, "visible.txt")

	if _, err := Move(Options{From: from, To: to, Number: 1, All: true}); err != nil {
		t.Fatal(err)
	}
	wantNames(t, to, ".hidden", "visible.txt")
}

func TestMoveTooFewFilesMovesNothing(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	writeFiles(t, from, "a.txt", "b.txt", ".hidden")
	fakeCreated(t, "a.txt", "b.txt", ".hidden")

	_, err := Move(Options{From: from, To: to, Number: 3})
	if err == nil {
		t.Fatal("expected an error")
	}
	wantNames(t, from, ".hidden", "a.txt", "b.txt")
	wantNames(t, to)
}

func TestMoveCollision(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	writeFiles(t, from, "a.txt", "b.txt")
	fakeCreated(t, "a.txt", "b.txt")
	if err := os.WriteFile(filepath.Join(to, "a.txt"), []byte("existing"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Without Force: fail, and move nothing (not even b.txt).
	_, err := Move(Options{From: from, To: to, Number: 2})
	if err == nil || !strings.Contains(err.Error(), "a.txt") {
		t.Fatalf("expected a collision error that names a.txt, got %v", err)
	}
	wantNames(t, from, "a.txt", "b.txt")
	wantNames(t, to, "a.txt")

	// With Force: overwrite.
	if _, err := Move(Options{From: from, To: to, Number: 2, Force: true}); err != nil {
		t.Fatal(err)
	}
	wantNames(t, from)
	wantNames(t, to, "a.txt", "b.txt")
	got, err := os.ReadFile(filepath.Join(to, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "a.txt" {
		t.Errorf("a.txt holds %q, want the moved file's content", got)
	}
}

func TestMoveForceDoesNotReplaceDirectory(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	writeFiles(t, from, "a.txt")
	fakeCreated(t, "a.txt")
	if err := os.Mkdir(filepath.Join(to, "a.txt"), 0o755); err != nil {
		t.Fatal(err)
	}

	if _, err := Move(Options{From: from, To: to, Number: 1, Force: true}); err == nil {
		t.Fatal("expected an error")
	}
	wantNames(t, from, "a.txt")
}

func TestMoveRejectsBadDirectories(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, "a.txt")
	fakeCreated(t, "a.txt")

	for name, opts := range map[string]Options{
		"same directory":      {From: dir, To: dir, Number: 1},
		"missing source":      {From: filepath.Join(dir, "missing"), To: dir, Number: 1},
		"missing destination": {From: dir, To: filepath.Join(dir, "missing"), Number: 1},
		"source is a file":    {From: filepath.Join(dir, "a.txt"), To: dir, Number: 1},
	} {
		if _, err := Move(opts); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	wantNames(t, dir, "a.txt")
}

func TestCopyFile(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "src"), filepath.Join(dir, "dst")
	if err := os.WriteFile(src, []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(src, dst); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "content" || info.Mode().Perm() != 0o600 {
		t.Errorf("copy holds %q with mode %v", got, info.Mode().Perm())
	}
	wantNames(t, dir, "dst", "src")
}

func TestRunExitCodes(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	writeFiles(t, from, "a.txt")
	fakeCreated(t, "a.txt")

	var stdout, stderr bytes.Buffer
	if code := Run([]string{"--help"}, &stdout, &stderr); code != exitOK || !strings.Contains(stdout.String(), "Usage: gmr") {
		t.Errorf("--help: code %d, stdout %q", code, stdout.String())
	}
	stdout.Reset()
	if code := Run([]string{"--version"}, &stdout, &stderr); code != exitOK || !strings.HasPrefix(stdout.String(), "gmr ") {
		t.Errorf("--version: code %d, stdout %q", code, stdout.String())
	}
	if code := Run([]string{"zero"}, &stdout, &stderr); code != exitUsage {
		t.Errorf("bad number: code %d, want %d", code, exitUsage)
	}
	if code := Run([]string{"-f", from, "-t", to, "2"}, &stdout, &stderr); code != exitError {
		t.Errorf("too few files: code %d, want %d", code, exitError)
	}

	stdout.Reset()
	if code := Run([]string{"-f", from, "-t", to}, &stdout, &stderr); code != exitOK {
		t.Errorf("move: code %d, want %d", code, exitOK)
	}
	if got, want := stdout.String(), filepath.Join(to, "a.txt")+"\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}
