package mcpkit

import (
	"context"
	"log/slog"
)

// Log returns a hook that logs one record per operation: action, paths and outcome.
func Log(l *slog.Logger) Hook { return logHook{logger: l} }

type logHook struct {
	logger *slog.Logger
}

func (logHook) Before(context.Context, Operation) error { return nil }

func (h logHook) After(ctx context.Context, op Operation, err error) {
	paths := make([]string, len(op.Changes))
	for i, c := range op.Changes {
		paths[i] = c.Path
	}
	if err != nil {
		h.logger.WarnContext(ctx, "operation", "action", op.Action, "paths", paths, "outcome", "failed", "error", err.Error())
		return
	}
	h.logger.InfoContext(ctx, "operation", "action", op.Action, "paths", paths, "outcome", "applied")
}
