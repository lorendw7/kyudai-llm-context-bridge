package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/lorendw7/kyudai-llm-context-bridge/internal/ollama"
)

const (
	ollamaURLVariable = "BRIDGE_OLLAMA_URL"
	defaultOllamaURL  = "http://127.0.0.1:11434"
)

// chatFunc is the one call the bridge needs from Ollama. ollama.Client.Chat
// satisfies it; tests pass a function instead of starting a server.
type chatFunc func(ctx context.Context, model string, messages []ollama.ChatMessage, limits ollama.Limits) (ollama.Reply, error)

// ollamaModelClient implements ModelClient on top of internal/ollama. It only
// converts types: provider types never leave this file (S2-3).
type ollamaModelClient struct {
	chat chatFunc
}

func (c ollamaModelClient) Generate(ctx context.Context, request GenerateRequest) (GenerateResult, error) {
	messages := make([]ollama.ChatMessage, 0, len(request.Messages))
	for _, m := range request.Messages {
		switch m.Role {
		case MessageRoleUser, MessageRoleAssistant:
			messages = append(messages, ollama.ChatMessage{Role: string(m.Role), Content: m.Content})
		default:
			return GenerateResult{}, fmt.Errorf("message %s has unsupported role %q", m.ID, m.Role)
		}
	}

	reply, err := c.chat(ctx, request.ModelID, messages, ollama.Limits{
		OutputTokens:  request.MaxOutputTokens,
		ContextTokens: request.ContextTokens,
	})
	if errors.Is(err, ollama.ErrContextExceeded) {
		return GenerateResult{}, fmt.Errorf("%w: %w", ErrContextTooLong, err)
	}
	if err != nil {
		return GenerateResult{}, err
	}
	return GenerateResult{
		Content:      reply.Content,
		InputTokens:  reply.InputTokens,
		OutputTokens: reply.OutputTokens,
		UsageKnown:   reply.UsageKnown,
		Truncated:    reply.Truncated,
	}, nil
}

// ollamaFromEnvironment builds the model client from BRIDGE_OLLAMA_URL, or
// the local default. Only http on a loopback IP address is accepted.
func ollamaFromEnvironment() (ModelClient, error) {
	raw := os.Getenv(ollamaURLVariable)
	if raw == "" {
		raw = defaultOllamaURL
	}
	client, err := ollama.NewClient(raw, nil)
	if err != nil {
		return nil, err
	}
	return ollamaModelClient{chat: client.Chat}, nil
}
