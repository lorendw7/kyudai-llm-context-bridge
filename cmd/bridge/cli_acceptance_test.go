package main

// S4-0 acceptance: can you hold the conversation through the entry other
// programs use? The minimal CLI (internal/cli) drives the real handler under
// httptest with synthetic models: A -> B -> A, then the conversation is shown.
// The token is never an argument and never appears in any output.

import (
	"bytes"
	"context"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lorendw7/kyudai-llm-context-bridge/internal/cli"
)

type cliRun struct {
	code           int
	stdout, stderr string
}

func runCLI(t *testing.T, baseURL string, requestID string, args ...string) cliRun {
	t.Helper()
	for _, arg := range args {
		if strings.Contains(arg, ownerToken) {
			t.Fatalf("the token was passed as an argument: %q", args)
		}
	}
	var stdout, stderr bytes.Buffer
	code := cli.Run(context.Background(), args, cli.Config{
		BaseURL:      baseURL,
		Token:        ownerToken,
		Stdout:       &stdout,
		Stderr:       &stderr,
		PollInterval: 2 * time.Millisecond,
		WaitTimeout:  2 * time.Second,
		NewRequestID: func() string { return requestID },
	})
	r := cliRun{code: code, stdout: stdout.String(), stderr: stderr.String()}
	if strings.Contains(r.stdout, ownerToken) || strings.Contains(r.stderr, ownerToken) {
		t.Fatalf("the token appeared in the output of %v", args)
	}
	return r
}

func TestCLISwitchBackToAThroughTheRealHandler(t *testing.T) {
	f := newTurnHTTPFixture(t, 2)
	server := httptest.NewServer(f.handler)
	t.Cleanup(server.Close)

	created := runCLI(t, server.URL, "", "session", "new")
	if created.code != cli.ExitOK {
		t.Fatalf("session new = %+v", created)
	}
	id := strings.TrimSuffix(created.stdout, "\n")
	if id == "" || strings.Contains(id, "\n") {
		t.Fatalf("session new stdout = %q; want one ID", created.stdout)
	}

	steps := []struct {
		requestID, model, text, answer string
	}{
		{"t1", "local-model-a", "The report deadline is November 12.", "Model A answer."},
		{"t2", "local-model-b", "Correction: the deadline is November 15.", "Model B answer."},
		{"t3", "local-model-a", "When is the report due?", "Model A answer."},
	}
	for _, step := range steps {
		r := runCLI(t, server.URL, step.requestID, "send", "--session", id, "--model", step.model, step.text)
		if r.code != cli.ExitOK || r.stdout != step.answer+"\n" {
			t.Fatalf("send %s = %+v; want exit 0 and %q", step.requestID, r, step.answer)
		}
		if !strings.Contains(r.stderr, "request_id: "+step.requestID) {
			t.Fatalf("send %s stderr = %q; want its request ID", step.requestID, r.stderr)
		}
	}

	// A read the whole conversation when it was switched back to.
	calls := f.models.recordedCalls()
	if len(calls) != 3 || calls[2].ModelID != "local-model-a" {
		t.Fatalf("calls = %d, last model %v; want 3 ending on local-model-a", len(calls), calls)
	}
	var read []string
	for _, m := range calls[2].Messages {
		read = append(read, m.Content)
	}
	want := []string{
		"The report deadline is November 12.", "Model A answer.",
		"Correction: the deadline is November 15.", "Model B answer.",
		"When is the report due?",
	}
	if !slices.Equal(read, want) {
		t.Fatalf("A read %q;\nwant %q", read, want)
	}

	shown := runCLI(t, server.URL, "", "show", "--session", id)
	wantShown := "#1 user t1 [complete]\nThe report deadline is November 12.\n" +
		"#2 assistant t1 [complete]\nModel A answer.\n" +
		"#3 user t2 [complete]\nCorrection: the deadline is November 15.\n" +
		"#4 assistant t2 [complete]\nModel B answer.\n" +
		"#5 user t3 [complete]\nWhen is the report due?\n" +
		"#6 assistant t3 [complete]\nModel A answer.\n"
	if shown.code != cli.ExitOK || shown.stdout != wantShown {
		t.Fatalf("show = %+v;\nwant stdout %q", shown, wantShown)
	}
}

func TestCLIExitCodesAgainstTheRealHandler(t *testing.T) {
	f := newTurnHTTPFixture(t, 2, "s1")
	server := httptest.NewServer(f.handler)
	t.Cleanup(server.Close)

	if r := runCLI(t, server.URL, "r1", "send", "--session", "s1", "--model", "local-model-down", "Hello."); r.code != cli.ExitTurnFailed {
		t.Fatalf("failing model: %+v; want exit %d", r, cli.ExitTurnFailed)
	}
	if r := runCLI(t, server.URL, "r2", "send", "--session", "s1", "--model", "not-allowed", "Hello."); r.code != cli.ExitUsage {
		t.Fatalf("model outside the allowlist: %+v; want exit %d", r, cli.ExitUsage)
	}
	if r := runCLI(t, server.URL, "r3", "send", "--session", "missing", "--model", "local-model-a", "Hello."); r.code != cli.ExitNotFound {
		t.Fatalf("missing session: %+v; want exit %d", r, cli.ExitNotFound)
	}
	// Reusing r1 with other text is a conflict, not a new turn.
	if r := runCLI(t, server.URL, "r1", "send", "--session", "s1", "--model", "local-model-a", "Other text."); r.code != cli.ExitConflict {
		t.Fatalf("reused ID with other text: %+v; want exit %d", r, cli.ExitConflict)
	}
	// Replaying r1 with the same text returns the same failed turn and no new call.
	before := len(f.models.recordedCalls())
	if r := runCLI(t, server.URL, "r1", "send", "--session", "s1", "--model", "local-model-down", "Hello."); r.code != cli.ExitTurnFailed {
		t.Fatalf("replay: %+v; want exit %d", r, cli.ExitTurnFailed)
	}
	if after := len(f.models.recordedCalls()); after != before {
		t.Fatalf("replay called the model again (%d -> %d)", before, after)
	}
}
