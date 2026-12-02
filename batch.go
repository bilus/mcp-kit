package mcpkit

import (
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bilus/mcp-kit/internal/edit"
)

type batchArgs struct {
	Actions []batchEntry `json:"actions" jsonschema:"the actions in their order; each one finds the files as the actions before it leave them"`
}

// batchEntry is one action: a tool's name beside that tool's arguments.
type batchEntry struct {
	Action      string        `json:"action" jsonschema:"the tool: change, delete, insert, copy, move or substitute"`
	Object      edit.Object   `json:"object,omitempty" jsonschema:"for change, delete, copy, move and substitute"`
	Text        string        `json:"text,omitempty" jsonschema:"for change and insert"`
	At          edit.Position `json:"at,omitempty" jsonschema:"for insert"`
	To          edit.Position `json:"to,omitempty" jsonschema:"for copy and move"`
	Pattern     string        `json:"pattern,omitempty" jsonschema:"for substitute"`
	Replacement string        `json:"replacement,omitempty" jsonschema:"for substitute"`
	Expect      *int          `json:"expect,omitempty" jsonschema:"for substitute: the total number of matches"`
}

func addBatch(s *mcp.Server, r *runner) {
	tool := &mcp.Tool{
		Name:        "batch",
		Description: "Apply several actions as one operation: all of them, or none when one of them fails. Use it for changes that belong together, such as several edits of one file.",
	}
	mcp.AddTool(s, tool, handler(r, tool.Name, batchArgs.resolve))
}

// resolve returns one change for each file that the actions change, each
// with the effect of all of them.
func (a batchArgs) resolve(open *contents) ([]Change, error) {
	if len(a.Actions) == 0 {
		return nil, errors.New("batch needs actions")
	}
	for i, entry := range a.Actions {
		changes, err := entry.resolve(open)
		if err == nil {
			err = open.stage(changes)
		}
		if err != nil {
			return nil, fmt.Errorf("action %d (%s): %w", i+1, entry.Action, err)
		}
	}
	return open.changes(), nil
}

func (e batchEntry) resolve(open *contents) ([]Change, error) {
	switch e.Action {
	case "change":
		return changeArgs{Object: e.Object, Text: e.Text}.resolve(open)
	case "delete":
		return deleteArgs{Object: e.Object}.resolve(open)
	case "insert":
		return insertArgs{At: e.At, Text: e.Text}.resolve(open)
	case "copy", "move":
		return transferArgs{Object: e.Object, To: e.To}.resolve(open, e.Action == "move")
	case "substitute":
		return substituteArgs{Object: e.Object, Pattern: e.Pattern, Replacement: e.Replacement, Expect: e.Expect}.resolve(open)
	}
	return nil, errors.New("no such action; a batch takes change, delete, insert, copy, move and substitute")
}
