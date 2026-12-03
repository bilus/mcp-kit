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

// pieces returns the parts of the content after the action, none for a
// removed file.
func (c Change) pieces() ([]piece, error) {
	if c.Removed {
		return nil, nil
	}
	return replaced([]piece{{kept: true, end: c.oldContent().Size()}}, c.Edits)
}

// then returns one change with the effect of c and of next after it. The
// spans of next's edits are offsets in the content after c.
func (c Change) then(next Change) (Change, error) {
	size := c.oldContent().Size()
	both := Change{Path: c.Path, Old: c.Old, Removed: next.Removed}
	if next.Removed {
		both.Edits = []Edit{{End: size}}
		return both, nil
	}
	pieces, err := c.pieces()
	if err == nil {
		pieces, err = replaced(pieces, next.Edits)
	}
	both.Edits = edits(pieces, size)
	return both, err
}

// edits returns the edits that make the pieces from an old content of the
// given size.
func edits(pieces []piece, size int64) []Edit {
	var out, gap []Edit
	// at is the end of the last span that the pieces keep.
	at := int64(0)
	// keep ends the gap before a kept span: its first edit takes the old
	// content that the gap leaves out, and the others insert after it.
	keep := func(start, end int64) {
		if len(gap) == 0 && start > at {
			gap = []Edit{{}}
		}
		for i := range gap {
			gap[i].Start, gap[i].End = start, start
		}
		if len(gap) > 0 {
			gap[0].Start = at
		}
		out, gap, at = append(out, gap...), nil, end
	}
	for _, p := range pieces {
		if p.kept {
			keep(p.start, p.end)
			continue
		}
		// An edit holds one text, followed by one content.
		if n := len(gap); n == 0 || gap[n-1].Source != nil {
			gap = append(gap, Edit{})
		}
		last := &gap[len(gap)-1]
		last.Text, last.Source = last.Text+p.text, p.source
	}
	keep(size, size)
	return out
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
		at := off + int64(n) - j.starts[i]
		want := min(int64(len(b)-n), j.parts[i].Size()-at)
		read, err := j.parts[i].ReadAt(b[n:n+int(want)], at)
		n += read
		// A part that ends before its size has lost bytes since the action
		// resolved, so the content is no longer the one that the edits fit.
		if int64(read) < want && (err == nil || err == io.EOF) {
			err = io.ErrUnexpectedEOF
		}
		if err != nil && err != io.EOF {
			return n, err
		}
	}
	if n < len(b) {
		return n, io.EOF
	}
	return n, nil
}
