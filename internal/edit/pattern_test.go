package edit_test

import (
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/bilus/mcp-kit/internal/edit"
)

func TestSubstitute(t *testing.T) {
	type subs = []edit.Substitution
	cases := []struct {
		name                          string
		content, pattern, replacement string
		want                          subs
		err                           string
	}{
		{name: "each match in each line", content: "id1 id22\nid3\n", pattern: `id(\d+)`, replacement: "n$1",
			want: subs{{edit.Span{0, 3}, "n1"}, {edit.Span{4, 8}, "n22"}, {edit.Span{9, 12}, "n3"}}},
		{name: "a group before a letter", content: "ab\n", pattern: `(a)b`, replacement: "${1}x", want: subs{{edit.Span{0, 2}, "ax"}}},
		{name: "the start of each line", content: "a\n\nb", pattern: `^`, replacement: "# ",
			want: subs{{edit.Span{0, 0}, "# "}, {edit.Span{2, 2}, "# "}, {edit.Span{3, 3}, "# "}}},
		{name: "the end of a line lies before its line end", content: "a\r\nb\n", pattern: `$`, replacement: ";",
			want: subs{{edit.Span{1, 1}, ";"}, {edit.Span{4, 4}, ";"}}},
		{name: "a carriage return alone ends no line", content: "a\r", pattern: `$`, replacement: ";", want: subs{{edit.Span{2, 2}, ";"}}},
		{name: "no match across a line end", content: "a\nb\n", pattern: `a\s*b`},
		{name: "no line in an empty content", content: "", pattern: `^`},
		{name: "a pattern with an error", content: "a", pattern: `(a`, err: "pattern: error parsing regexp: missing closing ): `(a`"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := edit.Substitute(strings.NewReader(c.content), c.pattern, c.replacement)
			if text := errText(err); text != c.err {
				t.Fatalf("got the error %q, want %q", text, c.err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestSubstitute_InALineLongerThanAChunk(t *testing.T) {
	long := strings.Repeat("x", 100<<10)
	// The second long line must not hold the first one's text.
	got, err := edit.Substitute(strings.NewReader(long+"id7"+long+"\n"+long+"id8"), `id(\d)`, "$1")
	at := int64(len(long))
	want := []edit.Substitution{{edit.Span{at, at + 3}, "7"}, {edit.Span{3*at + 4, 3*at + 7}, "8"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (error %v), want %v", got, err, want)
	}
}

func TestSubstitute_AllocatesLittleForManyLines(t *testing.T) {
	if raceDetector {
		t.Skip("the race detector empties the pools that keep the search from allocating")
	}
	content := strings.Repeat("fifteen letters\n", 1<<19) + "needle\n"
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	got, err := edit.Substitute(strings.NewReader(content), "needle", "")
	runtime.ReadMemStats(&after)
	if err != nil || len(got) != 1 {
		t.Fatalf("got %v (error %v), want one match", got, err)
	}
	if n := after.TotalAlloc - before.TotalAlloc; n > 1<<20 {
		t.Errorf("the search in %d bytes allocated %d bytes, want at most 1 MiB", len(content), n)
	}
}
