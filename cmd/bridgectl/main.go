// Command bridgectl is the minimal research-phase CLI (S4-0). It talks to the
// bridge over HTTP only; see internal/cli for the commands and exit codes.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/lorendw7/kyudai-llm-context-bridge/internal/cli"
)

const defaultBaseURL = "http://127.0.0.1:8080"

func main() {
	baseURL := os.Getenv("BRIDGE_URL")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	// Ctrl-C stops the wait, not the turn: the server keeps it (exit 6).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli.Run(ctx, os.Args[1:], cli.Config{
		BaseURL: baseURL,
		Token:   os.Getenv("BRIDGE_TOKEN"),
		Stdin:   os.Stdin,
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
	})
	stop()
	os.Exit(code)
}
