package mcpkit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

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
	id := op.questionID(question)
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
func (op Operation) questionID(question string) string {
	h := sha256.New()
	for _, part := range [][]byte{[]byte(op.Action), []byte(question)} {
		fmt.Fprintf(h, "%d:%s", len(part), part)
	}
	for _, c := range op.Changes {
		fmt.Fprintf(h, "%d:%s%d:%s%d:%s%t%t", len(c.Path), c.Path, len(c.Old), c.Old, len(c.New), c.New, c.Old == nil, c.New == nil)
	}
	return hex.EncodeToString(h.Sum(nil)[:12])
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
