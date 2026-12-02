package mcpkit

import (
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bilus/mcp-kit/internal/edit"
)

type deleteArgs struct {
	Object edit.Object `json:"object" jsonschema:"what to remove: a whole file, a match of a text, or whole lines"`
}

func addDelete(s *mcp.Server, r runner) {
	tool := &mcp.Tool{
		Name:        "delete",
		Description: "Remove an object. A file object removes the file itself; from with to, and lines, remove whole lines.",
	}
	mcp.AddTool(s, tool, handler(r, tool.Name, deleteArgs.resolve))
}

// resolve returns the change that removes the object from its file.
func (a deleteArgs) resolve(open *contents) ([]Change, error) {
	old, err := open.old(a.Object.File)
	if err != nil {
		return nil, err
	}
	if old == nil {
		return nil, fmt.Errorf("%s: no such file", a.Object.File)
	}
	c := Change{Path: a.Object.File, Old: old, Removed: a.Object.IsFile()}
	spans, err := a.Object.Spans(c.oldContent())
	if err != nil {
		return nil, err
	}
	for _, s := range spans {
		c.Edits = append(c.Edits, Edit{Start: s.Start, End: s.End})
	}
	return []Change{c}, nil
}
