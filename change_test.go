package mcpkit_test

import (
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
		{change: mcpkit.Change{Path: "a", Old: []byte("x\ny\n")}, want: "a: removed, it had 2 lines"},
	}
	for _, c := range cases {
		if got := c.change.String(); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}
