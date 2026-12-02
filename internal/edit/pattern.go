package edit

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"regexp"
)

// Substitution is one match of a pattern and the text that takes its place.
type Substitution struct {
	Span
	Text string
}

// Substitute returns each match of the pattern in content, with the
// replacement expanded for it.
//
// The pattern matches inside one line and never a line end, as in sed. In
// the replacement, $1 or ${1} stands for the first group.
func Substitute(content io.Reader, pattern, replacement string) ([]Substitution, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("pattern: %w", err)
	}
	var found []Substitution
	lines := bufio.NewReaderSize(content, chunk)
	// long holds a line that is longer than the reader's buffer.
	var long []byte
	// start is the offset of the line's first byte in the content.
	for start := int64(0); ; {
		// The reader's own buffer holds the line, so a file of many lines
		// needs no memory for each of them.
		line, err := lines.ReadSlice('\n')
		if err == bufio.ErrBufferFull {
			long = append(long[:0], line...)
			for err == bufio.ErrBufferFull {
				line, err = lines.ReadSlice('\n')
				long = append(long, line...)
			}
			line = long
		}
		if err != nil && err != io.EOF {
			return nil, err
		}
		text := line
		if cut, ok := bytes.CutSuffix(line, []byte("\n")); ok {
			text = bytes.TrimSuffix(cut, []byte("\r"))
		}
		// After the last line end there is no line, so ^ has no match there.
		if len(line) > 0 {
			for _, m := range re.FindAllSubmatchIndex(text, -1) {
				found = append(found, Substitution{
					Span: Span{Start: start + int64(m[0]), End: start + int64(m[1])},
					Text: string(re.Expand(nil, []byte(replacement), text, m)),
				})
			}
		}
		if err == io.EOF {
			return found, nil
		}
		start += int64(len(line))
	}
}
