package main

import (
	"context"
	"errors"
	"strings"
)

type CreateTurnRequest struct {
	SchemaVersion string `json:"schema_version"`
	RequestID     string `json:"request_id"`
	ModelID       string `json:"model_id"`
	Content       string `json:"content"`
}

func (r CreateTurnRequest) Validate() error {
	if r.SchemaVersion != "1" {
		return errors.New("unsupported schema version")
	}

	if strings.TrimSpace(r.RequestID) == "" {
		return errors.New("request ID is required")
	}

	// A path ending in /. or /.. is rewritten, so such a turn could not be
	// looked up or cancelled.
	if r.RequestID == "." || r.RequestID == ".." {
		return errors.New("request ID must not be . or ..")
	}

	if strings.TrimSpace(r.ModelID) == "" {
		return errors.New("model ID is required")
	}

	if strings.TrimSpace(r.Content) == "" {
		return errors.New("content is required")
	}

	return nil
}

type GenerateRequest struct {
	ModelID         string
	Messages        []Message
	MaxOutputTokens int
	ContextTokens   int // 0 leaves the runtime's own limit; set by budgetClient (S2-4)
}

type GenerateResult struct {
	Content      string
	InputTokens  int
	OutputTokens int
	// UsageKnown is false when the provider did not report both counts; the
	// counts are then 0 and must be read as missing, not as zero (S2-3).
	UsageKnown bool
	// Truncated is true when the answer stopped at the output limit (S2-3).
	// Both flags reach the turn record in S5-3.
	Truncated bool
}

type ModelClient interface {
	Generate(
		ctx context.Context,
		request GenerateRequest,
	) (GenerateResult, error)
}
