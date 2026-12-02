// Package edit finds the spans of a content that objects select.
package edit

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

// Object selects text in one file: the whole file, each match of a text or
// of a pattern, or the whole lines of a range.
type Object struct {
	File string `json:"file" jsonschema:"path of the file, relative to the server's root"`
	// Match is empty for a file object.
	Match string `json:"match,omitempty" jsonschema:"exact text to select; omit to select the whole file"`
	// Pattern is empty for every object but a pattern.
	Pattern string `json:"pattern,omitempty" jsonschema:"regular expression in Go's syntax, to select each of its matches; it matches inside one line and never a line end"`
	// Expect is nil for the default of one match.
	Expect *int `json:"expect,omitempty" jsonschema:"number of matches that the file must hold, 1 when omitted"`
	// From and To are empty for every object but a range.
	From string `json:"from,omitempty" jsonschema:"with to: select whole lines, from the one line that contains this text"`
	To   string `json:"to,omitempty" jsonschema:"with from: the selection ends with the first line after it that contains this text; the text may hold line ends, such as \"\\n}\\n\" for a line that holds a closing brace alone"`
}

// Span is a half-open range of bytes in a content.
type Span struct {
	Start, End int64
}

// IsFile reports whether the object selects its whole file.
func (o Object) IsFile() bool {
	return o.Match == "" && o.Pattern == "" && o.From == "" && o.To == ""
}

// Spans returns the places that the object selects in content, in order.
//
// It returns an error when a match or a pattern finds another number of
// matches than the object expects.
func (o Object) Spans(content *io.SectionReader) ([]Span, error) {
	if o.File == "" {
		return nil, errors.New("an object needs a file")
	}
	isRange := o.From != "" || o.To != ""
	want := 1
	if o.Expect != nil {
		want = *o.Expect
	}
	switch {
	case o.Match != "" && (o.Pattern != "" || isRange), o.Pattern != "" && isRange:
		return nil, fmt.Errorf("%s: an object takes one of match, pattern, and from with to", o.File)
	case o.Expect != nil && o.Match == "" && o.Pattern == "":
		return nil, fmt.Errorf("%s: expect needs a match or a pattern", o.File)
	case isRange:
		return o.between(content)
	case o.IsFile():
		return []Span{{Start: 0, End: content.Size()}}, nil
	case o.Pattern != "":
		return o.patternMatches(content, want)
	}
	return counted(o.File, content, o.Match, want)
}

// patternMatches returns the matches of the pattern, and an error for
// another number of them than want.
func (o Object) patternMatches(content *io.SectionReader, want int) ([]Span, error) {
	found, err := Substitute(io.NewSectionReader(content, 0, content.Size()), o.Pattern, "")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", o.File, err)
	}
	if len(found) != want {
		return nil, fmt.Errorf("%s: %s of the pattern %q, want %d", o.File, count(len(found), "match", "matches"), o.Pattern, want)
	}
	spans := make([]Span, len(found))
	for i, f := range found {
		spans[i] = f.Span
	}
	return spans, nil
}

// between returns the whole lines of a range: from the line of the one match
// of From through the line of the first match of To after it.
func (o Object) between(content *io.SectionReader) ([]Span, error) {
	if o.From == "" || o.To == "" {
		return nil, fmt.Errorf("%s: a range needs from and to", o.File)
	}
	from, err := counted(o.File, content, o.From, 1)
	if err != nil {
		return nil, err
	}
	rest := io.NewSectionReader(content, from[0].End, content.Size()-from[0].End)
	to, err := matches(rest, []byte(o.To), 1)
	if err == nil && len(to) == 0 {
		err = fmt.Errorf("no %q after %q", o.To, o.From)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", o.File, err)
	}
	start, err := lineStart(content, from[0].Start)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", o.File, err)
	}
	// The match's last byte may be the line end itself.
	end, err := lineEnd(content, from[0].End+to[0].End-1)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", o.File, err)
	}
	return []Span{{Start: start, End: end}}, nil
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
