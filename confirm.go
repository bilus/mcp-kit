package mcpkit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Confirm asks the user a yes or no question through the client, and returns
// nil for a yes.
//
// A hook returns Confirm's error from Before. The first call for a question
// returns an error that makes the server ask; the client then repeats its
// call with the answer. An answer counts only for the same question about
// the same changes.
func (op Operation) Confirm(question string) error {
	id, err := op.questionID(question)
	if err != nil {
		return err
	}
	answer, ok := op.answers[id].(*mcp.ElicitResult)
	if !ok {
		return &unanswered{id: id, question: question}
	}
	if answer.Action != "accept" {
		return fmt.Errorf("the user answered %s to %q", answer.Action, question)
	}
	return nil
}

// questionID names a question about the operation's exact changes, so that
// an answer cannot approve other content.
func (op Operation) questionID(question string) (string, error) {
	h := sha256.New()
	fmt.Fprintf(h, "%q%q", op.Action, question)
	for _, c := range op.Changes {
		// The edits and the old content fix the new content.
		fmt.Fprintf(h, "%q%t%t%d:", c.Path, c.Old == nil, c.Removed, c.oldContent().Size())
		if _, err := io.Copy(h, c.oldContent()); err != nil {
			return "", fmt.Errorf("read %s: %w", c.Path, err)
		}
		for _, e := range c.Edits {
			fmt.Fprintf(h, "%d-%d%q%t", e.Start, e.End, e.Text, e.Source == nil)
			if e.Source == nil {
				continue
			}
			fmt.Fprintf(h, "%d:", e.Source.Size())
			if _, err := io.Copy(h, io.NewSectionReader(e.Source, 0, e.Source.Size())); err != nil {
				return "", fmt.Errorf("read the source of %s: %w", c.Path, err)
			}
		}
	}
	return hex.EncodeToString(h.Sum(nil)[:12]), nil
}

// unanswered is the error of a question that the user has not seen.
type unanswered struct {
	id       string
	question string
}

func (u *unanswered) Error() string {
	return fmt.Sprintf("the user has not answered %q", u.question)
}

// request returns the question in the form that the client shows.
func (u *unanswered) request() mcp.InputRequestMap {
	return mcp.InputRequestMap{u.id: &mcp.ElicitParams{
		Message: u.question,
		// A yes or no needs no field in the form.
		RequestedSchema: map[string]any{"type": "object", "properties": map[string]any{}},
	}}
}
