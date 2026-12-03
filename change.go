package mcpkit

import (
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bilus/mcp-kit/internal/edit"
)

type changeArgs struct {
	Object edit.Object `json:"object" jsonschema:"what to replace: a whole file, a match of a text, or whole lines"`
	Text   string      `json:"text" jsonschema:"the text that takes the object's place"`
}

func addChange(s *mcp.Server, r *runner) {
	tool := &mcp.Tool{
		Name:        "change",
		Description: "Replace an object with text. A file object replaces the whole file, and creates a missing one.",
	}
	mcp.AddTool(s, tool, handler(r, tool.Name, changeArgs.resolve))
}

// resolve returns the change of the object's file.
func (a changeArgs) resolve(open *contents) ([]Change, error) {
	old, err := open.old(a.Object.File)
	if err != nil {
		return nil, err
	}
	// Only a file object can stand for a file that is not there.
	if old == nil && !a.Object.IsFile() {
		return nil, fmt.Errorf("%s: no such file", a.Object.File)
	}
	c := Change{Path: a.Object.File, Old: old}
	spans, err := a.Object.Spans(c.oldContent())
	if err != nil {
		return nil, err
	}
	for _, s := range spans {
		c.Edits = append(c.Edits, Edit{Start: s.Start, End: s.End, Text: a.Text})
	}
	return []Change{c}, nil
}
