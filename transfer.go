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

func addCopy(s *mcp.Server, r *runner) {
	tool := &mcp.Tool{
		Name:        "copy",
		Description: "Insert a copy of an object at a place of an existing file, on lines of its own, or create a file from it.",
	}
	mcp.AddTool(s, tool, handler(r, tool.Name, func(a transferArgs, open *contents) ([]Change, error) {
		return a.resolve(open, false)
	}))
}

func addMove(s *mcp.Server, r *runner) {
	tool := &mcp.Tool{
		Name:        "move",
		Description: "Take an object out of its file and insert it at a place of an existing file, on lines of its own, or create a file from it. A file object with a file's path alone renames the file.",
	}
	mcp.AddTool(s, tool, handler(r, tool.Name, func(a transferArgs, open *contents) ([]Change, error) {
		return a.resolve(open, true)
	}))
}

// resolve returns the changes that put a copy of the object at the
// destination and, for a move, take the object out of its source. The
// destination's change comes first, so a failed second write loses no text.
func (a transferArgs) resolve(open *contents, move bool) ([]Change, error) {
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
	span := spans[0]
	taken := io.NewSectionReader(source.Old, span.Start, span.End-span.Start)
	source.Edits, source.Removed = []Edit{{Start: span.Start, End: span.End}}, a.Object.IsFile()
	target := Change{Path: a.To.File, Old: source.Old}
	// Two spellings of one path must not become two changes of one file.
	same := path.Clean(a.To.File) == path.Clean(a.Object.File)
	if !same {
		if target.Old, err = open.old(a.To.File); err != nil {
			return nil, err
		}
	}
	switch {
	case a.To.IsFile() && target.Old != nil:
		return nil, fmt.Errorf("%s: the file exists; name a place in it with before, after or at", a.To.File)
	case a.To.IsFile():
		target.Edits = []Edit{{Source: taken}}
		return transferred(target, source, move && !same), nil
	case target.Old == nil:
		return nil, fmt.Errorf("%s: no such file", a.To.File)
	}
	at, err := a.To.Offset(target.oldContent())
	if err != nil {
		return nil, err
	}
	inOneFile := move && same
	switch {
	case inOneFile && a.Object.IsFile():
		return nil, fmt.Errorf("%s: a file cannot move into itself", a.To.File)
	case inOneFile && at > span.Start && at < span.End:
		return nil, fmt.Errorf("%s: the destination lies inside the object", a.To.File)
	}
	// After a move, the text before the object stands before a place at its end.
	after := at
	if inOneFile && at == span.End {
		after = span.Start
	}
	if target.Edits, err = onLines(target.oldContent(), at, after, taken); err != nil {
		return nil, err
	}
	if inOneFile && at <= span.Start {
		target.Edits = append(target.Edits, source.Edits...)
	} else if inOneFile {
		target.Edits = append(source.Edits, target.Edits...)
	}
	return transferred(target, source, move && !same), nil
}

// transferred returns the destination's change, followed by the source's
// change when the object leaves another file.
func transferred(target, source Change, leaves bool) []Change {
	if leaves {
		return []Change{target, source}
	}
	return []Change{target}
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
