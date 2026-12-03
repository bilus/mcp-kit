package mcpkit_test

import (
	"testing"

	mcpkit "github.com/bilus/mcp-kit"
)

func TestBatch(t *testing.T) {
	remove := func(text string) args {
		return args{"action": "delete", "object": args{"file": "a.txt", "match": text}}
	}
	cases := []struct {
		name    string
		actions []args
		// want holds the files after the batch, with nil for a file that is
		// gone; changed the paths of the operation; err the refusal's text.
		want    args
		changed []string
		err     string
	}{
		{name: "a later action finds the text of an earlier one",
			actions: []args{
				{"action": "change", "object": args{"file": "a.txt", "match": "two"}, "text": "2"},
				{"action": "insert", "at": args{"file": "a.txt", "after": "2"}, "text": "2.5"},
				{"action": "substitute", "object": args{"file": "a.txt"}, "pattern": `^(\d)`, "replacement": "n$1"},
			},
			want: args{"a.txt": "one\nn2\nn2.5\nthree\nfour\n"}, changed: []string{"a.txt"}},
		{name: "a later action does not find a text that an earlier one removed",
			actions: []args{remove("one\n"), remove("one\n")}, err: `action 2 (delete): a.txt: 0 matches of "one\n", want 1`},
		{name: "a file that the batch creates",
			actions: []args{
				{"action": "copy", "object": args{"file": "a.txt", "from": "two", "to": "three"}, "to": args{"file": "b.txt"}},
				{"action": "insert", "at": args{"file": "b.txt", "at": "start"}, "text": "zero"},
				{"action": "substitute", "object": args{"file": "*.txt"}, "pattern": "t", "replacement": "T", "expect": 4},
			},
			want: args{"a.txt": "one\nTwo\nThree\nfour\n", "b.txt": "zero\nTwo\nThree\n"}, changed: []string{"a.txt", "b.txt"}},
		{name: "a file that the batch removes and creates again",
			actions: []args{
				{"action": "delete", "object": args{"file": "a.txt"}},
				{"action": "change", "object": args{"file": "a.txt"}, "text": "new\n"},
			},
			want: args{"a.txt": "new\n"}, changed: []string{"a.txt"}},
		{name: "a file that the batch creates and removes is no change",
			actions: []args{
				{"action": "change", "object": args{"file": "b.txt"}, "text": "new\n"},
				remove("one\n"),
				{"action": "delete", "object": args{"file": "b.txt"}},
			},
			want: args{"a.txt": "two\nthree\nfour\n", "b.txt": nil}, changed: []string{"a.txt"}},
		{name: "a removed file is gone for a later action",
			actions: []args{{"action": "delete", "object": args{"file": "a.txt"}}, remove("one")}, err: "action 2 (delete): a.txt: no such file"},
		{name: "no file below the path of a file that the batch removes",
			actions: []args{
				{"action": "delete", "object": args{"file": "a.txt"}},
				{"action": "change", "object": args{"file": "a.txt/b"}, "text": "new\n"},
			},
			err: "action 2 (change): read a.txt/b: not a directory"},
		{name: "a substitute keeps a file open that an earlier copy reads",
			actions: []args{
				{"action": "change", "object": args{"file": "c.txt"}, "text": "needle\n"},
				{"action": "copy", "object": args{"file": "a.txt"}, "to": args{"file": "b.txt"}},
				{"action": "substitute", "object": args{"file": "*.txt"}, "pattern": "needle", "replacement": "N"},
			},
			want: args{"a.txt": poem, "b.txt": poem, "c.txt": "N\n"}, changed: []string{"c.txt", "b.txt"}},
		{name: "an empty text", actions: []args{{"action": "change", "object": args{"file": "a.txt"}, "text": ""}},
			want: args{"a.txt": ""}, changed: []string{"a.txt"}},
		{name: "a change without a text", actions: []args{{"action": "change", "object": args{"file": "a.txt"}}},
			err: "action 1 (change): change needs a text"},
		{name: "an insert without a text", actions: []args{{"action": "insert", "at": args{"file": "a.txt", "at": "end"}}},
			err: "action 1 (insert): insert needs a text"},
		{name: "a substitute without a replacement", actions: []args{{"action": "substitute", "object": args{"file": "a.txt"}, "pattern": "o"}},
			err: "action 1 (substitute): substitute needs a replacement"},
		{name: "a substitute without a pattern", actions: []args{{"action": "substitute", "object": args{"file": "a.txt"}, "replacement": "x"}},
			err: "action 1 (substitute): substitute needs a pattern"},
		{name: "no action", actions: []args{}, err: "batch needs actions"},
		{name: "an unknown action", actions: []args{{"action": "rename"}},
			err: "action 1 (rename): no such action; a batch takes change, delete, insert, copy, move and substitute"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := module(t, args{"a.txt": poem})
			var changed []string
			h := &spy{before: func(op mcpkit.Operation) error {
				for _, c := range op.Changes {
					changed = append(changed, c.Path)
				}
				return nil
			}}
			text, failed := call(t, connect(t, root, nil, h), "batch", args{"actions": c.actions})
			if failed != (c.err != "") || failed && text != c.err {
				t.Fatalf("got %q, failed %v; want the error %q", text, failed, c.err)
			}
			if len(changed) != len(c.changed) {
				t.Errorf("the operation changes %v, want %v", changed, c.changed)
			}
			if c.err != "" {
				c.want = args{"a.txt": poem}
			}
			for name, content := range c.want {
				if content == nil {
					gone(t, root, name)
					continue
				}
				want(t, root, name, content.(string))
			}
		})
	}
}
