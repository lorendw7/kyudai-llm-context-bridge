// Package ollama talks to a local Ollama server over its HTTP API. It is the
// first package extracted from cmd/bridge (S2-3): its types stay here, and
// cmd/bridge converts them to its own Message and GenerateResult.
package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
)

// maxResponseBytes bounds how much of a response is read. A non-streaming
// answer is one JSON object; 4 MiB is far above any answer the bridge asks for.
const maxResponseBytes = 4 << 20

var (
	ErrUnexpectedStatus = errors.New("ollama: unexpected HTTP status")
	ErrResponseTooLarge = errors.New("ollama: response too large")
	ErrInvalidBaseURL   = errors.New("ollama: base URL must be http on a loopback IP address")
	ErrNoMessages       = errors.New("ollama: at least one message is required")
	ErrInvalidLimits    = errors.New("ollama: token limits must not be negative")
	ErrContextExceeded  = errors.New("ollama: the messages exceed the context size")
)

// ChatMessage is one entry of the history sent to /api/chat.
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Limits bounds one call. A zero leaves Ollama's own setting in place.
type Limits struct {
	OutputTokens  int // num_predict
	ContextTokens int // num_ctx, for the messages and the answer together
}

type chatOptions struct {
	NumPredict int `json:"num_predict,omitempty"`
	NumCtx     int `json:"num_ctx,omitempty"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
	Think    bool          `json:"think"`
	Truncate bool          `json:"truncate"`
	Shift    bool          `json:"shift"`
	Options  *chatOptions  `json:"options,omitempty"`
}

// Client calls one Ollama server. It is safe for concurrent use.
type Client struct {
	chatURL string
	http    *http.Client
}

// NewClient accepts only http on a loopback IP address, such as
// http://127.0.0.1:11434: prompts never leave the machine in the research
// phase. The HTTP client carries no timeout of its own; the caller's context
// deadline (the executor's generation deadline) bounds each call.
func NewClient(baseURL string, httpClient *http.Client) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Scheme != "http" || u.User != nil ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return nil, ErrInvalidBaseURL
	}
	ip := net.ParseIP(u.Hostname())
	if ip == nil || !ip.IsLoopback() || u.Port() == "" {
		return nil, ErrInvalidBaseURL
	}
	own := http.Client{}
	if httpClient != nil {
		own = *httpClient
	}
	// A redirect is never followed: it could carry the prompt elsewhere.
	own.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{
		chatURL: "http://" + u.Host + "/api/chat",
		http:    &own,
	}, nil
}

// Chat sends the history to model and waits for one complete answer.
// Messages that exceed the context give ErrContextExceeded; none are dropped.
func (c *Client) Chat(
	ctx context.Context,
	model string,
	messages []ChatMessage,
	limits Limits,
) (Reply, error) {
	if len(messages) == 0 {
		return Reply{}, ErrNoMessages
	}
	if limits.OutputTokens < 0 || limits.ContextTokens < 0 {
		return Reply{}, ErrInvalidLimits
	}

	request := chatRequest{
		Model:    model,
		Messages: messages,
		Stream:   false,
		Think:    false, // S2-3, 2026-12-18: no reasoning text in answers or history
		// S2-4, 2026-12-25: by default Ollama silently drops the oldest
		// messages (truncate), or the oldest tokens while answering (shift).
		Truncate: false,
		Shift:    false,
	}
	if limits != (Limits{}) {
		request.Options = &chatOptions{NumPredict: limits.OutputTokens, NumCtx: limits.ContextTokens}
	}
	payload, err := json.Marshal(request)
	if err != nil {
		return Reply{}, err
	}

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, c.chatURL, bytes.NewReader(payload))
	if err != nil {
		return Reply{}, err
	}
	httpRequest.Header.Set("Content-Type", "application/json")

	response, err := c.http.Do(httpRequest)
	if err != nil {
		// The context error comes first, so errors.Is(err,
		// context.DeadlineExceeded) holds after a generation timeout.
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Reply{}, ctxErr
		}
		return Reply{}, fmt.Errorf("ollama: request failed: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Reply{}, ctxErr
		}
		return Reply{}, fmt.Errorf("ollama: reading response: %w", err)
	}
	if len(body) > maxResponseBytes {
		return Reply{}, ErrResponseTooLarge
	}

	if response.StatusCode != http.StatusOK {
		// Only the status and Ollama's short error text are kept; the body
		// is never echoed whole, so a prompt cannot leak through an error.
		text := errorText(body)
		if response.StatusCode == http.StatusBadRequest && isContextError(text) {
			return Reply{}, fmt.Errorf("%w %s", ErrContextExceeded, text)
		}
		return Reply{}, fmt.Errorf("%w: %d %s", ErrUnexpectedStatus, response.StatusCode, text)
	}

	return decodeChatResponse(body, model)
}

// isContextError recognizes Ollama's refusal of messages that do not fit. Both
// wordings were seen with v0.40.25 on 2026-12-25: the first when truncate and
// shift are both false, as here, and the second when only truncate is. If a
// later version changes them, the turn still fails, only without its reason.
func isContextError(text string) bool {
	return strings.Contains(text, "longer than the context length") ||
		strings.Contains(text, "exceeds the available context size")
}

// errorText returns Ollama's {"error": "..."} message, cut to 200 bytes, or
// nothing when the body has no such field.
func errorText(body []byte) string {
	var e struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &e) != nil || e.Error == "" {
		return ""
	}
	text := strings.ToValidUTF8(e.Error, "")
	if len(text) > 200 {
		text = strings.ToValidUTF8(text[:200], "")
	}
	return "(" + text + ")"
}
