package memory

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

const testToken = "synthetic-worker-secret"

var testScope = Scope{LabID: "lab-a", UserID: "user-1", SessionID: "s1"}

type step struct {
	Name       string          `json:"name"`
	Operation  string          `json:"operation"`
	Request    json.RawMessage `json:"request"`
	Status     int             `json:"status"`
	Response   json.RawMessage `json:"response"`
	Token      string          `json:"token"`
	WorkerOnly bool            `json:"worker_only"`
}

// loadContract returns the shared steps that the Go client can send.
func loadContract(t *testing.T) (string, []step) {
	t.Helper()
	data, err := os.ReadFile("../../contracts/memory-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var contract struct {
		Token string `json:"token"`
		Steps []step `json:"steps"`
	}
	if err := json.Unmarshal(data, &contract); err != nil {
		t.Fatal(err)
	}
	var steps []step
	for _, s := range contract.Steps {
		if !s.WorkerOnly {
			steps = append(steps, s)
		}
	}
	if len(steps) == 0 {
		t.Fatal("the contract has no steps for the Go client")
	}
	return contract.Token, steps
}

func sameJSON(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatal(err)
	}
	return reflect.DeepEqual(x, y)
}

// runStep makes the call a step describes and checks the outcome.
func runStep(t *testing.T, baseURL, token string, s step) {
	t.Helper()
	if s.Token != "" {
		token = s.Token
	}
	client, err := NewClient(baseURL, token)
	if err != nil {
		t.Fatal(err)
	}
	var in struct {
		Scope       Scope           `json:"scope"`
		OperationID string          `json:"operation_id"`
		Messages    []SourceMessage `json:"messages"`
		Query       string          `json:"query"`
		Limit       int             `json:"limit"`
	}
	if err := json.Unmarshal(s.Request, &in); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var memories []Memory
	var deleted int
	switch s.Operation {
	case "ingest":
		memories, err = client.Ingest(ctx, in.Scope, in.OperationID, in.Messages)
	case "search":
		memories, err = client.Search(ctx, in.Scope, in.Query, in.Limit)
	case "list":
		memories, err = client.List(ctx, in.Scope)
	case "delete":
		deleted, err = client.Delete(ctx, in.Scope, in.OperationID)
	default:
		t.Fatalf("unknown operation %q", s.Operation)
	}

	var want struct {
		Memories  []Memory `json:"memories"`
		Deleted   int      `json:"deleted"`
		Code      string   `json:"code"`
		Retryable bool     `json:"retryable"`
	}
	if jsonErr := json.Unmarshal(s.Response, &want); jsonErr != nil {
		t.Fatal(jsonErr)
	}
	if s.Status != http.StatusOK {
		var refusal *Error
		if !errors.As(err, &refusal) || *refusal != (Error{s.Status, want.Code, want.Retryable}) {
			t.Fatalf("error = %v, want %d %s", err, s.Status, want.Code)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if deleted != want.Deleted || !reflect.DeepEqual(memories, want.Memories) {
		t.Fatalf("got %+v, %d; want %+v, %d", memories, deleted, want.Memories, want.Deleted)
	}
}

// The client writes exactly the contract's requests and understands exactly
// its responses, checked without Python.
func TestClientFollowsTheSharedContract(t *testing.T) {
	token, steps := loadContract(t)
	for _, s := range steps {
		t.Run(s.Name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil || !sameJSON(t, body, s.Request) {
					t.Errorf("request body = %s, want %s", body, s.Request)
				}
				wantToken := token
				if s.Token != "" {
					wantToken = s.Token
				}
				if r.Method != http.MethodPost || r.URL.String() != "/v1/"+s.Operation ||
					r.Header.Get("Authorization") != "Bearer "+wantToken {
					t.Errorf("unexpected request line or secret: %s %s", r.Method, r.URL)
				}
				w.WriteHeader(s.Status)
				_, _ = w.Write(s.Response)
			}))
			defer server.Close()
			runStep(t, server.URL, token, s)
		})
	}
}

// The same steps, in order, against the real Python worker.
func TestClientWithTheRealWorker(t *testing.T) {
	name := "python3"
	if runtime.GOOS == "windows" {
		name = "python" // python3 may be the Microsoft Store placeholder
	}
	python, err := exec.LookPath(name)
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("Python is required in CI")
		}
		t.Skip("Python is not installed")
	}
	token, steps := loadContract(t)
	command := exec.Command(python, "-B", "../../worker/memory_worker.py")
	command.Env = append(os.Environ(), "BRIDGE_WORKER_TOKEN="+token, "BRIDGE_WORKER_ADDRESS=127.0.0.1:0")
	command.Stderr = os.Stderr
	stdout, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	giveUp := time.AfterFunc(30*time.Second, func() { _ = command.Process.Kill() })
	defer func() {
		giveUp.Stop()
		_ = command.Process.Kill()
		_ = command.Wait()
	}()
	line, err := bufio.NewReader(stdout).ReadString('\n')
	baseURL, ok := strings.CutPrefix(strings.TrimSpace(line), "Memory worker at ")
	if err != nil || !ok {
		t.Fatalf("worker did not start: %q, %v", line, err)
	}
	for _, s := range steps {
		t.Run(s.Name, func(t *testing.T) { runStep(t, baseURL, token, s) })
	}
}

func TestNewClientRefusesUnsafeSettings(t *testing.T) {
	for _, raw := range []string{"", "https://127.0.0.1:1", "http://localhost:1", "http://192.168.0.1:1",
		"http://127.0.0.1", "http://u:p@127.0.0.1:1", "http://127.0.0.1:1/x", "http://127.0.0.1:1?x=1"} {
		if _, err := NewClient(raw, testToken); !errors.Is(err, ErrInvalidBaseURL) {
			t.Errorf("NewClient(%q) error = %v", raw, err)
		}
	}
	for _, token := range []string{"", "short", "has spaces in the secret", "line-break-in-secret\n"} {
		if _, err := NewClient("http://127.0.0.1:1", token); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("token of length %d: error = %v", len(token), err)
		}
	}
}

func clientFor(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := NewClient(server.URL, testToken)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestClientRefusesResponsesOutsideTheContract(t *testing.T) {
	for name, response := range map[string]struct {
		status int
		body   string
	}{
		"not JSON":        {200, "<html>"},
		"no memories":     {200, `{"schema_version":"1"}`},
		"other version":   {200, `{"schema_version":"2","memories":[]}`},
		"no source":       {200, `{"schema_version":"1","memories":[{"id":"m","text":"t","source_ids":[]}]}`},
		"error, no code":  {500, `{}`},
		"error, not JSON": {502, "bad gateway"},
	} {
		t.Run(name, func(t *testing.T) {
			client := clientFor(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(response.status)
				_, _ = io.WriteString(w, response.body)
			})
			if _, err := client.List(context.Background(), testScope); !errors.Is(err, ErrInvalidResponse) {
				t.Fatalf("error = %v", err)
			}
		})
	}
	client := clientFor(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"schema_version":"1"}`)
	})
	if _, err := client.Delete(context.Background(), testScope, "op-1"); !errors.Is(err, ErrInvalidResponse) {
		t.Fatalf("delete without a count: error = %v", err)
	}
	client = clientFor(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(make([]byte, maxResponseBytes+1))
	})
	if _, err := client.List(context.Background(), testScope); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("large response: error = %v", err)
	}
}

func TestClientDoesNotFollowRedirects(t *testing.T) {
	followed := false
	client := clientFor(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/elsewhere" {
			followed = true
		}
		http.Redirect(w, r, "/elsewhere", http.StatusTemporaryRedirect)
	})
	if _, err := client.List(context.Background(), testScope); err == nil || followed {
		t.Fatalf("error = %v, followed = %v", err, followed)
	}
}

func TestClientStopsAtTheDeadline(t *testing.T) {
	release := make(chan struct{})
	client := clientFor(t, func(http.ResponseWriter, *http.Request) { <-release })
	defer close(release)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := client.List(ctx, testScope); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v", err)
	}
}
