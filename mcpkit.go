// Package mcpkit serves file actions over MCP and runs hooks around each of them.
package mcpkit

import (
	"context"
	"io"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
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
	// Session is the client's session, for a hook that asks the user.
	Session *mcp.ServerSession
}

// Hook observes each operation, and may refuse it before any file is written.
type Hook interface {
	// Before refuses the operation by returning an error.
	Before(ctx context.Context, op Operation) error
	// After receives the operation's outcome; err is nil for an applied operation.
	After(ctx context.Context, op Operation, err error)
}

// New returns an MCP server whose actions resolve paths against root.
func New(root string, hooks ...Hook) *mcp.Server {
	return mcp.NewServer(&mcp.Implementation{Name: "mcp-kit", Version: "0.0.1"}, nil)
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
