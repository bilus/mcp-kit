package edit

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
)

// lineStart returns the offset of the first byte of the line that holds the
// byte at.
func lineStart(content *io.SectionReader, at int64) (int64, error) {
	buf := make([]byte, chunk)
	for end := at; end > 0; {
		start := max(0, end-chunk)
		n, err := content.ReadAt(buf[:end-start], start)
		if int64(n) < end-start {
			return 0, err
		}
		if i := bytes.LastIndexByte(buf[:n], '\n'); i >= 0 {
			return start + int64(i) + 1, nil
		}
		end = start
	}
	return 0, nil
}

// lineEnd returns the offset after the first line end at or after the byte
// at, and the content's size when no line end follows.
func lineEnd(content *io.SectionReader, at int64) (int64, error) {
	buf := make([]byte, chunk)
	for at < content.Size() {
		n, err := content.ReadAt(buf, at)
		if i := bytes.IndexByte(buf[:n], '\n'); i >= 0 {
			return at + int64(i) + 1, nil
		}
		if err != nil && err != io.EOF {
			return 0, err
		}
		at += int64(n)
	}
	return content.Size(), nil
}

// numbered returns the whole lines from the first number in Lines through
// the second.
func (o Object) numbered(content *io.SectionReader) ([]Span, error) {
	if len(o.Lines) != 2 || o.Lines[0] < 1 || o.Lines[1] < o.Lines[0] {
		return nil, fmt.Errorf("%s: lines needs the first and the last line's number, counted from 1", o.File)
	}
	r := bufio.NewReaderSize(io.NewSectionReader(content, 0, content.Size()), chunk)
	var start, at int64
	for n := 1; ; n++ {
		length, err := lineLength(r)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", o.File, err)
		}
		if length == 0 {
			return nil, fmt.Errorf("%s: lines %d to %d, but the file has %s", o.File, o.Lines[0], o.Lines[1], count(n-1, "line", "lines"))
		}
		if n == o.Lines[0] {
			start = at
		}
		at += length
		if n == o.Lines[1] {
			return []Span{{Start: start, End: at}}, nil
		}
	}
}

// lineLength returns the next line's number of bytes with its line end, and
// 0 at the content's end.
func lineLength(r *bufio.Reader) (int64, error) {
	for n := int64(0); ; {
		part, err := r.ReadSlice('\n')
		n += int64(len(part))
		// A line longer than the buffer comes in parts.
		if err == bufio.ErrBufferFull {
			continue
		}
		if err == io.EOF {
			err = nil
		}
		return n, err
	}
}
