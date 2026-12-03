package mcpkit_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCopy(t *testing.T) {
	two := 2
	cases := []struct {
		name   string
		object args
		to     args
		want   args
		err    string
	}{
		{name: "a range to another file", object: args{"file": "a.txt", "from": "two", "to": "three"}, to: args{"file": "b.txt", "at": "start"}, want: args{"b.txt": "two\nthree\nzero"}},
		{name: "a match becomes a line", object: args{"file": "a.txt", "match": "thr"}, to: args{"file": "a.txt", "before": "two"}, want: args{"a.txt": "one\nthr\ntwo\nthree\nfour\n"}},
		{name: "after a last line without a line end", object: args{"file": "a.txt", "match": "one\n"}, to: args{"file": "b.txt", "at": "end"}, want: args{"b.txt": "zero\none\n"}},
		{name: "a file to a new path", object: args{"file": "a.txt"}, to: args{"file": "sub/c.txt"}, want: args{"sub/c.txt": poem}},
		{name: "a file into a place", object: args{"file": "b.txt"}, to: args{"file": "a.txt", "after": "one"}, want: args{"a.txt": "one\nzero\ntwo\nthree\nfour\n"}},
		{name: "a match to a new file", object: args{"file": "a.txt", "match": "two"}, to: args{"file": "c.txt"}, want: args{"c.txt": "two"}},
		{name: "another spelling of the same file", object: args{"file": "a.txt", "match": "one\n"}, to: args{"file": "./a.txt", "at": "end"}, want: args{"a.txt": poem + "one\n"}},
		{name: "a file that exists", object: args{"file": "a.txt"}, to: args{"file": "b.txt"}, err: "b.txt: the file exists; name a place in it with before, after or at"},
		{name: "two matches", object: args{"file": "a.txt", "match": "t", "expect": two}, to: args{"file": "b.txt", "at": "end"}, err: "a.txt: 2 matches cannot go to one destination"},
		{name: "a missing source", object: args{"file": "none.txt"}, to: args{"file": "b.txt", "at": "end"}, err: "none.txt: no such file"},
		{name: "a place in a missing file", object: args{"file": "a.txt"}, to: args{"file": "none.txt", "at": "end"}, err: "none.txt: no such file"},
		{name: "a destination with an empty path", object: args{"file": "a.txt"}, to: args{"file": ""}, err: "a destination needs a file"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := module(t, args{"a.txt": poem, "b.txt": "zero"})
			text, failed := call(t, connect(t, root, nil), "copy", args{"object": c.object, "to": c.to})
			if failed != (c.err != "") || !strings.Contains(text, c.err) {
				t.Errorf("got %q, failed %v; want the error %q", text, failed, c.err)
			}
			files := args{"a.txt": poem, "b.txt": "zero"}
			for name, content := range c.want {
				files[name] = content
			}
			for name, content := range files {
				want(t, root, name, content.(string))
			}
		})
	}
}

func TestMove(t *testing.T) {
	cases := []struct {
		name   string
		object args
		to     args
		want   args
		gone   string
		err    string
	}{
		{name: "a range to another file", object: args{"file": "a.txt", "from": "two", "to": "three"}, to: args{"file": "b.txt", "at": "end"}, want: args{"a.txt": "one\nfour\n", "b.txt": "zero\ntwo\nthree\n"}},
		{name: "a line down", object: args{"file": "a.txt", "from": "one", "to": "\n"}, to: args{"file": "a.txt", "after": "three"}, want: args{"a.txt": "two\nthree\none\nfour\n"}},
		{name: "a line up", object: args{"file": "a.txt", "from": "four", "to": "\n"}, to: args{"file": "a.txt", "at": "start"}, want: args{"a.txt": "four\none\ntwo\nthree\n"}},
		{name: "a line to its own end", object: args{"file": "a.txt", "from": "two", "to": "\n"}, to: args{"file": "a.txt", "after": "two"}, want: args{}},
		{name: "a line to its own start", object: args{"file": "a.txt", "from": "two", "to": "\n"}, to: args{"file": "a.txt", "before": "two"}, want: args{}},
		{name: "the whole text to the end of a file without a last line end", object: args{"file": "b.txt", "match": "zero"}, to: args{"file": "b.txt", "at": "end"}, want: args{"b.txt": "zero\n"}},
		{name: "a file to a new path", object: args{"file": "a.txt"}, to: args{"file": "sub/c.txt"}, want: args{"sub/c.txt": poem}, gone: "a.txt"},
		{name: "a file into a place", object: args{"file": "b.txt"}, to: args{"file": "a.txt", "at": "end"}, want: args{"a.txt": poem + "zero\n"}, gone: "b.txt"},
		{name: "a match to a new file", object: args{"file": "a.txt", "match": "two\n"}, to: args{"file": "c.txt"}, want: args{"a.txt": "one\nthree\nfour\n", "c.txt": "two\n"}},
		{name: "a place inside the object", object: args{"file": "a.txt", "from": "two", "to": "four"}, to: args{"file": "a.txt", "before": "three"}, err: "a.txt: the destination lies inside the object"},
		{name: "a file into itself", object: args{"file": "a.txt"}, to: args{"file": "a.txt", "at": "end"}, err: "a.txt: a file cannot move into itself"},
		{name: "a file onto itself", object: args{"file": "a.txt"}, to: args{"file": "./a.txt"}, err: "./a.txt: the file exists"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := module(t, args{"a.txt": poem, "b.txt": "zero"})
			text, failed := call(t, connect(t, root, nil), "move", args{"object": c.object, "to": c.to})
			if failed != (c.err != "") || !strings.Contains(text, c.err) {
				t.Errorf("got %q, failed %v; want the error %q", text, failed, c.err)
			}
			files := args{"a.txt": poem, "b.txt": "zero"}
			for name, content := range c.want {
				files[name] = content
			}
			delete(files, c.gone)
			for name, content := range files {
				want(t, root, name, content.(string))
			}
			if c.gone != "" {
				gone(t, root, c.gone)
			}
		})
	}
}

func TestMove_RestoresTheDestinationWhenTheSourceCannotChange(t *testing.T) {
	cases := []struct {
		name   string
		object args
		to     args
	}{
		{name: "a changed file", object: args{"file": "locked/a.txt", "match": "one\n"}, to: args{"file": "b.txt", "at": "end"}},
		{name: "a created file", object: args{"file": "locked/a.txt"}, to: args{"file": "c.txt"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := module(t, args{"b.txt": "zero\n"})
			locked := filepath.Join(root, "locked")
			if err := os.Mkdir(locked, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(locked, "a.txt"), []byte(poem), 0o644); err != nil {
				t.Fatal(err)
			}
			// A directory without the write permission refuses the source's change.
			if err := os.Chmod(locked, 0o555); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
			h := &spy{}
			text, failed := call(t, connect(t, root, nil, h), "move", args{"object": c.object, "to": c.to})
			if !failed || !strings.Contains(text, "locked/a.txt: permission denied") || len(h.outcomes) != 1 || h.outcomes[0] == nil {
				t.Errorf("got %q, failed %v, outcomes %v; want a failed write of the source", text, failed, h.outcomes)
			}
			want(t, root, "b.txt", "zero\n")
			want(t, root, "locked/a.txt", poem)
			gone(t, root, "c.txt")
		})
	}
}
