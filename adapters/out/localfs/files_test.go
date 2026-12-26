package localfs

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Given a successful write
// When WriteFile runs
// Then the file holds the content with the given modification time
func TestWriteFileCommits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.jpg")
	ts := time.Unix(1700000000, 0)
	err := Files{}.WriteFile(path, ts, func(w io.Writer) error {
		_, err := w.Write([]byte("data"))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != "data" {
		t.Fatalf("got (%q, %v), want (data, nil)", b, err)
	}
	fi, _ := os.Stat(path)
	if !fi.ModTime().Equal(ts) {
		t.Fatalf("got mod time %v, want %v", fi.ModTime(), ts)
	}
}

// Given a write that fails midway
// When WriteFile returns
// Then neither the file nor its .part remains
func TestWriteFileFailureLeavesNothing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.jpg")
	err := Files{}.WriteFile(path, time.Now(), func(w io.Writer) error {
		return errors.New("boom")
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatalf("directory not empty: %v", entries)
	}
}

// Given an interrupted write and another write to the same destination
// When the second write completes before the first one fails
// Then the completed file contains only the second write's data
func TestWriteFileOverlappingWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.jpg")
	files := Files{}
	interrupted := errors.New("interrupted")
	err := files.WriteFile(path, time.Now(), func(first io.Writer) error {
		if err := files.WriteFile(path, time.Now(), func(second io.Writer) error {
			_, err := io.WriteString(second, "complete")
			return err
		}); err != nil {
			return err
		}
		if _, err := io.WriteString(first, "partial"); err != nil {
			return err
		}
		return interrupted
	})
	if !errors.Is(err, interrupted) {
		t.Fatalf("got %v, want interruption", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "complete" {
		t.Fatalf("got (%q, %v), want (complete, nil)", data, err)
	}
}

// Given an existing and a missing path
// When Exists is called for each
// Then only the existing path is reported
func TestExists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !(Files{}).Exists(path) {
		t.Fatal("existing file reported missing")
	}
	if (Files{}).Exists(path + "x") {
		t.Fatal("missing file reported existing")
	}
}
