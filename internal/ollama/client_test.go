package ollama

// S2-3 client tests against a fake Ollama server (httptest). No real model is
// started and nothing leaves the machine. These tests also need
// decodeChatResponse, so they pass once the user has written it.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var history = []ChatMessage{
	{Role: "user", Content: "The deadline is the 12th."},
	{Role: "assistant", Content: "Noted: the 12th."},
	{Role: "user", Content: "Correction: it is the 15th. What is the deadline?"},
}

func fakeServer(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := NewClient(server.URL, server.Client())
	if err != nil {
		t.Fatalf("NewClient(%q) error = %v", server.URL, err)
	}
	return client
}

func TestChatSendsTheAgreedRequest(t *testing.T) {
	var got map[string]any
	client := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/chat" {
			t.Errorf("request = %s %s, want POST /api/chat", r.Method, r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q", ct)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode request: %v", err)
		}
		io.WriteString(w, goodBody)
	})

	reply, err := client.Chat(context.Background(), model, history, Limits{OutputTokens: 128, ContextTokens: 8192})
	if err != nil {
		t.Fatalf("Chat() error = %v", err)
	}
	if reply.Content != "The deadline is the 15th." || !reply.UsageKnown {
		t.Fatalf("Chat() = %+v", reply)
	}

	if got["model"] != model || got["stream"] != false || got["think"] != false {
		t.Fatalf("model/stream/think = %v/%v/%v, want %s/false/false", got["model"], got["stream"], got["think"], model)
	}
	if got["truncate"] != false || got["shift"] != false {
		t.Fatalf("truncate/shift = %v/%v, want both false: nothing may be dropped silently", got["truncate"], got["shift"])
	}
	options, _ := got["options"].(map[string]any)
	if options["num_predict"] != float64(128) || options["num_ctx"] != float64(8192) {
		t.Fatalf("options = %v, want num_predict 128 and num_ctx 8192", got["options"])
	}
	messages, _ := got["messages"].([]any)
	if len(messages) != len(history) {
		t.Fatalf("messages = %v, want %d entries in order", messages, len(history))
	}
	for i, m := range messages {
		entry := m.(map[string]any)
		if entry["role"] != history[i].Role || entry["content"] != history[i].Content {
			t.Fatalf("message %d = %v, want %+v", i, entry, history[i])
		}
	}
}

func TestChatOmitsOptionsWithoutOutputLimit(t *testing.T) {
	var raw []byte
	client := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ = io.ReadAll(r.Body)
		io.WriteString(w, goodBody)
	})
	if _, err := client.Chat(context.Background(), model, history, Limits{}); err != nil {
		t.Fatalf("Chat() error = %v", err)
	}
	if strings.Contains(string(raw), "options") {
		t.Fatalf("request = %s, want no options when the limit is 0", raw)
	}
}

func TestChatPassesDecodeErrorsThrough(t *testing.T) {
	client := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"model":"llama3:8b","message":{"role":"assistant","content":"Ok."},"done":true}`)
	})
	_, err := client.Chat(context.Background(), model, history, Limits{})
	if !errors.Is(err, ErrModelMismatch) {
		t.Fatalf("Chat() error = %v, want ErrModelMismatch", err)
	}
}

func TestChatReportsStatusWithoutEchoingTheBody(t *testing.T) {
	client := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"error":"model \"qwen3:8b\" not found, try pulling it first","prompt":"SECRET-PROMPT"}`)
	})
	_, err := client.Chat(context.Background(), model, history, Limits{})
	if !errors.Is(err, ErrUnexpectedStatus) {
		t.Fatalf("Chat() error = %v, want ErrUnexpectedStatus", err)
	}
	if !strings.Contains(err.Error(), "404") || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("error = %q, want the status and Ollama's error text", err)
	}
	if strings.Contains(err.Error(), "SECRET-PROMPT") {
		t.Fatalf("error = %q, must not echo the rest of the body", err)
	}
}

// The bodies are what Ollama v0.40.25 returned on 2026-12-25 (S2-4).
func TestChatReportsMessagesThatDoNotFit(t *testing.T) {
	for _, body := range []string{
		`{"error":"the prompt is longer than the context length currently available to the model; shorten the prompt, adjust the context length in settings, or use a model with a longer context length"}`,
		`{"error":"request (931 tokens) exceeds the available context size (512 tokens), try increasing it"}`,
	} {
		client := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, body)
		})
		_, err := client.Chat(context.Background(), model, history, Limits{ContextTokens: 512})
		if !errors.Is(err, ErrContextExceeded) {
			t.Fatalf("%s: Chat() error = %v, want ErrContextExceeded", body, err)
		}
	}

	other := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"error":"invalid options"}`)
	})
	_, err := other.Chat(context.Background(), model, history, Limits{})
	if !errors.Is(err, ErrUnexpectedStatus) || errors.Is(err, ErrContextExceeded) {
		t.Fatalf("another 400: error = %v, want only ErrUnexpectedStatus", err)
	}
}

func TestChatStopsAtTheContextDeadline(t *testing.T) {
	release := make(chan struct{})
	client := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	defer close(release)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := client.Chat(ctx, model, history, Limits{})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Chat() error = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("Chat() returned after %v, want soon after the deadline", elapsed)
	}
}

func TestChatStopsWhenCancelled(t *testing.T) {
	var calls atomic.Int32
	release := make(chan struct{})
	client := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	// Runs before the server's cleanup, so a handler that never sees the
	// hang-up cannot keep server.Close waiting.
	defer close(release)
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(20 * time.Millisecond); cancel() }()
	_, err := client.Chat(ctx, model, history, Limits{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Chat() error = %v, want context.Canceled", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("server saw %d calls, want 1 (no retry)", calls.Load())
	}
}

func TestChatRejectsOversizedResponse(t *testing.T) {
	client := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"model":"qwen3:8b","message":{"role":"assistant","content":"`)
		io.WriteString(w, strings.Repeat("a", maxResponseBytes))
		io.WriteString(w, `"},"done":true}`)
	})
	_, err := client.Chat(context.Background(), model, history, Limits{})
	if !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("Chat() error = %v, want ErrResponseTooLarge", err)
	}
}

func TestChatRefusesBadArgumentsWithoutCalling(t *testing.T) {
	var calls atomic.Int32
	client := fakeServer(t, func(w http.ResponseWriter, r *http.Request) { calls.Add(1) })
	if _, err := client.Chat(context.Background(), model, nil, Limits{}); !errors.Is(err, ErrNoMessages) {
		t.Fatalf("no messages: error = %v, want ErrNoMessages", err)
	}
	if _, err := client.Chat(context.Background(), model, history, Limits{OutputTokens: -1}); !errors.Is(err, ErrInvalidLimits) {
		t.Fatalf("negative limit: error = %v, want ErrInvalidLimits", err)
	}
	if calls.Load() != 0 {
		t.Fatalf("server saw %d calls, want 0", calls.Load())
	}
}

func TestNewClientAcceptsOnlyLoopbackHTTP(t *testing.T) {
	good := []string{"http://127.0.0.1:11434", "http://127.0.0.1:11434/", "http://[::1]:11434"}
	for _, raw := range good {
		if _, err := NewClient(raw, nil); err != nil {
			t.Errorf("NewClient(%q) error = %v, want ok", raw, err)
		}
	}
	bad := []string{
		"",
		"127.0.0.1:11434",
		"https://127.0.0.1:11434",
		"http://localhost:11434",   // a name could resolve elsewhere
		"http://192.168.1.5:11434", // another machine
		"http://0.0.0.0:11434",
		"http://127.0.0.1",            // no port
		"http://127.0.0.1:11434/api",  // a path
		"http://u:p@127.0.0.1:11434",  // credentials
		"http://127.0.0.1:11434/?x=1", // a query
	}
	for _, raw := range bad {
		if _, err := NewClient(raw, nil); !errors.Is(err, ErrInvalidBaseURL) {
			t.Errorf("NewClient(%q) error = %v, want ErrInvalidBaseURL", raw, err)
		}
	}
}

// The conversation goes only to the checked loopback address, even when that
// server answers with a redirect.
func TestChatDoesNotFollowRedirects(t *testing.T) {
	reached := false
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
	defer other.Close()
	client := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	})

	_, err := client.Chat(context.Background(), "m", []ChatMessage{{Role: "user", Content: "synthetic"}}, Limits{})
	if reached || !errors.Is(err, ErrUnexpectedStatus) {
		t.Fatalf("redirect target reached: %v, error: %v; want false and ErrUnexpectedStatus", reached, err)
	}
}

// The cut falls inside a three-byte character, which is dropped whole.
func TestLongErrorTextIsCutTo200Bytes(t *testing.T) {
	kept := strings.Repeat("a", 199)
	client := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, `{"error":"`+kept+`長 and the rest"}`)
	})
	_, err := client.Chat(context.Background(), model, history, Limits{})
	if !errors.Is(err, ErrUnexpectedStatus) || !strings.HasSuffix(err.Error(), "("+kept+")") {
		t.Fatalf("error = %q, want the first 199 bytes and nothing after them", err)
	}
}
