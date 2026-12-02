// Package disk reads and writes the files below one directory.
package disk

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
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
	return &Content{SectionReader: io.NewSectionReader(relative{f: f, path: path}, 0, info.Size()), file: f}, true, nil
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

// Glob returns the files whose paths match the pattern of [path.Match].
func (d Dir) Glob(pattern string) ([]string, error) {
	// fs.Glob takes no path that starts with a dot and a slash.
	names, err := fs.Glob(os.DirFS(string(d)), path.Clean(pattern))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", pattern, err)
	}
	var files []string
	for _, name := range names {
		if info, err := os.Stat(d.abs(name)); err == nil && info.Mode().IsRegular() {
			files = append(files, name)
		}
	}
	return files, nil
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

// relative reads a file and names its relative path in an error.
type relative struct {
	f    *os.File
	path string
}

func (r relative) ReadAt(p []byte, off int64) (int, error) {
	n, err := r.f.ReadAt(p, off)
	if err != nil && err != io.EOF {
		err = fmt.Errorf("read %s: %w", r.path, unwrapPath(err))
	}
	return n, err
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
