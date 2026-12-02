// Package disk reads and writes the files below one directory.
package disk

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Dir is a directory; every path it takes is relative to it.
type Dir string

// Content is an open file's content, which many readers can read at once.
type Content struct {
	*io.SectionReader
	file *os.File
}

// Open returns the file's content, and false for a file that does not exist.
//
// The content does not change when a later Write replaces the file.
func (d Dir) Open(path string) (*Content, bool, error) {
	f, err := os.Open(d.abs(path))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("read %s: %w", path, unwrapPath(err))
	}
	info, err := f.Stat()
	if err == nil && info.IsDir() {
		err = errors.New("is a directory")
	}
	if err != nil {
		return nil, false, errors.Join(fmt.Errorf("read %s: %w", path, unwrapPath(err)), f.Close())
	}
	return &Content{SectionReader: io.NewSectionReader(f, 0, info.Size()), file: f}, true, nil
}

// Read returns the file's content, and false for a file that does not exist.
func (d Dir) Read(path string) ([]byte, bool, error) {
	content, err := os.ReadFile(d.abs(path))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("read %s: %w", path, unwrapPath(err))
	}
	return content, true, nil
}

// Write replaces the file's content in one rename, creating the file and its
// directories when they are missing.
func (d Dir) Write(path string, content io.Reader) error {
	abs := d.abs(path)
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return fmt.Errorf("write %s: %w", path, unwrapPath(err))
	}
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(abs); err == nil {
		mode = info.Mode().Perm()
	}
	// A reader sees the old content or the new one, never a part of either.
	tmp, err := os.CreateTemp(filepath.Dir(abs), ".mcp-kit-*")
	if err != nil {
		return fmt.Errorf("write %s: %w", path, unwrapPath(err))
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, content)
	err = errors.Join(err, tmp.Chmod(mode), tmp.Close())
	if err == nil {
		err = os.Rename(tmp.Name(), abs)
	}
	if err != nil {
		return fmt.Errorf("write %s: %w", path, unwrapPath(err))
	}
	return nil
}

// Close ends the reads of the content.
func (c *Content) Close() error {
	return c.file.Close()
}

// Remove deletes the file.
func (d Dir) Remove(path string) error {
	if err := os.Remove(d.abs(path)); err != nil {
		return fmt.Errorf("remove %s: %w", path, unwrapPath(err))
	}
	return nil
}

func (d Dir) abs(path string) string {
	return filepath.Join(string(d), filepath.FromSlash(path))
}

// unwrapPath drops the absolute path that the os package puts into its
// errors, since the caller names the relative one.
func unwrapPath(err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Err
	}
	var linkErr *os.LinkError
	if errors.As(err, &linkErr) {
		return linkErr.Err
	}
	return err
}
