package mcpkit

import (
	"bytes"
	"fmt"
	"io"

	"github.com/modelcontextprotocol/go-sdk/mcp"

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
	mcp.AddTool(s, tool, handler(r, tool.Name, changeArgs.resolve))
}

// resolve returns the change of the object's file.
func (a changeArgs) resolve(open *contents) ([]Change, error) {
	path := a.Object.File
	content, err := open.old(path)
	if err != nil {
		return nil, err
	}
	// Only a file object can stand for a file that is not there.
	if content == nil && !a.Object.IsFile() {
		return nil, fmt.Errorf("%s: no such file", path)
	}
	var old []byte
	if content != nil {
		if old, err = io.ReadAll(content); err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
	}
	spans, err := a.Object.Spans(io.NewSectionReader(bytes.NewReader(old), 0, int64(len(old))))
	if err != nil {
		return nil, err
	}
	edits := make([]Edit, len(spans))
	for i, s := range spans {
		edits[i] = Edit{Start: s.Start, End: s.End, Text: a.Text}
	}
	replaced, err := a.Object.Replace(old, a.Text)
	if err != nil {
		return nil, err
	}
	return []Change{{Path: path, Old: old, New: replaced, Edits: edits}}, nil
}
