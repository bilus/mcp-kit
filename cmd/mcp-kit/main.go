// Command mcp-kit serves file actions on a directory over stdio.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	mcpkit "github.com/bilus/mcp-kit"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "mcp-kit:", err)
		os.Exit(1)
	}
}

func run() error {
	root := flag.String("root", ".", "directory that the actions' paths are relative to")
	journal := flag.String("journal", "", "file that gets one JSON line per applied operation")
	approve := flag.Bool("approve", false, "ask the user before each operation")
	flag.Parse()
	dir, err := filepath.Abs(*root)
	if err != nil {
		return fmt.Errorf("root: %w", err)
	}
	// Stdout carries the protocol, so the log goes to stderr.
	hooks := []mcpkit.Hook{mcpkit.Log(slog.New(slog.NewTextHandler(os.Stderr, nil)))}
	if *approve {
		hooks = append(hooks, mcpkit.Approve())
	}
	if *journal != "" {
		// A path that cannot be opened is an error before the first operation.
		if _, err := journalFile(*journal).Write(nil); err != nil {
			return fmt.Errorf("journal: %w", err)
		}
		hooks = append(hooks, mcpkit.Record(journalFile(*journal)))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return mcpkit.New(dir, hooks...).Run(ctx, &mcp.StdioTransport{})
}

// journalFile appends to the file at its path. It opens the file for every
// write, since an action may replace a journal that lies below the root.
type journalFile string

func (j journalFile) Write(line []byte) (int, error) {
	f, err := os.OpenFile(string(j), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	n, err := f.Write(line)
	return n, errors.Join(err, f.Close())
}
