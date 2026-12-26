package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"unicode"
	"unicode/utf8"
)

// ErrContextTooLong means the conversation, or the conversation plus its
// answer, does not fit the model's context. Nothing is ever cut silently (S2-4).
var ErrContextTooLong = errors.New("the conversation does not fit the model's context")

const (
	contextTokensVariable = "BRIDGE_CONTEXT_TOKENS"
	defaultContextTokens  = 8192
	minContextTokens      = 512

	// The chat template ("envelope") as measured in S2-2 for one message with
	// both chosen models: 12 tokens, split here into 5 per message and 7 once.
	tokensPerMessage = 5
	tokensPerRequest = 7

	// Only a conversation estimated at over twice the limit is refused without
	// asking Ollama. Anything closer is counted exactly by Ollama.
	refuseAtTimesLimit = 2
)

// estimateTokens guesses how many tokens the model will read. A digit counts as
// one token, and so does a non-ASCII character outside the Latin, Greek and
// Cyrillic scripts. Four other characters count as one, and a run of spaces as
// a single character. It is a guess: the exact count exists only after the
// model has read it, and Ollama refuses what a low guess lets through.
func estimateTokens(messages []Message) int {
	total := tokensPerRequest
	for _, m := range messages {
		single, other, last := 0, 0, rune(0)
		for _, r := range m.Content {
			switch {
			case r == ' ' && last == ' ': // a run of spaces is about one token
			case r >= '0' && r <= '9', r >= utf8.RuneSelf && !unicode.In(r, unicode.Latin, unicode.Cyrillic, unicode.Greek):
				single++
			default:
				other++
			}
			last = r
		}
		total += tokensPerMessage + single + (other+3)/4
	}
	return total
}

// budgetClient checks the size of a conversation around another ModelClient:
// a cheap estimate before sending, and the runtime's exact refusal after.
type budgetClient struct {
	inner         ModelClient
	contextTokens int
	logf          func(format string, args ...any)
}

func (c budgetClient) Generate(ctx context.Context, request GenerateRequest) (GenerateResult, error) {
	estimate := estimateTokens(request.Messages)
	if estimate > refuseAtTimesLimit*c.contextTokens {
		c.logf("tokens: model=%s estimated=%d limit=%d refused before sending", request.ModelID, estimate, c.contextTokens)
		return GenerateResult{}, fmt.Errorf("%w: about %d tokens, limit %d", ErrContextTooLong, estimate, c.contextTokens)
	}

	request.ContextTokens = c.contextTokens
	result, err := c.inner.Generate(ctx, request)
	if err != nil {
		if errors.Is(err, ErrContextTooLong) {
			c.logf("tokens: model=%s estimated=%d limit=%d refused by the runtime: %v", request.ModelID, estimate, c.contextTokens, err)
		}
		return GenerateResult{}, err
	}

	if result.UsageKnown {
		c.logf("tokens: model=%s estimated=%d actual=%d difference=%+d limit=%d",
			request.ModelID, estimate, result.InputTokens, estimate-result.InputTokens, c.contextTokens)
	} else {
		c.logf("tokens: model=%s estimated=%d actual=unknown limit=%d", request.ModelID, estimate, c.contextTokens)
	}

	// Without an output limit an answer is only cut off when the context is
	// full, so half an answer is a failure too, not a complete turn.
	if result.Truncated && request.MaxOutputTokens == 0 {
		return GenerateResult{}, fmt.Errorf("%w: no room left to finish the answer", ErrContextTooLong)
	}
	return result, nil
}

func contextTokensFromEnvironment() (int, error) {
	raw := os.Getenv(contextTokensVariable)
	if raw == "" {
		return defaultContextTokens, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < minContextTokens {
		return 0, fmt.Errorf("%s must be a whole number of at least %d", contextTokensVariable, minContextTokens)
	}
	return n, nil
}

// withBudget puts the size check in front of a model client.
func withBudget(inner ModelClient, contextTokens int) ModelClient {
	return budgetClient{inner: inner, contextTokens: contextTokens, logf: log.Printf}
}
