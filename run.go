package mcpkit

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bilus/mcp-kit/internal/disk"
)

// runner takes an action from its changes to the files, with the hooks
// around the write.
type runner struct {
	dir   disk.Dir
	hooks []Hook
}

// run resolves an action's changes, asks the hooks, writes the files and
// tells the hooks the outcome. It returns the first error; no file changes
// when resolve or a hook returns one.
func (r runner) run(ctx context.Context, action string, session *mcp.ServerSession, resolve func(disk.Dir) ([]Change, error)) (Operation, error) {
	changes, err := resolve(r.dir)
	op := Operation{Action: action, Changes: changes, Session: session}
	if err == nil {
		err = r.before(ctx, op)
	}
	if err == nil {
		err = apply(r.dir, changes)
	}
	// A hook that logs or records needs the failed actions too.
	for _, h := range r.hooks {
		h.After(ctx, op, err)
	}
	return op, err
}

func (r runner) before(ctx context.Context, op Operation) error {
	for _, h := range r.hooks {
		if err := h.Before(ctx, op); err != nil {
			return err
		}
	}
	return nil
}

// apply writes each change to its file.
func apply(dir disk.Dir, changes []Change) error {
	for _, c := range changes {
		var err error
		if c.New == nil {
			err = dir.Remove(c.Path)
		} else {
			err = dir.Write(c.Path, c.New)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
