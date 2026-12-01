package mcpkit_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	mcpkit "github.com/bilus/mcp-kit"
)

func TestRecord_EntryHoldsEachFilesContentBeforeAndAfter(t *testing.T) {
	root := module(t, args{"a.txt": "one\n"})
	var journal bytes.Buffer
	cs := connect(t, root, nil, mcpkit.Record(&journal))
	mustCall(t, cs, "change", args{"object": args{"file": "new.txt"}, "text": "x\n"})
	mustCall(t, cs, "change", args{"object": args{"file": "a.txt", "match": "one"}, "text": "1"})
	call(t, cs, "change", args{"object": args{"file": "a.txt", "match": "missing"}, "text": "1"})
	var got []string
	for _, line := range strings.Split(strings.TrimSpace(journal.String()), "\n") {
		var entry struct {
			Time    string
			Action  string
			Changes []struct {
				Path     string
				Old, New *string
			}
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil || entry.Time == "" || len(entry.Changes) != 1 {
			t.Fatalf("the line %s is no entry with one change: %v", line, err)
		}
		c := entry.Changes[0]
		old := "none"
		if c.Old != nil {
			old = *c.Old
		}
		got = append(got, entry.Action+" "+c.Path+" "+old+"->"+*c.New)
	}
	want := "change new.txt none->x\n|change a.txt one\n->1\n"
	if strings.Join(got, "|") != want {
		t.Errorf("the journal holds %q, want %q", strings.Join(got, "|"), want)
	}
}

func TestLog_NamesAFailedOperationsError(t *testing.T) {
	root := module(t, args{"a.txt": "one\n"})
	var out bytes.Buffer
	cs := connect(t, root, nil, mcpkit.Log(slog.New(slog.NewTextHandler(&out, nil))))
	call(t, cs, "change", args{"object": args{"file": "a.txt", "match": "missing"}, "text": "1"})
	got := out.String()
	for _, part := range []string{"level=WARN", "action=change", "outcome=failed", `0 matches of`} {
		if !strings.Contains(got, part) {
			t.Errorf("the log %q lacks %q", got, part)
		}
	}
}
