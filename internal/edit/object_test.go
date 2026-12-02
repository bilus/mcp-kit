package edit_test

import (
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/bilus/mcp-kit/internal/edit"
)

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

func section(content string) *io.SectionReader {
	return io.NewSectionReader(strings.NewReader(content), 0, int64(len(content)))
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
