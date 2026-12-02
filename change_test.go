package mcpkit_test

import (
	"reflect"
	"testing"

	mcpkit "github.com/bilus/mcp-kit"
)

func TestChange_String(t *testing.T) {
	cases := []struct {
		change mcpkit.Change
		want   string
	}{
		{change: mcpkit.Change{Path: "a", Old: []byte("one\ntwo\n"), New: []byte("one\n")}, want: "a: 2 lines, now 1"},
		{change: mcpkit.Change{Path: "a", Old: []byte("done"), New: []byte("approved")}, want: "a: 1 line, now 1"},
		{change: mcpkit.Change{Path: "a", Old: []byte{}, New: []byte("x\ny")}, want: "a: 0 lines, now 2"},
		{change: mcpkit.Change{Path: "a", New: []byte("x\n")}, want: "a: created with 1 line"},
		{change: mcpkit.Change{Path: "a", Old: []byte("x\ny\n"), Removed: true}, want: "a: removed, it had 2 lines"},
	}
	for _, c := range cases {
		if got := c.change.String(); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}

func TestChange_Edits(t *testing.T) {
	root := module(t, args{"a.txt": "one two one"})
	two := 2
	h := &spy{before: func(op mcpkit.Operation) error {
		want := []mcpkit.Edit{{Start: 0, End: 3, Text: "1"}, {Start: 8, End: 11, Text: "1"}}
		if got := op.Changes[0].Edits; !reflect.DeepEqual(got, want) {
			t.Errorf("got the edits %v, want %v", got, want)
		}
		return nil
	}}
	mustCall(t, connect(t, root, nil, h), "change", args{"object": args{"file": "a.txt", "match": "one", "expect": two}, "text": "1"})
	want(t, root, "a.txt", "1 two 1")
}
