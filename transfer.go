package mcpkit

import (
	"errors"
	"fmt"
	"io"
	"path"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bilus/mcp-kit/internal/edit"
)

type transferArgs struct {
	Object edit.Object   `json:"object" jsonschema:"what to take: a whole file, one match of a text, or the whole lines of a range"`
	To     edit.Position `json:"to" jsonschema:"where to put it: a place in an existing file, or a file's path alone to create that file"`
}

func addCopy(s *mcp.Server, r runner) {
	tool := &mcp.Tool{
		Name:        "copy",
		Description: "Insert a copy of an object at a place of an existing file, on lines of its own, or create a file from it.",
	}
	mcp.AddTool(s, tool, handler(r, tool.Name, transferArgs.resolve))
}

// resolve returns the change that puts a copy of the object at the destination.
func (a transferArgs) resolve(open *contents) ([]Change, error) {
	if a.To.File == "" {
		return nil, errors.New("a destination needs a file")
	}
	source := Change{Path: a.Object.File}
	var err error
	if source.Old, err = open.old(a.Object.File); err != nil {
		return nil, err
	}
	if source.Old == nil {
		return nil, fmt.Errorf("%s: no such file", a.Object.File)
	}
	spans, err := a.Object.Spans(source.oldContent())
	if err != nil {
		return nil, err
	}
	if len(spans) != 1 {
		return nil, fmt.Errorf("%s: %d matches cannot go to one destination", a.Object.File, len(spans))
	}
	taken := io.NewSectionReader(source.Old, spans[0].Start, spans[0].End-spans[0].Start)
	target := Change{Path: a.To.File, Old: source.Old}
	// Two spellings of one path must not become two changes of one file.
	if path.Clean(a.To.File) != path.Clean(a.Object.File) {
		if target.Old, err = open.old(a.To.File); err != nil {
			return nil, err
		}
	}
	switch {
	case a.To.IsFile() && target.Old != nil:
		return nil, fmt.Errorf("%s: the file exists; name a place in it with before, after or at", a.To.File)
	case a.To.IsFile():
		target.Edits = []Edit{{Source: taken}}
		return []Change{target}, nil
	case target.Old == nil:
		return nil, fmt.Errorf("%s: no such file", a.To.File)
	}
	at, err := a.To.Offset(target.oldContent())
	if err != nil {
		return nil, err
	}
	if target.Edits, err = onLines(target.oldContent(), at, at, taken); err != nil {
		return nil, err
	}
	return []Change{target}, nil
}

// onLines returns the edits that insert the taken content at the offset at,
// on lines of its own. The byte before the offset after is the last one
// that will stand before the content.
func onLines(content *io.SectionReader, at, after int64, taken *io.SectionReader) ([]Edit, error) {
	if taken.Size() == 0 {
		return nil, nil
	}
	edits := []Edit{{Start: at, End: at, Source: taken}}
	last := make([]byte, 1)
	if after > 0 {
		if _, err := content.ReadAt(last, after-1); err != nil {
			return nil, err
		}
		if last[0] != '\n' {
			edits[0].Text = "\n"
		}
	}
	if _, err := taken.ReadAt(last, taken.Size()-1); err != nil {
		return nil, err
	}
	if last[0] != '\n' {
		edits = append(edits, Edit{Start: at, End: at, Text: "\n"})
	}
	return edits, nil
}
