package disk_test

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/bilus/mcp-kit/internal/disk"
)

func TestDir_Write(t *testing.T) {
	root := t.TempDir()
	d := disk.Dir(root)
	if err := os.WriteFile(filepath.Join(root, "run.sh"), []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{"run.sh": "new", "sub/dir/a.txt": "created"} {
		if err := d.Write(path, strings.NewReader(content)); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(root, path))
		if err != nil || string(got) != content {
			t.Errorf("%s holds %q (error %v), want %q", path, got, err, content)
		}
	}
	if info, err := os.Stat(filepath.Join(root, "run.sh")); err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("run.sh has the mode %v (error %v), want 0755", info.Mode().Perm(), err)
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 2 {
		t.Errorf("the root holds %d entries (error %v), want run.sh and sub alone", len(entries), err)
	}
}

func TestDir_Write_Error(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	err := disk.Dir(root).Write("a/b.txt", strings.NewReader("x"))
	if err == nil || err.Error() != "write a/b.txt: not a directory" {
		t.Errorf("got the error %v, want one with the relative path", err)
	}
}

func TestDir_Remove(t *testing.T) {
	d := disk.Dir(t.TempDir())
	if err := d.Write("a.txt", strings.NewReader("x")); err != nil {
		t.Fatal(err)
	}
	if err := d.Remove("a.txt"); err != nil {
		t.Fatal(err)
	}
	if _, exists, _ := d.Open("a.txt"); exists {
		t.Error("a.txt exists after its removal")
	}
	if err := d.Remove("a.txt"); err == nil || err.Error() != "remove a.txt: no such file or directory" {
		t.Errorf("got the error %v for a second removal", err)
	}
}

func TestDir_Open(t *testing.T) {
	d := disk.Dir(t.TempDir())
	if err := d.Write("a.txt", strings.NewReader("old")); err != nil {
		t.Fatal(err)
	}
	content, exists, err := d.Open("a.txt")
	if err != nil || !exists {
		t.Fatalf("got exists %v, error %v", exists, err)
	}
	defer content.Close()
	if err := d.Write("a.txt", strings.NewReader("new content")); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, content.Size())
	if _, err := content.ReadAt(got, 0); err != nil || string(got) != "old" {
		t.Errorf("the open content holds %q (error %v), want the old content", got, err)
	}
}

func TestDir_Open_Error(t *testing.T) {
	d := disk.Dir(t.TempDir())
	if content, exists, err := d.Open("none.txt"); content != nil || exists || err != nil {
		t.Errorf("got %v, exists %v, error %v; want a missing file without an error", content, exists, err)
	}
	if err := d.Write("sub/a.txt", strings.NewReader("")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.Open("sub"); err == nil || err.Error() != "read sub: is a directory" {
		t.Errorf("got the error %v for a directory", err)
	}
}

func TestContent_ReadAt_AfterClose(t *testing.T) {
	d := disk.Dir(t.TempDir())
	if err := d.Write("a.txt", strings.NewReader("x")); err != nil {
		t.Fatal(err)
	}
	content, _, err := d.Open("a.txt")
	if err != nil || content.Close() != nil {
		t.Fatal(err)
	}
	if _, err := content.ReadAt(make([]byte, 1), 0); err == nil || err.Error() != "read a.txt: file already closed" {
		t.Errorf("got the error %v, want one with the relative path", err)
	}
}

func TestDir_Glob(t *testing.T) {
	d := disk.Dir(t.TempDir())
	for _, name := range []string{"a.txt", "b.txt", "c.go", "sub/d.txt", "dir.txt/e.go"} {
		if err := d.Write(name, strings.NewReader("")); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		pattern string
		want    []string
		err     string
	}{
		{pattern: "*.txt", want: []string{"a.txt", "b.txt"}},
		{pattern: "./a.txt", want: []string{"a.txt"}},
		{pattern: "*/*.txt", want: []string{"sub/d.txt"}},
		{pattern: "none.*"},
		{pattern: "../*"},
		{pattern: "[", err: "[: syntax error in pattern"},
	}
	for _, c := range cases {
		got, err := d.Glob(c.pattern)
		if text := fmt.Sprint(err); !slices.Equal(got, c.want) || (err != nil || c.err != "") && text != c.err {
			t.Errorf("%s: got %v (error %v), want %v (error %q)", c.pattern, got, err, c.want, c.err)
		}
	}
}

func TestDir_Write_OfAContentThatFails(t *testing.T) {
	root := t.TempDir()
	d := disk.Dir(root)
	if err := d.Write("a.txt", strings.NewReader("old")); err != nil {
		t.Fatal(err)
	}
	broken := io.MultiReader(strings.NewReader("ne"), iotest.ErrReader(errors.New("lost")))
	if err := d.Write("a.txt", broken); err == nil || err.Error() != "write a.txt: lost" {
		t.Errorf("got the error %v, want the reader's", err)
	}
	got, err := os.ReadFile(filepath.Join(root, "a.txt"))
	if entries, _ := os.ReadDir(root); err != nil || string(got) != "old" || len(entries) != 1 {
		t.Errorf("a.txt holds %q (error %v) among %d entries, want the old content alone", got, err, len(entries))
	}
}
