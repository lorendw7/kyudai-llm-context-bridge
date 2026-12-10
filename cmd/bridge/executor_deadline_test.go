package main

// L4-6 executor tests: the generation deadline and cancellation propagation.
// Shapes approved by the user on 2026-12-08 (PLAN.md, L4-6 decisions L–T):
//
//	func NewExecutor(store *MemorySessionStore, client ModelClient, workers int,
//		generationTimeout time.Duration) (*Executor, error)   // N: rejects <= 0
//	func (e *Executor) Cancel(sessionID, requestID string) (Turn, error)
//
// O: the executor computes one deadline, records it with StartGenerating and
//    gives the model a context with that same deadline.
// R: Cancel calls store.CancelTurn; when the turn became cancelled while
//    generating, it also cancels that turn's context.
// S: these tests use the real clock with short timeouts. Exact deadline
//    boundaries are checked in turn_deadline_store_test.go without sleeping.

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"testing"
	"time"
)

// testGenerationTimeout is long enough that ordinary tests never reach it.
const testGenerationTimeout = 5 * time.Second

// contextModelClient is a test-only fake that takes `delay` to answer.
// With ignoreContext false it gives up as soon as ctx is done, like a
// well-behaved HTTP client. With ignoreContext true it sleeps through the
// deadline and any cancel, then answers anyway: the late answer.
type contextModelClient struct {
	delay         time.Duration
	ignoreContext bool
	started       chan struct{} // when non-nil, receives one value per call

	mu        sync.Mutex
	deadlines []time.Time
	ctxErrs   []error
}

func (f *contextModelClient) Generate(ctx context.Context, request GenerateRequest) (GenerateResult, error) {
	deadline, _ := ctx.Deadline()
	f.mu.Lock()
	f.deadlines = append(f.deadlines, deadline)
	f.mu.Unlock()
	if f.started != nil {
		f.started <- struct{}{}
	}

	if f.ignoreContext {
		time.Sleep(f.delay)
		return GenerateResult{Content: "The deadline is November 15."}, nil
	}

	timer := time.NewTimer(f.delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return GenerateResult{Content: "The deadline is November 15."}, nil
	case <-ctx.Done():
		f.mu.Lock()
		f.ctxErrs = append(f.ctxErrs, ctx.Err())
		f.mu.Unlock()
		return GenerateResult{}, ctx.Err()
	}
}

func (f *contextModelClient) seen() ([]time.Time, []error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]time.Time(nil), f.deadlines...), append([]error(nil), f.ctxErrs...)
}

var _ ModelClient = (*contextModelClient)(nil)

// closeWithin fails the test if Close takes longer than limit, which means
// a worker is still stuck in a model call.
func closeWithin(t *testing.T, executor *Executor, limit time.Duration) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		executor.Close()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(limit):
		t.Fatalf("Close did not return within %v: a worker is still waiting for the model", limit)
	}
}

func admitAndSubmit(t *testing.T, store *MemorySessionStore, executor *Executor, sessionID, requestID string) {
	t.Helper()
	mustAdmit(t, store, sessionID, requestID)
	if err := executor.Submit(sessionID, requestID); err != nil {
		t.Fatalf("Submit(%s, %s): %v", sessionID, requestID, err)
	}
}

func TestNewExecutorRejectsNonPositiveGenerationTimeout(t *testing.T) {
	store := newLimitedAdmitStore(t, 2)
	for _, timeout := range []time.Duration{0, -time.Second} {
		if e, err := NewExecutor(store, newSyntheticModels(), 1, timeout); err == nil || e != nil {
			t.Fatalf("timeout %v: got %v, %v; want nil and an error", timeout, e, err)
		}
	}
}

// Decision O: the deadline the model sees is the one the store recorded.
func TestExecutorGivesModelTheRecordedDeadline(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	models := &contextModelClient{}
	executor, err := NewExecutor(store, models, 1, testGenerationTimeout)
	if err != nil {
		t.Fatal(err)
	}

	earliest := time.Now().Add(testGenerationTimeout)
	admitAndSubmit(t, store, executor, "s1", "r1")
	waitForTurnState(t, store, "s1", "r1", TurnStateComplete)
	latest := time.Now().Add(testGenerationTimeout)
	executor.Close()

	deadlines, _ := models.seen()
	if len(deadlines) != 1 || deadlines[0].IsZero() {
		t.Fatalf("model saw deadlines %v; want exactly one non-zero deadline", deadlines)
	}
	turn, _ := store.GetTurn("s1", "r1")
	if !turn.Deadline.Equal(deadlines[0]) {
		t.Fatalf("store recorded %v but the model saw %v; want the same moment", turn.Deadline, deadlines[0])
	}
	// Decision L: counted from the move to generating, which happens
	// between these two readings of the clock.
	if turn.Deadline.Before(earliest) || turn.Deadline.After(latest) {
		t.Fatalf("Deadline %v outside [%v, %v]", turn.Deadline, earliest, latest)
	}
}

// First line of defence: a model that honours ctx stops at the deadline,
// the turn fails and the worker is free again.
func TestExecutorDeadlineFailsModelThatHonoursContext(t *testing.T) {
	before := runtime.NumGoroutine()
	store := newLimitedAdmitStore(t, 2, "s1")
	models := &contextModelClient{delay: time.Minute}
	executor, err := NewExecutor(store, models, 1, 50*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}

	admitAndSubmit(t, store, executor, "s1", "r1")
	waitForTurnState(t, store, "s1", "r1", TurnStateFailed)
	closeWithin(t, executor, 2*time.Second)
	requireNoLeakedGoroutines(t, before)

	if _, errs := models.seen(); len(errs) != 1 || !errors.Is(errs[0], context.DeadlineExceeded) {
		t.Fatalf("model saw ctx errors %v; want [context.DeadlineExceeded]", errs)
	}
	if got := len(store.Messages("s1")); got != 1 {
		t.Fatalf("messages = %d; want only the user message", got)
	}
}

// Second line of defence: a model that ignores ctx answers after the
// deadline, and CommitAnswer discards that answer.
func TestExecutorDiscardsLateAnswerFromModelIgnoringContext(t *testing.T) {
	before := runtime.NumGoroutine()
	store := newLimitedAdmitStore(t, 2, "s1")
	models := &contextModelClient{delay: 300 * time.Millisecond, ignoreContext: true}
	executor, err := NewExecutor(store, models, 1, 50*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}

	admitAndSubmit(t, store, executor, "s1", "r1")
	waitForTurnState(t, store, "s1", "r1", TurnStateFailed)
	executor.Close()
	requireNoLeakedGoroutines(t, before)

	if got := len(store.Messages("s1")); got != 1 {
		t.Fatalf("messages = %d; the late answer was written", got)
	}
	if session, _ := store.Get("s1"); session.Revision != 2 {
		t.Fatalf("revision = %d; want 2 (creation, user message)", session.Revision)
	}
}

// Decision R: cancelling a generating turn reaches the model through ctx,
// so the worker does not sit out the whole generation deadline.
func TestExecutorCancelReachesGeneratingModel(t *testing.T) {
	before := runtime.NumGoroutine()
	store := newLimitedAdmitStore(t, 2, "s1")
	models := &contextModelClient{delay: time.Minute, started: make(chan struct{}, 1)}
	executor, err := NewExecutor(store, models, 1, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	admitAndSubmit(t, store, executor, "s1", "r1")
	<-models.started

	turn, err := executor.Cancel("s1", "r1")
	if err != nil || turn.State != TurnStateCancelled {
		t.Fatalf("Cancel = %s, %v; want cancelled", turn.State, err)
	}
	closeWithin(t, executor, 2*time.Second)
	requireNoLeakedGoroutines(t, before)

	if _, errs := models.seen(); len(errs) != 1 || !errors.Is(errs[0], context.Canceled) {
		t.Fatalf("model saw ctx errors %v; want [context.Canceled]", errs)
	}
	// The model's error must not overwrite cancelled with failed.
	mustTurnState(t, store, "s1", "r1", TurnStateCancelled)
	if got := len(store.Messages("s1")); got != 1 {
		t.Fatalf("messages = %d; want only the user message", got)
	}
}

// The contract's separate fixture: a fake that ignores the cancel and
// answers late. The cancel already won, so the answer is not saved.
func TestExecutorCancelledTurnIgnoresLateAnswer(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	models := &contextModelClient{delay: 200 * time.Millisecond, ignoreContext: true, started: make(chan struct{}, 1)}
	executor, err := NewExecutor(store, models, 1, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	admitAndSubmit(t, store, executor, "s1", "r1")
	<-models.started
	if turn, err := executor.Cancel("s1", "r1"); err != nil || turn.State != TurnStateCancelled {
		t.Fatalf("Cancel = %s, %v; want cancelled", turn.State, err)
	}
	executor.Close() // waits for the late answer to arrive and be refused

	mustTurnState(t, store, "s1", "r1", TurnStateCancelled)
	if got := len(store.Messages("s1")); got != 1 {
		t.Fatalf("messages = %d; the late answer was written", got)
	}
}

func TestExecutorCancelQueuedTurnNeverCallsModel(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1", "s2")
	models := newSyntheticModels()
	models.release = make(chan struct{})
	models.started = make(chan struct{}, 4)
	executor, err := NewExecutor(store, models, 1, testGenerationTimeout)
	if err != nil {
		t.Fatal(err)
	}

	admitAndSubmit(t, store, executor, "s1", "r1") // occupies the only worker
	<-models.started
	admitAndSubmit(t, store, executor, "s2", "r1") // waits in the queue

	turn, err := executor.Cancel("s2", "r1")
	if err != nil || turn.State != TurnStateCancelled {
		t.Fatalf("Cancel queued turn = %s, %v; want cancelled", turn.State, err)
	}

	close(models.release)
	executor.Close()

	mustTurnState(t, store, "s1", "r1", TurnStateComplete)
	mustTurnState(t, store, "s2", "r1", TurnStateCancelled)
	if calls := models.recordedCalls(); len(calls) != 1 {
		t.Fatalf("Generate called %d times; want 1 (the cancelled turn must not run)", len(calls))
	}
}

// Cancelling cannot undo an answer that was saved first.
func TestExecutorCancelAfterCompleteKeepsAnswer(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	executor, err := NewExecutor(store, newSyntheticModels(), 1, testGenerationTimeout)
	if err != nil {
		t.Fatal(err)
	}
	defer executor.Close()

	submitAndWait(t, store, executor, "s1", syntheticAdmitRequest("r1"))
	turn, err := executor.Cancel("s1", "r1")
	if err != nil || turn.State != TurnStateComplete {
		t.Fatalf("Cancel after complete = %s, %v; want complete and nil", turn.State, err)
	}
	if got := len(store.Messages("s1")); got != 2 {
		t.Fatalf("messages = %d; want the user message and the saved answer", got)
	}
}

func TestExecutorCancelUnknownTurn(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	executor, err := NewExecutor(store, newSyntheticModels(), 1, testGenerationTimeout)
	if err != nil {
		t.Fatal(err)
	}
	defer executor.Close()

	if _, err := executor.Cancel("s1", "missing"); !errors.Is(err, ErrTurnNotFound) {
		t.Fatalf("err = %v; want ErrTurnNotFound", err)
	}
}
