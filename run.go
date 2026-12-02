package mcpkit

import (
	"bytes"
	"context"
	"errors"
	"io"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bilus/mcp-kit/internal/disk"
)

// runner takes an action from its changes to the files, with the hooks
// around the write.
type runner struct {
	dir   disk.Dir
	hooks []Hook
}

// handler returns a tool's handler that runs the action which resolve
// computes from the tool's arguments.
func handler[In any](r runner, action string, resolve func(In, *contents) ([]Change, error)) mcp.ToolHandlerFor[In, any] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		op, err := r.run(ctx, action, req.Params.InputResponses, func(open *contents) ([]Change, error) { return resolve(in, open) })
		var question *unanswered
		switch {
		case errors.As(err, &question):
			return &mcp.CallToolResult{InputRequests: question.request()}, nil, nil
		case err != nil:
			return nil, nil, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: op.String()}}}, nil, nil
	}
}

// run resolves an action's changes, asks the hooks, writes the files and
// tells the hooks the outcome. It returns the first error; no file changes
// when resolve or a hook returns one.
func (r runner) run(ctx context.Context, action string, answers mcp.InputResponseMap, resolve func(*contents) ([]Change, error)) (Operation, error) {
	// The hooks read the old contents until the last After returns.
	open := &contents{dir: r.dir}
	defer open.close()
	changes, err := resolve(open)
	op := Operation{Action: action, Changes: changes, answers: answers}
	if err == nil {
		err = r.before(ctx, op)
	}
	// An open question is no outcome: the client calls again with the answer.
	var question *unanswered
	if errors.As(err, &question) {
		return op, err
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
			err = dir.Write(c.Path, bytes.NewReader(c.New))
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// contents opens the files of one operation and closes them together.
type contents struct {
	dir  disk.Dir
	open []*disk.Content
}

// old returns the file's content, and nil for a file that does not exist.
func (c *contents) old(path string) (*io.SectionReader, error) {
	content, exists, err := c.dir.Open(path)
	if err != nil || !exists {
		return nil, err
	}
	c.open = append(c.open, content)
	return content.SectionReader, nil
}

func (c *contents) close() {
	for _, content := range c.open {
		_ = content.Close()
	}
}
