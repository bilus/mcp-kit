package mcpkit_test

import (
	"bytes"
	"strings"
	"testing"

	mcpkit "github.com/bilus/mcp-kit"
)

func TestDelete(t *testing.T) {
	two := 2
	cases := []struct {
		name   string
		object args
		want   string
		err    string
	}{
		{name: "a match", object: args{"file": "a.txt", "match": "two\n"}, want: "one\nthree\nfour\n"},
		{name: "each of two matches", object: args{"file": "a.txt", "match": "t", "expect": two}, want: "one\nwo\nhree\nfour\n"},
		{name: "a range", object: args{"file": "a.txt", "from": "two", "to": "three"}, want: "one\nfour\n"},
		{name: "lines", object: args{"file": "a.txt", "lines": []int{1, 3}}, want: "four\n"},
		{name: "a missing match", object: args{"file": "a.txt", "match": "five"}, want: poem, err: `a.txt: 0 matches of "five", want 1`},
		{name: "a missing file", object: args{"file": "none.txt"}, want: poem, err: "none.txt: no such file"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := module(t, args{"a.txt": poem})
			text, failed := call(t, connect(t, root, nil), "delete", args{"object": c.object})
			if failed != (c.err != "") || !strings.Contains(text, c.err) {
				t.Errorf("got %q, failed %v; want the error %q", text, failed, c.err)
			}
			want(t, root, "a.txt", c.want)
		})
	}
}

func TestDelete_OfAFileIsRecordedWithItsContent(t *testing.T) {
	root := module(t, args{"a.txt": poem})
	var journal bytes.Buffer
	text, failed := call(t, connect(t, root, nil, mcpkit.Record(&journal)), "delete", args{"object": args{"file": "a.txt"}})
	if failed || text != "a.txt: removed, it had 4 lines" {
		t.Errorf("got %q, failed %v", text, failed)
	}
	gone(t, root, "a.txt")
	if !strings.Contains(journal.String(), `"removed":true,"edits":[{"start":0,"end":19,"old":"one\ntwo\nthree\nfour\n","new":""}]`) {
		t.Errorf("the journal holds %s", journal.String())
	}
}
