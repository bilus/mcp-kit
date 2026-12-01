package mcpkit

import (
	"context"
	"fmt"
)

// Approve returns a hook that asks the user through the client before each operation.
//
// It refuses the operation unless the user accepts, also when the client
// cannot ask.
func Approve() Hook { return approve{} }

type approve struct{}

func (approve) Before(_ context.Context, op Operation) error {
	if err := op.Confirm(fmt.Sprintf("Allow %s?\n%s", op.Action, op)); err != nil {
		return fmt.Errorf("approval: %w", err)
	}
	return nil
}

func (approve) After(context.Context, Operation, error) {}
