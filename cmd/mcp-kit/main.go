// Command mcp-kit serves file actions on a directory over stdio.
package main

import (
	"context"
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
		f, err := os.OpenFile(*journal, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return fmt.Errorf("journal: %w", err)
		}
		defer f.Close()
		hooks = append(hooks, mcpkit.Record(f))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return mcpkit.New(dir, hooks...).Run(ctx, &mcp.StdioTransport{})
}
