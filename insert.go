package mcpkit

import (
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bilus/mcp-kit/internal/edit"
)

type insertArgs struct {
	At   edit.Position `json:"at" jsonschema:"where to insert: before or after a line, or at the file's start or end"`
	Text string        `json:"text" jsonschema:"the lines to insert; a missing line end is added"`
}

func addInsert(s *mcp.Server, r *runner) {
	tool := &mcp.Tool{
		Name:        "insert",
		Description: "Insert whole lines at a position of an existing file, without replacing anything.",
	}
	mcp.AddTool(s, tool, handler(r, tool.Name, insertArgs.resolve))
}

// resolve returns the change that adds the text at the position.
func (a insertArgs) resolve(open *contents) ([]Change, error) {
	if a.Text == "" {
		return nil, errors.New("insert needs a text")
	}
	old, err := open.old(a.At.File)
	if err != nil {
		return nil, err
	}
	if old == nil {
		return nil, fmt.Errorf("%s: no such file", a.At.File)
	}
	c := Change{Path: a.At.File, Old: old}
	at, text, err := a.At.Insert(c.oldContent(), a.Text)
	if err != nil {
		return nil, err
	}
	c.Edits = []Edit{{Start: at, End: at, Text: text}}
	return []Change{c}, nil
}
