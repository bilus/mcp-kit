package mcpkit

import (
	"fmt"
	"io"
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
