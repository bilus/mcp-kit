package edit

import (
	"bytes"
	"io"
)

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
