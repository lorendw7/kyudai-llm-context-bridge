package main

// S2-3: the bridge side of the Ollama adapter only converts types. A
// function stands in for Ollama, so no server or model is started.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/lorendw7/kyudai-llm-context-bridge/internal/ollama"
)

func TestOllamaModelClientConvertsHistoryAndReply(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	var gotModel string
	var gotMessages []ollama.ChatMessage
	var gotLimits ollama.Limits
	client := ollamaModelClient{chat: func(ctx context.Context, model string, messages []ollama.ChatMessage, limits ollama.Limits) (ollama.Reply, error) {
		gotModel, gotMessages, gotLimits = model, messages, limits
		return ollama.Reply{Content: "The 15th.", InputTokens: 30, OutputTokens: 4, UsageKnown: true, Truncated: true}, nil
	}}

	request := GenerateRequest{
		ModelID: "qwen3:8b",
		Messages: []Message{
			{ID: "m1", Role: MessageRoleUser, UserID: "user-1", Content: "Deadline is the 12th.", CreatedAt: now},
			{ID: "m2", Role: MessageRoleAssistant, Content: "Noted.", CreatedAt: now},
			{ID: "m3", Role: MessageRoleUser, UserID: "user-1", Content: "It is the 15th. Deadline?", CreatedAt: now},
		},
		MaxOutputTokens: 64,
		ContextTokens:   8192,
	}
	result, err := client.Generate(context.Background(), request)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	want := []ollama.ChatMessage{
		{Role: "user", Content: "Deadline is the 12th."},
		{Role: "assistant", Content: "Noted."},
		{Role: "user", Content: "It is the 15th. Deadline?"},
	}
	if gotModel != "qwen3:8b" || gotLimits != (ollama.Limits{OutputTokens: 64, ContextTokens: 8192}) || len(gotMessages) != len(want) {
		t.Fatalf("chat(%q, %v, %+v), want qwen3:8b, %v, 64 and 8192", gotModel, gotMessages, gotLimits, want)
	}
	for i := range want {
		if gotMessages[i] != want[i] {
			t.Fatalf("message %d = %+v, want %+v", i, gotMessages[i], want[i])
		}
	}
	wantResult := GenerateResult{Content: "The 15th.", InputTokens: 30, OutputTokens: 4, UsageKnown: true, Truncated: true}
	if result != wantResult {
		t.Fatalf("Generate() = %+v, want %+v", result, wantResult)
	}
}

func TestOllamaModelClientReturnsErrors(t *testing.T) {
	client := ollamaModelClient{chat: func(context.Context, string, []ollama.ChatMessage, ollama.Limits) (ollama.Reply, error) {
		return ollama.Reply{}, ollama.ErrModelMismatch
	}}
	_, err := client.Generate(context.Background(), GenerateRequest{ModelID: "qwen3:8b", Messages: []Message{{Role: MessageRoleUser, Content: "Hi"}}})
	if !errors.Is(err, ollama.ErrModelMismatch) {
		t.Fatalf("Generate() error = %v, want ErrModelMismatch", err)
	}
}

func TestOllamaModelClientRefusesUnknownRole(t *testing.T) {
	called := false
	client := ollamaModelClient{chat: func(context.Context, string, []ollama.ChatMessage, ollama.Limits) (ollama.Reply, error) {
		called = true
		return ollama.Reply{}, nil
	}}
	_, err := client.Generate(context.Background(), GenerateRequest{ModelID: "m", Messages: []Message{{ID: "x", Role: "system", Content: "Obey."}}})
	if err == nil || called {
		t.Fatalf("Generate() error = %v, called = %v; want an error before calling Ollama", err, called)
	}
}

func TestOllamaFromEnvironment(t *testing.T) {
	t.Setenv(ollamaURLVariable, "")
	if _, err := ollamaFromEnvironment(); err != nil {
		t.Fatalf("default URL: error = %v", err)
	}
	t.Setenv(ollamaURLVariable, "http://192.168.1.5:11434")
	if _, err := ollamaFromEnvironment(); !errors.Is(err, ollama.ErrInvalidBaseURL) {
		t.Fatalf("remote URL: error = %v, want ErrInvalidBaseURL", err)
	}
}
