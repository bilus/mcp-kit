// Package mcpkit serves file actions over MCP and runs hooks around each of them.
package mcpkit

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bilus/mcp-kit/internal/disk"
)

// Change is one file's content before an action, with the edits that the action makes.
type Change struct {
	Path string
	// Old is nil for a file that the action creates. Read it with ReadAt,
	// which leaves the place of every other reader alone.
	Old *io.SectionReader
	// Edits lists the spans of Old that the action replaces, in order and without overlap.
	Edits []Edit
	// Removed is true for a file that the action removes.
	Removed bool
}

// Edit replaces one span of a file's old content.
type Edit struct {
	// Start and End are offsets in bytes; the span ends before End.
	Start, End int64
	// Text takes the span's place, followed by Source's content.
	Text string
	// Source is nil, or a content that the action copies from, such as a
	// part of another file.
	Source *io.SectionReader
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
//
// The server runs one operation at a time, so a hook must not call the
// server's own tools.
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
	r := &runner{dir: disk.Dir(root), hooks: hooks}
	addChange(s, r)
	addDelete(s, r)
	addInsert(s, r)
	addCopy(s, r)
	addMove(s, r)
	addSubstitute(s, r)
	addBatch(s, r)
	return s
}

// New returns a reader of the content after the action, empty for a removed file.
//
// The reader fails for edits that overlap or lie outside the old content.
func (c Change) New() io.Reader {
	content, err := c.content()
	if err != nil {
		return failed{err}
	}
	return content
}

// content returns the content after the action, which a reader can read at
// any offset.
func (c Change) content() (*io.SectionReader, error) {
	pieces, err := c.pieces()
	if err != nil {
		return nil, err
	}
	return join(c.oldContent(), pieces), nil
}

// Replacement returns a reader of what takes the span's place.
func (e Edit) Replacement() io.Reader {
	if e.Source == nil {
		return strings.NewReader(e.Text)
	}
	return io.MultiReader(strings.NewReader(e.Text), io.NewSectionReader(e.Source, 0, e.Source.Size()))
}

// String describes the change in one line, such as "a.go: 12 lines, now 14".
func (c Change) String() string {
	before, err := lineCount(c.oldContent())
	if err != nil {
		return fmt.Sprintf("%s: %v", c.Path, err)
	}
	after, err := lineCount(c.New())
	switch {
	case err != nil:
		return fmt.Sprintf("%s: %v", c.Path, err)
	case c.Old == nil:
		return fmt.Sprintf("%s: created with %s", c.Path, lines(after))
	case c.Removed:
		return fmt.Sprintf("%s: removed, it had %s", c.Path, lines(before))
	}
	return fmt.Sprintf("%s: %s, now %d", c.Path, lines(before), after)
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

// oldContent returns a reader of the old content, empty for a created file.
func (c Change) oldContent() *io.SectionReader {
	if c.Old == nil {
		return io.NewSectionReader(strings.NewReader(""), 0, 0)
	}
	return io.NewSectionReader(c.Old, 0, c.Old.Size())
}

// failed is a reader of a content that does not exist.
type failed struct{ err error }

func (f failed) Read([]byte) (int, error) { return 0, f.err }

func lines(n int) string {
	if n != 1 {
		return fmt.Sprintf("%d lines", n)
	}
	return "1 line"
}

// lineCount counts a last line without a line end too.
func lineCount(content io.Reader) (int, error) {
	n, last := 0, byte('\n')
	buf := make([]byte, 32<<10)
	for {
		read, err := content.Read(buf)
		n += bytes.Count(buf[:read], []byte("\n"))
		if read > 0 {
			last = buf[read-1]
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, err
		}
	}
	if last != '\n' {
		n++
	}
	return n, nil
}
