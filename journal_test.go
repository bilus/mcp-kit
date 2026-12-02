package mcpkit_test

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
)

// journalEntry is one line that the Record hook writes.
type journalEntry struct {
	Changes []struct {
		Path             string
		Created, Removed bool
		Edits            []journalEdit
	}
}

type journalEdit struct {
	Start, End int
	Old, New   string
}

// replay returns the files after the journal's operations, or with backwards
// the files before them, undone from the last operation to the first.
func replay(files map[string]string, journal string, backwards bool) (map[string]string, error) {
	files = maps.Clone(files)
	lines := strings.Split(strings.TrimSpace(journal), "\n")
	if backwards {
		slices.Reverse(lines)
	}
	for _, line := range lines {
		var entry journalEntry
		if line == "" {
			continue
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			return nil, err
		}
		for _, c := range entry.Changes {
			if gone := c.Removed && !backwards || c.Created && backwards; gone {
				delete(files, c.Path)
				continue
			}
			files[c.Path] = rewrite(files[c.Path], c.Edits, backwards)
		}
	}
	return files, nil
}

// rewrite applies the edits to the old content, or with backwards takes them
// out of the new content.
func rewrite(content string, edits []journalEdit, backwards bool) string {
	var out strings.Builder
	at, shift := 0, 0
	for _, e := range edits {
		start, removed, added := e.Start, e.Old, e.New
		if backwards {
			// The edits before this one moved its place in the new content.
			start, removed, added = e.Start+shift, e.New, e.Old
		}
		out.WriteString(content[at:start] + added)
		at = start + len(removed)
		shift += len(e.New) - len(e.Old)
	}
	return out.String() + content[at:]
}
