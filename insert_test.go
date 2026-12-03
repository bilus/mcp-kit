package mcpkit_test

import (
	"strings"
	"testing"
)

func TestInsert(t *testing.T) {
	cases := []struct {
		name string
		at   args
		text string
		want string
		err  string
	}{
		{name: "before a line", at: args{"file": "a.txt", "before": "three"}, text: "x\n", want: "one\ntwo\nx\nthree\nfour\n"},
		{name: "at the start, without a line end", at: args{"file": "a.txt", "at": "start"}, text: "zero", want: "zero\none\ntwo\nthree\nfour\n"},
		{name: "after the last line", at: args{"file": "a.txt", "after": "four"}, text: "five\n", want: poem + "five\n"},
		{name: "at the end, without a line end", at: args{"file": "a.txt", "at": "end"}, text: "five", want: poem + "five\n"},
		{name: "no text", at: args{"file": "a.txt", "at": "end"}, want: poem, err: "insert needs a text"},
		{name: "a text that matches twice", at: args{"file": "a.txt", "after": "t"}, text: "x", want: poem, err: `a.txt: 2 matches of "t", want 1`},
		{name: "a missing file", at: args{"file": "none.txt", "at": "end"}, text: "x", want: poem, err: "none.txt: no such file"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := module(t, args{"a.txt": poem})
			text, failed := call(t, connect(t, root, nil), "insert", args{"at": c.at, "text": c.text})
			if failed != (c.err != "") || !strings.Contains(text, c.err) {
				t.Errorf("got %q, failed %v; want the error %q", text, failed, c.err)
			}
			want(t, root, "a.txt", c.want)
		})
	}
}
