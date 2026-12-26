// Command bridgerun is the experiment runner (S5-1). So far it only writes and
// checks the manifest of a run; replaying conversations is S5-2. See
// internal/manifest for the commands, the fields and the exit codes.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/lorendw7/kyudai-llm-context-bridge/internal/manifest"
)

const defaultOllamaURL = "http://127.0.0.1:11434" // the bridge's default

func main() {
	ollamaURL := os.Getenv("BRIDGE_OLLAMA_URL")
	if ollamaURL == "" {
		ollamaURL = defaultOllamaURL
	}
	runner, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: cannot find this program's own file:", err)
		os.Exit(manifest.ExitUsage)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := manifest.Run(ctx, os.Args[1:], manifest.Config{
		OllamaURL:  ollamaURL,
		RunnerPath: runner,
		Stdout:     os.Stdout,
		Stderr:     os.Stderr,
	})
	stop()
	os.Exit(code)
}
