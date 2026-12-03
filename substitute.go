package mcpkit

import (
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bilus/mcp-kit/internal/edit"
)

type substituteArgs struct {
	Object      edit.Object `json:"object" jsonschema:"the files to change: a file's path, or a glob such as *.go or cmd/*/main.go, where * stays inside one directory"`
	Pattern     string      `json:"pattern" jsonschema:"regular expression in Go's syntax; it matches inside one line and never a line end"`
	Replacement string      `json:"replacement" jsonschema:"the text for each match; $1 or ${1} stands for the first group, and $$ for a dollar sign"`
	Expect      *int        `json:"expect,omitempty" jsonschema:"total number of matches in all files; any number above zero when omitted"`
}

func addSubstitute(s *mcp.Server, r *runner) {
	tool := &mcp.Tool{
		Name:        "substitute",
		Description: "Replace each match of a regular expression in one file, or in every file that a glob matches.",
	}
	mcp.AddTool(s, tool, handler(r, tool.Name, substituteArgs.resolve))
}

// resolve returns one change for each file that holds a match.
func (a substituteArgs) resolve(open *contents) ([]Change, error) {
	if !a.Object.IsFile() || a.Object.Expect != nil {
		return nil, errors.New("substitute takes a file object, with pattern and expect beside it")
	}
	// An empty pattern would match between all characters of every line.
	if a.Pattern == "" {
		return nil, errors.New("substitute needs a pattern")
	}
	paths, err := open.glob(a.Object.File)
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("%s: no file matches", a.Object.File)
	}
	var changes []Change
	total := 0
	for _, path := range paths {
		c := Change{Path: path}
		if c.Old, err = open.old(path); err != nil {
			return nil, err
		}
		found, err := edit.Substitute(c.oldContent(), a.Pattern, a.Replacement)
		if err != nil {
			return nil, err
		}
		if len(found) == 0 {
			// A glob can match more files than a process may hold open.
			open.release(path)
			continue
		}
		for _, f := range found {
			c.Edits = append(c.Edits, Edit{Start: f.Start, End: f.End, Text: f.Text})
		}
		changes = append(changes, c)
		total += len(found)
	}
	switch {
	case total == 0:
		return nil, fmt.Errorf("%s: no match of the pattern %q", a.Object.File, a.Pattern)
	case a.Expect != nil && total != *a.Expect:
		return nil, fmt.Errorf("%s: %d matches of the pattern %q, want %d", a.Object.File, total, a.Pattern, *a.Expect)
	}
	return changes, nil
}
