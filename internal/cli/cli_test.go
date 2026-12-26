package cli

// S4-0 unit tests against a test-only fake server. The acceptance test with
// the real handler (A -> B -> A) is cmd/bridge/cli_acceptance_test.go.
// Only synthetic tokens and text are used.

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

const testToken = "synthetic-cli-token"

type result struct {
	code   int
	stdout string
	stderr string
}

func run(t *testing.T, baseURL string, stdin string, args ...string) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), args, Config{
		BaseURL:      baseURL,
		Token:        testToken,
		Stdin:        strings.NewReader(stdin),
		Stdout:       &stdout,
		Stderr:       &stderr,
		PollInterval: time.Millisecond,
		WaitTimeout:  2 * time.Second,
		NewRequestID: func() string { return "req-fixed" },
	})
	r := result{code: code, stdout: stdout.String(), stderr: stderr.String()}
	if strings.Contains(r.stdout, testToken) || strings.Contains(r.stderr, testToken) {
		t.Fatalf("the token appeared in the output: %+v", r)
	}
	return r
}

// fakeServer records requests and answers with handle.
type fakeServer struct {
	mu       sync.Mutex
	requests []recorded
}

type recorded struct {
	method, path, auth string
	body               map[string]any
}

func newFake(t *testing.T, handle func(w http.ResponseWriter, r *http.Request, n int)) (*httptest.Server, *fakeServer) {
	t.Helper()
	f := &fakeServer{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		data, _ := io.ReadAll(r.Body)
		if len(data) > 0 {
			_ = json.Unmarshal(data, &body)
		}
		f.mu.Lock()
		f.requests = append(f.requests, recorded{r.Method, r.URL.EscapedPath(), r.Header.Get("Authorization"), body})
		n := len(f.requests)
		f.mu.Unlock()
		handle(w, r, n)
	}))
	t.Cleanup(server.Close)
	return server, f
}

func (f *fakeServer) all() []recorded {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]recorded(nil), f.requests...)
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	io.WriteString(w, body)
}

func turnJSON(state, answer string) string {
	turn := map[string]any{"session_id": "s1", "request_id": "req-fixed", "model_id": "model-a", "state": state}
	if answer != "" {
		turn["answer"] = map[string]any{"seq": 2, "request_id": "req-fixed", "role": "assistant", "content": answer, "turn_state": state}
	}
	data, _ := json.Marshal(turn)
	return string(data)
}

func noServer(t *testing.T) string {
	t.Helper()
	server, f := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
	})
	t.Cleanup(func() {
		if got := f.all(); len(got) != 0 {
			t.Errorf("%d requests sent; want none", len(got))
		}
	})
	return server.URL
}

func TestRunRejectsInvalidInputWithoutSending(t *testing.T) {
	cases := map[string][]string{
		"no command":            {},
		"unknown command":       {"delete"},
		"session without new":   {"session"},
		"session new with args": {"session", "new", "extra"},
		"send without --model":  {"send", "--session", "s1", "hello"},
		"send without session":  {"send", "--model", "model-a", "hello"},
		"send without text":     {"send", "--session", "s1", "--model", "model-a"},
		"send with two texts":   {"send", "--session", "s1", "--model", "model-a", "a", "b"},
		"send with blank text":  {"send", "--session", "s1", "--model", "model-a", " \n"},
		"no token flag exists":  {"send", "--token", "x", "--session", "s1", "--model", "model-a", "hi"},
		"show without session":  {"show"},
		"show with extra args":  {"show", "--session", "s1", "x"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			r := run(t, noServer(t), "", args...)
			if r.code != ExitUsage {
				t.Fatalf("exit = %d, stderr %q; want %d", r.code, r.stderr, ExitUsage)
			}
			if r.stdout != "" {
				t.Fatalf("stdout = %q; want nothing on invalid input", r.stdout)
			}
		})
	}
}

func TestRunRequiresTokenAndValidURL(t *testing.T) {
	var stderr bytes.Buffer
	if code := Run(context.Background(), []string{"show", "--session", "s1"},
		Config{BaseURL: "http://127.0.0.1:1", Stderr: &stderr}); code != ExitUsage {
		t.Fatalf("without token: exit %d; want %d", code, ExitUsage)
	}
	if !strings.Contains(stderr.String(), "BRIDGE_TOKEN") {
		t.Fatalf("stderr = %q; want it to name BRIDGE_TOKEN", stderr.String())
	}
	for _, bad := range []string{"", "127.0.0.1:8080", "ftp://host", "http://user:pw@host", "http://host/?q=1"} {
		if code := Run(context.Background(), []string{"show", "--session", "s1"},
			Config{BaseURL: bad, Token: testToken}); code != ExitUsage {
			t.Fatalf("BRIDGE_URL %q: exit %d; want %d", bad, code, ExitUsage)
		}
	}
}

func TestSessionNewPrintsOnlyTheID(t *testing.T) {
	server, f := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, http.StatusCreated, `{"id":"s-123","policy_id":"full-history-v1","revision":0,"created_at":"2026-12-21T00:00:00Z","future_field":1}`)
	})
	r := run(t, server.URL, "", "session", "new")
	if r.code != ExitOK || r.stdout != "s-123\n" {
		t.Fatalf("result = %+v; want exit 0 and only the ID on stdout", r)
	}
	got := f.all()[0]
	if got.method != "POST" || got.path != "/v1/sessions" || got.auth != "Bearer "+testToken {
		t.Fatalf("request = %+v", got)
	}
	if got.body["schema_version"] != "1" || got.body["policy_id"] != "full-history-v1" {
		t.Fatalf("body = %v", got.body)
	}
}

func TestSendWaitsForTheAnswer(t *testing.T) {
	server, f := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		switch n {
		case 1:
			writeJSON(w, http.StatusAccepted, turnJSON("accepted", ""))
		case 2:
			writeJSON(w, http.StatusOK, turnJSON("generating", ""))
		default:
			writeJSON(w, http.StatusOK, turnJSON("complete", "The deadline is the 15th."))
		}
	})
	r := run(t, server.URL, "", "send", "--session", "s1", "--model", "model-a", "When is it due?")
	if r.code != ExitOK || r.stdout != "The deadline is the 15th.\n" {
		t.Fatalf("result = %+v; want exit 0 and only the answer on stdout", r)
	}
	if !strings.Contains(r.stderr, "request_id: req-fixed") || !strings.Contains(r.stderr, "session_id: s1") {
		t.Fatalf("stderr = %q; want the session and request IDs", r.stderr)
	}
	requests := f.all()
	submit := requests[0]
	if submit.method != "POST" || submit.path != "/v1/sessions/s1/messages" {
		t.Fatalf("submit = %+v", submit)
	}
	want := map[string]any{"schema_version": "1", "request_id": "req-fixed", "model_id": "model-a", "content": "When is it due?"}
	for k, v := range want {
		if submit.body[k] != v {
			t.Fatalf("submit body = %v; want %v", submit.body, want)
		}
	}
	if len(submit.body) != len(want) {
		t.Fatalf("submit body has extra fields: %v", submit.body)
	}
	for _, lookup := range requests[1:] {
		if lookup.method != "GET" || lookup.path != "/v1/sessions/s1/turns/req-fixed" {
			t.Fatalf("lookup = %+v", lookup)
		}
	}
}

func TestSendReadsStandardInputAndReusesRequestID(t *testing.T) {
	server, f := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, http.StatusOK, strings.ReplaceAll(turnJSON("complete", "Same turn."), "req-fixed", "req-old"))
	})
	r := run(t, server.URL, "Line one.\nLine two.\n", "send", "--session", "s1", "--model", "model-a", "--request-id", "req-old", "-")
	if r.code != ExitOK || r.stdout != "Same turn.\n" {
		t.Fatalf("result = %+v", r)
	}
	body := f.all()[0].body
	if body["request_id"] != "req-old" || body["content"] != "Line one.\nLine two.\n" {
		t.Fatalf("body = %v; want the reused ID and stdin text unchanged", body)
	}
}

func TestSendRejectsOversizedStandardInput(t *testing.T) {
	r := run(t, noServer(t), strings.Repeat("x", maxContentBytes+1), "send", "--session", "s1", "--model", "model-a", "-")
	if r.code != ExitUsage {
		t.Fatalf("exit = %d; want %d", r.code, ExitUsage)
	}
}

func TestSendExitCodeFollowsTheTurnState(t *testing.T) {
	cases := []struct {
		state string
		want  int
	}{
		{"failed", ExitTurnFailed},
		{"cancelled", ExitTurnFailed},
		{"memory_pending", ExitUnresolved},
		{"recovery_required", ExitUnresolved},
		{"brand_new_state", ExitIncompatible},
	}
	for _, tc := range cases {
		t.Run(tc.state, func(t *testing.T) {
			server, _ := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
				if n == 1 {
					writeJSON(w, http.StatusAccepted, turnJSON("accepted", ""))
					return
				}
				writeJSON(w, http.StatusOK, turnJSON(tc.state, ""))
			})
			r := run(t, server.URL, "", "send", "--session", "s1", "--model", "model-a", "hi")
			if r.code != tc.want || r.stdout != "" {
				t.Fatalf("result = %+v; want exit %d and empty stdout", r, tc.want)
			}
		})
	}
}

func TestSendCompleteWithoutAnswerIsIncompatible(t *testing.T) {
	server, _ := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, http.StatusOK, turnJSON("complete", ""))
	})
	if r := run(t, server.URL, "", "send", "--session", "s1", "--model", "model-a", "hi"); r.code != ExitIncompatible {
		t.Fatalf("result = %+v; want %d", r, ExitIncompatible)
	}
}

func TestHTTPStatusesMapToExitCodes(t *testing.T) {
	cases := []struct {
		status int
		body   string
		want   int
	}{
		{401, `{"code":"unauthorized","retryable":false}`, ExitNotFound},
		{404, `{"code":"session_not_found","retryable":false}`, ExitNotFound},
		{409, `{"code":"session_busy","request_id":"req-fixed","retryable":false}`, ExitConflict},
		{413, `{"code":"request_too_large","retryable":false}`, ExitUsage},
		{422, `{"code":"model_not_allowed","request_id":"req-fixed","retryable":false}`, ExitUsage},
		{429, `{"code":"limit","retryable":true}`, ExitConflict},
		{503, `{"code":"executor_full","retryable":true}`, ExitUnavailable},
		{500, `not json`, ExitIncompatible},
		{418, ``, ExitIncompatible},
	}
	for _, tc := range cases {
		server, _ := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
			writeJSON(w, tc.status, tc.body)
		})
		for _, args := range [][]string{
			{"session", "new"},
			{"send", "--session", "s1", "--model", "model-a", "hi"},
			{"show", "--session", "s1"},
		} {
			r := run(t, server.URL, "", args...)
			if r.code != tc.want || r.stdout != "" {
				t.Fatalf("%d on %v: result = %+v; want exit %d and empty stdout", tc.status, args, r, tc.want)
			}
		}
	}
}

func TestUnreachableServerIsExit5(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	url := server.URL
	server.Close()
	for _, args := range [][]string{
		{"session", "new"},
		{"send", "--session", "s1", "--model", "model-a", "hi"},
		{"show", "--session", "s1"},
	} {
		if r := run(t, url, "", args...); r.code != ExitUnavailable {
			t.Fatalf("%v: result = %+v; want %d", args, r, ExitUnavailable)
		}
	}
}

// The case the user predicted on 2026-12-21: the server accepted the turn,
// then the connection is lost while waiting. The outcome is unknown, not
// failed, so the exit code is 6 and the request ID is on stderr.
func TestLostContactAfterAcceptanceIsUnresolved(t *testing.T) {
	var server *httptest.Server
	server, _ = newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		if n == 1 {
			writeJSON(w, http.StatusAccepted, turnJSON("accepted", ""))
			return
		}
		// Drop the connection without an HTTP response.
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			t.Error("cannot hijack")
			return
		}
		conn, _, err := hijacker.Hijack()
		if err == nil {
			conn.Close()
		}
	})
	r := run(t, server.URL, "", "send", "--session", "s1", "--model", "model-a", "hi")
	if r.code != ExitUnresolved {
		t.Fatalf("result = %+v; want %d", r, ExitUnresolved)
	}
	if !strings.Contains(r.stderr, "request_id: req-fixed") {
		t.Fatalf("stderr = %q; want the request ID for a later lookup", r.stderr)
	}
}

func TestWaitTimeoutIsUnresolved(t *testing.T) {
	server, _ := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		status := http.StatusOK
		if n == 1 {
			status = http.StatusAccepted
		}
		writeJSON(w, status, turnJSON("generating", ""))
	})
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"send", "--session", "s1", "--model", "model-a", "hi"}, Config{
		BaseURL: server.URL, Token: testToken, Stdout: &stdout, Stderr: &stderr,
		PollInterval: time.Millisecond, WaitTimeout: 50 * time.Millisecond,
		NewRequestID: func() string { return "req-fixed" },
	})
	if code != ExitUnresolved || stdout.Len() != 0 {
		t.Fatalf("exit = %d, stdout %q; want %d and nothing", code, stdout.String(), ExitUnresolved)
	}
}

func TestShowPrintsEveryMessageWithItsState(t *testing.T) {
	server, f := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, http.StatusOK, `{"session_id":"s1","revision":3,"messages":[
			{"id":"m1","seq":1,"request_id":"r1","role":"user","content":"Due the 12th.","created_at":"2026-12-21T00:00:00Z","turn_state":"complete"},
			{"id":"m2","seq":2,"request_id":"r1","role":"assistant","content":"Noted.","created_at":"2026-12-21T00:00:01Z","turn_state":"complete"},
			{"id":"m3","seq":3,"request_id":"r2","role":"user","content":"Hello?","created_at":"2026-12-21T00:00:02Z","turn_state":"failed"}]}`)
	})
	r := run(t, server.URL, "", "show", "--session", "s1")
	want := "#1 user r1 [complete]\nDue the 12th.\n#2 assistant r1 [complete]\nNoted.\n#3 user r2 [failed]\nHello?\n"
	if r.code != ExitOK || r.stdout != want {
		t.Fatalf("result = %+v;\nwant stdout %q", r, want)
	}
	if got := f.all()[0]; got.method != "GET" || got.path != "/v1/sessions/s1/messages" {
		t.Fatalf("request = %+v", got)
	}
}

func TestPathSegmentsAreEscaped(t *testing.T) {
	server, f := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, http.StatusOK, `{"session_id":"x","messages":[]}`)
	})
	run(t, server.URL, "", "show", "--session", "a/../b?c")
	if got := f.all()[0].path; got != "/v1/sessions/a%2F..%2Fb%3Fc/messages" {
		t.Fatalf("path = %q; want the session ID as one escaped segment", got)
	}
}

func TestAnswersCannotControlTheTerminal(t *testing.T) {
	answer := "red\x1b[31m bell\a cr\r c1\u009b keep\ttab\nand 日本語"
	server, _ := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, http.StatusOK, turnJSON("complete", answer))
	})
	r := run(t, server.URL, "", "send", "--session", "s1", "--model", "model-a", "hi")
	want := `red\x1b[31m bell\x07 cr\x0d c1\x9b keep` + "\ttab\nand 日本語\n"
	if r.code != ExitOK || r.stdout != want {
		t.Fatalf("stdout = %q;\nwant %q", r.stdout, want)
	}
}

func TestHelpGoesToStdout(t *testing.T) {
	r := run(t, noServer(t), "", "help")
	if r.code != ExitOK || !strings.Contains(r.stdout, "bridgectl send") {
		t.Fatalf("result = %+v", r)
	}
}

// README: once accepted, not learning the outcome is exit 6. A lookup that
// fails for a moment is tried again.
func TestLookupErrorsAfterAcceptance(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		times  int // lookups that fail before one succeeds
		want   int
	}{
		{"one 503", 503, 1, ExitOK},
		{"one 500", 500, 1, ExitOK},
		{"one 429", 429, 1, ExitOK},
		{"503 every time", 503, 99, ExitUnresolved},
		{"404", 404, 1, ExitUnresolved},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, _ := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
				switch {
				case n == 1:
					writeJSON(w, http.StatusAccepted, turnJSON("accepted", ""))
				case n <= 1+tc.times:
					writeJSON(w, tc.status, `{"code":"synthetic","retryable":false}`)
				default:
					writeJSON(w, http.StatusOK, turnJSON("complete", "The 15th."))
				}
			})
			if r := run(t, server.URL, "", "send", "--session", "s1", "--model", "model-a", "hi"); r.code != tc.want {
				t.Fatalf("exit %d; want %d; stderr %q", r.code, tc.want, r.stderr)
			}
		})
	}
}

// The session ID is part of the URL, and a transport error quotes the URL. A
// token pasted there by mistake must not be printed; run checks that too.
func TestTransportErrorDoesNotShowTheToken(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	url := server.URL
	server.Close()
	r := run(t, url, "", "show", "--session", testToken)
	if r.code != ExitUnavailable || !strings.Contains(r.stderr, "[token]") {
		t.Fatalf("result = %+v; want exit %d and [token] in its place", r, ExitUnavailable)
	}
}

func TestShortLossOfContactIsSurvived(t *testing.T) {
	server, _ := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
		switch n {
		case 1:
			writeJSON(w, http.StatusAccepted, turnJSON("accepted", ""))
		case 2, 3:
			panic(http.ErrAbortHandler) // drop the connection without a response
		default:
			writeJSON(w, http.StatusOK, turnJSON("complete", "Still here."))
		}
	})
	r := run(t, server.URL, "", "send", "--session", "s1", "--model", "model-a", "hi")
	if r.code != ExitOK || !strings.Contains(r.stdout, "Still here.") {
		t.Fatalf("result = %+v; want exit %d and the answer", r, ExitOK)
	}
}

func TestReplyForAnotherRequestIsIncompatible(t *testing.T) {
	other := strings.ReplaceAll(turnJSON("complete", "Not yours."), "req-fixed", "req-other")
	for wrongAt, want := range map[int]string{1: "the accepted turn", 2: "the looked-up turn"} {
		server, _ := newFake(t, func(w http.ResponseWriter, r *http.Request, n int) {
			if n < wrongAt {
				writeJSON(w, http.StatusAccepted, turnJSON("accepted", ""))
				return
			}
			writeJSON(w, http.StatusOK, other)
		})
		r := run(t, server.URL, "", "send", "--session", "s1", "--model", "model-a", "hi")
		if r.code != ExitIncompatible || r.stdout != "" || !strings.Contains(r.stderr, want) {
			t.Errorf("reply %d: result = %+v; want exit %d, no answer and %q", wrongAt, r, ExitIncompatible, want)
		}
	}
}
