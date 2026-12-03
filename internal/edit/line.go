package edit

import (
	"bytes"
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
		// A content that ends before its size would never reach it.
		if n == 0 {
			return 0, io.ErrUnexpectedEOF
		}
		at += int64(n)
	}
	return content.Size(), nil
}
