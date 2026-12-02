package mcpkit

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// piece is a part of a file's content after a change: a span of the old
// content, a text, or another content.
type piece struct {
	// kept is true for a span of the old content, from start to end.
	kept       bool
	start, end int64
	text       string
	source     *io.SectionReader
}

func (p piece) size() int64 {
	switch {
	case p.kept:
		return p.end - p.start
	case p.source != nil:
		return p.source.Size()
	}
	return int64(len(p.text))
}

// slice returns the piece's bytes from i to j.
func (p piece) slice(i, j int64) piece {
	switch {
	case p.kept:
		return piece{kept: true, start: p.start + i, end: p.start + j}
	case p.source != nil:
		return piece{source: io.NewSectionReader(p.source, i, j-i)}
	}
	return piece{text: p.text[i:j]}
}

// replaced returns the pieces of a content after the edits, whose spans are
// offsets in that content.
func replaced(content []piece, edits []Edit) ([]piece, error) {
	var out []piece
	// The place in the content is off bytes into its piece i.
	i, off := 0, int64(0)
	// pass moves the place n bytes on and returns the pieces that it passes.
	pass := func(n int64) ([]piece, bool) {
		var passed []piece
		for n > 0 && i < len(content) {
			step := min(n, content[i].size()-off)
			if step > 0 {
				passed = append(passed, content[i].slice(off, off+step))
			}
			n, off = n-step, off+step
			if off == content[i].size() {
				i, off = i+1, 0
			}
		}
		return passed, n == 0
	}
	at := int64(0)
	for _, e := range edits {
		before, inside := pass(e.Start - at)
		_, ends := pass(e.End - e.Start)
		if e.Start < at || e.End < e.Start || !inside || !ends {
			return nil, fmt.Errorf("the edit of bytes %d to %d overlaps another or lies outside the content", e.Start, e.End)
		}
		out = append(out, before...)
		if e.Text != "" {
			out = append(out, piece{text: e.Text})
		}
		if e.Source != nil {
			out = append(out, piece{source: e.Source})
		}
		at = e.End
	}
	if i < len(content) {
		out = append(append(out, content[i].slice(off, content[i].size())), content[i+1:]...)
	}
	return out, nil
}

// joined reads the parts of a content as one content.
type joined struct {
	parts []*io.SectionReader
	// starts holds each part's offset in the content.
	starts []int64
}

// join returns the content that the pieces make from the old content.
func join(old *io.SectionReader, pieces []piece) *io.SectionReader {
	var j joined
	size := int64(0)
	for _, p := range pieces {
		part := p.source
		switch {
		case p.kept:
			part = io.NewSectionReader(old, p.start, p.size())
		case part == nil:
			part = io.NewSectionReader(strings.NewReader(p.text), 0, p.size())
		}
		j.parts, j.starts = append(j.parts, part), append(j.starts, size)
		size += p.size()
	}
	return io.NewSectionReader(j, 0, size)
}

func (j joined) ReadAt(b []byte, off int64) (int, error) {
	// The first part that ends after the offset holds its byte.
	i := sort.Search(len(j.parts), func(i int) bool { return j.starts[i]+j.parts[i].Size() > off })
	n := 0
	for ; i < len(j.parts) && n < len(b); i++ {
		read, err := j.parts[i].ReadAt(b[n:], off+int64(n)-j.starts[i])
		n += read
		if err != nil && err != io.EOF {
			return n, err
		}
	}
	if n < len(b) {
		return n, io.EOF
	}
	return n, nil
}
