package mcpkit_test

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	mcpkit "github.com/bilus/mcp-kit"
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
	hook  *spy
	// refuse makes the hook refuse the next operation.
	refuse bool
	// seen is the change that the hook got in its last Before.
	seen view
	// first holds the files before any action, and journal every applied one.
	first   map[string]string
	journal bytes.Buffer
}

// view is one change as a hook reads it.
type view struct {
	path             string
	existed, removed bool
	old, new         string
}

func newMachine(t *testing.T, rt *rapid.T) *machine {
	files := rapid.MapOfN(rapid.SampledFrom([]string{"a.txt", "b.txt"}), content(), 1, 2).Draw(rt, "files")
	written := args{}
	for path, text := range files {
		written[path] = text
	}
	m := &machine{t: t, root: module(t, written), files: files, hook: &spy{}, first: maps.Clone(files)}
	m.hook.before = func(op mcpkit.Operation) error {
		if m.refuse {
			return errors.New("refused by the test")
		}
		c := op.Changes[0]
		m.seen = view{path: c.Path, existed: c.Old != nil, removed: c.Removed, new: read(t, c.New())}
		if c.Old != nil {
			m.seen.old = read(t, io.NewSectionReader(c.Old, 0, c.Old.Size()))
		}
		return nil
	}
	m.cs = connect(t, m.root, nil, m.hook, mcpkit.Record(&m.journal))
	return m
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
	// The journal alone leads from the first files to the last and back.
	if last, err := replay(m.first, m.journal.String(), false); err != nil || !reflect.DeepEqual(last, m.files) {
		rt.Fatalf("the journal replays to %q (error %v), want %q\n%s", last, err, m.files, m.journal.String())
	}
	if first, err := replay(m.files, m.journal.String(), true); err != nil || !reflect.DeepEqual(first, m.first) {
		rt.Fatalf("the journal replays backwards to %q (error %v), want %q\n%s", first, err, m.first, m.journal.String())
	}
}

func (m *machine) ChangeFile(rt *rapid.T) {
	path := rapid.SampledFrom([]string{"a.txt", "b.txt", "dir/c.txt"}).Draw(rt, "path")
	text := content().Draw(rt, "content")
	m.apply(rt, "change", args{"object": args{"file": path}, "text": text}, path, &text)
}

func (m *machine) ChangeMatch(rt *rapid.T) {
	path := m.path(rt)
	old, text := part(rt, m.files[path]), content().Draw(rt, "text")
	after := strings.ReplaceAll(m.files[path], old, text)
	m.apply(rt, "change", args{"object": m.match(rt, path, old), "text": text}, path, &after)
}

func (m *machine) DeleteMatch(rt *rapid.T) {
	path := m.path(rt)
	old := part(rt, m.files[path])
	after := strings.ReplaceAll(m.files[path], old, "")
	m.apply(rt, "delete", args{"object": m.match(rt, path, old)}, path, &after)
}

func (m *machine) DeleteFile(rt *rapid.T) {
	path := m.path(rt)
	m.apply(rt, "delete", args{"object": args{"file": path}}, path, nil)
}

// DeleteLines removes a span of whole lines, which it names by numbers or
// by a range with anchors in its first and last line.
func (m *machine) DeleteLines(rt *rapid.T) {
	path := m.path(rt)
	content := m.files[path]
	lines := wholeLines(content)
	if len(lines) == 0 {
		rt.Skip("the file has no line")
	}
	first := rapid.IntRange(0, len(lines)-1).Draw(rt, "first")
	last := rapid.IntRange(first, len(lines)-1).Draw(rt, "last")
	start := len(strings.Join(lines[:first], ""))
	lastStart := len(strings.Join(lines[:last], ""))
	end := lastStart + len(lines[last])
	after := content[:start] + content[end:]
	object := args{"file": path, "lines": []int{first + 1, last + 1}}
	if lines[first] != "\n" && lines[last] != "\n" && rapid.Bool().Draw(rt, "by a range") {
		from, to := part(rt, strings.TrimSuffix(lines[first], "\n")), part(rt, lines[last])
		// The anchors name these lines only when from occurs once and
		// the first to after it ends in the last line.
		fromAt := strings.Index(content, from)
		toAt := strings.Index(content[fromAt+len(from):], to)
		toEnd := fromAt + len(from) + toAt + len(to)
		if strings.Count(content, from) == 1 && fromAt >= start && toAt >= 0 && toEnd > lastStart && toEnd <= end {
			object = args{"file": path, "from": from, "to": to}
		}
	}
	m.apply(rt, "delete", args{"object": object}, path, &after)
}

// InsertLines adds a text at a boundary between two lines, which it names by
// an end of the file or by an anchor in the line before or after.
func (m *machine) InsertLines(rt *rapid.T) {
	path := m.path(rt)
	old := m.files[path]
	lines := wholeLines(old)
	boundary := rapid.IntRange(0, len(lines)).Draw(rt, "boundary")
	at := len(strings.Join(lines[:boundary], ""))
	text := content().Filter(func(s string) bool { return s != "" }).Draw(rt, "text")
	inserted := strings.TrimSuffix(text, "\n") + "\n"
	if at > 0 && old[at-1] != '\n' {
		inserted = "\n" + inserted
	}
	var places []args
	if boundary == 0 {
		places = append(places, args{"file": path, "at": "start"})
	}
	if boundary == len(lines) {
		places = append(places, args{"file": path, "at": "end"})
	}
	// An anchor names its line only when it occurs once in the file.
	if boundary < len(lines) {
		if anchor := part(rt, lines[boundary]); strings.Count(old, anchor) == 1 {
			places = append(places, args{"file": path, "before": anchor})
		}
	}
	if boundary > 0 {
		if anchor := part(rt, lines[boundary-1]); strings.Count(old, anchor) == 1 {
			places = append(places, args{"file": path, "after": anchor})
		}
	}
	if len(places) == 0 {
		rt.Skip("no anchor occurs once")
	}
	after := old[:at] + inserted + old[at:]
	m.apply(rt, "insert", args{"at": rapid.SampledFrom(places).Draw(rt, "place"), "text": text}, path, &after)
}

// match returns a match object that expects the true number of matches,
// and leaves a number of 1 out at times.
func (m *machine) match(rt *rapid.T, path, text string) args {
	object := args{"file": path, "match": text}
	if n := strings.Count(m.files[path], text); n != 1 || rapid.Bool().Draw(rt, "expect 1") {
		object["expect"] = n
	}
	return object
}

// apply calls the tool and gives the model the file's content after it; nil
// stands for a removed file. The call must succeed, unless the hook refuses
// it, and then the model stays as it is.
func (m *machine) apply(rt *rapid.T, tool string, a args, path string, after *string) {
	want := view{path: path, removed: after == nil}
	want.old, want.existed = m.files[path]
	if after != nil {
		want.new = *after
	}
	m.refuse = rapid.IntRange(0, 7).Draw(rt, "refuse") == 0
	calls := len(m.hook.outcomes)
	text, failed := call(m.t, m.cs, tool, a)
	if len(m.hook.outcomes) != calls+1 {
		rt.Fatalf("After ran %d times for %s %v, want 1", len(m.hook.outcomes)-calls, tool, a)
	}
	switch {
	case m.refuse && failed && strings.Contains(text, "refused by the test") && m.hook.outcomes[calls] != nil:
		return
	case m.refuse || failed || m.hook.outcomes[calls] != nil:
		rt.Fatalf("%s %v with refuse %v: got %q, failed %v, outcome %v", tool, a, m.refuse, text, failed, m.hook.outcomes[calls])
	case m.seen != want:
		rt.Fatalf("the hook saw %+v for %s %v, want %+v", m.seen, tool, a, want)
	}
	if after == nil {
		delete(m.files, path)
		return
	}
	m.files[path] = *after
}

// path draws one of the model's files.
func (m *machine) path(rt *rapid.T) string {
	paths := make([]string, 0, len(m.files))
	for path := range m.files {
		paths = append(paths, path)
	}
	if len(paths) == 0 {
		rt.Skip("no file is left")
	}
	sort.Strings(paths)
	return rapid.SampledFrom(paths).Draw(rt, "file")
}

// wholeLines splits the content into its lines with their line ends.
func wholeLines(content string) []string {
	lines := strings.SplitAfter(content, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// part draws a text from inside the content, cut between two characters.
func part(rt *rapid.T, content string) string {
	runes := []rune(content)
	if len(runes) == 0 {
		rt.Skip("the content is empty")
	}
	start := rapid.IntRange(0, len(runes)-1).Draw(rt, "start")
	return string(runes[start:rapid.IntRange(start+1, len(runes)).Draw(rt, "end")])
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
