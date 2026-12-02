package disk_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
		got, exists, err := d.Read(path)
		if err != nil || !exists || string(got) != content {
			t.Errorf("%s holds %q (exists %v, error %v), want %q", path, got, exists, err, content)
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

func TestDir_Read_MissingFile(t *testing.T) {
	content, exists, err := disk.Dir(t.TempDir()).Read("none.txt")
	if content != nil || exists || err != nil {
		t.Errorf("got %q, exists %v, error %v; want a missing file without an error", content, exists, err)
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
	if _, exists, _ := d.Read("a.txt"); exists {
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
