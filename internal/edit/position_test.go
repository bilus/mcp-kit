package edit_test

import (
	"testing"

	"github.com/bilus/mcp-kit/internal/edit"
)

func TestPosition_Insert(t *testing.T) {
	cases := []struct {
		name     string
		position edit.Position
		content  string
		text     string
		at       int64
		want     string
		err      string
	}{
		{name: "before a line", position: edit.Position{File: "a", Before: "wo"}, content: poem, text: "x\n", at: 4, want: "x\n"},
		{name: "after a line", position: edit.Position{File: "a", After: "wo"}, content: poem, text: "x\n", at: 8, want: "x\n"},
		{name: "after a text that ends with the line end", position: edit.Position{File: "a", After: "two\n"}, content: poem, text: "x\n", at: 8, want: "x\n"},
		{name: "at the start", position: edit.Position{File: "a", At: "start"}, content: poem, text: "x\n", at: 0, want: "x\n"},
		{name: "at the end", position: edit.Position{File: "a", At: "end"}, content: poem, text: "x", at: 19, want: "x\n"},
		{name: "a text without a line end before a line", position: edit.Position{File: "a", Before: "two"}, content: poem, text: "x", at: 4, want: "x\n"},
		{name: "after a last line without a line end", position: edit.Position{File: "a", After: "two"}, content: "one\ntwo", text: "x\n", at: 7, want: "\nx\n"},
		{name: "into an empty content", position: edit.Position{File: "a", At: "end"}, content: "", text: "x", at: 0, want: "x\n"},
		{name: "the text matches twice", position: edit.Position{File: "a", After: "o"}, content: poem, text: "x", err: `a: 3 matches of "o", want 1`},
		{name: "two places", position: edit.Position{File: "a", After: "one", At: "end"}, content: poem, text: "x", err: `a: a position takes one of before, after and at, and at is "start" or "end"`},
		{name: "an unknown end", position: edit.Position{File: "a", At: "middle"}, content: poem, text: "x", err: `a: a position takes one of before, after and at, and at is "start" or "end"`},
		{name: "no place", position: edit.Position{File: "a"}, content: poem, text: "x", err: `a: a position takes one of before, after and at, and at is "start" or "end"`},
		{name: "no file", position: edit.Position{At: "end"}, content: poem, text: "x", err: "a position needs a file"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			at, text, err := c.position.Insert(section(c.content), c.text)
			if got := errText(err); got != c.err {
				t.Fatalf("got the error %q, want %q", got, c.err)
			}
			if at != c.at || text != c.want {
				t.Errorf("got %q at %d, want %q at %d", text, at, c.want, c.at)
			}
		})
	}
}
