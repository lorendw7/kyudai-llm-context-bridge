package main

// L4-8 acceptance: how does a user who lost the response learn the outcome?
// Shapes from 2026-12-17 (PLAN.md decision log, API, L4-8):
//
//	POST /v1/sessions/{id}/messages                      submit: 202 new, 200 replay
//	GET  /v1/sessions/{id}/turns/{request_id}            lookup: state, answer when complete
//	POST /v1/sessions/{id}/turns/{request_id}/cancel     cancel: no body
//	GET  /v1/sessions/{id}/messages                      reload: every message with its turn state
//
// Errors use one envelope: code, request_id, retryable and state. 404 hides
// whether another owner's session exists. Only synthetic models and tokens
// are used, through httptest; nothing opens a listener.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	ownerToken        = "synthetic-token-a" // lab-a / user-1, owns every fixture session
	sameLabOtherToken = "synthetic-token-b" // lab-a / user-2
	otherLabSameToken = "synthetic-token-c" // lab-b / user-1
)

// httpModelClient is a test-only fake. It records every call, answers with a
// fixed text per model, fails models listed in down, and makes models listed
// in gated wait until release is called or the turn's context ends.
type httpModelClient struct {
	mu      sync.Mutex
	calls   []GenerateRequest
	answers map[string]string
	down    map[string]bool
	gated   map[string]bool
	gate    chan struct{}
	once    sync.Once
}

func newHTTPModels() *httpModelClient {
	return &httpModelClient{
		answers: map[string]string{
			"local-model-a": "Model A answer.",
			"local-model-b": "Model B answer.",
		},
		down:  map[string]bool{"local-model-down": true},
		gated: map[string]bool{"local-model-slow": true},
		gate:  make(chan struct{}),
	}
}

func (f *httpModelClient) Generate(ctx context.Context, request GenerateRequest) (GenerateResult, error) {
	copied := request
	copied.Messages = append([]Message(nil), request.Messages...)
	f.mu.Lock()
	f.calls = append(f.calls, copied)
	f.mu.Unlock()

	if f.gated[request.ModelID] {
		select {
		case <-f.gate:
			return GenerateResult{Content: "Slow model answer."}, nil
		case <-ctx.Done():
			return GenerateResult{}, ctx.Err()
		}
	}
	if f.down[request.ModelID] {
		return GenerateResult{}, errors.New("synthetic model is down")
	}
	return GenerateResult{Content: f.answers[request.ModelID]}, nil
}

func (f *httpModelClient) release() { f.once.Do(func() { close(f.gate) }) }

func (f *httpModelClient) recordedCalls() []GenerateRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]GenerateRequest(nil), f.calls...)
}

var _ ModelClient = (*httpModelClient)(nil)

type turnHTTPFixture struct {
	handler  http.Handler
	store    *MemorySessionStore
	models   *httpModelClient
	executor *Executor
}

func newTurnHTTPFixture(t *testing.T, maxWaiting int, sessionIDs ...string) turnHTTPFixture {
	t.Helper()
	auth, err := NewTokenAuthenticator(map[string]Principal{
		ownerToken:        {LabID: "lab-a", UserID: "user-1"},
		sameLabOtherToken: {LabID: "lab-a", UserID: "user-2"},
		otherLabSameToken: {LabID: "lab-b", UserID: "user-1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	allowlist, err := NewModelAllowlist([]string{
		"local-model-a", "local-model-b", "local-model-down", "local-model-slow",
	})
	if err != nil {
		t.Fatal(err)
	}
	store := newLimitedAdmitStore(t, maxWaiting, sessionIDs...)
	models := newHTTPModels()
	executor, err := NewExecutor(store, models, 1, testGenerationTimeout)
	if err != nil {
		t.Fatal(err)
	}
	// Cleanups run last-in first-out: release the gate, then drain.
	t.Cleanup(executor.Close)
	t.Cleanup(models.release)

	service := TurnService{store: store, executor: executor}
	return turnHTTPFixture{
		handler:  newAPIHandlerWithTurns(auth, allowlist, service),
		store:    store,
		models:   models,
		executor: executor,
	}
}

func (f turnHTTPFixture) do(t *testing.T, method, path, token, body string) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	r := httptest.NewRequest(method, path, reader)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	response := w.Result()
	t.Cleanup(func() { response.Body.Close() })
	return response, w.Body.Bytes()
}

func turnBody(requestID, modelID, content string) string {
	body, _ := json.Marshal(CreateTurnRequest{
		SchemaVersion: "1", RequestID: requestID, ModelID: modelID, Content: content,
	})
	return string(body)
}

func decodeTurnResponse(t *testing.T, body []byte) TurnResponse {
	t.Helper()
	var turn TurnResponse
	if err := json.Unmarshal(body, &turn); err != nil {
		t.Fatalf("invalid turn JSON %q: %v", body, err)
	}
	return turn
}

func decodeAPIError(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var envelope map[string]any
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("invalid error JSON %q: %v", body, err)
	}
	return envelope
}

// requireAPIError checks the status, the JSON content type and the envelope.
// wantRequestID and wantState are "" when the field must be absent.
func requireAPIError(t *testing.T, response *http.Response, body []byte,
	status int, code string, retryable bool, wantRequestID string, wantState TurnState) {
	t.Helper()
	if response.StatusCode != status || response.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("response = %d %q, body %s; want %d JSON", response.StatusCode,
			response.Header.Get("Content-Type"), body, status)
	}
	envelope := decodeAPIError(t, body)
	if envelope["code"] != code || envelope["retryable"] != retryable {
		t.Fatalf("envelope = %v; want code %s, retryable %v", envelope, code, retryable)
	}
	if got, present := envelope["request_id"]; (wantRequestID == "") == present || (present && got != wantRequestID) {
		t.Fatalf("envelope request_id = %v (present %v); want %q", got, present, wantRequestID)
	}
	if got, present := envelope["state"]; (wantState == "") == present || (present && got != string(wantState)) {
		t.Fatalf("envelope state = %v (present %v); want %q", got, present, wantState)
	}
	for key := range envelope {
		if !slices.Contains([]string{"code", "request_id", "retryable", "state"}, key) {
			t.Fatalf("envelope has unexpected field %q: %s", key, body)
		}
	}
}

// waitForTurnHTTP polls the lookup route as a client would.
func (f turnHTTPFixture) waitForTurnHTTP(t *testing.T, sessionID, requestID string, want TurnState) TurnResponse {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		response, body := f.do(t, "GET", "/v1/sessions/"+sessionID+"/turns/"+requestID, ownerToken, "")
		if response.StatusCode == http.StatusOK {
			if turn := decodeTurnResponse(t, body); turn.State == want {
				return turn
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("turn %s/%s did not reach %s over HTTP; last %d %s", sessionID, requestID, want, response.StatusCode, body)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (f turnHTTPFixture) submitHTTP(t *testing.T, sessionID, requestID, modelID, content string) TurnResponse {
	t.Helper()
	response, body := f.do(t, "POST", "/v1/sessions/"+sessionID+"/messages", ownerToken,
		turnBody(requestID, modelID, content))
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("submit %s: status %d, body %s; want 202", requestID, response.StatusCode, body)
	}
	return decodeTurnResponse(t, body)
}

func TestTurnHTTPSubmitReturnsAcceptedWithLocation(t *testing.T) {
	f := newTurnHTTPFixture(t, 2, "s1")

	response, body := f.do(t, "POST", "/v1/sessions/s1/messages", ownerToken,
		turnBody("r1", "local-model-a", "The report deadline is November 12."))

	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("status = %d, body %s; want 202", response.StatusCode, body)
	}
	if got := response.Header.Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := response.Header.Get("Location"); got != "/v1/sessions/s1/turns/r1" {
		t.Fatalf("Location = %q; want /v1/sessions/s1/turns/r1", got)
	}
	turn := decodeTurnResponse(t, body)
	if turn.SessionID != "s1" || turn.RequestID != "r1" || turn.ModelID != "local-model-a" {
		t.Fatalf("turn = %+v; want s1/r1 on local-model-a", turn)
	}
	if turn.State != TurnStateAccepted && turn.State != TurnStateGenerating && turn.State != TurnStateComplete {
		t.Fatalf("state = %q; want a state at or after accepted", turn.State)
	}
	if turn.CreatedAt.IsZero() {
		t.Fatal("created_at is zero")
	}
	f.waitForTurnHTTP(t, "s1", "r1", TurnStateComplete)
}

func TestTurnHTTPSwitchBackToAOverHTTP(t *testing.T) {
	f := newTurnHTTPFixture(t, 2)

	// The session is created through the real route, owned by the token.
	response, body := f.do(t, "POST", "/v1/sessions", ownerToken,
		`{"schema_version":"1","policy_id":"full-history-v1"}`)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create session: %d %s", response.StatusCode, body)
	}
	var session CreateSessionResponse
	if err := json.Unmarshal(body, &session); err != nil {
		t.Fatal(err)
	}
	id := session.ID

	f.submitHTTP(t, id, "t1", "local-model-a", "The report deadline is November 12.")
	first := f.waitForTurnHTTP(t, id, "t1", TurnStateComplete)
	f.submitHTTP(t, id, "t2", "local-model-b", "Correction: the deadline is November 15.")
	second := f.waitForTurnHTTP(t, id, "t2", TurnStateComplete)
	f.submitHTTP(t, id, "t3", "local-model-a", "When is the report due?")
	f.waitForTurnHTTP(t, id, "t3", TurnStateComplete)

	if first.Answer == nil || first.Answer.Content != "Model A answer." {
		t.Fatalf("t1 answer = %+v; want Model A answer.", first.Answer)
	}
	if second.Answer == nil || second.Answer.Content != "Model B answer." {
		t.Fatalf("t2 answer = %+v; want Model B answer.", second.Answer)
	}

	calls := f.models.recordedCalls()
	if len(calls) != 3 {
		t.Fatalf("Generate called %d times; want 3", len(calls))
	}
	last := calls[2]
	if last.ModelID != "local-model-a" {
		t.Fatalf("last model = %s; want local-model-a", last.ModelID)
	}
	var contents []string
	for _, m := range last.Messages {
		contents = append(contents, m.Content)
	}
	want := []string{
		"The report deadline is November 12.", "Model A answer.",
		"Correction: the deadline is November 15.", "Model B answer.",
		"When is the report due?",
	}
	if !slices.Equal(contents, want) {
		t.Fatalf("A read %q;\nwant %q", contents, want)
	}
}

// The done-when case: the response to the submit is lost, and the client
// learns the outcome by lookup and by replaying the same request.
func TestTurnHTTPLostResponseIsRecoveredByLookupAndReplay(t *testing.T) {
	f := newTurnHTTPFixture(t, 2, "s1")
	body := turnBody("r1", "local-model-slow", "The report deadline is November 12.")

	response, _ := f.do(t, "POST", "/v1/sessions/s1/messages", ownerToken, body)
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("status = %d; want 202", response.StatusCode)
	}
	// The client never reads that response. The model is still working.
	waitForTurnState(t, f.store, "s1", "r1", TurnStateGenerating)
	pending := f.waitForTurnHTTP(t, "s1", "r1", TurnStateGenerating)
	if pending.Answer != nil {
		t.Fatalf("a generating turn returned an answer: %+v", pending.Answer)
	}

	f.models.release()
	done := f.waitForTurnHTTP(t, "s1", "r1", TurnStateComplete)
	if done.Answer == nil || done.Answer.Content != "Slow model answer." ||
		done.Answer.Role != MessageRoleAssistant || done.Answer.RequestID != "r1" {
		t.Fatalf("answer = %+v; want the slow model's assistant message for r1", done.Answer)
	}

	// Replaying the same request returns 200 with the outcome and runs nothing.
	response, replayBody := f.do(t, "POST", "/v1/sessions/s1/messages", ownerToken, body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("replay status = %d, body %s; want 200", response.StatusCode, replayBody)
	}
	replay := decodeTurnResponse(t, replayBody)
	if replay.State != TurnStateComplete || replay.Answer == nil || replay.Answer.Content != "Slow model answer." {
		t.Fatalf("replay = %+v; want complete with the answer", replay)
	}
	if got := len(f.models.recordedCalls()); got != 1 {
		t.Fatalf("Generate called %d times; want 1", got)
	}
	if got := len(f.store.Messages("s1")); got != 2 {
		t.Fatalf("stored %d messages; want 2", got)
	}
}

func TestTurnHTTPBusyAndConflict(t *testing.T) {
	f := newTurnHTTPFixture(t, 2, "s1")
	f.submitHTTP(t, "s1", "r1", "local-model-slow", "The report deadline is November 12.")
	waitForTurnState(t, f.store, "s1", "r1", TurnStateGenerating)

	// Another request while r1 is active: busy, and the client must not retry by itself.
	response, body := f.do(t, "POST", "/v1/sessions/s1/messages", ownerToken,
		turnBody("r2", "local-model-a", "Another message."))
	requireAPIError(t, response, body, http.StatusConflict, "session_busy", false, "r2", "")
	if _, exists := f.store.GetTurn("s1", "r2"); exists {
		t.Fatal("a busy request created a turn")
	}

	// The same request ID with different text: conflict, with the stored turn's state.
	response, body = f.do(t, "POST", "/v1/sessions/s1/messages", ownerToken,
		turnBody("r1", "local-model-slow", "The report deadline is November 15."))
	requireAPIError(t, response, body, http.StatusConflict, "request_conflict", false, "r1", TurnStateGenerating)

	f.models.release()
	f.waitForTurnHTTP(t, "s1", "r1", TurnStateComplete)
	if got := len(f.store.Messages("s1")); got != 2 {
		t.Fatalf("stored %d messages; want 2", got)
	}
}

func TestTurnHTTPExecutorFullAndClosedAreRetryable(t *testing.T) {
	f := newTurnHTTPFixture(t, 1, "s1", "s2", "s3")

	// s1 occupies the only worker; s2 fills the only waiting place.
	f.submitHTTP(t, "s1", "r1", "local-model-slow", "First.")
	waitForTurnState(t, f.store, "s1", "r1", TurnStateGenerating)
	f.submitHTTP(t, "s2", "r1", "local-model-a", "Second.")

	response, body := f.do(t, "POST", "/v1/sessions/s3/messages", ownerToken,
		turnBody("r1", "local-model-a", "Third."))
	requireAPIError(t, response, body, http.StatusServiceUnavailable, "executor_full", true, "r1", "")
	if _, exists := f.store.GetTurn("s3", "r1"); exists {
		t.Fatal("a full executor left a turn behind")
	}

	f.models.release()
	f.waitForTurnHTTP(t, "s2", "r1", TurnStateComplete)
	f.executor.Close()

	response, body = f.do(t, "POST", "/v1/sessions/s3/messages", ownerToken,
		turnBody("r2", "local-model-a", "After shutdown."))
	requireAPIError(t, response, body, http.StatusServiceUnavailable, "executor_closed", true, "r2", "")
	// Decision Y: the admitted turn is failed, so the session is not left busy.
	mustTurnState(t, f.store, "s3", "r2", TurnStateFailed)
}

func TestTurnHTTPSubmitRejectsInvalidRequestsAndWritesNothing(t *testing.T) {
	f := newTurnHTTPFixture(t, 2, "s1")
	cases := []struct {
		name, body, code string
		status           int
		requestID        string
	}{
		{"malformed JSON", `{"schema_version":`, "invalid_request", 422, ""},
		{"two JSON values", turnBody("r1", "local-model-a", "x") + `{}`, "invalid_request", 422, ""},
		{"unknown field such as user_id",
			`{"schema_version":"1","request_id":"r1","model_id":"local-model-a","content":"x","user_id":"forged"}`,
			"invalid_request", 422, ""},
		{"unsupported schema version",
			`{"schema_version":"2","request_id":"r1","model_id":"local-model-a","content":"x"}`,
			"invalid_request", 422, "r1"},
		{"empty content", turnBody("r1", "local-model-a", "   "), "invalid_request", 422, "r1"},
		{"missing request ID", turnBody("", "local-model-a", "x"), "invalid_request", 422, ""},
		{"model not allowed", turnBody("r1", "unlisted-model", "x"), "model_not_allowed", 422, "r1"},
		{"body over 64 KiB", turnBody("r1", "local-model-a", strings.Repeat("x", 64<<10)), "request_too_large", 413, ""},
	}
	before := takeAdmitSnapshot(t, f.store, "s1")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response, body := f.do(t, "POST", "/v1/sessions/s1/messages", ownerToken, tc.body)
			requireAPIError(t, response, body, tc.status, tc.code, false, tc.requestID, "")
			if response.Header.Get("Location") != "" {
				t.Fatal("a refused request returned Location")
			}
			requireUnchanged(t, f.store, "s1", before)
			if _, exists := f.store.GetTurn("s1", "r1"); exists {
				t.Fatal("a refused request created a turn")
			}
		})
	}
	if got := len(f.models.recordedCalls()); got != 0 {
		t.Fatalf("Generate called %d times; want 0", got)
	}
}

func TestTurnHTTPCancel(t *testing.T) {
	f := newTurnHTTPFixture(t, 2, "s1")

	// A generating turn becomes cancelled, and the model's context is cancelled.
	f.submitHTTP(t, "s1", "r1", "local-model-slow", "Please wait.")
	waitForTurnState(t, f.store, "s1", "r1", TurnStateGenerating)
	response, body := f.do(t, "POST", "/v1/sessions/s1/turns/r1/cancel", ownerToken, "")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("cancel status = %d, body %s; want 200", response.StatusCode, body)
	}
	if turn := decodeTurnResponse(t, body); turn.State != TurnStateCancelled || turn.Answer != nil {
		t.Fatalf("cancelled turn = %+v; want cancelled without an answer", turn)
	}

	// The session is free again; a completed turn stays complete when cancelled.
	f.submitHTTP(t, "s1", "r2", "local-model-a", "Next question.")
	f.waitForTurnHTTP(t, "s1", "r2", TurnStateComplete)
	response, body = f.do(t, "POST", "/v1/sessions/s1/turns/r2/cancel", ownerToken, "")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("cancel after complete: %d %s; want 200", response.StatusCode, body)
	}
	if turn := decodeTurnResponse(t, body); turn.State != TurnStateComplete || turn.Answer == nil {
		t.Fatalf("turn = %+v; want complete with its answer", turn)
	}

	response, body = f.do(t, "POST", "/v1/sessions/s1/turns/no-such-turn/cancel", ownerToken, "")
	requireAPIError(t, response, body, http.StatusNotFound, "turn_not_found", false, "no-such-turn", "")
}

func TestTurnHTTPLookupUnknownTurn(t *testing.T) {
	f := newTurnHTTPFixture(t, 2, "s1")
	response, body := f.do(t, "GET", "/v1/sessions/s1/turns/no-such-turn", ownerToken, "")
	requireAPIError(t, response, body, http.StatusNotFound, "turn_not_found", false, "no-such-turn", "")
}

// Reload shows people the whole record, unlike the model input: failed and
// cancelled user messages appear with their turn state.
func TestTurnHTTPReloadShowsEveryMessageWithItsTurnState(t *testing.T) {
	f := newTurnHTTPFixture(t, 2, "s1")

	f.submitHTTP(t, "s1", "t1", "local-model-a", "The report deadline is November 12.")
	f.waitForTurnHTTP(t, "s1", "t1", TurnStateComplete)
	f.submitHTTP(t, "s1", "t2", "local-model-down", "This hits a model that is down.")
	f.waitForTurnHTTP(t, "s1", "t2", TurnStateFailed)
	f.submitHTTP(t, "s1", "t3", "local-model-slow", "This one is cancelled.")
	waitForTurnState(t, f.store, "s1", "t3", TurnStateGenerating)
	if response, body := f.do(t, "POST", "/v1/sessions/s1/turns/t3/cancel", ownerToken, ""); response.StatusCode != 200 {
		t.Fatalf("cancel: %d %s", response.StatusCode, body)
	}

	response, body := f.do(t, "GET", "/v1/sessions/s1/messages", ownerToken, "")
	if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("reload: %d %q %s", response.StatusCode, response.Header.Get("Content-Type"), body)
	}
	var conversation ConversationResponse
	if err := json.Unmarshal(body, &conversation); err != nil {
		t.Fatal(err)
	}
	if conversation.SessionID != "s1" {
		t.Fatalf("session_id = %q; want s1", conversation.SessionID)
	}
	session, _ := f.store.Get("s1")
	if conversation.Revision != session.Revision {
		t.Fatalf("revision = %d; want %d", conversation.Revision, session.Revision)
	}

	type row struct {
		requestID string
		role      MessageRole
		state     TurnState
		seq       uint64
	}
	var got []row
	for _, m := range conversation.Messages {
		got = append(got, row{m.RequestID, m.Role, m.TurnState, m.Seq})
	}
	want := []row{
		{"t1", MessageRoleUser, TurnStateComplete, 1},
		{"t1", MessageRoleAssistant, TurnStateComplete, 2},
		{"t2", MessageRoleUser, TurnStateFailed, 3},
		{"t3", MessageRoleUser, TurnStateCancelled, 4},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("messages = %+v;\nwant %+v", got, want)
	}
	if conversation.Messages[1].Content != "Model A answer." || conversation.Messages[0].ID == "" {
		t.Fatalf("messages lost content or IDs: %+v", conversation.Messages)
	}
}

func TestTurnHTTPReloadOfEmptySessionIsAnEmptyList(t *testing.T) {
	f := newTurnHTTPFixture(t, 2, "s1")
	response, body := f.do(t, "GET", "/v1/sessions/s1/messages", ownerToken, "")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", response.StatusCode)
	}
	if !strings.Contains(string(body), `"messages":[]`) {
		t.Fatalf("body = %s; want an empty messages array, not null", body)
	}
}

// All four routes answer another owner exactly as they answer a missing
// session, and change nothing.
func TestTurnHTTPOtherOwnersGetNotFoundOnEveryRoute(t *testing.T) {
	f := newTurnHTTPFixture(t, 2, "s1")
	f.submitHTTP(t, "s1", "r1", "local-model-a", "Private message.")
	f.waitForTurnHTTP(t, "s1", "r1", TurnStateComplete)
	before := takeAdmitSnapshot(t, f.store, "s1")

	routes := []struct{ method, path, body string }{
		{"POST", "/v1/sessions/%s/messages", turnBody("r2", "local-model-a", "Intrusion.")},
		{"GET", "/v1/sessions/%s/turns/r1", ""},
		{"POST", "/v1/sessions/%s/turns/r1/cancel", ""},
		{"GET", "/v1/sessions/%s/messages", ""},
	}
	callers := []struct{ name, token, session string }{
		{"same lab, other user", sameLabOtherToken, "s1"},
		{"other lab, same user ID", otherLabSameToken, "s1"},
		{"owner, missing session", ownerToken, "no-such-session"},
	}
	for _, route := range routes {
		for _, caller := range callers {
			path := strings.Replace(route.path, "%s", caller.session, 1)
			response, body := f.do(t, route.method, path, caller.token, route.body)
			if response.StatusCode != http.StatusNotFound {
				t.Fatalf("%s %s as %s: %d %s; want 404", route.method, path, caller.name, response.StatusCode, body)
			}
			envelope := decodeAPIError(t, body)
			if envelope["code"] != "session_not_found" || envelope["retryable"] != false || envelope["state"] != nil {
				t.Fatalf("%s %s as %s: envelope %v", route.method, path, caller.name, envelope)
			}
			if strings.Contains(string(body), "Private") || strings.Contains(string(body), "Model A") {
				t.Fatalf("404 body leaked content: %s", body)
			}
		}
	}
	requireUnchanged(t, f.store, "s1", before)
	mustTurnState(t, f.store, "s1", "r1", TurnStateComplete)
	if _, exists := f.store.GetTurn("s1", "r2"); exists {
		t.Fatal("another owner created a turn")
	}
}

func TestTurnHTTPRoutesRequireAuthentication(t *testing.T) {
	f := newTurnHTTPFixture(t, 2, "s1")
	routes := []struct{ method, path, body string }{
		{"POST", "/v1/sessions/s1/messages", turnBody("r1", "local-model-a", "x")},
		{"GET", "/v1/sessions/s1/turns/r1", ""},
		{"POST", "/v1/sessions/s1/turns/r1/cancel", ""},
		{"GET", "/v1/sessions/s1/messages", ""},
	}
	for _, route := range routes {
		response, body := f.do(t, route.method, route.path, "", route.body)
		requireAPIError(t, response, body, http.StatusUnauthorized, "unauthorized", false, "", "")
		if response.Header.Get("WWW-Authenticate") != "Bearer" {
			t.Fatalf("%s %s: missing WWW-Authenticate", route.method, route.path)
		}
	}
	if _, exists := f.store.GetTurn("s1", "r1"); exists {
		t.Fatal("an unauthenticated request created a turn")
	}
}

// Cancelled turns give their places back, so a new message is accepted and the
// turns still waiting keep their order (found on 2026-12-26).
func TestCancelledTurnsDoNotKeepTheirPlaceInTheQueue(t *testing.T) {
	f := newTurnHTTPFixture(t, 3, "s1", "s2", "s3", "s4", "s5")
	submit := func(session, model string) int {
		body := `{"schema_version":"1","request_id":"r","model_id":"` + model + `","content":"synthetic"}`
		response, _ := f.do(t, "POST", "/v1/sessions/"+session+"/messages", ownerToken, body)
		return response.StatusCode
	}
	waitFor := func(session string, want TurnState) {
		t.Helper()
		for limit := time.Now().Add(5 * time.Second); time.Now().Before(limit); time.Sleep(time.Millisecond) {
			if turn, _ := f.store.GetTurn(session, "r"); turn.State == want {
				return
			}
		}
		t.Fatalf("%s never became %s", session, want)
	}

	submit("s1", "local-model-slow")
	waitFor("s1", TurnStateGenerating)
	for _, session := range []string{"s2", "s3", "s4"} {
		if got := submit(session, "local-model-a"); got != http.StatusAccepted {
			t.Fatalf("submit %s = %d", session, got)
		}
	}
	f.do(t, "POST", "/v1/sessions/s2/turns/r/cancel", ownerToken, "")

	if got := submit("s5", "local-model-a"); got != http.StatusAccepted {
		t.Fatalf("submit after a cancel = %d; want 202", got)
	}
	var order []string
	for len(f.executor.queue) > 0 {
		order = append(order, (<-f.executor.queue).SessionID)
	}
	if !slices.Equal(order, []string{"s3", "s4", "s5"}) {
		t.Fatalf("queue = %v; want s3, s4, s5", order)
	}
}

// A path ending in /. or /.. is rewritten, so these could never be looked up.
func TestDotRequestIDsAreRefused(t *testing.T) {
	f := newTurnHTTPFixture(t, 1, "s1")
	for _, id := range []string{".", ".."} {
		body := `{"schema_version":"1","request_id":"` + id + `","model_id":"local-model-a","content":"synthetic"}`
		if response, _ := f.do(t, "POST", "/v1/sessions/s1/messages", ownerToken, body); response.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("request_id %q = %d; want 422", id, response.StatusCode)
		}
	}
}
