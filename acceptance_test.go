package mcpkit_test

import (
	"testing"
)

// pending marks an acceptance test whose milestone has not landed.
const pending = "pending: see docs/plans/2026-12-01-file-actions.md"

const poem = "one\ntwo\nthree\nfour\n"

func TestChange_ReplacesTheObject(t *testing.T) {
	t.Skip(pending)
	root := module(t, args{"a.txt": poem})
	mustCall(t, connect(t, root, nil), "change", args{"object": args{"file": "a.txt", "match": "two"}, "text": "2"})
	want(t, root, "a.txt", "one\n2\nthree\nfour\n")
}

func TestDelete_RemovesTheObject(t *testing.T) {
	t.Skip(pending)
	root := module(t, args{"a.txt": poem, "b.txt": "x"})
	cs := connect(t, root, nil)
	mustCall(t, cs, "delete", args{"object": args{"file": "a.txt", "from": "two", "to": "three"}})
	mustCall(t, cs, "delete", args{"object": args{"file": "b.txt"}})
	want(t, root, "a.txt", "one\nfour\n")
	gone(t, root, "b.txt")
}

func TestInsert_AddsTextAtThePosition(t *testing.T) {
	t.Skip(pending)
	root := module(t, args{"a.txt": poem})
	cs := connect(t, root, nil)
	mustCall(t, cs, "insert", args{"at": args{"file": "a.txt", "after": "two"}, "text": "two and a half\n"})
	mustCall(t, cs, "insert", args{"at": args{"file": "a.txt", "at": "end"}, "text": "five\n"})
	want(t, root, "a.txt", "one\ntwo\ntwo and a half\nthree\nfour\nfive\n")
}

func TestMove_TakesTheObjectToThePosition(t *testing.T) {
	t.Skip(pending)
	root := module(t, args{"a.txt": poem, "b.txt": "zero\n"})
	cs := connect(t, root, nil)
	mustCall(t, cs, "move", args{"object": args{"file": "a.txt", "lines": []int{2, 3}}, "to": args{"file": "b.txt", "at": "end"}})
	mustCall(t, cs, "move", args{"object": args{"file": "a.txt"}, "to": args{"file": "sub/c.txt"}})
	want(t, root, "b.txt", "zero\ntwo\nthree\n")
	want(t, root, "sub/c.txt", "one\nfour\n")
	gone(t, root, "a.txt")
}

func TestCopy_RepeatsTheObjectAtThePosition(t *testing.T) {
	t.Skip(pending)
	root := module(t, args{"a.txt": poem})
	mustCall(t, connect(t, root, nil), "copy", args{"object": args{"file": "a.txt", "match": "one\n"}, "to": args{"file": "a.txt", "at": "end"}})
	want(t, root, "a.txt", poem+"one\n")
}

func TestSubstitute_ReplacesEachMatchInTheFiles(t *testing.T) {
	t.Skip(pending)
	root := module(t, args{"a.txt": "id1 id22\n", "b.txt": "id3\n"})
	mustCall(t, connect(t, root, nil), "substitute", args{"object": args{"file": "*.txt"}, "pattern": `id(\d+)`, "replacement": "n$1"})
	want(t, root, "a.txt", "n1 n22\n")
	want(t, root, "b.txt", "n3\n")
}
