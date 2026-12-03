package mcpkit_test

import (
	"context"
	"io"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	mcpkit "github.com/bilus/mcp-kit"
)

func TestChange_String(t *testing.T) {
	cases := []struct {
		change mcpkit.Change
		want   string
	}{
		{change: mcpkit.Change{Path: "a", Old: section("one\ntwo\n"), Edits: []mcpkit.Edit{{Start: 4, End: 8}}}, want: "a: 2 lines, now 1"},
		{change: mcpkit.Change{Path: "a", Old: section("done"), Edits: []mcpkit.Edit{{End: 4, Text: "approved"}}}, want: "a: 1 line, now 1"},
		{change: mcpkit.Change{Path: "a", Old: section(""), Edits: []mcpkit.Edit{{Text: "x\ny"}}}, want: "a: 0 lines, now 2"},
		{change: mcpkit.Change{Path: "a", Edits: []mcpkit.Edit{{Text: "x\n"}}}, want: "a: created with 1 line"},
		{change: mcpkit.Change{Path: "a", Old: section("x\ny\n"), Removed: true}, want: "a: removed, it had 2 lines"},
		{change: mcpkit.Change{Path: "a", Old: section("x"), Edits: []mcpkit.Edit{{Start: 1, End: 2}}}, want: "a: the edit of bytes 1 to 2 overlaps another or lies outside the content"},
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

func TestChange_New(t *testing.T) {
	cases := []struct {
		name   string
		change mcpkit.Change
		want   string
	}{
		{name: "two edits", change: mcpkit.Change{Old: section("one two one"), Edits: []mcpkit.Edit{{End: 3, Text: "1"}, {Start: 8, End: 11, Text: "1"}}}, want: "1 two 1"},
		{name: "an insert without a removed span", change: mcpkit.Change{Old: section("ab"), Edits: []mcpkit.Edit{{Start: 1, End: 1, Text: "-"}}}, want: "a-b"},
		{name: "no edit", change: mcpkit.Change{Old: section("ab")}, want: "ab"},
		{name: "a created file", change: mcpkit.Change{Edits: []mcpkit.Edit{{Text: "x"}}}, want: "x"},
		{name: "a text and a source", change: mcpkit.Change{Old: section("ab"), Edits: []mcpkit.Edit{{Start: 1, End: 1, Text: "-", Source: section("xy")}, {Start: 2, End: 2, Source: section("z")}}}, want: "a-xybz"},
		{name: "a removed file", change: mcpkit.Change{Old: section("ab"), Removed: true}, want: ""},
	}
	for _, c := range cases {
		if got := read(t, c.change.New()); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	overlap := mcpkit.Change{Old: section("abc"), Edits: []mcpkit.Edit{{End: 2}, {Start: 1, End: 3}}}
	if _, err := io.ReadAll(overlap.New()); err == nil {
		t.Error("edits that overlap gave a content")
	}
}

func TestChange_AnswersWithTheLineCounts(t *testing.T) {
	root := module(t, args{"a.txt": poem})
	text, failed := call(t, connect(t, root, nil), "change", args{"object": args{"file": "a.txt", "match": "two\n"}, "text": ""})
	if failed || text != "a.txt: 4 lines, now 3" {
		t.Errorf("got %q, failed %v", text, failed)
	}
}

func TestChange_New_OfAContentShorterThanItsSize(t *testing.T) {
	// The file lost bytes after the action resolved its edits.
	short := io.NewSectionReader(strings.NewReader("ab"), 0, 4)
	c := mcpkit.Change{Path: "a", Old: short, Edits: []mcpkit.Edit{{Start: 0, End: 1, Text: "X"}}}
	if got, err := io.ReadAll(c.New()); err != io.ErrUnexpectedEOF {
		t.Errorf("got %q (error %v), want the error %v", got, err, io.ErrUnexpectedEOF)
	}
}

func TestChange_ConcurrentCallsKeepBothEdits(t *testing.T) {
	root := module(t, args{"a.txt": "one two\n"})
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	// The first operation waits in its hook after it has resolved its edit.
	h := &spy{before: func(mcpkit.Operation) error {
		once.Do(func() {
			close(entered)
			<-release
		})
		return nil
	}}
	cs := connect(t, root, nil, h)
	var calls sync.WaitGroup
	edit := func(old, text string) {
		defer calls.Done()
		if got, failed := call(t, cs, "change", args{"object": args{"file": "a.txt", "match": old}, "text": text}); failed {
			t.Errorf("the change of %s failed: %s", old, got)
		}
	}
	calls.Add(2)
	go edit("one", "ONE")
	<-entered
	go edit("two", "TWO")
	// Without a lock the second call ends within this time.
	time.Sleep(100 * time.Millisecond)
	close(release)
	calls.Wait()
	want(t, root, "a.txt", "ONE TWO\n")
}

func TestChange_OfAClientThatGaveUpWhileItWaited(t *testing.T) {
	root := module(t, args{"a.txt": "one two\n"})
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	h := &spy{before: func(mcpkit.Operation) error {
		once.Do(func() {
			close(entered)
			<-release
		})
		return nil
	}}
	s := mcpkit.New(root, h)
	calls := atomic.Int32{}
	// The second call reaches its tool after the server has read that the
	// client gave up, which the client cannot observe.
	s.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method == "tools/call" && calls.Add(1) == 2 {
				<-ctx.Done()
			}
			return next(ctx, method, req)
		}
	})
	cs := connectTo(t, s, nil)
	done := make(chan struct{})
	go func() {
		defer close(done)
		mustCall(t, cs, "change", args{"object": args{"file": "a.txt", "match": "one"}, "text": "ONE"})
	}()
	<-entered
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	a := args{"object": args{"file": "a.txt", "match": "two"}, "text": "TWO"}
	if _, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "change", Arguments: a}); err == nil {
		t.Error("the call that waited past its deadline succeeded")
	}
	close(release)
	<-done
	// The server ends the abandoned call before the next one begins.
	mustCall(t, cs, "insert", args{"at": args{"file": "a.txt", "at": "end"}, "text": "end"})
	want(t, root, "a.txt", "ONE two\nend\n")
}
