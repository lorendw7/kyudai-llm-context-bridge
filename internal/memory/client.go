// Package memory calls the Python memory worker over loopback HTTP (S3-1).
// The contract is in PLAN.md ("Contract with the memory worker"), and its
// examples are in contracts/memory-v1.json, which the Go and Python tests
// both read.
package memory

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
)

const (
	schemaVersion    = "1"
	minTokenLength   = 16
	maxResponseBytes = 4 << 20
)

var (
	ErrInvalidBaseURL   = errors.New("memory: base URL must be http on a loopback IP address")
	ErrInvalidToken     = errors.New("memory: token must be at least 16 visible ASCII characters")
	ErrInvalidResponse  = errors.New("memory: response does not follow the contract")
	ErrResponseTooLarge = errors.New("memory: response too large")
)

// Scope says whose memory a request is about. The bridge fills it in from
// the authenticated caller and the owned session, never from client input.
type Scope struct {
	LabID     string `json:"lab_id"`
	UserID    string `json:"user_id"`
	SessionID string `json:"session_id"`
}

// SourceMessage is one original message to remember.
type SourceMessage struct {
	ID      string `json:"id"`
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Memory is one remembered item and the messages it came from.
type Memory struct {
	ID        string   `json:"id"`
	Text      string   `json:"text"`
	SourceIDs []string `json:"source_ids"`
}

// Error is a refusal by the worker. Any other error from an Ingest or Delete
// that was sent leaves the outcome unknown: send it again with the same
// operation ID and content, and the worker will not write twice.
type Error struct {
	Status    int
	Code      string
	Retryable bool
}

func (e *Error) Error() string {
	return fmt.Sprintf("memory: worker refused: %d %s", e.Status, e.Code)
}

// Client calls one worker. It is safe for concurrent use. It has no timeout
// of its own: the caller's context bounds each call.
type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

// NewClient accepts only http on a loopback IP address with a port.
func NewClient(baseURL, token string) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Scheme != "http" || u.User != nil ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return nil, ErrInvalidBaseURL
	}
	ip := net.ParseIP(u.Hostname())
	if ip == nil || !ip.IsLoopback() || u.Port() == "" {
		return nil, ErrInvalidBaseURL
	}
	if len(token) < minTokenLength {
		return nil, ErrInvalidToken
	}
	for _, b := range []byte(token) {
		if b < '!' || b > '~' {
			return nil, ErrInvalidToken
		}
	}
	return &Client{
		baseURL: "http://" + u.Host,
		token:   token,
		// A redirect is never followed: it could carry the content elsewhere.
		http: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
	}, nil
}

// common is in every request.
type common struct {
	SchemaVersion string `json:"schema_version"`
	Scope         Scope  `json:"scope"`
}

// Ingest remembers messages and waits until the worker has finished.
func (c *Client) Ingest(ctx context.Context, scope Scope, operationID string, messages []SourceMessage) ([]Memory, error) {
	return c.memories(ctx, "ingest", struct {
		common
		OperationID string          `json:"operation_id"`
		Messages    []SourceMessage `json:"messages"`
	}{common{schemaVersion, scope}, operationID, messages})
}

// Search returns at most limit memories related to query, best first.
func (c *Client) Search(ctx context.Context, scope Scope, query string, limit int) ([]Memory, error) {
	return c.memories(ctx, "search", struct {
		common
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}{common{schemaVersion, scope}, query, limit})
}

// List returns every memory in the scope.
func (c *Client) List(ctx context.Context, scope Scope) ([]Memory, error) {
	return c.memories(ctx, "list", common{schemaVersion, scope})
}

// Delete removes every memory in the scope and returns how many there were.
func (c *Client) Delete(ctx context.Context, scope Scope, operationID string) (int, error) {
	var reply struct {
		SchemaVersion string `json:"schema_version"`
		Deleted       *int   `json:"deleted"`
	}
	err := c.call(ctx, "delete", struct {
		common
		OperationID string `json:"operation_id"`
	}{common{schemaVersion, scope}, operationID}, &reply)
	if err != nil {
		return 0, err
	}
	if reply.SchemaVersion != schemaVersion || reply.Deleted == nil || *reply.Deleted < 0 {
		return 0, ErrInvalidResponse
	}
	return *reply.Deleted, nil
}

func (c *Client) memories(ctx context.Context, operation string, request any) ([]Memory, error) {
	var reply struct {
		SchemaVersion string   `json:"schema_version"`
		Memories      []Memory `json:"memories"`
	}
	if err := c.call(ctx, operation, request, &reply); err != nil {
		return nil, err
	}
	if reply.SchemaVersion != schemaVersion || reply.Memories == nil {
		return nil, ErrInvalidResponse
	}
	for _, m := range reply.Memories {
		if m.ID == "" || m.Text == "" || len(m.SourceIDs) == 0 {
			return nil, ErrInvalidResponse // a memory without a source cannot be traced
		}
	}
	return reply.Memories, nil
}

// call sends one request and decodes a 200 body into reply. Errors never
// contain the token or any content.
func (c *Client) call(ctx context.Context, operation string, request, reply any) error {
	payload, err := json.Marshal(request)
	if err != nil {
		return err
	}
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/"+operation, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("Authorization", "Bearer "+c.token)

	response, err := c.http.Do(httpRequest)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		return fmt.Errorf("memory: request failed: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		return fmt.Errorf("memory: reading response: %w", err)
	}
	if len(body) > maxResponseBytes {
		return ErrResponseTooLarge
	}

	if response.StatusCode != http.StatusOK {
		var refusal struct {
			Code      string `json:"code"`
			Retryable bool   `json:"retryable"`
		}
		if json.Unmarshal(body, &refusal) != nil || refusal.Code == "" || len(refusal.Code) > 64 {
			return fmt.Errorf("%w: status %d", ErrInvalidResponse, response.StatusCode)
		}
		return &Error{Status: response.StatusCode, Code: refusal.Code, Retryable: refusal.Retryable}
	}
	if json.Unmarshal(body, reply) != nil {
		return ErrInvalidResponse
	}
	return nil
}
