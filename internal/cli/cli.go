// Package cli is the minimal research-phase client (S4-0). It reaches the
// bridge only over HTTP, through the same routes other people's programs use.
//
// Shapes decided by the user on 2026-12-21 (PLAN.md decision log, S4-0):
// a separate program, cmd/bridgectl, with its logic here; send requires
// --model every time; the server API is unchanged. Exit codes follow the
// proposed table in PLAN.md ("Next model and the CLI").
package cli

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// Exit codes (PLAN.md, proposed table for S4-1 and S4-5; S4-0 uses all of them).
const (
	ExitOK           = 0 // success
	ExitTurnFailed   = 1 // the turn ended failed or cancelled
	ExitUsage        = 2 // invalid input, including a missing --model
	ExitNotFound     = 3 // authentication failure or not found
	ExitConflict     = 4 // conflict, busy or limit
	ExitUnavailable  = 5 // server unreachable or 503
	ExitUnresolved   = 6 // accepted, but the outcome is not known yet
	ExitIncompatible = 7 // a response this client cannot understand
)

const (
	maxContentBytes  = 64 << 10 // the server's submit body limit (L4-8)
	maxResponseBytes = 4 << 20
	// After the server accepted a turn, this many lookups in a row that never
	// reach it end the wait as unresolved.
	maxLookupFailures = 3
)

// Config is everything Run needs from outside. cmd/bridgectl fills it from
// the environment; tests fill it directly.
type Config struct {
	BaseURL      string // e.g. http://127.0.0.1:8080
	Token        string // from BRIDGE_TOKEN only; never a flag, never printed
	HTTP         *http.Client
	Stdin        io.Reader
	Stdout       io.Writer
	Stderr       io.Writer
	PollInterval time.Duration // between lookups while send waits
	WaitTimeout  time.Duration // send gives up waiting after this, exit 6
	NewRequestID func() string // nil means a random ID
}

// Run executes one command and returns its exit code.
func Run(ctx context.Context, args []string, cfg Config) int {
	if cfg.Stdout == nil {
		cfg.Stdout = io.Discard
	}
	if cfg.Stderr == nil {
		cfg.Stderr = io.Discard
	}
	if len(args) == 0 {
		writeUsage(cfg.Stderr)
		return ExitUsage
	}
	if args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		writeUsage(cfg.Stdout)
		return ExitOK
	}

	c, err := newClient(cfg)
	if err != nil {
		fmt.Fprintln(cfg.Stderr, "error:", err)
		return ExitUsage
	}

	switch args[0] {
	case "session":
		if len(args) < 2 || args[1] != "new" {
			fmt.Fprintln(cfg.Stderr, "error: the only session command is \"session new\"")
			return ExitUsage
		}
		return c.sessionNew(ctx, args[2:])
	case "send":
		return c.send(ctx, args[1:])
	case "show":
		return c.show(ctx, args[1:])
	default:
		fmt.Fprintf(cfg.Stderr, "error: unknown command %q\n", escapeControl(args[0]))
		writeUsage(cfg.Stderr)
		return ExitUsage
	}
}

func writeUsage(w io.Writer) {
	fmt.Fprint(w, `usage:
  bridgectl session new
  bridgectl send --session ID --model MODEL [--request-id ID] TEXT|-
  bridgectl show --session ID

environment:
  BRIDGE_URL    server address (default http://127.0.0.1:8080)
  BRIDGE_TOKEN  access token (required; there is no token flag)

Results go to stdout; request IDs, progress and errors go to stderr.
exit codes: 0 ok, 1 failed or cancelled, 2 invalid input, 3 unauthorized or
not found, 4 conflict or busy, 5 unreachable, 6 outcome unknown, 7 incompatible
`)
}

type client struct {
	cfg  Config
	base *url.URL
}

func newClient(cfg Config) (*client, error) {
	if cfg.Token == "" {
		return nil, errors.New("BRIDGE_TOKEN is not set")
	}
	base, err := url.Parse(strings.TrimRight(cfg.BaseURL, "/"))
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" ||
		base.User != nil || base.RawQuery != "" || base.Fragment != "" {
		return nil, errors.New("BRIDGE_URL must be an http or https address such as http://127.0.0.1:8080")
	}
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{Timeout: 30 * time.Second}
	}
	if cfg.Stdin == nil {
		cfg.Stdin = strings.NewReader("")
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 500 * time.Millisecond
	}
	if cfg.WaitTimeout <= 0 {
		cfg.WaitTimeout = 10 * time.Minute
	}
	if cfg.NewRequestID == nil {
		cfg.NewRequestID = randomRequestID
	}
	return &client{cfg: cfg, base: base}, nil
}

func randomRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("crypto/rand failed: " + err.Error())
	}
	return "cli-" + hex.EncodeToString(b[:])
}

// Wire shapes. Unknown fields are ignored so the server may add fields;
// an unknown turn state is not ignored (see send).

type sessionResponse struct {
	ID string `json:"id"`
}

type messageResponse struct {
	Seq       uint64 `json:"seq"`
	RequestID string `json:"request_id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	TurnState string `json:"turn_state"`
}

type turnResponse struct {
	SessionID string           `json:"session_id"`
	RequestID string           `json:"request_id"`
	ModelID   string           `json:"model_id"`
	State     string           `json:"state"`
	Answer    *messageResponse `json:"answer"`
	// FailureCode is absent unless the server knows why the turn failed (S2-4).
	FailureCode string `json:"failure_code"`
}

type conversationResponse struct {
	SessionID string            `json:"session_id"`
	Messages  []messageResponse `json:"messages"`
}

type apiError struct {
	Code      string `json:"code"`
	RequestID string `json:"request_id"`
	Retryable bool   `json:"retryable"`
	State     string `json:"state"`
}

// errTooLarge marks a response body over maxResponseBytes.
var errTooLarge = errors.New("response is too large")

// call sends one request. A non-nil error means no usable HTTP response
// arrived (or its body was unreadable); status codes are the caller's.
func (c *client) call(ctx context.Context, method, path string, body any) (int, []byte, error) {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		reader = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, c.base.String()+path, reader)
	if err != nil {
		return 0, nil, err
	}
	request.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.cfg.HTTP.Do(request)
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		return 0, nil, err
	}
	if len(data) > maxResponseBytes {
		return response.StatusCode, nil, errTooLarge
	}
	return response.StatusCode, data, nil
}

// exitForStatus maps an unexpected HTTP status to an exit code.
func exitForStatus(status int) int {
	switch status {
	case http.StatusBadRequest, http.StatusRequestEntityTooLarge, http.StatusUnprocessableEntity:
		return ExitUsage
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
		return ExitNotFound
	case http.StatusConflict, http.StatusTooManyRequests:
		return ExitConflict
	case http.StatusServiceUnavailable:
		return ExitUnavailable
	default:
		return ExitIncompatible
	}
}

// reportStatus writes the server's error code to stderr and returns the exit
// code for status. It never echoes the request or the token.
func (c *client) reportStatus(status int, data []byte) int {
	var envelope apiError
	detail := ""
	if json.Unmarshal(data, &envelope) == nil && envelope.Code != "" {
		detail = " " + escapeControl(envelope.Code)
		if envelope.State != "" {
			detail += " (state " + escapeControl(envelope.State) + ")"
		}
		if envelope.Retryable {
			detail += ", retryable"
		}
	}
	fmt.Fprintf(c.cfg.Stderr, "error: server answered HTTP %d%s\n", status, detail)
	return exitForStatus(status)
}

func (c *client) reportUnreachable(err error) int {
	if errors.Is(err, errTooLarge) {
		fmt.Fprintln(c.cfg.Stderr, "error: the server's response is too large")
		return ExitIncompatible
	}
	fmt.Fprintln(c.cfg.Stderr, "error: could not reach the server:", escapeControl(redact(err.Error(), c.cfg.Token)))
	return ExitUnavailable
}

func (c *client) incompatible(what string) int {
	fmt.Fprintln(c.cfg.Stderr, "error: incompatible response:", what)
	return ExitIncompatible
}

func newFlags(name string, stderr io.Writer) *flag.FlagSet {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	return flags
}

func (c *client) sessionNew(ctx context.Context, args []string) int {
	flags := newFlags("session new", c.cfg.Stderr)
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		if err == nil {
			fmt.Fprintln(c.cfg.Stderr, "error: session new takes no arguments")
		}
		return ExitUsage
	}

	status, data, err := c.call(ctx, http.MethodPost, "/v1/sessions",
		map[string]string{"schema_version": "1", "policy_id": "full-history-v1"})
	if err != nil {
		return c.reportUnreachable(err)
	}
	if status != http.StatusCreated {
		return c.reportStatus(status, data)
	}
	var session sessionResponse
	if json.Unmarshal(data, &session) != nil || session.ID == "" {
		return c.incompatible("session without an id")
	}
	fmt.Fprintln(c.cfg.Stdout, escapeControl(session.ID))
	return ExitOK
}

func (c *client) send(ctx context.Context, args []string) int {
	flags := newFlags("send", c.cfg.Stderr)
	sessionID := flags.String("session", "", "session ID")
	modelID := flags.String("model", "", "model ID (required in S4-0)")
	requestID := flags.String("request-id", "", "reuse an ID to replay a request whose outcome was lost")
	if err := flags.Parse(args); err != nil {
		return ExitUsage
	}
	switch {
	case strings.TrimSpace(*sessionID) == "":
		fmt.Fprintln(c.cfg.Stderr, "error: --session is required")
		return ExitUsage
	case strings.TrimSpace(*modelID) == "":
		fmt.Fprintln(c.cfg.Stderr, "error: --model is required")
		return ExitUsage
	case flags.NArg() != 1:
		fmt.Fprintln(c.cfg.Stderr, "error: send takes exactly one TEXT argument, or - to read standard input")
		return ExitUsage
	}

	content, code := c.readContent(flags.Arg(0))
	if code != ExitOK {
		return code
	}
	if *requestID == "" {
		*requestID = c.cfg.NewRequestID()
	}

	// The ID goes out before the request, so it is known even if the reply
	// is lost: replaying with the same ID and text returns the same turn.
	fmt.Fprintf(c.cfg.Stderr, "session_id: %s\nrequest_id: %s\n",
		escapeControl(*sessionID), escapeControl(*requestID))

	submitPath := "/v1/sessions/" + url.PathEscape(*sessionID) + "/messages"
	status, data, err := c.call(ctx, http.MethodPost, submitPath, map[string]string{
		"schema_version": "1",
		"request_id":     *requestID,
		"model_id":       *modelID,
		"content":        content,
	})
	if err != nil {
		code := c.reportUnreachable(err)
		if code == ExitUnavailable {
			fmt.Fprintln(c.cfg.Stderr, "hint: the server may or may not have accepted it; send again with --request-id and the same text")
		}
		return code
	}
	if status != http.StatusAccepted && status != http.StatusOK {
		return c.reportStatus(status, data)
	}
	var turn turnResponse
	if json.Unmarshal(data, &turn) != nil || turn.RequestID != *requestID {
		return c.incompatible("the accepted turn does not carry this request ID")
	}
	return c.wait(ctx, *sessionID, turn)
}

func (c *client) readContent(arg string) (string, int) {
	content := arg
	if arg == "-" {
		data, err := io.ReadAll(io.LimitReader(c.cfg.Stdin, maxContentBytes+1))
		if err != nil {
			fmt.Fprintln(c.cfg.Stderr, "error: could not read standard input:", err)
			return "", ExitUsage
		}
		content = string(data)
	}
	switch {
	case len(content) > maxContentBytes:
		fmt.Fprintf(c.cfg.Stderr, "error: the text is over %d bytes\n", maxContentBytes)
		return "", ExitUsage
	case !utf8.ValidString(content):
		fmt.Fprintln(c.cfg.Stderr, "error: the text is not valid UTF-8")
		return "", ExitUsage
	case strings.TrimSpace(content) == "":
		fmt.Fprintln(c.cfg.Stderr, "error: the text is empty")
		return "", ExitUsage
	}
	return content, ExitOK
}

// wait polls the lookup route until the turn settles. Once the server has
// accepted the turn, not learning its outcome is exit 6, never a failure:
// the turn exists and can be looked up or replayed later.
func (c *client) wait(ctx context.Context, sessionID string, turn turnResponse) int {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.WaitTimeout)
	defer cancel()
	lookupPath := "/v1/sessions/" + url.PathEscape(sessionID) + "/turns/" + url.PathEscape(turn.RequestID)
	failures := 0

	for {
		switch turn.State {
		case "complete":
			if turn.Answer == nil {
				return c.incompatible("a complete turn without an answer")
			}
			c.writeText(turn.Answer.Content)
			return ExitOK
		case "failed", "cancelled":
			fmt.Fprintf(c.cfg.Stderr, "turn %s\n", turn.State)
			if turn.FailureCode == "context_too_long" {
				fmt.Fprintln(c.cfg.Stderr, "reason: the conversation is too long for the model; nothing was removed from it")
			} else if turn.FailureCode != "" {
				fmt.Fprintf(c.cfg.Stderr, "reason: %s\n", escapeControl(turn.FailureCode))
			}
			return ExitTurnFailed
		case "memory_pending", "recovery_required":
			fmt.Fprintf(c.cfg.Stderr, "turn %s: the outcome is not settled yet\n", turn.State)
			return ExitUnresolved
		case "accepted", "generating", "answer_saved":
			// still running
		default:
			// An unknown state name stops the client (PLAN.md, API).
			return c.incompatible("unknown turn state " + strconvQuote(turn.State))
		}

		select {
		case <-ctx.Done():
			return c.unresolved("stopped waiting")
		case <-time.After(c.cfg.PollInterval):
		}

		status, data, err := c.call(ctx, http.MethodGet, lookupPath, nil)
		if err != nil {
			if ctx.Err() != nil {
				return c.unresolved("stopped waiting")
			}
			if errors.Is(err, errTooLarge) {
				return c.reportUnreachable(err)
			}
			failures++
			if failures >= maxLookupFailures {
				return c.unresolved("lost contact with the server")
			}
			continue
		}
		if status != http.StatusOK {
			c.reportStatus(status, data)
			failures++
			if failures < maxLookupFailures && (status >= 500 || status == http.StatusTooManyRequests) {
				continue
			}
			return c.unresolved("could not look up the outcome")
		}
		failures = 0
		var next turnResponse
		if json.Unmarshal(data, &next) != nil || next.RequestID != turn.RequestID {
			return c.incompatible("the looked-up turn does not carry this request ID")
		}
		turn = next
	}
}

func (c *client) unresolved(why string) int {
	fmt.Fprintf(c.cfg.Stderr, "%s before the turn settled; the server keeps it. Look it up later or send again with the same --request-id and text\n", why)
	return ExitUnresolved
}

func (c *client) show(ctx context.Context, args []string) int {
	flags := newFlags("show", c.cfg.Stderr)
	sessionID := flags.String("session", "", "session ID")
	if err := flags.Parse(args); err != nil {
		return ExitUsage
	}
	if strings.TrimSpace(*sessionID) == "" || flags.NArg() != 0 {
		fmt.Fprintln(c.cfg.Stderr, "error: show takes only --session ID")
		return ExitUsage
	}

	status, data, err := c.call(ctx, http.MethodGet, "/v1/sessions/"+url.PathEscape(*sessionID)+"/messages", nil)
	if err != nil {
		return c.reportUnreachable(err)
	}
	if status != http.StatusOK {
		return c.reportStatus(status, data)
	}
	var conversation conversationResponse
	if json.Unmarshal(data, &conversation) != nil {
		return c.incompatible("the conversation is not valid JSON")
	}
	for _, m := range conversation.Messages {
		fmt.Fprintf(c.cfg.Stdout, "#%d %s %s [%s]\n", m.Seq,
			escapeControl(m.Role), escapeControl(m.RequestID), escapeControl(m.TurnState))
		c.writeText(m.Content)
	}
	return ExitOK
}

// writeText prints model or user text with control characters escaped and
// one final newline.
func (c *client) writeText(text string) {
	text = escapeControl(text)
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	io.WriteString(c.cfg.Stdout, text)
}

// escapeControl makes text safe to print: C0 and C1 control characters
// (other than newline and tab) and DEL become \xNN, so a model's answer
// cannot move the cursor, recolor or rewrite the terminal.
func escapeControl(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\n' || r == '\t':
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f):
			fmt.Fprintf(&b, `\x%02x`, r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func strconvQuote(s string) string { return fmt.Sprintf("%q", s) }

// redact removes the token from a message before it is printed, in case a
// transport error ever echoes a header.
func redact(message, token string) string {
	if token == "" {
		return message
	}
	return strings.ReplaceAll(message, token, "[token]")
}
