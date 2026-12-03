package mcpkit_test

import (
	"maps"
	"regexp"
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
	// A batch with valid actions before the invalid one must fail as a whole.
	before := maps.Clone(m.files)
	defer func() { m.files = before }()
	var earlier []args
	if rapid.Bool().Draw(rt, "in a batch") {
		earlier, _ = m.collect(rt, rapid.IntRange(0, 2).Draw(rt, "earlier"), before)
	}
	path := m.path(rt)
	content := m.files[path]
	absent := rapid.StringN(1, 6, -1).Filter(func(s string) bool { return !strings.Contains(content, s) })
	tool, a := "delete", args{}
	switch kind := rapid.SampledFrom(invalidKinds).Draw(rt, "kind"); kind {
	case "a match that is absent":
		a = args{"object": args{"file": path, "match": absent.Draw(rt, "absent")}}
	case "another number of matches":
		text := part(rt, content)
		a = args{"object": args{"file": path, "match": text, "expect": strings.Count(content, text) + rapid.IntRange(1, 3).Draw(rt, "more")}}
	case "two kinds of object":
		a = args{"object": args{"file": path, "match": part(rt, content), "from": "a", "to": "b"}}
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
	case "a copy onto a file that exists":
		tool, a = "copy", args{"object": args{"file": path}, "to": args{"file": path}}
	case "a move of a file into itself":
		tool, a = "move", args{"object": args{"file": path}, "to": args{"file": path, "at": "end"}}
	case "a move to a place in a missing file":
		tool, a = "move", args{"object": args{"file": path}, "to": args{"file": "none/" + path, "at": "start"}}
	case "a copy of a match that is absent":
		tool, a = "copy", args{"object": args{"file": path, "match": absent.Draw(rt, "absent")}, "to": args{"file": "new.txt"}}
	case "a substitute without a match":
		tool, a = "substitute", args{"object": args{"file": path}, "pattern": regexp.QuoteMeta(absent.Draw(rt, "absent")), "replacement": "x"}
	case "a substitute with another total":
		tool, a = "substitute", args{"object": args{"file": "*"}, "pattern": "^", "replacement": "x", "expect": 99}
	case "a substitute with a broken pattern":
		tool, a = "substitute", args{"object": args{"file": path}, "pattern": "(", "replacement": "x"}
	case "a substitute in no file":
		tool, a = "substitute", args{"object": args{"file": "*.none"}, "pattern": "a", "replacement": "x"}
	case "a pattern object with another number of matches":
		a = args{"object": args{"file": path, "pattern": "^", "expect": 99}}
	case "a batch without actions":
		tool, a, earlier = "batch", args{"actions": []args{}}, nil
	case "an unknown action":
		a = args{"object": args{"file": path}}
		tool = rapid.SampledFrom([]string{"batch", "rename", ""}).Draw(rt, "tool")
		earlier = append([]args{}, earlier...)
	case "an insert into a missing file":
		tool, a = "insert", args{"at": args{"file": "none/" + path, "at": "end"}, "text": "x"}
	}
	if earlier != nil {
		a["action"] = tool
		tool, a = "batch", args{"actions": append(earlier, a)}
	}
	m.refuse = false
	calls := len(m.hook.outcomes)
	text, failed := call(m.t, m.cs, tool, a)
	if !failed || len(m.hook.outcomes) != calls+1 || m.hook.outcomes[calls] == nil {
		rt.Fatalf("%s %v: got %q, failed %v, %d outcomes %v; want a failure that After learns of", tool, a, text, failed, len(m.hook.outcomes)-calls, m.hook.outcomes[calls:])
	}
}

var invalidKinds = []string{
	"a match that is absent", "another number of matches",
	"two kinds of object", "expect without a match", "a range whose from is absent", "a range without to",
	"a missing file", "a match in a missing file", "an insert without text", "an insert at two places",
	"an insert at an unknown end", "an insert at an absent anchor", "an insert into a missing file",
	"a copy onto a file that exists", "a move of a file into itself", "a move to a place in a missing file",
	"a copy of a match that is absent",
	"a substitute without a match", "a substitute with another total", "a substitute with a broken pattern",
	"a substitute in no file", "a pattern object with another number of matches",
	"a batch without actions", "an unknown action",
}
