package mcpkit

import (
	"context"
	"errors"
	"io"
	"path"
	"slices"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bilus/mcp-kit/internal/disk"
)

// runner takes an action from its changes to the files, with the hooks
// around the write.
type runner struct {
	dir   disk.Dir
	hooks []Hook
	// mu makes each operation read the files that the one before it wrote.
	mu sync.Mutex
}

// handler returns a tool's handler that runs the action which resolve
// computes from the tool's arguments.
func handler[In any](r *runner, action string, resolve func(In, *contents) ([]Change, error)) mcp.ToolHandlerFor[In, any] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		text, err := r.run(ctx, action, req.Params.InputResponses, func(open *contents) ([]Change, error) { return resolve(in, open) })
		var question *unanswered
		switch {
		case errors.As(err, &question):
			return &mcp.CallToolResult{InputRequests: question.request()}, nil, nil
		case err != nil:
			return nil, nil, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
	}
}

// run resolves an action's changes, asks the hooks, writes the files and
// tells the hooks the outcome. It returns the operation's description, or
// the first error; no file changes when resolve or a hook returns one.
func (r *runner) run(ctx context.Context, action string, answers mcp.InputResponseMap, resolve func(*contents) ([]Change, error)) (string, error) {
	// An operation that resolved its edits before another one's write would
	// write a content without that operation's edits.
	r.mu.Lock()
	defer r.mu.Unlock()
	// The client may have given up while this operation waited.
	if err := ctx.Err(); err != nil {
		return "", err
	}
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
		return "", err
	}
	// The description reads the old contents, which close with this call.
	text := op.String()
	if err == nil {
		err = apply(r.dir, changes)
	}
	// A hook that logs or records needs the failed actions too.
	for _, h := range r.hooks {
		h.After(ctx, op, err)
	}
	return text, err
}

func (r *runner) before(ctx context.Context, op Operation) error {
	for _, h := range r.hooks {
		if err := h.Before(ctx, op); err != nil {
			return err
		}
	}
	return nil
}

// apply writes each change to its file. When a write fails, it puts the
// files that it has changed back, so the operation changes all files or none.
func apply(dir disk.Dir, changes []Change) error {
	for i, c := range changes {
		var err error
		if c.Removed {
			err = dir.Remove(c.Path)
		} else {
			err = dir.Write(c.Path, c.New())
		}
		if err == nil {
			continue
		}
		for _, done := range slices.Backward(changes[:i]) {
			err = errors.Join(err, restore(dir, done))
		}
		return err
	}
	return nil
}

// restore gives the file the content that it had before the change.
func restore(dir disk.Dir, c Change) error {
	if c.Old == nil {
		return dir.Remove(c.Path)
	}
	return dir.Write(c.Path, c.oldContent())
}

// contents opens the files of one operation and closes them together. In a
// batch it also holds the changes of the actions so far.
type contents struct {
	dir disk.Dir
	// open holds each file that the operation has opened, by its clean path.
	open map[string]opened
	// actions counts the staged actions.
	actions int
	// staged holds one change for each file that an action has changed, by
	// its clean path, and paths holds those paths in their first order.
	staged map[string]Change
	paths  []string
}

// old returns the file's content after the staged changes, and nil for a
// file that does not exist.
func (c *contents) old(name string) (*io.SectionReader, error) {
	key := path.Clean(name)
	if staged, ok := c.staged[key]; ok {
		if staged.Removed {
			return nil, nil
		}
		return staged.content()
	}
	// Many actions of a batch may read one file, which needs one open file.
	if file, ok := c.open[key]; ok {
		return io.NewSectionReader(file.content, 0, file.content.Size()), nil
	}
	content, exists, err := c.dir.Open(name)
	if err != nil || !exists {
		return nil, err
	}
	if c.open == nil {
		c.open = map[string]opened{}
	}
	c.open[key] = opened{content: content, action: c.actions}
	return io.NewSectionReader(content, 0, content.Size()), nil
}

// stage adds an action's changes, whose old contents came from old.
func (c *contents) stage(changes []Change) error {
	c.actions++
	for _, next := range changes {
		name := path.Clean(next.Path)
		staged, ok := c.staged[name]
		if !ok {
			staged = Change{Path: next.Path, Old: next.Old}
		}
		both, err := staged.then(next)
		if err != nil {
			return err
		}
		// A refused change leaves no trace, so the path joins the list here.
		if !ok {
			c.paths = append(c.paths, name)
		}
		if c.staged == nil {
			c.staged = map[string]Change{}
		}
		c.staged[name] = both
	}
	return nil
}

// changes returns the staged changes, without the files that one action
// created and a later one removed.
func (c *contents) changes() []Change {
	var changes []Change
	for _, name := range c.paths {
		if staged := c.staged[name]; staged.Old != nil || !staged.Removed {
			changes = append(changes, staged)
		}
	}
	return changes
}

// glob returns the files whose paths match the pattern, after the staged
// changes.
func (c *contents) glob(pattern string) ([]string, error) {
	files, err := c.dir.Glob(pattern)
	if err != nil {
		return nil, err
	}
	for _, name := range c.paths {
		staged := c.staged[name]
		switch matches, _ := path.Match(path.Clean(pattern), name); {
		case staged.Removed:
			files = slices.DeleteFunc(files, func(file string) bool { return file == name })
		case staged.Old == nil && matches:
			files = append(files, name)
		}
	}
	slices.Sort(files)
	return files, nil
}

// release closes a file that the present action opened and no longer reads.
func (c *contents) release(name string) {
	key := path.Clean(name)
	// A change of an earlier action may hold a part of a file that it opened.
	if file, ok := c.open[key]; ok && file.action == c.actions {
		_ = file.content.Close()
		delete(c.open, key)
	}
}

func (c *contents) close() {
	for _, file := range c.open {
		_ = file.content.Close()
	}
}

// opened is an open file with the number of actions staged before it opened.
type opened struct {
	content *disk.Content
	action  int
}
