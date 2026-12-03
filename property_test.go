package mcpkit_test

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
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
	// seen holds the changes that the hook got in its last Before, by path.
	seen map[string]view
	// first holds the files before any action, and journal every applied one.
	first   map[string]string
	journal bytes.Buffer
	// batch is not nil while a batch collects its actions, and touched
	// holds the paths that they change.
	batch   []args
	touched map[string]bool
}

// view is one change as a hook reads it.
type view struct {
	path             string
	existed, removed bool
	// failed is true when the hook could not read a content.
	failed   bool
	old, new string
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
		m.seen = map[string]view{}
		for _, c := range op.Changes {
			// A failed read is part of the view: the hook runs on the
			// server's goroutine, where the test cannot stop.
			after, err := io.ReadAll(c.New())
			v := view{path: c.Path, existed: c.Old != nil, removed: c.Removed, new: string(after), failed: err != nil}
			if c.Old != nil {
				before, err := io.ReadAll(io.NewSectionReader(c.Old, 0, c.Old.Size()))
				v.old, v.failed = string(before), v.failed || err != nil
			}
			m.seen[c.Path] = v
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

// DeleteLines removes a span of whole lines, which it names by a range with
// anchors in its first and last line.
func (m *machine) DeleteLines(rt *rapid.T) {
	path := m.path(rt)
	object, start, end := m.lineRange(rt, path)
	after := m.files[path][:start] + m.files[path][end:]
	m.apply(rt, "delete", args{"object": object}, path, &after)
}

// lineRange draws a span of whole lines of the file, and returns a range
// object that names it with the span's first and last byte offsets.
func (m *machine) lineRange(rt *rapid.T, path string) (args, int, int) {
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
	from, to := part(rt, strings.TrimSuffix(lines[first], "\n")), part(rt, lines[last])
	// The anchors name these lines only when from occurs once and the
	// first to after it ends in the last line.
	fromAt := strings.Index(content, from)
	toAt := strings.Index(content[fromAt+len(from):], to)
	toEnd := fromAt + len(from) + toAt + len(to)
	if strings.Count(content, from) != 1 || toAt < 0 || toEnd <= lastStart || toEnd > end {
		rt.Skip("no anchors name these lines")
	}
	return args{"file": path, "from": from, "to": to}, start, end
}

// InsertLines adds a text at a boundary between two lines, which it names by
// an end of the file or by an anchor in the line before or after.
func (m *machine) InsertLines(rt *rapid.T) {
	path := m.path(rt)
	old := m.files[path]
	place, at := m.place(rt, path)
	text := content().Filter(func(s string) bool { return s != "" }).Draw(rt, "text")
	inserted := strings.TrimSuffix(text, "\n") + "\n"
	if at > 0 && old[at-1] != '\n' {
		inserted = "\n" + inserted
	}
	after := old[:at] + inserted + old[at:]
	m.apply(rt, "insert", args{"at": place, "text": text}, path, &after)
}

// place draws a boundary between two lines of the file, and returns a
// position that names it with the boundary's byte offset.
func (m *machine) place(rt *rapid.T, path string) (args, int) {
	old := m.files[path]
	lines := wholeLines(old)
	boundary := rapid.IntRange(0, len(lines)).Draw(rt, "boundary")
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
	return rapid.SampledFrom(places).Draw(rt, "place"), len(strings.Join(lines[:boundary], ""))
}

// Transfer copies or moves a span of lines or a whole file, to a boundary
// between two lines of a file or to a path without a file. The model takes
// the text out first and inserts it after that, so a move must equal a copy
// with a delete.
func (m *machine) Transfer(rt *rapid.T) {
	tool := rapid.SampledFrom([]string{"copy", "move"}).Draw(rt, "tool")
	from := m.path(rt)
	old := m.files[from]
	object, start, end := args{"file": from}, 0, len(old)
	whole := rapid.Bool().Draw(rt, "whole file")
	if !whole {
		object, start, end = m.lineRange(rt, from)
	}
	taken, left := old[start:end], old[:start]+old[end:]
	after := map[string]*string{}
	if tool == "move" {
		after[from] = &left
		if whole {
			after[from] = nil
		}
	}
	var free []string
	for _, path := range []string{"a.txt", "b.txt", "dir/c.txt", "new.txt"} {
		if _, exists := m.files[path]; !exists {
			free = append(free, path)
		}
	}
	if len(free) > 0 && rapid.Bool().Draw(rt, "to a new file") {
		to := rapid.SampledFrom(free).Draw(rt, "to")
		after[to] = &taken
		m.applyAll(rt, tool, args{"object": object, "to": args{"file": to}}, after)
		return
	}
	to := m.path(rt)
	place, at := m.place(rt, to)
	rest := m.files[to]
	if to == from && tool == "move" {
		if whole || at > start && at < end {
			rt.Skip("the place lies inside the object")
		}
		rest = left
		if at >= end {
			at -= end - start
		}
	}
	inserted := taken
	if taken != "" && !strings.HasSuffix(taken, "\n") {
		inserted += "\n"
	}
	if taken != "" && at > 0 && rest[at-1] != '\n' {
		inserted = "\n" + inserted
	}
	result := rest[:at] + inserted + rest[at:]
	after[to] = &result
	m.applyAll(rt, tool, args{"object": object, "to": place}, after)
}

// Substitute replaces each match of a pattern in one file or in the files
// of a glob. The pattern is a text of one line, at times as a group that
// the replacement repeats. The model applies the pattern to each line in
// memory. At times the call is a change of a pattern object.
func (m *machine) Substitute(rt *rapid.T) {
	from := m.path(rt)
	lines := wholeLines(m.files[from])
	if len(lines) == 0 {
		rt.Skip("the file has no line")
	}
	pattern := regexp.QuoteMeta(part(rt, strings.TrimSuffix(rapid.SampledFrom(lines).Draw(rt, "line"), "\n")))
	text := content().Draw(rt, "replacement")
	replacement := strings.ReplaceAll(text, "$", "$$")
	group := rapid.Bool().Draw(rt, "group")
	if group {
		pattern, replacement = "("+pattern+")", replacement+"${1}"
	}
	glob := from
	if rapid.Bool().Draw(rt, "glob") {
		glob = "*.txt"
	}
	after, total := map[string]*string{}, 0
	for name, old := range m.files {
		if ok, _ := path.Match(glob, name); ok {
			if result, n := substituted(old, regexp.MustCompile(pattern), replacement); n > 0 {
				after[name], total = &result, total+n
			}
		}
	}
	if total == 0 {
		rt.Skip("the text ends with a carriage return that belongs to the line end")
	}
	object := args{"file": glob}
	if glob == from && !group && rapid.Bool().Draw(rt, "as a change") {
		object["pattern"], object["expect"] = pattern, total
		m.applyAll(rt, "change", args{"object": object, "text": text}, after)
		return
	}
	a := args{"object": object, "pattern": pattern, "replacement": replacement}
	if rapid.Bool().Draw(rt, "expect") {
		a["expect"] = total
	}
	m.applyAll(rt, "substitute", a, after)
}

// substituted replaces each match of the pattern inside the lines of the
// content, and returns the number of matches.
func substituted(content string, re *regexp.Regexp, replacement string) (string, int) {
	var b strings.Builder
	n := 0
	for _, line := range wholeLines(content) {
		text := line
		if cut, ok := strings.CutSuffix(line, "\n"); ok {
			text = strings.TrimSuffix(cut, "\r")
		}
		n += len(re.FindAllStringIndex(text, -1))
		b.WriteString(re.ReplaceAllString(text, replacement) + line[len(text):])
	}
	return b.String(), n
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

// apply runs applyAll for an action that changes one file.
func (m *machine) apply(rt *rapid.T, tool string, a args, path string, after *string) {
	m.applyAll(rt, tool, a, map[string]*string{path: after})
}

// applyAll gives the model each file's content after the action; nil stands
// for a removed file. It calls the tool, unless a batch collects the action.
func (m *machine) applyAll(rt *rapid.T, tool string, a args, after map[string]*string) {
	before := maps.Clone(m.files)
	for path, content := range after {
		if content == nil {
			delete(m.files, path)
			continue
		}
		m.files[path] = *content
	}
	if m.batch != nil {
		entry := maps.Clone(a)
		entry["action"] = tool
		m.batch = append(m.batch, entry)
		for path := range after {
			m.touched[path] = true
		}
		return
	}
	m.run(rt, tool, a, before, slices.Collect(maps.Keys(after)))
}

// run calls the tool for an action that led from the files before to the
// model's files and changed the touched paths. The call must succeed, unless
// the hook refuses it, and then the model returns to the files before.
func (m *machine) run(rt *rapid.T, tool string, a args, before map[string]string, touched []string) {
	want := map[string]view{}
	for _, path := range touched {
		v := view{path: path}
		v.old, v.existed = before[path]
		after, exists := m.files[path]
		// A file that a batch creates and removes is no part of its operation.
		if v.existed || exists {
			v.new, v.removed = after, !exists
			want[path] = v
		}
	}
	m.refuse = rapid.IntRange(0, 7).Draw(rt, "refuse") == 0
	calls := len(m.hook.outcomes)
	text, failed := call(m.t, m.cs, tool, a)
	if len(m.hook.outcomes) != calls+1 {
		rt.Fatalf("After ran %d times for %s %v, want 1", len(m.hook.outcomes)-calls, tool, a)
	}
	switch {
	case m.refuse && failed && strings.Contains(text, "refused by the test") && m.hook.outcomes[calls] != nil:
		m.files = before
	case m.refuse || failed || m.hook.outcomes[calls] != nil:
		rt.Fatalf("%s %v with refuse %v: got %q, failed %v, outcome %v", tool, a, m.refuse, text, failed, m.hook.outcomes[calls])
	case !reflect.DeepEqual(m.seen, want):
		rt.Fatalf("the hook saw %+v for %s %v, want %+v", m.seen, tool, a, want)
	}
}

// Batch calls the batch tool with a few valid actions. Each action derives
// its arguments from the model after the actions before it, so the batch
// must equal its actions in sequence.
func (m *machine) Batch(rt *rapid.T) {
	before := maps.Clone(m.files)
	entries, touched := m.collect(rt, rapid.IntRange(1, 4).Draw(rt, "actions"), before)
	m.run(rt, "batch", args{"actions": entries}, before, touched)
}

// collect draws n valid actions and gives their effects to the model without
// a call of their tools. It returns the actions as entries of a batch, with
// the paths that they change. When an action finds no valid arguments, the
// model returns to the files before.
func (m *machine) collect(rt *rapid.T, n int, before map[string]string) ([]args, []string) {
	m.batch, m.touched = []args{}, map[string]bool{}
	done := false
	defer func() {
		m.batch = nil
		if !done {
			m.files = before
		}
	}()
	for range n {
		steps[rapid.SampledFrom(slices.Sorted(maps.Keys(steps))).Draw(rt, "action")](m, rt)
	}
	done = true
	return m.batch, slices.Sorted(maps.Keys(m.touched))
}

// steps holds the actions that a batch can hold.
var steps = map[string]func(*machine, *rapid.T){
	"ChangeFile": (*machine).ChangeFile, "ChangeMatch": (*machine).ChangeMatch, "DeleteMatch": (*machine).DeleteMatch,
	"DeleteFile": (*machine).DeleteFile, "DeleteLines": (*machine).DeleteLines, "InsertLines": (*machine).InsertLines,
	"Transfer": (*machine).Transfer, "Substitute": (*machine).Substitute,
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
