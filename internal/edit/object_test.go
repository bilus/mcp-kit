package edit_test

import (
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/bilus/mcp-kit/internal/edit"
)

const poem = "one\ntwo\nthree\nfour\n"

func TestObject_Spans(t *testing.T) {
	two := 2
	cases := []struct {
		name    string
		object  edit.Object
		content string
		want    []edit.Span
		err     string
	}{
		{name: "a file object selects the whole content", object: edit.Object{File: "a"}, content: "abc", want: []edit.Span{{0, 3}}},
		{name: "a file object selects an empty content", object: edit.Object{File: "a"}, content: "", want: []edit.Span{{0, 0}}},
		{name: "one match", object: edit.Object{File: "a", Match: "b"}, content: "abc", want: []edit.Span{{1, 2}}},
		{name: "two expected matches", object: edit.Object{File: "a", Match: "b", Expect: &two}, content: "bab", want: []edit.Span{{0, 1}, {2, 3}}},
		{name: "matches do not overlap", object: edit.Object{File: "a", Match: "aa", Expect: &two}, content: "aaaaa", want: []edit.Span{{0, 2}, {2, 4}}},
		{name: "no match", object: edit.Object{File: "a", Match: "x"}, content: "abc", err: `a: 0 matches of "x", want 1`},
		{name: "more matches than expected", object: edit.Object{File: "a", Match: "b"}, content: "bab", err: `a: 2 matches of "b", want 1`},
		{name: "fewer matches than expected", object: edit.Object{File: "a", Match: "c", Expect: &two}, content: "abc", err: `a: 1 match of "c", want 2`},
		{name: "expect without a match", object: edit.Object{File: "a", Expect: &two}, content: "abc", err: "a: expect needs a match"},
		{name: "no file", object: edit.Object{Match: "b"}, content: "abc", err: "an object needs a file"},
		{name: "a range selects whole lines", object: edit.Object{File: "a", From: "wo", To: "hre"}, content: poem, want: []edit.Span{{4, 14}}},
		{name: "a range inside one line", object: edit.Object{File: "a", From: "t", To: "o"}, content: "one\ntwo\n", want: []edit.Span{{4, 8}}},
		{name: "a range to the last line without a line end", object: edit.Object{File: "a", From: "one", To: "two"}, content: "one\ntwo", want: []edit.Span{{0, 7}}},
		{name: "a range whose to ends with the line end", object: edit.Object{File: "a", From: "one", To: "two\n"}, content: poem, want: []edit.Span{{0, 8}}},
		{name: "to is searched after from", object: edit.Object{File: "a", From: "three", To: "o"}, content: poem, want: []edit.Span{{8, 19}}},
		{name: "from matches twice", object: edit.Object{File: "a", From: "o", To: "four"}, content: poem, err: `a: 3 matches of "o", want 1`},
		{name: "no to after from", object: edit.Object{File: "a", From: "three", To: "one"}, content: poem, err: `a: no "one" after "three"`},
		{name: "a range without to", object: edit.Object{File: "a", From: "one"}, content: poem, err: "a: a range needs from and to"},
		{name: "lines in the middle", object: edit.Object{File: "a", Lines: []int{2, 3}}, content: poem, want: []edit.Span{{4, 14}}},
		{name: "one line", object: edit.Object{File: "a", Lines: []int{1, 1}}, content: poem, want: []edit.Span{{0, 4}}},
		{name: "the last line without a line end", object: edit.Object{File: "a", Lines: []int{2, 2}}, content: "one\ntwo", want: []edit.Span{{4, 7}}},
		{name: "lines past the end", object: edit.Object{File: "a", Lines: []int{3, 5}}, content: poem, err: "a: lines 3 to 5, but the file has 4 lines"},
		{name: "lines of an empty file", object: edit.Object{File: "a", Lines: []int{1, 1}}, content: "", err: "a: lines 1 to 1, but the file has 0 lines"},
		{name: "lines in the wrong order", object: edit.Object{File: "a", Lines: []int{3, 2}}, content: poem, err: "a: lines needs the first and the last line's number, counted from 1"},
		{name: "one number", object: edit.Object{File: "a", Lines: []int{3}}, content: poem, err: "a: lines needs the first and the last line's number, counted from 1"},
		{name: "lines with a match", object: edit.Object{File: "a", Match: "one", Lines: []int{1, 1}}, content: poem, err: "a: an object takes one of match, from with to, and lines"},
		{name: "a match with a range", object: edit.Object{File: "a", Match: "one", From: "one", To: "two"}, content: poem, err: "a: an object takes one of match, from with to, and lines"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.object.Spans(section(c.content))
			if text := errText(err); text != c.err {
				t.Fatalf("got the error %q, want %q", text, c.err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestObject_Spans_AcrossChunks(t *testing.T) {
	// The first match crosses the border of the first chunk of 64 KiB.
	const border = 64 << 10
	two := 2
	content := strings.Repeat("n", border-3) + "needle" + strings.Repeat("e", border) + "needle"
	got, err := edit.Object{File: "a", Match: "needle", Expect: &two}.Spans(section(content))
	want := []edit.Span{{border - 3, border + 3}, {2*border + 3, 2*border + 9}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (error %v), want %v", got, err, want)
	}
}

func TestObject_Spans_RangeAcrossChunks(t *testing.T) {
	// Both lines are longer than one chunk of 64 KiB.
	long := strings.Repeat("x", 100<<10)
	content := "first\n" + long + "FROM" + long + "\n" + long + "TO" + long + "\nlast\n"
	got, err := edit.Object{File: "a", From: "FROM", To: "TO"}.Spans(section(content))
	want := []edit.Span{{6, int64(len(content) - 5)}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (error %v), want %v", got, err, want)
	}
}

func TestObject_Spans_LinesLongerThanAChunk(t *testing.T) {
	long := strings.Repeat("x", 100<<10)
	content := "first\n" + long + "\n" + long + "\nlast\n"
	got, err := edit.Object{File: "a", Lines: []int{2, 3}}.Spans(section(content))
	want := []edit.Span{{6, int64(len(content) - 5)}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (error %v), want %v", got, err, want)
	}
}

func section(content string) *io.SectionReader {
	return io.NewSectionReader(strings.NewReader(content), 0, int64(len(content)))
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
