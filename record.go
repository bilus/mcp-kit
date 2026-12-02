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
// A line holds the time, the action, and each file's path with its edits:
// the offsets in the old content, the removed text and the inserted text.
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
	Path    string        `json:"path"`
	Created bool          `json:"created,omitempty"`
	Removed bool          `json:"removed,omitempty"`
	Edits   []journalEdit `json:"edits"`
}

type journalEdit struct {
	Start int64  `json:"start"`
	End   int64  `json:"end"`
	Old   string `json:"old"`
	New   string `json:"new"`
}

func (*recordHook) Before(context.Context, Operation) error { return nil }

func (h *recordHook) After(_ context.Context, op Operation, err error) {
	if err != nil {
		return
	}
	entry := journalEntry{Time: time.Now().UTC(), Action: op.Action, Changes: make([]journalChange, len(op.Changes))}
	for i, c := range op.Changes {
		edits, err := journalEdits(c)
		if err != nil {
			return
		}
		entry.Changes[i] = journalChange{Path: c.Path, Created: c.Old == nil, Removed: c.Removed, Edits: edits}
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

// journalEdits returns the change's edits with the text that each one removes.
func journalEdits(c Change) ([]journalEdit, error) {
	edits := make([]journalEdit, len(c.Edits))
	for i, e := range c.Edits {
		removed, err := io.ReadAll(io.NewSectionReader(c.oldContent(), e.Start, e.End-e.Start))
		if err != nil {
			return nil, err
		}
		added, err := io.ReadAll(e.Replacement())
		if err != nil {
			return nil, err
		}
		edits[i] = journalEdit{Start: e.Start, End: e.End, Old: string(removed), New: string(added)}
	}
	return edits, nil
}
