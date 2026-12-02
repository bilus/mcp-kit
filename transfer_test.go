package mcpkit_test

import (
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
