package mcpkit_test

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	mcpkit "github.com/bilus/mcp-kit"
)

type args = map[string]any

type elicit = func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error)

// spy is a hook that counts its calls and keeps each outcome.
type spy struct {
	before   func(mcpkit.Operation) error
	after    func(error)
	befores  int
	outcomes []error
}

func (s *spy) Before(_ context.Context, op mcpkit.Operation) error {
	s.befores++
	if s.before == nil {
		return nil
	}
	return s.before(op)
}

func (s *spy) After(_ context.Context, _ mcpkit.Operation, err error) {
	s.outcomes = append(s.outcomes, err)
	if s.after != nil {
		s.after(err)
	}
}

// module writes the files into a new directory and returns it.
func module(t *testing.T, files args) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content.(string)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// connect starts a server on root and returns a client's session with it.
func connect(t *testing.T, root string, ask elicit, hooks ...mcpkit.Hook) *mcp.ClientSession {
	t.Helper()
	return connectTo(t, mcpkit.New(root, hooks...), ask)
}

// connectTo returns a client's session with the server.
func connectTo(t *testing.T, s *mcp.Server, ask elicit) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := s.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, &mcp.ClientOptions{ElicitationHandler: ask})
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

// call returns the tool's text and whether the call failed.
func call(t *testing.T, cs *mcp.ClientSession, tool string, a args) (string, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: a})
	if err != nil {
		return err.Error(), true
	}
	text := ""
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			text += tc.Text
		}
	}
	return text, res.IsError
}

func mustCall(t *testing.T, cs *mcp.ClientSession, tool string, a args) {
	t.Helper()
	if text, failed := call(t, cs, tool, a); failed {
		t.Fatalf("%s failed: %s", tool, text)
	}
}

func want(t *testing.T, root, name, content string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != content {
		t.Errorf("%s holds %q, want %q", name, got, content)
	}
}

func gone(t *testing.T, root, name string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(root, name)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("%s still exists: %v", name, err)
	}
}

func read(t *testing.T, content io.Reader) string {
	t.Helper()
	got, err := io.ReadAll(content)
	if err != nil {
		t.Fatal(err)
	}
	return string(got)
}

// section returns the text as a file's old content.
func section(text string) *io.SectionReader {
	return io.NewSectionReader(strings.NewReader(text), 0, int64(len(text)))
}
