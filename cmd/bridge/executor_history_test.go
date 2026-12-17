package main

// L4-7 acceptance: what does A read when you switch back?
// The final model input must equal exactly [user1, answer1, user2, answer2,
// user3]. A failed message, a cancelled message and a marker from another
// session must be absent (PLAN.md, L4-7 done-when, decisions U–V).

import (
	"context"
	"errors"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

// historyModelClient is a test-only fake. It records every call, answers
// with a fixed text per model, and fails every call to a model listed in down.
type historyModelClient struct {
	mu      sync.Mutex
	calls   []GenerateRequest
	answers map[string]string
	down    map[string]bool
}

func (f *historyModelClient) Generate(ctx context.Context, request GenerateRequest) (GenerateResult, error) {
	copied := request
	copied.Messages = append([]Message(nil), request.Messages...)
	f.mu.Lock()
	f.calls = append(f.calls, copied)
	f.mu.Unlock()

	if f.down[request.ModelID] {
		return GenerateResult{}, errors.New("synthetic model is down")
	}
	return GenerateResult{Content: f.answers[request.ModelID]}, nil
}

func (f *historyModelClient) recordedCalls() []GenerateRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]GenerateRequest(nil), f.calls...)
}

var _ ModelClient = (*historyModelClient)(nil)

const otherSessionMarker = "MARKER-FROM-SESSION-S2"

// storedID returns the ID of the message the store recorded for one turn
// and role. It relies on Message.RequestID (decision U).
func storedID(t *testing.T, store *MemorySessionStore, sessionID, requestID string, role MessageRole) string {
	t.Helper()
	for _, m := range store.Messages(sessionID) {
		if m.RequestID == requestID && m.Role == role {
			return m.ID
		}
	}
	t.Fatalf("no %s message for %s/%s", role, sessionID, requestID)
	return ""
}

func admitSubmitAndWait(t *testing.T, store *MemorySessionStore, executor *Executor,
	sessionID string, request CreateTurnRequest, want TurnState) {
	t.Helper()
	if _, err := store.AdmitTurn(sessionID, request, "m-"+sessionID+"-"+request.RequestID, syntheticAdmitTime); err != nil {
		t.Fatalf("AdmitTurn %s/%s: %v", sessionID, request.RequestID, err)
	}
	if err := executor.Submit(sessionID, request.RequestID); err != nil {
		t.Fatalf("Submit %s/%s: %v", sessionID, request.RequestID, err)
	}
	waitForTurnState(t, store, sessionID, request.RequestID, want)
}

func TestSwitchBackToAReadsOnlyCompletedPairsAndCurrentMessage(t *testing.T) {
	before := runtime.NumGoroutine()
	store := newLimitedAdmitStore(t, 2, "s1", "s2")
	models := &historyModelClient{
		answers: map[string]string{
			"local-model-a": "Model A answer.",
			"local-model-b": "Model B answer.",
		},
		down: map[string]bool{"local-model-c": true},
	}
	executor, err := NewExecutor(store, models, 1, testGenerationTimeout)
	if err != nil {
		t.Fatal(err)
	}

	turn := func(requestID, modelID, content string) CreateTurnRequest {
		return CreateTurnRequest{SchemaVersion: "1", RequestID: requestID, ModelID: modelID, Content: content}
	}

	// Another session's conversation runs first and must never leak into s1.
	admitSubmitAndWait(t, store, executor, "s2",
		turn("t1", "local-model-a", otherSessionMarker), TurnStateComplete)

	// user1 and answer1: A hears the 12th.
	admitSubmitAndWait(t, store, executor, "s1",
		turn("t1", "local-model-a", "The report deadline is November 12."), TurnStateComplete)

	// A failed turn: the model is down. Its user message stays recorded.
	admitSubmitAndWait(t, store, executor, "s1",
		turn("t2", "local-model-c", "This message hit a model that is down."), TurnStateFailed)

	// user2 and answer2: B hears the correction.
	admitSubmitAndWait(t, store, executor, "s1",
		turn("t3", "local-model-b", "Correction: the deadline is November 15."), TurnStateComplete)

	// A cancelled turn: cancelled while it waits, before it is submitted.
	cancelled := turn("t4", "local-model-b", "This message was cancelled.")
	if _, err := store.AdmitTurn("s1", cancelled, "m-s1-t4", syntheticAdmitTime); err != nil {
		t.Fatal(err)
	}
	if got, err := executor.Cancel("s1", "t4"); err != nil || got.State != TurnStateCancelled {
		t.Fatalf("Cancel t4 = %v, %v; want cancelled", got.State, err)
	}

	// user3: back to A.
	admitSubmitAndWait(t, store, executor, "s1",
		turn("t5", "local-model-a", "When is the report due?"), TurnStateComplete)

	executor.Close()
	requireNoLeakedGoroutines(t, before)

	calls := models.recordedCalls()
	if len(calls) != 5 {
		t.Fatalf("Generate called %d times; want 5 (s2, t1, t2, t3, t5)", len(calls))
	}
	last := calls[len(calls)-1]
	if last.ModelID != "local-model-a" {
		t.Fatalf("last call model = %s; want local-model-a", last.ModelID)
	}

	want := []string{
		storedID(t, store, "s1", "t1", MessageRoleUser),
		storedID(t, store, "s1", "t1", MessageRoleAssistant),
		storedID(t, store, "s1", "t3", MessageRoleUser),
		storedID(t, store, "s1", "t3", MessageRoleAssistant),
		storedID(t, store, "s1", "t5", MessageRoleUser),
	}
	requireMessageIDs(t, "final model input", last.Messages, want)

	for _, m := range last.Messages {
		if m.SessionID != "s1" || strings.Contains(m.Content, otherSessionMarker) {
			t.Fatalf("final input contains a message from another session: %+v", m)
		}
		if m.RequestID == "t2" || m.RequestID == "t4" {
			t.Fatalf("final input contains a failed or cancelled message: %+v", m)
		}
	}

	// The failed and cancelled user messages stay in the record.
	recorded := messageIDs(store.Messages("s1"))
	for _, id := range []string{"m-s1-t2", "m-s1-t4"} {
		if !slices.Contains(recorded, id) {
			t.Fatalf("stored messages %v lost %s", recorded, id)
		}
	}
}
