package edit_test

import (
	"reflect"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/bilus/mcp-kit/internal/edit"
)

func TestProperty_SpansEqualASearchInMemory(t *testing.T) {
	// Spans reads 64 KiB at once, so the padding puts the drawn text near
	// the border between two reads.
	const chunk = 64 << 10
	rapid.Check(t, func(rt *rapid.T) {
		filler := rapid.SampledFrom([]string{"x", "\n", "é", "ab\n"}).Draw(rt, "filler")
		padding := rapid.SampledFrom([]int{0, chunk - 3, chunk - 1, chunk, 2*chunk - 2}).Draw(rt, "padding")
		char := rapid.OneOf(rapid.RuneFrom([]rune("xab\né")), rapid.Rune())
		body := rapid.StringOfN(char, 1, 30, -1).Draw(rt, "body")
		content := strings.Repeat(filler, padding/len(filler)) + body + strings.Repeat(filler, rapid.IntRange(0, 5).Draw(rt, "tail"))

		runes := []rune(body)
		start := rapid.IntRange(0, len(runes)-1).Draw(rt, "start")
		text := string(runes[start:rapid.IntRange(start+1, len(runes)).Draw(rt, "end")])
		var matches []edit.Span
		for at := 0; ; {
			i := strings.Index(content[at:], text)
			if i < 0 {
				break
			}
			matches = append(matches, edit.Span{Start: int64(at + i), End: int64(at + i + len(text))})
			at += i + len(text)
		}
		n := len(matches)
		got, err := edit.Object{File: "a", Match: text, Expect: &n}.Spans(section(content))
		if err != nil || !reflect.DeepEqual(got, matches) {
			rt.Fatalf("the match %q: got %v (error %v), want %v", text, got, err, matches)
		}

		lines := strings.SplitAfter(strings.TrimSuffix(content, "\n"), "\n")
		first := rapid.IntRange(1, len(lines)).Draw(rt, "first line")
		last := rapid.IntRange(first, len(lines)).Draw(rt, "last line")
		from := len(strings.Join(lines[:first-1], ""))
		// TrimSuffix took the last line's end away, if it had one.
		to := min(len(content), from+len(strings.Join(lines[first-1:last], ""))+1)
		if last < len(lines) {
			to = from + len(strings.Join(lines[first-1:last], ""))
		}
		got, err = edit.Object{File: "a", Lines: []int{first, last}}.Spans(section(content))
		if want := []edit.Span{{Start: int64(from), End: int64(to)}}; err != nil || !reflect.DeepEqual(got, want) {
			rt.Fatalf("the lines %d to %d: got %v (error %v), want %v", first, last, got, err, want)
		}
	})
}
