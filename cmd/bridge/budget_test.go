package main

// S2-4: a conversation that does not fit fails with a reason, and nothing is
// removed from it. A function stands in for the model; none is started.

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lorendw7/kyudai-llm-context-bridge/internal/cli"
	"github.com/lorendw7/kyudai-llm-context-bridge/internal/ollama"
)

type modelFunc func(context.Context, GenerateRequest) (GenerateResult, error)

func (f modelFunc) Generate(ctx context.Context, r GenerateRequest) (GenerateResult, error) {
	return f(ctx, r)
}

func userMessages(contents ...string) []Message {
	var messages []Message
	for _, c := range contents {
		messages = append(messages, Message{Role: MessageRoleUser, Content: c})
	}
	return messages
}

// The measured column is prompt_eval_count from Genkai job 7911137
// (2026-12-25, think=false), the larger of Qwen3.8 27B and Gemma 4 31B.
func TestEstimateIsCloseToTheMeasuredCounts(t *testing.T) {
	english := "The report deadline is November 15."
	tests := []struct {
		text     string
		measured int
	}{
		{"The report deadline is November 12. Reply in one short sentence.", 28},
		{"Hello.", 15},
		{english, 22},
		{"締切は11月15日です。", 24},
		{"截止日是11月15日。", 23},
		{strings.TrimSpace(strings.Repeat(english+" ", 10)), 103},
	}
	for _, tt := range tests {
		got := estimateTokens(userMessages(tt.text))
		if got < tt.measured-1 || got > tt.measured*5/4 {
			t.Errorf("estimate for %.20q = %d, measured %d; want within -1 and +25%%", tt.text, got, tt.measured)
		}
	}
}

func TestBudgetRefusesOnlyTheClearlyTooLongBeforeSending(t *testing.T) {
	const limit = 100
	// Digits count one each, so the estimate is 12 + the number of digits.
	for _, tt := range []struct {
		digits   int
		wantSent bool
	}{{10, true}, {188, true}, {189, false}} {
		sent := false
		var logged string
		client := budgetClient{contextTokens: limit,
			logf: func(format string, args ...any) { logged = fmt.Sprintf(format, args...) },
			inner: modelFunc(func(_ context.Context, r GenerateRequest) (GenerateResult, error) {
				sent = true
				if r.ContextTokens != limit || len(r.Messages) != 1 || len(r.Messages[0].Content) != tt.digits {
					t.Errorf("the model received %+v; want everything, and limit %d", r, limit)
				}
				return GenerateResult{Content: "Ok.", InputTokens: 20, OutputTokens: 2, UsageKnown: true}, nil
			})}
		_, err := client.Generate(context.Background(), GenerateRequest{ModelID: "m", Messages: userMessages(strings.Repeat("7", tt.digits))})
		if sent != tt.wantSent || errors.Is(err, ErrContextTooLong) == tt.wantSent {
			t.Errorf("%d digits: sent = %v, error = %v; want sent = %v", tt.digits, sent, err, tt.wantSent)
		}
		if strings.Contains(logged, "777") || !strings.Contains(logged, fmt.Sprintf("estimated=%d", 12+tt.digits)) {
			t.Errorf("log = %q; want the numbers and never the text", logged)
		}
		if tt.wantSent && !strings.Contains(logged, fmt.Sprintf("actual=20 difference=%+d", 12+tt.digits-20)) {
			t.Errorf("log = %q; want the estimate compared with the actual count", logged)
		}
	}
}

func TestAnswerCutOffByAFullContextFails(t *testing.T) {
	cut := modelFunc(func(context.Context, GenerateRequest) (GenerateResult, error) {
		return GenerateResult{Content: "The deadline is", Truncated: true}, nil
	})
	client := budgetClient{inner: cut, contextTokens: 100, logf: t.Logf}
	request := GenerateRequest{ModelID: "m", Messages: userMessages("Hi")}
	if _, err := client.Generate(context.Background(), request); !errors.Is(err, ErrContextTooLong) {
		t.Fatalf("no output limit: error = %v, want ErrContextTooLong", err)
	}
	// With an output limit, stopping there is what the caller asked for.
	request.MaxOutputTokens = 3
	if result, err := client.Generate(context.Background(), request); err != nil || !result.Truncated {
		t.Fatalf("with an output limit: %+v, %v; want the partial answer", result, err)
	}
}

func TestContextTokensFromEnvironment(t *testing.T) {
	for raw, want := range map[string]int{"": defaultContextTokens, "512": 512, "32768": 32768, "511": 0, "-1": 0, "8k": 0, " 8192": 0} {
		t.Setenv(contextTokensVariable, raw)
		got, err := contextTokensFromEnvironment()
		if got != want || (err == nil) != (want != 0) {
			t.Errorf("%q: %d, %v; want %d", raw, got, err, want)
		}
	}
}

// The whole path, as a person meets it: Ollama's refusal becomes a failed
// turn with its reason, and the earlier conversation is still complete.
func TestTooLongConversationIsAFailedTurnWithItsReason(t *testing.T) {
	calls := 0
	client := ollamaModelClient{chat: func(_ context.Context, _ string, messages []ollama.ChatMessage, limits ollama.Limits) (ollama.Reply, error) {
		calls++
		if limits.ContextTokens != 600 {
			t.Errorf("context limit = %d, want 600", limits.ContextTokens)
		}
		if len(messages) > 1 {
			return ollama.Reply{}, fmt.Errorf("%w (request (931 tokens) exceeds the available context size (600 tokens))", ollama.ErrContextExceeded)
		}
		return ollama.Reply{Content: "Noted: November 15.", InputTokens: 30, OutputTokens: 5, UsageKnown: true}, nil
	}}
	auth, err := NewTokenAuthenticator(map[string]Principal{ownerToken: {LabID: "lab-a", UserID: "user-1"}})
	if err != nil {
		t.Fatal(err)
	}
	allowlist, err := NewModelAllowlist([]string{"m"})
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewMemorySessionStoreWithLimit(2)
	if err != nil {
		t.Fatal(err)
	}
	executor, err := NewExecutor(store, budgetClient{inner: client, contextTokens: 600, logf: t.Logf}, 1, generationTimeout)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(executor.Close)
	server := httptest.NewServer(newAPIHandlerWithTurns(auth, allowlist, TurnService{store: store, executor: executor}))
	t.Cleanup(server.Close)

	id := strings.TrimSpace(runCLI(t, server.URL, "", "session", "new").stdout)
	correction := "Correction: the deadline is November 15."
	if r := runCLI(t, server.URL, "r1", "send", "--session", id, "--model", "m", correction); r.code != cli.ExitOK {
		t.Fatalf("short conversation: %+v", r)
	}
	// r2 is refused by Ollama's exact count, r3 by the estimate alone.
	for i, text := range []string{"When is it due?", strings.Repeat("長", 1300)} {
		requestID := fmt.Sprintf("r%d", i+2)
		r := runCLI(t, server.URL, requestID, "send", "--session", id, "--model", "m", text)
		if r.code != cli.ExitTurnFailed || r.stdout != "" || !strings.Contains(r.stderr, "too long") {
			t.Fatalf("%s: %+v; want exit %d, no answer and the reason", requestID, r, cli.ExitTurnFailed)
		}
		if turn, _ := store.GetTurn(id, requestID); turn.State != TurnStateFailed || turn.FailureCode != "context_too_long" {
			t.Fatalf("%s: stored turn %+v; want failed with context_too_long", requestID, turn)
		}
	}
	if calls != 2 {
		t.Errorf("Ollama was asked %d times, want 2: the estimate stops r3 first", calls)
	}
	shown := runCLI(t, server.URL, "", "show", "--session", id).stdout
	if !strings.Contains(shown, "[complete]\n"+correction+"\n") || !strings.Contains(shown, "Noted: November 15.") {
		t.Errorf("show = %.300q; want the earlier conversation untouched", shown)
	}
}
