package edit_test

import (
	"testing"

	"github.com/bilus/mcp-kit/internal/edit"
)

func TestObject_Replace(t *testing.T) {
	two := 2
	cases := []struct {
		name    string
		object  edit.Object
		content string
		text    string
		want    string
		err     string
	}{
		{name: "a match", object: edit.Object{File: "a", Match: "two"}, content: "one\ntwo\n", text: "2", want: "one\n2\n"},
		{name: "a match by nothing", object: edit.Object{File: "a", Match: "two\n"}, content: "one\ntwo\n", text: "", want: "one\n"},
		{name: "each of two matches", object: edit.Object{File: "a", Match: "x", Expect: &two}, content: "x-x", text: "yy", want: "yy-yy"},
		{name: "a whole file", object: edit.Object{File: "a"}, content: "one\n", text: "two\n", want: "two\n"},
		{name: "a missing file's empty content", object: edit.Object{File: "a"}, content: "", text: "new\n", want: "new\n"},
		{name: "a missing match", object: edit.Object{File: "a", Match: "x"}, content: "one\n", text: "y", err: `a: 0 matches of "x", want 1`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.object.Replace([]byte(c.content), c.text)
			if text := errText(err); text != c.err {
				t.Fatalf("got the error %q, want %q", text, c.err)
			}
			if string(got) != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
