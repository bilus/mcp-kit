// Package edit computes new file contents from objects, without touching a file.
package edit

import (
	"bytes"
	"errors"
	"fmt"
)

// Object selects text in one file: the whole file, or each match of a text.
type Object struct {
	File string `json:"file" jsonschema:"path of the file, relative to the server's root"`
	// Match is empty for a file object.
	Match string `json:"match,omitempty" jsonschema:"exact text to select; omit to select the whole file"`
	// Expect is nil for the default of one match.
	Expect *int `json:"expect,omitempty" jsonschema:"number of matches that the file must hold, 1 when omitted"`
}

// Span is a half-open range of bytes in a content.
type Span struct {
	Start, End int
}

// IsFile reports whether the object selects its whole file.
func (o Object) IsFile() bool {
	return o.Match == ""
}

// Spans returns the places that the object selects in content, in order.
//
// It returns an error when a match object finds another number of matches
// than it expects.
func (o Object) Spans(content []byte) ([]Span, error) {
	if o.File == "" {
		return nil, errors.New("an object needs a file")
	}
	if o.IsFile() {
		if o.Expect != nil {
			return nil, fmt.Errorf("%s: expect needs a match", o.File)
		}
		return []Span{{Start: 0, End: len(content)}}, nil
	}
	want := 1
	if o.Expect != nil {
		want = *o.Expect
	}
	spans := matches(content, []byte(o.Match))
	if len(spans) != want {
		return nil, fmt.Errorf("%s: %s of %q, want %d", o.File, count(len(spans), "match", "matches"), o.Match, want)
	}
	return spans, nil
}

// matches returns the occurrences of text that do not overlap.
func matches(content, text []byte) []Span {
	var spans []Span
	for at := 0; ; {
		i := bytes.Index(content[at:], text)
		if i < 0 {
			return spans
		}
		spans = append(spans, Span{Start: at + i, End: at + i + len(text)})
		at += i + len(text)
	}
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
