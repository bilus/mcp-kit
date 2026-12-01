package mcpkit

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bilus/mcp-kit/internal/disk"
	"github.com/bilus/mcp-kit/internal/edit"
)

type changeArgs struct {
	Object edit.Object `json:"object" jsonschema:"what to replace: a whole file, or a match of a text in it"`
	Text   string      `json:"text" jsonschema:"the text that takes the object's place"`
}

func addChange(s *mcp.Server, r runner) {
	tool := &mcp.Tool{
		Name:        "change",
		Description: "Replace an object with text. A file object replaces the whole file, and creates a missing one.",
	}
	mcp.AddTool(s, tool, func(ctx context.Context, req *mcp.CallToolRequest, in changeArgs) (*mcp.CallToolResult, any, error) {
		op, err := r.run(ctx, tool.Name, req.Session, in.resolve)
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: op.String()}}}, nil, nil
	})
}

// resolve returns the change of the object's file.
func (a changeArgs) resolve(dir disk.Dir) ([]Change, error) {
	path := a.Object.File
	old, exists, err := dir.Read(path)
	if err != nil {
		return nil, err
	}
	// Only a file object can stand for a file that is not there.
	if !exists && !a.Object.IsFile() {
		return nil, fmt.Errorf("%s: no such file", path)
	}
	replaced, err := a.Object.Replace(old, a.Text)
	if err != nil {
		return nil, err
	}
	return []Change{{Path: path, Old: old, New: replaced}}, nil
}
