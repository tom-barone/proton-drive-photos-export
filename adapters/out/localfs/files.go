// Package localfs stores downloaded photos on the local disk.
package localfs

import (
	"crypto/rand"
	"io"
	"os"
	"path/filepath"
	"time"
)

type Files struct{}

func (Files) MkdirAll(dir string) error {
	return os.MkdirAll(dir, 0o755)
}

func (Files) Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// WriteFile streams through a .part file renamed into place on success,
// so interrupted downloads never leave half files behind.
func (Files) WriteFile(path string, modTime time.Time, write func(io.Writer) error) error {
	part := filepath.Join(filepath.Dir(path), ".photos-export-"+rand.Text()+".part")
	f, err := os.OpenFile(part, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return err
	}
	defer os.Remove(part)

	if err := write(f); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	os.Chtimes(part, modTime, modTime) // best effort
	return os.Rename(part, path)
}
