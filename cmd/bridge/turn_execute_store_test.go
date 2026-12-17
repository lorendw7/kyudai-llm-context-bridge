package main

// L4-5 store tests: the waiting bound and the operations the executor uses.
// Shapes agreed with the user on 2026-12-02 (PLAN.md, L4-5 decisions H–K):
//
//	func NewMemorySessionStoreWithLimit(maxWaiting int) (*MemorySessionStore, error)
//	var ErrExecutorFull, ErrTurnNotFound error
//	func (s *MemorySessionStore) GetTurn(sessionID, requestID string) (Turn, bool)
//	func (s *MemorySessionStore) StartGenerating(sessionID, requestID string, deadline time.Time) (GenerateRequest, error) // deadline added in L4-6
//	func (s *MemorySessionStore) CommitAnswer(sessionID, requestID string,
//		result GenerateResult, messageID string, now time.Time) (Turn, error)
//	func (s *MemorySessionStore) FailTurn(sessionID, requestID string) (Turn, error)
//
// "Waiting" means a turn in the accepted state, counted across all sessions.
// AdmitTurn checks, in order: session, replay, busy, waiting bound, validation.

import (
	"errors"
	"testing"
	"time"
)

func newLimitedAdmitStore(t *testing.T, maxWaiting int, sessionIDs ...string) *MemorySessionStore {
	t.Helper()
	store, err := NewMemorySessionStoreWithLimit(maxWaiting)
	if err != nil {
		t.Fatalf("NewMemorySessionStoreWithLimit(%d): %v", maxWaiting, err)
	}
	for _, id := range sessionIDs {
		if err := store.Add(syntheticSession(t, id)); err != nil {
			t.Fatal(err)
		}
	}
	return store
}

func mustAdmit(t *testing.T, store *MemorySessionStore, sessionID, requestID string) AdmitResult {
	t.Helper()
	result, err := store.AdmitTurn(sessionID, syntheticAdmitRequest(requestID),
		"m-"+sessionID+"-"+requestID, syntheticAdmitTime)
	if err != nil {
		t.Fatalf("AdmitTurn(%s, %s): %v", sessionID, requestID, err)
	}
	return result
}

func mustTurnState(t *testing.T, store *MemorySessionStore, sessionID, requestID string, want TurnState) {
	t.Helper()
	turn, ok := store.GetTurn(sessionID, requestID)
	if !ok {
		t.Fatalf("GetTurn(%s, %s) not found", sessionID, requestID)
	}
	if turn.State != want {
		t.Fatalf("turn %s/%s state = %s; want %s", sessionID, requestID, turn.State, want)
	}
}

func TestNewMemorySessionStoreWithLimitRejectsNonPositive(t *testing.T) {
	for _, limit := range []int{0, -1} {
		if store, err := NewMemorySessionStoreWithLimit(limit); err == nil || store != nil {
			t.Fatalf("limit %d: got %v, %v; want nil store and an error", limit, store, err)
		}
	}
}

func TestAdmitTurnRefusesBeyondWaitingLimitAcrossSessions(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1", "s2", "s3")
	mustAdmit(t, store, "s1", "r1")
	mustAdmit(t, store, "s2", "r1")
	before := takeAdmitSnapshot(t, store, "s3")

	_, err := store.AdmitTurn("s3", syntheticAdmitRequest("r1"), "m3", syntheticAdmitTime)
	if !errors.Is(err, ErrExecutorFull) {
		t.Fatalf("third waiting turn: err = %v; want ErrExecutorFull", err)
	}
	requireUnchanged(t, store, "s3", before)
	if _, ok := store.GetTurn("s3", "r1"); ok {
		t.Fatal("refused admission left a turn behind")
	}
}

func TestWaitingLimitDoesNotRefuseReplayOrHideBusy(t *testing.T) {
	store := newLimitedAdmitStore(t, 1, "s1")
	first := mustAdmit(t, store, "s1", "r1")

	replay, err := store.AdmitTurn("s1", syntheticAdmitRequest("r1"), "m-unused", syntheticAdmitTime)
	if err != nil || !replay.Replayed || replay.Turn != first.Turn {
		t.Fatalf("replay while full = %+v, %v; want the original turn", replay, err)
	}

	// Busy is checked before the bound, so the caller learns the more specific reason.
	if _, err := store.AdmitTurn("s1", syntheticAdmitRequest("r2"), "m2", syntheticAdmitTime); !errors.Is(err, ErrSessionBusy) {
		t.Fatalf("new ID in an active session while full: err = %v; want ErrSessionBusy", err)
	}
}

func TestGeneratingTurnNoLongerCountsAsWaiting(t *testing.T) {
	store := newLimitedAdmitStore(t, 1, "s1", "s2")
	mustAdmit(t, store, "s1", "r1")
	if _, err := store.StartGenerating("s1", "r1", syntheticDeadline); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AdmitTurn("s2", syntheticAdmitRequest("r1"), "m2", syntheticAdmitTime); err != nil {
		t.Fatalf("waiting slot not freed after StartGenerating: %v", err)
	}
}

// Decision F (L4-4): recovery_required still blocks the session.
// No store operation reaches recovery_required yet, so this test sets the
// state through the package-private map written in L4-4.
func TestRecoveryRequiredTurnKeepsSessionBusy(t *testing.T) {
	store := newLimitedAdmitStore(t, 4, "s1")
	admitted := mustAdmit(t, store, "s1", "r1")
	stuck := admitted.Turn
	stuck.State = TurnStateRecoveryRequired
	store.mu.Lock()
	store.turns[turnKey{SessionID: "s1", RequestID: "r1"}] = stuck
	store.mu.Unlock()

	if _, err := store.AdmitTurn("s1", syntheticAdmitRequest("r2"), "m2", syntheticAdmitTime); !errors.Is(err, ErrSessionBusy) {
		t.Fatalf("new request beside recovery_required: err = %v; want ErrSessionBusy", err)
	}
}

func TestStartGeneratingReturnsHistorySnapshot(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	admitted := mustAdmit(t, store, "s1", "r1")

	request, err := store.StartGenerating("s1", "r1", syntheticDeadline)
	if err != nil {
		t.Fatalf("StartGenerating: %v", err)
	}
	mustTurnState(t, store, "s1", "r1", TurnStateGenerating)
	if request.ModelID != "local-model-a" {
		t.Fatalf("ModelID = %q; want local-model-a", request.ModelID)
	}
	if len(request.Messages) != 1 || request.Messages[0] != admitted.Message {
		t.Fatalf("Messages = %+v; want [%+v]", request.Messages, admitted.Message)
	}

	request.Messages[0].Content = "changed by the executor"
	if store.Messages("s1")[0].Content != admitted.Message.Content {
		t.Fatal("history passed to the model shares memory with the store")
	}
}

func TestStartGeneratingRefusesWrongStateOrUnknownTurn(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	mustAdmit(t, store, "s1", "r1")
	if _, err := store.StartGenerating("s1", "r1", syntheticDeadline); err != nil {
		t.Fatal(err)
	}

	if _, err := store.StartGenerating("s1", "r1", syntheticDeadline); !errors.Is(err, ErrInvalidTurnTransition) {
		t.Fatalf("second StartGenerating: err = %v; want ErrInvalidTurnTransition", err)
	}
	if _, err := store.StartGenerating("s1", "missing", syntheticDeadline); !errors.Is(err, ErrTurnNotFound) {
		t.Fatalf("unknown request: err = %v; want ErrTurnNotFound", err)
	}
	if _, err := store.StartGenerating("missing", "r1", syntheticDeadline); !errors.Is(err, ErrTurnNotFound) {
		t.Fatalf("unknown session: err = %v; want ErrTurnNotFound", err)
	}
}

func TestCommitAnswerAppendsAssistantMessageAndCompletes(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	mustAdmit(t, store, "s1", "r1")
	if _, err := store.StartGenerating("s1", "r1", syntheticDeadline); err != nil {
		t.Fatal(err)
	}
	answerTime := syntheticAdmitTime.Add(time.Minute)

	turn, err := store.CommitAnswer("s1", "r1",
		GenerateResult{Content: "Noted: November 12.", InputTokens: 10, OutputTokens: 4},
		"a1", answerTime)
	if err != nil {
		t.Fatalf("CommitAnswer: %v", err)
	}
	if turn.State != TurnStateComplete {
		t.Fatalf("returned state = %s; want complete", turn.State)
	}
	mustTurnState(t, store, "s1", "r1", TurnStateComplete)

	messages := store.Messages("s1")
	want := Message{
		ID: "a1", SessionID: "s1", Seq: 2, UserID: "", Role: MessageRoleAssistant,
		Content: "Noted: November 12.", CreatedAt: answerTime, RequestID: "r1",
	}
	if len(messages) != 2 || messages[1] != want {
		t.Fatalf("Messages = %+v; want second message %+v", messages, want)
	}
	if session, _ := store.Get("s1"); session.Revision != 3 {
		t.Fatalf("revision = %d; want 3 (creation, user, assistant)", session.Revision)
	}

	// A completed turn frees the session for the next request.
	mustAdmit(t, store, "s1", "r2")
}

func TestCommitAnswerOnlyFromGeneratingAndWritesNothingOtherwise(t *testing.T) {
	result := GenerateResult{Content: "late answer"}

	t.Run("still accepted", func(t *testing.T) {
		store := newLimitedAdmitStore(t, 2, "s1")
		mustAdmit(t, store, "s1", "r1")
		before := takeAdmitSnapshot(t, store, "s1")
		if _, err := store.CommitAnswer("s1", "r1", result, "a1", syntheticAdmitTime); !errors.Is(err, ErrInvalidTurnTransition) {
			t.Fatalf("err = %v; want ErrInvalidTurnTransition", err)
		}
		requireUnchanged(t, store, "s1", before)
		mustTurnState(t, store, "s1", "r1", TurnStateAccepted)
	})

	t.Run("already complete", func(t *testing.T) {
		store := newLimitedAdmitStore(t, 2, "s1")
		mustAdmit(t, store, "s1", "r1")
		store.StartGenerating("s1", "r1", syntheticDeadline)
		if _, err := store.CommitAnswer("s1", "r1", GenerateResult{Content: "first"}, "a1", syntheticAdmitTime); err != nil {
			t.Fatal(err)
		}
		before := takeAdmitSnapshot(t, store, "s1")
		if _, err := store.CommitAnswer("s1", "r1", result, "a2", syntheticAdmitTime); !errors.Is(err, ErrInvalidTurnTransition) {
			t.Fatalf("err = %v; want ErrInvalidTurnTransition", err)
		}
		requireUnchanged(t, store, "s1", before)
	})

	t.Run("already failed", func(t *testing.T) {
		store := newLimitedAdmitStore(t, 2, "s1")
		mustAdmit(t, store, "s1", "r1")
		store.StartGenerating("s1", "r1", syntheticDeadline)
		if _, err := store.FailTurn("s1", "r1"); err != nil {
			t.Fatal(err)
		}
		before := takeAdmitSnapshot(t, store, "s1")
		if _, err := store.CommitAnswer("s1", "r1", result, "a1", syntheticAdmitTime); !errors.Is(err, ErrInvalidTurnTransition) {
			t.Fatalf("err = %v; want ErrInvalidTurnTransition", err)
		}
		requireUnchanged(t, store, "s1", before)
		mustTurnState(t, store, "s1", "r1", TurnStateFailed)
	})

	t.Run("invalid answer leaves the turn generating", func(t *testing.T) {
		store := newLimitedAdmitStore(t, 2, "s1")
		mustAdmit(t, store, "s1", "r1")
		store.StartGenerating("s1", "r1", syntheticDeadline)
		before := takeAdmitSnapshot(t, store, "s1")
		if _, err := store.CommitAnswer("s1", "r1", GenerateResult{Content: "  "}, "a1", syntheticAdmitTime); err == nil {
			t.Fatal("empty answer committed")
		}
		requireUnchanged(t, store, "s1", before)
		mustTurnState(t, store, "s1", "r1", TurnStateGenerating)
	})

	t.Run("unknown turn", func(t *testing.T) {
		store := newLimitedAdmitStore(t, 2, "s1")
		if _, err := store.CommitAnswer("s1", "missing", result, "a1", syntheticAdmitTime); !errors.Is(err, ErrTurnNotFound) {
			t.Fatalf("err = %v; want ErrTurnNotFound", err)
		}
	})
}

// L4-7 decision Y added accepted -> failed for a turn the executor refused.
func TestFailTurnFromAcceptedOrGenerating(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	mustAdmit(t, store, "s1", "r0")
	before0 := takeAdmitSnapshot(t, store, "s1")
	if turn, err := store.FailTurn("s1", "r0"); err != nil || turn.State != TurnStateFailed {
		t.Fatalf("FailTurn from accepted = %+v, %v; want failed", turn, err)
	}
	requireUnchanged(t, store, "s1", before0)
	if _, err := store.FailTurn("s1", "r0"); !errors.Is(err, ErrInvalidTurnTransition) {
		t.Fatalf("FailTurn from failed: err = %v; want ErrInvalidTurnTransition", err)
	}

	mustAdmit(t, store, "s1", "r1")
	store.StartGenerating("s1", "r1", syntheticDeadline)
	before := takeAdmitSnapshot(t, store, "s1")

	turn, err := store.FailTurn("s1", "r1")
	if err != nil || turn.State != TurnStateFailed {
		t.Fatalf("FailTurn = %+v, %v; want failed", turn, err)
	}
	requireUnchanged(t, store, "s1", before) // failing writes no message and no revision
	mustTurnState(t, store, "s1", "r1", TurnStateFailed)

	if _, err := store.FailTurn("s1", "missing"); !errors.Is(err, ErrTurnNotFound) {
		t.Fatalf("unknown turn: err = %v; want ErrTurnNotFound", err)
	}
	// A failed turn is terminal, so the session accepts a new request.
	mustAdmit(t, store, "s1", "r2")
}
