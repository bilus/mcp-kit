package edit

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// Position is a place between two lines of one file, or at one of its ends.
type Position struct {
	File string `json:"file" jsonschema:"path of the file, relative to the server's root"`
	// Before, After and At are empty but for the one that names the place.
	Before string `json:"before,omitempty" jsonschema:"the place before the one line that contains this text"`
	After  string `json:"after,omitempty" jsonschema:"the place after the one line that contains this text"`
	At     string `json:"at,omitempty" jsonschema:"start or end, for the file's first or last place"`
}

// Insert returns the position's offset in content, and text with the line
// ends that keep it on lines of its own.
func (p Position) Insert(content *io.SectionReader, text string) (int64, string, error) {
	at, err := p.Offset(content)
	if err != nil {
		return 0, "", err
	}
	// Only the content's end can follow a line without a line end.
	if at > 0 {
		last := make([]byte, 1)
		if _, err := content.ReadAt(last, at-1); err != nil {
			return 0, "", fmt.Errorf("%s: %w", p.File, err)
		}
		if last[0] != '\n' {
			text = "\n" + text
		}
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return at, text, nil
}

// IsFile reports whether the position names a file alone, without a place.
func (p Position) IsFile() bool {
	return p.Before == "" && p.After == "" && p.At == ""
}

// Offset returns the offset of the position's place in content.
func (p Position) Offset(content *io.SectionReader) (int64, error) {
	if p.File == "" {
		return 0, errors.New("a position needs a file")
	}
	var at int64
	var err error
	switch {
	case p.Before != "" && p.After == "" && p.At == "":
		var spans []Span
		if spans, err = counted(p.File, content, p.Before, 1); err != nil {
			return 0, err
		}
		at, err = lineStart(content, spans[0].Start)
	case p.After != "" && p.Before == "" && p.At == "":
		var spans []Span
		if spans, err = counted(p.File, content, p.After, 1); err != nil {
			return 0, err
		}
		// The match's last byte may be the line end itself.
		at, err = lineEnd(content, spans[0].End-1)
	case p.At == "start" && p.Before == "" && p.After == "":
		at = 0
	case p.At == "end" && p.Before == "" && p.After == "":
		at = content.Size()
	default:
		return 0, fmt.Errorf(`%s: a position takes one of before, after and at, and at is "start" or "end"`, p.File)
	}
	if err != nil {
		return 0, fmt.Errorf("%s: %w", p.File, err)
	}
	return at, nil
}
