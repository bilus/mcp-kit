package mcpkit

import (
	"context"
	"encoding/json"
	"io"
	"sync"
	"time"
)

// Record returns a hook that appends one JSON line per applied operation to w.
//
// A line holds the time, the action, and each file's path with its content
// before and after; the content is null for a file that did not exist then.
func Record(w io.Writer) Hook { return &recordHook{w: w} }

type recordHook struct {
	// mu keeps the lines of concurrent operations apart.
	mu sync.Mutex
	w  io.Writer
}

type journalEntry struct {
	Time    time.Time       `json:"time"`
	Action  string          `json:"action"`
	Changes []journalChange `json:"changes"`
}

type journalChange struct {
	Path string  `json:"path"`
	Old  *string `json:"old"`
	New  *string `json:"new"`
}

func (*recordHook) Before(context.Context, Operation) error { return nil }

func (h *recordHook) After(_ context.Context, op Operation, err error) {
	if err != nil {
		return
	}
	entry := journalEntry{Time: time.Now().UTC(), Action: op.Action, Changes: make([]journalChange, len(op.Changes))}
	for i, c := range op.Changes {
		entry.Changes[i] = journalChange{Path: c.Path, Old: text(c.Old), New: text(c.New)}
	}
	line, err := json.Marshal(entry)
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	// After has no way to report a failed write of the journal.
	_, _ = h.w.Write(append(line, '\n'))
}

// text returns the content as a string, and nil for no file.
func text(content []byte) *string {
	if content == nil {
		return nil
	}
	s := string(content)
	return &s
}
