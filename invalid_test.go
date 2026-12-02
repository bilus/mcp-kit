package mcpkit_test

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func TestProperty_InvalidActionsFailAndChangeNoFile(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		rt.Repeat(rapid.StateMachineActions(&faulty{newMachine(t, rt)}))
	})
}

// faulty adds actions that the server must refuse to the valid ones.
type faulty struct{ *machine }

// Invalid calls a tool with arguments that select nothing in the model's
// files; the model stays as it is, and Check compares the disk with it.
func (m *faulty) Invalid(rt *rapid.T) {
	path := m.path(rt)
	content := m.files[path]
	absent := rapid.StringN(1, 6, -1).Filter(func(s string) bool { return !strings.Contains(content, s) })
	lines := len(wholeLines(content))
	tool, a := "delete", args{}
	switch kind := rapid.SampledFrom(invalidKinds).Draw(rt, "kind"); kind {
	case "a match that is absent":
		a = args{"object": args{"file": path, "match": absent.Draw(rt, "absent")}}
	case "another number of matches":
		text := part(rt, content)
		a = args{"object": args{"file": path, "match": text, "expect": strings.Count(content, text) + rapid.IntRange(1, 3).Draw(rt, "more")}}
	case "lines past the end":
		a = args{"object": args{"file": path, "lines": []int{rapid.IntRange(1, lines+1).Draw(rt, "first"), lines + rapid.IntRange(1, 3).Draw(rt, "past")}}}
	case "lines in the wrong order":
		a = args{"object": args{"file": path, "lines": []int{2, 1}}}
	case "two kinds of object":
		a = args{"object": args{"file": path, "match": part(rt, content), "lines": []int{1, 1}}}
	case "expect without a match":
		a = args{"object": args{"file": path, "expect": 1}}
	case "a range whose from is absent":
		a = args{"object": args{"file": path, "from": absent.Draw(rt, "absent"), "to": "a"}}
	case "a range without to":
		a = args{"object": args{"file": path, "from": part(rt, content)}}
	case "a missing file":
		a = args{"object": args{"file": "none/" + path}}
	case "a match in a missing file":
		tool, a = "change", args{"object": args{"file": "none/" + path, "match": "a"}, "text": "b"}
	case "an insert without text":
		tool, a = "insert", args{"at": args{"file": path, "at": "end"}, "text": ""}
	case "an insert at two places":
		tool, a = "insert", args{"at": args{"file": path, "at": "start", "after": part(rt, content)}, "text": "x"}
	case "an insert at an unknown end":
		tool, a = "insert", args{"at": args{"file": path, "at": "middle"}, "text": "x"}
	case "an insert at an absent anchor":
		tool, a = "insert", args{"at": args{"file": path, "before": absent.Draw(rt, "absent")}, "text": "x"}
	case "an insert into a missing file":
		tool, a = "insert", args{"at": args{"file": "none/" + path, "at": "end"}, "text": "x"}
	}
	m.refuse = false
	calls := len(m.hook.outcomes)
	text, failed := call(m.t, m.cs, tool, a)
	if !failed || len(m.hook.outcomes) != calls+1 || m.hook.outcomes[calls] == nil {
		rt.Fatalf("%s %v: got %q, failed %v, %d outcomes %v; want a failure that After learns of", tool, a, text, failed, len(m.hook.outcomes)-calls, m.hook.outcomes[calls:])
	}
}

var invalidKinds = []string{
	"a match that is absent", "another number of matches", "lines past the end", "lines in the wrong order",
	"two kinds of object", "expect without a match", "a range whose from is absent", "a range without to",
	"a missing file", "a match in a missing file", "an insert without text", "an insert at two places",
	"an insert at an unknown end", "an insert at an absent anchor", "an insert into a missing file",
}
