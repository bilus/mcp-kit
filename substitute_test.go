package mcpkit_test

import (
	"os"
	"path/filepath"
	"testing"

	mcpkit "github.com/bilus/mcp-kit"
)

func TestSubstitute(t *testing.T) {
	files := args{"a.txt": "id1 id22\n", "b.txt": "id3\n", "c.md": "id4\n"}
	cases := []struct {
		name string
		args args
		// want holds the files that change; err the refusal's text.
		want args
		err  string
	}{
		{name: "one file", args: args{"object": args{"file": "a.txt"}, "pattern": `id`, "replacement": "n"}, want: args{"a.txt": "n1 n22\n"}},
		{name: "a group before a digit", args: args{"object": args{"file": "b.txt"}, "pattern": `(i)d`, "replacement": "${1}0"}, want: args{"b.txt": "i03\n"}},
		{name: "the expected total over a glob", args: args{"object": args{"file": "*.txt"}, "pattern": `\d+`, "replacement": "#", "expect": 3},
			want: args{"a.txt": "id# id#\n", "b.txt": "id#\n"}},
		{name: "a file without a match stays as it is", args: args{"object": args{"file": "*"}, "pattern": `id4`, "replacement": ""}, want: args{"c.md": "\n"}},
		{name: "another total", args: args{"object": args{"file": "*.txt"}, "pattern": `id`, "replacement": "n", "expect": 2},
			err: `*.txt: 3 matches of the pattern "id", want 2`},
		{name: "no match", args: args{"object": args{"file": "*.txt"}, "pattern": `x`, "replacement": "n"}, err: `*.txt: no match of the pattern "x"`},
		{name: "a glob without a file", args: args{"object": args{"file": "*.go"}, "pattern": `id`, "replacement": "n"}, err: "*.go: no file matches"},
		{name: "a directory alone", args: args{"object": args{"file": "sub"}, "pattern": `id`, "replacement": "n"}, err: "sub: no file matches"},
		{name: "a pattern with an error", args: args{"object": args{"file": "a.txt"}, "pattern": `(`, "replacement": "n"},
			err: "pattern: error parsing regexp: missing closing ): `(`"},
		{name: "an empty pattern", args: args{"object": args{"file": "a.txt"}, "pattern": "", "replacement": "n"}, err: "substitute needs a pattern"},
		{name: "a match object", args: args{"object": args{"file": "a.txt", "match": "id"}, "pattern": `id`, "replacement": "n"},
			err: "substitute takes a file object, with pattern and expect beside it"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := module(t, files)
			if err := os.Mkdir(filepath.Join(root, "sub"), 0o755); err != nil {
				t.Fatal(err)
			}
			var changed []string
			h := &spy{before: func(op mcpkit.Operation) error {
				for _, c := range op.Changes {
					changed = append(changed, c.Path)
				}
				return nil
			}}
			text, failed := call(t, connect(t, root, nil, h), "substitute", c.args)
			if failed != (c.err != "") || failed && text != c.err {
				t.Fatalf("got %q, failed %v; want the error %q", text, failed, c.err)
			}
			if len(changed) != len(c.want) {
				t.Errorf("the hook saw changes of %v, want those of %v", changed, c.want)
			}
			for name, content := range files {
				if after, ok := c.want[name]; ok {
					content = after
				}
				want(t, root, name, content.(string))
			}
		})
	}
}
