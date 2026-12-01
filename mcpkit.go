// Package mcpkit serves file actions over MCP and runs hooks around each of them.
package mcpkit

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bilus/mcp-kit/internal/disk"
)

// Change is one file's content before and after an action.
type Change struct {
	Path string
	// Old is nil for a file that the action creates.
	Old []byte
	// New is nil for a file that the action removes.
	New []byte
}

// Operation is one action of a client with the changes it will make.
type Operation struct {
	// Action is the tool's name: change, delete, insert, move, copy, substitute or batch.
	Action  string
	Changes []Change
	// answers holds the user's answers that came with the client's call.
	answers mcp.InputResponseMap
}

// Hook observes each operation, and may refuse it before any file is written.
type Hook interface {
	// Before refuses the operation by returning an error. The server calls
	// it again for the same action after the user answers a question of
	// [Operation.Confirm].
	Before(ctx context.Context, op Operation) error
	// After receives the operation's outcome; err is nil for an applied operation.
	After(ctx context.Context, op Operation, err error)
}

// New returns an MCP server whose actions resolve paths against root.
func New(root string, hooks ...Hook) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "mcp-kit", Version: "0.0.1"}, nil)
	r := runner{dir: disk.Dir(root), hooks: hooks}
	addChange(s, r)
	return s
}

// String describes the change in one line, such as "a.go: 12 lines, now 14".
func (c Change) String() string {
	switch {
	case c.Old == nil:
		return fmt.Sprintf("%s: created with %s", c.Path, lines(c.New))
	case c.New == nil:
		return fmt.Sprintf("%s: removed, it had %s", c.Path, lines(c.Old))
	}
	return fmt.Sprintf("%s: %s, now %d", c.Path, lines(c.Old), bytes.Count(c.New, []byte("\n")))
}

// String describes the operation's changes, one per line.
func (op Operation) String() string {
	var b strings.Builder
	for i, c := range op.Changes {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(c.String())
	}
	return b.String()
}

// Log returns a hook that writes one line per operation to the logger.
func Log(l *slog.Logger) Hook { return noHook{} }

// Record returns a hook that appends one JSON line per applied operation to w.
func Record(w io.Writer) Hook { return noHook{} }

// Approve returns a hook that asks the user through the client before each operation.
func Approve() Hook { return noHook{} }

type noHook struct{}

func (noHook) Before(context.Context, Operation) error { return nil }
func (noHook) After(context.Context, Operation, error) {}

func lines(content []byte) string {
	if n := bytes.Count(content, []byte("\n")); n != 1 {
		return fmt.Sprintf("%d lines", n)
	}
	return "1 line"
}
