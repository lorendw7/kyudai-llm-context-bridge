package ollama

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Reply is one finished answer from Ollama's /api/chat, in this package's own
// terms. cmd/bridge converts it to GenerateResult.
type Reply struct {
	Content      string
	InputTokens  int  // prompt_eval_count
	OutputTokens int  // eval_count
	UsageKnown   bool // false when either count is missing (S2-3, 2026-12-18)
	Truncated    bool // done_reason == "length" (S2-3, 2026-12-18)
}

var (
	ErrMalformedResponse = errors.New("ollama: malformed response")
	ErrModelMismatch     = errors.New("ollama: response is from another model")
	ErrIncomplete        = errors.New("ollama: response is not done")
	ErrEmptyAnswer       = errors.New("ollama: empty answer")
)

type ollamaResponse struct {
	Model   string `json:"model"`
	Message struct {
		Content string `json:"content"`
		Role    string `json:"role"`
	} `json:"message"`
	Done            bool   `json:"Done"`
	DoneReason      string `json:"done_reason"`
	PromptEvalCount *int   `json:"prompt_eval_count"`
	EvalCount       *int   `json:"eval_count"`
}

// decodeChatResponse turns one non-streaming /api/chat response body into a
// Reply, or says why the body cannot be trusted.
//
// Core item, written by the user (S2-3, authorship changed 2026-12-18).
// The rules are fixed by decode_test.go.
func decodeChatResponse(body []byte, wantModel string) (Reply, error) {
	var o ollamaResponse
	if err := json.Unmarshal(body, &o); err != nil {
		return Reply{}, fmt.Errorf("%w : %v", ErrMalformedResponse, err)
	}

	if o.Message.Role != "assistant" {
		return Reply{}, ErrMalformedResponse
	}

	if o.Model != wantModel {
		return Reply{}, ErrModelMismatch
	}

	if !o.Done {
		return Reply{}, ErrIncomplete
	}

	if strings.TrimSpace(o.Message.Content) == "" {
		return Reply{}, ErrEmptyAnswer
	}

	if o.EvalCount != nil && *o.EvalCount < 0 {
		return Reply{}, ErrMalformedResponse
	}
	if o.PromptEvalCount != nil && *o.PromptEvalCount < 0 {
		return Reply{}, ErrMalformedResponse
	}

	reply := Reply{
		Content:   o.Message.Content,
		Truncated: o.DoneReason == "length",
	}

	if o.EvalCount != nil && o.PromptEvalCount != nil {
		reply.UsageKnown = true
		reply.InputTokens = *o.PromptEvalCount
		reply.OutputTokens = *o.EvalCount
	}

	return reply, nil
}
