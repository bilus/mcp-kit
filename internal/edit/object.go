// Package edit finds the spans of a content that objects select.
package edit

import (
	"bytes"
	"errors"
	"fmt"
	"io"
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
	Start, End int64
}

// IsFile reports whether the object selects its whole file.
func (o Object) IsFile() bool {
	return o.Match == ""
}

// Spans returns the places that the object selects in content, in order.
//
// It returns an error when a match object finds another number of matches
// than it expects.
func (o Object) Spans(content *io.SectionReader) ([]Span, error) {
	if o.File == "" {
		return nil, errors.New("an object needs a file")
	}
	if o.IsFile() {
		if o.Expect != nil {
			return nil, fmt.Errorf("%s: expect needs a match", o.File)
		}
		return []Span{{Start: 0, End: content.Size()}}, nil
	}
	want := 1
	if o.Expect != nil {
		want = *o.Expect
	}
	return counted(o.File, content, o.Match, want)
}

// counted returns the matches of text, and an error for another number of
// them than want.
func counted(file string, content *io.SectionReader, text string, want int) ([]Span, error) {
	// A reader of its own leaves the caller's place in content alone.
	spans, err := matches(io.NewSectionReader(content, 0, content.Size()), []byte(text), 0)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if len(spans) != want {
		return nil, fmt.Errorf("%s: %s of %q, want %d", file, count(len(spans), "match", "matches"), text, want)
	}
	return spans, nil
}

// chunk is the number of bytes that matches reads at once.
const chunk = 64 << 10

// matches returns the occurrences of text that do not overlap, and stops
// after limit of them when limit is above zero.
func matches(content io.Reader, text []byte, limit int) ([]Span, error) {
	var spans []Span
	buf := make([]byte, 0, chunk+len(text))
	// base is the offset of buf's first byte in the content.
	for base := int64(0); ; {
		n, err := io.ReadFull(content, buf[len(buf):len(buf)+chunk])
		buf = buf[:len(buf)+n]
		at := 0
		for i := bytes.Index(buf, text); i >= 0; i = bytes.Index(buf[at:], text) {
			spans = append(spans, Span{Start: base + int64(at+i), End: base + int64(at+i+len(text))})
			at += i + len(text)
			if len(spans) == limit {
				return spans, nil
			}
		}
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			return spans, nil
		}
		if err != nil {
			return nil, err
		}
		// A match can begin in the last bytes and end in the next chunk.
		keep := max(at, len(buf)-len(text)+1)
		base += int64(keep)
		buf = buf[:copy(buf, buf[keep:])]
	}
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
