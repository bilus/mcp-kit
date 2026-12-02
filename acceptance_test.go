package mcpkit_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	mcpkit "github.com/bilus/mcp-kit"
)

// pending marks an acceptance test whose milestone has not landed.
const pending = "pending: see docs/plans/2026-12-01-file-actions.md"

const poem = "one\ntwo\nthree\nfour\n"

func TestChange_ReplacesTheObject(t *testing.T) {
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

func TestObject_WithAnotherCountOfMatchesIsRefused(t *testing.T) {
	root := module(t, args{"a.txt": "x x\n"})
	if text, failed := call(t, connect(t, root, nil), "change", args{"object": args{"file": "a.txt", "match": "x"}, "text": "y"}); !failed || !strings.Contains(text, "2 matches") {
		t.Errorf("got %q, failed %v; want an error that names 2 matches", text, failed)
	}
	want(t, root, "a.txt", "x x\n")
}

func TestBatch_AppliesAllActionsOrNone(t *testing.T) {
	t.Skip(pending)
	root := module(t, args{"a.txt": poem, "b.txt": poem})
	first := args{"action": "delete", "object": args{"file": "a.txt", "match": "one\n"}}
	if _, failed := call(t, connect(t, root, nil), "batch", args{"actions": []args{first, {"action": "delete", "object": args{"file": "b.txt", "match": "missing"}}}}); !failed {
		t.Error("the batch with a missing match succeeded")
	}
	want(t, root, "a.txt", poem)
	mustCall(t, connect(t, root, nil), "batch", args{"actions": []args{first, {"action": "delete", "object": args{"file": "b.txt", "match": "four\n"}}}})
	want(t, root, "a.txt", "two\nthree\nfour\n")
	want(t, root, "b.txt", "one\ntwo\nthree\n")
}

func TestHook_SeesTheChangesBeforeAnyWrite(t *testing.T) {
	root := module(t, args{"a.txt": poem})
	h := &spy{before: func(op mcpkit.Operation) error {
		if len(op.Changes) != 1 || read(t, op.Changes[0].Old) != poem || read(t, op.Changes[0].New()) != "one\n" || op.Action != "change" {
			t.Errorf("the hook got %+v", op)
		}
		want(t, root, "a.txt", poem)
		return nil
	}}
	mustCall(t, connect(t, root, nil, h), "change", args{"object": args{"file": "a.txt"}, "text": "one\n"})
	if h.befores != 1 {
		t.Errorf("Before ran %d times, want 1", h.befores)
	}
}

func TestHook_RefusalLeavesFilesUnchanged(t *testing.T) {
	root := module(t, args{"a.txt": poem})
	h := &spy{before: func(mcpkit.Operation) error { return errors.New("a.txt is read-only") }}
	if text, failed := call(t, connect(t, root, nil, h), "change", args{"object": args{"file": "a.txt"}, "text": ""}); !failed || !strings.Contains(text, "a.txt is read-only") {
		t.Errorf("got %q, failed %v; want the hook's reason", text, failed)
	}
	want(t, root, "a.txt", poem)
}

func TestHook_LearnsTheOutcome(t *testing.T) {
	root := module(t, args{"a.txt": poem})
	h := &spy{}
	cs := connect(t, root, nil, h)
	mustCall(t, cs, "change", args{"object": args{"file": "a.txt", "match": "one"}, "text": "1"})
	call(t, cs, "change", args{"object": args{"file": "a.txt", "match": "missing"}, "text": "1"})
	if len(h.outcomes) != 2 || h.outcomes[0] != nil || h.outcomes[1] == nil {
		t.Errorf("the hook got the outcomes %v, want nil and an error", h.outcomes)
	}
}

func TestApprove_AppliesOnlyAfterTheUsersYes(t *testing.T) {
	for answer, content := range map[string]string{"accept": "one\n", "decline": poem} {
		root := module(t, args{"a.txt": poem})
		asked := ""
		ask := func(_ context.Context, r *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			asked = r.Params.Message
			return &mcp.ElicitResult{Action: answer}, nil
		}
		call(t, connect(t, root, ask, mcpkit.Approve()), "change", args{"object": args{"file": "a.txt"}, "text": "one\n"})
		want(t, root, "a.txt", content)
		if !strings.Contains(asked, "a.txt") {
			t.Errorf("%s: the question %q does not name a.txt", answer, asked)
		}
	}
}

func TestRecord_AppendsOneEntryPerAppliedOperation(t *testing.T) {
	root := module(t, args{"a.txt": poem})
	var journal bytes.Buffer
	cs := connect(t, root, nil, mcpkit.Record(&journal))
	mustCall(t, cs, "change", args{"object": args{"file": "a.txt", "match": "one"}, "text": "1"})
	mustCall(t, cs, "change", args{"object": args{"file": "a.txt", "match": "two"}, "text": "zero"})
	lines := strings.Split(strings.TrimSpace(journal.String()), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `"action":"change"`) || !strings.Contains(lines[1], "zero") {
		t.Errorf("the journal holds\n%s", journal.String())
	}
}

func TestLog_WritesOneLinePerOperation(t *testing.T) {
	root := module(t, args{"a.txt": poem})
	var out bytes.Buffer
	cs := connect(t, root, nil, mcpkit.Log(slog.New(slog.NewTextHandler(&out, nil))))
	mustCall(t, cs, "change", args{"object": args{"file": "a.txt", "match": "one"}, "text": "1"})
	if got := out.String(); strings.Count(got, "\n") != 1 || !strings.Contains(got, "action=change") || !strings.Contains(got, "a.txt") {
		t.Errorf("the log holds\n%s", got)
	}
}

func TestChange_OfALargeFileAllocatesLittle(t *testing.T) {
	t.Skip(pending)
	const size, limit = 64 << 20, 1 << 20
	root := t.TempDir()
	path := filepath.Join(root, "big.txt")
	chunk := bytes.Repeat([]byte("0123456789abcde\n"), 1<<16)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	for written := 0; written < size; written += len(chunk) {
		if _, err := f.Write(chunk); err != nil {
			t.Fatal(err)
		}
	}
	// The match crosses the border between two chunks of the file.
	if _, err := f.WriteAt([]byte("needle"), size/2-3); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	cs := connect(t, root, nil)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	mustCall(t, cs, "change", args{"object": args{"file": "big.txt", "match": "needle"}, "text": "pin"})
	runtime.ReadMemStats(&after)
	if got := after.TotalAlloc - before.TotalAlloc; got > limit {
		t.Errorf("the change allocated %d bytes, want at most %d", got, limit)
	}
	changed, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer changed.Close()
	at := make([]byte, 5)
	info, _ := changed.Stat()
	if _, err := changed.ReadAt(at, size/2-4); err != nil || string(at) != "cpin3" || info.Size() != size-3 {
		t.Errorf("the file holds %q at the match and has %d bytes (error %v)", at, info.Size(), err)
	}
}
