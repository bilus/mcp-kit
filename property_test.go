package mcpkit_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"pgregory.net/rapid"
)

func TestProperty_ValidActionsGiveTheModelsFiles(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		rt.Repeat(rapid.StateMachineActions(newMachine(t, rt)))
	})
}

// machine runs random actions on a server and on a model of its files.
//
// Each action picks its effect on the model first and derives the tool's
// arguments from that effect, so the model never repeats the server's search.
type machine struct {
	t    *testing.T
	root string
	cs   *mcp.ClientSession
	// files is the model: the content that each file must hold.
	files map[string]string
}

func newMachine(t *testing.T, rt *rapid.T) *machine {
	files := rapid.MapOfN(rapid.SampledFrom([]string{"a.txt", "b.txt"}), content(), 1, 2).Draw(rt, "files")
	written := args{}
	for path, text := range files {
		written[path] = text
	}
	root := module(t, written)
	return &machine{t: t, root: root, cs: connect(t, root, nil), files: files}
}

// Check compares the files below the root with the model.
func (m *machine) Check(rt *rapid.T) {
	got := map[string]string{}
	err := filepath.WalkDir(m.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		text, err := os.ReadFile(path)
		rel, _ := filepath.Rel(m.root, path)
		got[filepath.ToSlash(rel)] = string(text)
		return err
	})
	if err != nil {
		rt.Fatal(err)
	}
	if !reflect.DeepEqual(got, m.files) {
		rt.Fatalf("the root holds %q, want %q", got, m.files)
	}
}

func (m *machine) ChangeFile(rt *rapid.T) {
	path := rapid.SampledFrom([]string{"a.txt", "b.txt", "dir/c.txt"}).Draw(rt, "path")
	text := content().Draw(rt, "content")
	m.apply(rt, "change", args{"object": args{"file": path}, "text": text}, path, &text)
}

// apply calls the tool, which must succeed, and gives the model the file's
// content after it; nil stands for a removed file.
func (m *machine) apply(rt *rapid.T, tool string, a args, path string, after *string) {
	if text, failed := call(m.t, m.cs, tool, a); failed {
		rt.Fatalf("%s %v failed: %s", tool, a, text)
	}
	if after == nil {
		delete(m.files, path)
		return
	}
	m.files[path] = *after
}

// content draws lines of arbitrary Unicode text. A few frequent characters
// make a text that occurs twice likely.
func content() *rapid.Generator[string] {
	char := rapid.OneOf(rapid.RuneFrom([]rune("ab} \t")), rapid.Rune())
	line := rapid.Map(rapid.StringOfN(char, 0, 6, -1), func(s string) string { return strings.ReplaceAll(s, "\n", "") })
	return rapid.Custom(func(rt *rapid.T) string {
		lines := rapid.SliceOfN(line, 0, 6).Draw(rt, "lines")
		if len(lines) > 0 && rapid.Bool().Draw(rt, "final line end") {
			lines = append(lines, "")
		}
		return strings.Join(lines, "\n")
	})
}
