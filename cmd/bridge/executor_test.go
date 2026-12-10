package main

// L4-5 executor tests. Agreed shapes (PLAN.md, L4-5 decisions H–K):
//
//	func NewExecutor(store *MemorySessionStore, client ModelClient, workers int, generationTimeout time.Duration) (*Executor, error)
//	func (e *Executor) Submit(sessionID, requestID string) error
//	func (e *Executor) Close() // stops accepting, finishes queued turns, waits for workers
//	var ErrExecutorClosed error
//
// The executor calls StartGenerating, then ModelClient.Generate outside the
// store lock, then CommitAnswer, or FailTurn when generation or commit fails.

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"testing"
	"time"
)

// scriptedModelClient is a test-only fake. It records every call, answers
// with a fixed text per model, and can be told to block or fail.
type scriptedModelClient struct {
	mu      sync.Mutex
	calls   []GenerateRequest
	answers map[string]string
	fail    error
	release chan struct{} // when non-nil, Generate waits for it to close
	started chan struct{} // when non-nil, receives one value per call
}

func (f *scriptedModelClient) Generate(ctx context.Context, request GenerateRequest) (GenerateResult, error) {
	copied := request
	copied.Messages = append([]Message(nil), request.Messages...)
	f.mu.Lock()
	f.calls = append(f.calls, copied)
	f.mu.Unlock()

	if f.started != nil {
		f.started <- struct{}{}
	}
	if f.release != nil {
		select {
		case <-f.release:
		case <-ctx.Done():
			return GenerateResult{}, ctx.Err()
		}
	}
	if f.fail != nil {
		return GenerateResult{}, f.fail
	}
	return GenerateResult{Content: f.answers[request.ModelID]}, nil
}

func (f *scriptedModelClient) recordedCalls() []GenerateRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]GenerateRequest(nil), f.calls...)
}

var _ ModelClient = (*scriptedModelClient)(nil)

func newSyntheticModels() *scriptedModelClient {
	return &scriptedModelClient{answers: map[string]string{
		"local-model-a": "Model A answer.",
		"local-model-b": "Model B answer.",
	}}
}

func waitForTurnState(t *testing.T, store *MemorySessionStore, sessionID, requestID string, want TurnState) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		turn, ok := store.GetTurn(sessionID, requestID)
		if ok && turn.State == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("turn %s/%s did not reach %s (now %+v, found %v)", sessionID, requestID, want, turn.State, ok)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// requireNoLeakedGoroutines fails if more goroutines are running than before.
// Exited goroutines can take a moment to disappear, so it retries briefly.
func requireNoLeakedGoroutines(t *testing.T, before int) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			buf := make([]byte, 1<<16)
			n := runtime.Stack(buf, true)
			t.Fatalf("goroutines: %d before, %d after Close\n%s", before, runtime.NumGoroutine(), buf[:n])
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func submitAndWait(t *testing.T, store *MemorySessionStore, executor *Executor, sessionID string, request CreateTurnRequest) {
	t.Helper()
	if _, err := store.AdmitTurn(sessionID, request, "m-"+request.RequestID, syntheticAdmitTime); err != nil {
		t.Fatalf("AdmitTurn %s: %v", request.RequestID, err)
	}
	if err := executor.Submit(sessionID, request.RequestID); err != nil {
		t.Fatalf("Submit %s: %v", request.RequestID, err)
	}
	waitForTurnState(t, store, sessionID, request.RequestID, TurnStateComplete)
}

func TestNewExecutorRejectsInvalidArguments(t *testing.T) {
	store := newLimitedAdmitStore(t, 2)
	if e, err := NewExecutor(store, newSyntheticModels(), 0, testGenerationTimeout); err == nil || e != nil {
		t.Fatalf("zero workers: got %v, %v; want nil and an error", e, err)
	}
	if e, err := NewExecutor(nil, newSyntheticModels(), 1, testGenerationTimeout); err == nil || e != nil {
		t.Fatalf("nil store: got %v, %v; want nil and an error", e, err)
	}
	if e, err := NewExecutor(store, nil, 1, testGenerationTimeout); err == nil || e != nil {
		t.Fatalf("nil client: got %v, %v; want nil and an error", e, err)
	}
}

// The synthetic conversation: A hears the 12th, B corrects it to the 15th,
// then A is asked again and must receive the whole history in order.
func TestExecutorRunsABAInOrderWithFullHistory(t *testing.T) {
	before := runtime.NumGoroutine()
	store := newLimitedAdmitStore(t, 2, "s1")
	models := newSyntheticModels()
	executor, err := NewExecutor(store, models, 1, testGenerationTimeout)
	if err != nil {
		t.Fatal(err)
	}

	steps := []CreateTurnRequest{
		{SchemaVersion: "1", RequestID: "t1", ModelID: "local-model-a", Content: "The report deadline is November 12."},
		{SchemaVersion: "1", RequestID: "t2", ModelID: "local-model-b", Content: "Correction: the deadline is November 15."},
		{SchemaVersion: "1", RequestID: "t3", ModelID: "local-model-a", Content: "When is the report due?"},
	}
	for _, step := range steps {
		submitAndWait(t, store, executor, "s1", step)
	}
	executor.Close()
	requireNoLeakedGoroutines(t, before)

	calls := models.recordedCalls()
	if len(calls) != 3 {
		t.Fatalf("Generate called %d times; want 3", len(calls))
	}
	for i, want := range []string{"local-model-a", "local-model-b", "local-model-a"} {
		if calls[i].ModelID != want {
			t.Fatalf("call %d model = %s; want %s", i+1, calls[i].ModelID, want)
		}
	}

	wantHistory := []struct {
		role    MessageRole
		content string
	}{
		{MessageRoleUser, steps[0].Content},
		{MessageRoleAssistant, "Model A answer."},
		{MessageRoleUser, steps[1].Content},
		{MessageRoleAssistant, "Model B answer."},
		{MessageRoleUser, steps[2].Content},
	}
	last := calls[2].Messages
	if len(last) != len(wantHistory) {
		t.Fatalf("third call received %d messages; want %d: %+v", len(last), len(wantHistory), last)
	}
	for i, want := range wantHistory {
		if last[i].Role != want.role || last[i].Content != want.content || last[i].Seq != uint64(i+1) {
			t.Fatalf("third call message %d = %+v; want Seq %d %s %q", i, last[i], i+1, want.role, want.content)
		}
	}

	if got := len(store.Messages("s1")); got != 6 {
		t.Fatalf("stored messages = %d; want 6", got)
	}
	if session, _ := store.Get("s1"); session.Revision != 7 {
		t.Fatalf("revision = %d; want 7", session.Revision)
	}
}

// One worker, at most two waiting turns: five sessions ask at once.
func TestExecutorWaitingLimitRefusesOverflow(t *testing.T) {
	before := runtime.NumGoroutine()
	store := newLimitedAdmitStore(t, 2, "s1", "s2", "s3", "s4", "s5")
	models := newSyntheticModels()
	models.release = make(chan struct{})
	models.started = make(chan struct{}, 8)
	executor, err := NewExecutor(store, models, 1, testGenerationTimeout)
	if err != nil {
		t.Fatal(err)
	}

	// s1 occupies the only worker and leaves the waiting count.
	mustAdmit(t, store, "s1", "r1")
	if err := executor.Submit("s1", "r1"); err != nil {
		t.Fatal(err)
	}
	<-models.started
	mustTurnState(t, store, "s1", "r1", TurnStateGenerating)

	for _, id := range []string{"s2", "s3"} {
		mustAdmit(t, store, id, "r1")
		if err := executor.Submit(id, "r1"); err != nil {
			t.Fatalf("Submit %s: %v", id, err)
		}
	}
	for _, id := range []string{"s4", "s5"} {
		before := takeAdmitSnapshot(t, store, id)
		if _, err := store.AdmitTurn(id, syntheticAdmitRequest("r1"), "m-"+id, syntheticAdmitTime); !errors.Is(err, ErrExecutorFull) {
			t.Fatalf("%s: err = %v; want ErrExecutorFull", id, err)
		}
		requireUnchanged(t, store, id, before)
	}

	close(models.release)
	executor.Close() // finishes s1, then the queued s2 and s3
	for _, id := range []string{"s1", "s2", "s3"} {
		mustTurnState(t, store, id, "r1", TurnStateComplete)
	}
	requireNoLeakedGoroutines(t, before)

	// Once the queue has drained, the refused sessions may be admitted again.
	mustAdmit(t, store, "s4", "r1")
}

func TestExecutorMarksModelErrorAsFailed(t *testing.T) {
	before := runtime.NumGoroutine()
	store := newLimitedAdmitStore(t, 2, "s1")
	models := newSyntheticModels()
	models.fail = errors.New("synthetic model failure")
	executor, err := NewExecutor(store, models, 1, testGenerationTimeout)
	if err != nil {
		t.Fatal(err)
	}

	mustAdmit(t, store, "s1", "r1")
	if err := executor.Submit("s1", "r1"); err != nil {
		t.Fatal(err)
	}
	waitForTurnState(t, store, "s1", "r1", TurnStateFailed)
	executor.Close()
	requireNoLeakedGoroutines(t, before)

	if got := len(store.Messages("s1")); got != 1 {
		t.Fatalf("messages = %d; want only the user message", got)
	}
	mustAdmit(t, store, "s1", "r2") // failed is terminal, so the session is free
}

func TestExecutorMarksEmptyAnswerAsFailed(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	models := &scriptedModelClient{answers: map[string]string{}} // returns ""
	executor, err := NewExecutor(store, models, 1, testGenerationTimeout)
	if err != nil {
		t.Fatal(err)
	}
	defer executor.Close()

	mustAdmit(t, store, "s1", "r1")
	if err := executor.Submit("s1", "r1"); err != nil {
		t.Fatal(err)
	}
	waitForTurnState(t, store, "s1", "r1", TurnStateFailed)
}

func TestExecutorCloseRefusesSubmitAndIsIdempotent(t *testing.T) {
	before := runtime.NumGoroutine()
	store := newLimitedAdmitStore(t, 2, "s1")
	executor, err := NewExecutor(store, newSyntheticModels(), 2, testGenerationTimeout)
	if err != nil {
		t.Fatal(err)
	}
	executor.Close()
	executor.Close() // a second Close must not panic

	if err := executor.Submit("s1", "r1"); !errors.Is(err, ErrExecutorClosed) {
		t.Fatalf("Submit after Close: err = %v; want ErrExecutorClosed", err)
	}
	requireNoLeakedGoroutines(t, before)
}

// Submit and Close racing must neither panic (send on a closed channel)
// nor trip the race detector.
func TestExecutorSubmitRacingCloseDoesNotPanic(t *testing.T) {
	store := newLimitedAdmitStore(t, 64, "s1")
	executor, err := NewExecutor(store, newSyntheticModels(), 1, testGenerationTimeout)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			err := executor.Submit("s1", "missing")
			if err != nil && !errors.Is(err, ErrExecutorClosed) {
				t.Errorf("Submit: unexpected error %v", err)
			}
		}()
	}
	close(start)
	executor.Close()
	wg.Wait()
}
