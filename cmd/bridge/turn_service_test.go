package main

// L4-7 ownership and the turn use case. Shapes approved by the user on
// 2026-12-10 (PLAN.md, L4-7 decisions W–Y):
//
//	func ownedSession(store *MemorySessionStore, principal Principal,
//		sessionID string) (Session, error) // W
//	type TurnService struct { store *MemorySessionStore; executor *Executor }
//	func (s TurnService) Submit(principal Principal, sessionID string,
//		request CreateTurnRequest, now time.Time) (AdmitResult, error) // X
//
// W: missing and foreign-owned sessions both give ErrSessionNotFound.
// X: check ownership, create the message ID outside the critical section,
//    AdmitTurn, return a replay as is, otherwise executor.Submit.
// Y: when executor.Submit fails after admission, FailTurn marks the turn
//    failed and Submit returns the error.
//
// syntheticSession is owned by lab-a / user-1.

import (
	"errors"
	"testing"
)

var (
	ownerPrincipal        = Principal{LabID: "lab-a", UserID: "user-1"}
	otherUserPrincipal    = Principal{LabID: "lab-a", UserID: "user-2"}
	sameUserOtherLabOwner = Principal{LabID: "lab-b", UserID: "user-1"}
)

func TestOwnedSessionReturnsTheOwnersSession(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	got, err := ownedSession(store, ownerPrincipal, "s1")
	if err != nil {
		t.Fatalf("ownedSession: %v", err)
	}
	if want, _ := store.Get("s1"); got != want {
		t.Fatalf("ownedSession = %+v; want %+v", got, want)
	}
}

func TestOwnedSessionHidesMissingAndForeignSessionsAlike(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	cases := []struct {
		name      string
		principal Principal
		sessionID string
	}{
		{"missing session", ownerPrincipal, "no-such-session"},
		{"another user in the same lab", otherUserPrincipal, "s1"},
		{"the same user ID in another lab", sameUserOtherLabOwner, "s1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ownedSession(store, tc.principal, tc.sessionID)
			if !errors.Is(err, ErrSessionNotFound) {
				t.Fatalf("err = %v; want ErrSessionNotFound", err)
			}
			if got != (Session{}) {
				t.Fatalf("session = %+v; want the zero Session", got)
			}
		})
	}
}

func newTurnServiceForTest(t *testing.T, sessionIDs ...string) (TurnService, *MemorySessionStore, *historyModelClient, *Executor) {
	t.Helper()
	store := newLimitedAdmitStore(t, 2, sessionIDs...)
	models := &historyModelClient{answers: map[string]string{"local-model-a": "Model A answer."}}
	executor, err := NewExecutor(store, models, 1, testGenerationTimeout)
	if err != nil {
		t.Fatal(err)
	}
	return TurnService{store: store, executor: executor}, store, models, executor
}

func TestTurnServiceSubmitRunsTheOwnersTurn(t *testing.T) {
	service, store, models, executor := newTurnServiceForTest(t, "s1")
	defer executor.Close()

	request := syntheticAdmitRequest("r1")
	result, err := service.Submit(ownerPrincipal, "s1", request, syntheticAdmitTime)
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if result.Replayed {
		t.Fatal("a new request was reported as a replay")
	}
	if result.Turn.RequestID != "r1" || result.Message.RequestID != "r1" {
		t.Fatalf("result = %+v; want turn and message for r1", result)
	}
	if result.Message.ID == "" {
		t.Fatal("Submit did not create a message ID")
	}

	waitForTurnState(t, store, "s1", "r1", TurnStateComplete)
	if got := len(models.recordedCalls()); got != 1 {
		t.Fatalf("Generate called %d times; want 1", got)
	}
}

func TestTurnServiceSubmitRefusesOtherOwnersAndWritesNothing(t *testing.T) {
	service, store, models, executor := newTurnServiceForTest(t, "s1")
	defer executor.Close()

	for _, principal := range []Principal{otherUserPrincipal, sameUserOtherLabOwner} {
		before := takeAdmitSnapshot(t, store, "s1")
		_, err := service.Submit(principal, "s1", syntheticAdmitRequest("r1"), syntheticAdmitTime)
		if !errors.Is(err, ErrSessionNotFound) {
			t.Fatalf("Submit as %+v: err = %v; want ErrSessionNotFound", principal, err)
		}
		requireUnchanged(t, store, "s1", before)
		if _, exists := store.GetTurn("s1", "r1"); exists {
			t.Fatalf("Submit as %+v created a turn", principal)
		}
	}

	_, err := service.Submit(ownerPrincipal, "no-such-session", syntheticAdmitRequest("r1"), syntheticAdmitTime)
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("Submit to a missing session: err = %v; want ErrSessionNotFound", err)
	}

	if got := len(models.recordedCalls()); got != 0 {
		t.Fatalf("Generate called %d times; want 0", got)
	}
}

func TestTurnServiceReplayDoesNotSubmitAgain(t *testing.T) {
	service, store, models, executor := newTurnServiceForTest(t, "s1")
	defer executor.Close()

	request := syntheticAdmitRequest("r1")
	first, err := service.Submit(ownerPrincipal, "s1", request, syntheticAdmitTime)
	if err != nil {
		t.Fatal(err)
	}
	waitForTurnState(t, store, "s1", "r1", TurnStateComplete)

	replay, err := service.Submit(ownerPrincipal, "s1", request, syntheticAdmitTime)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if !replay.Replayed || replay.Turn.State != TurnStateComplete {
		t.Fatalf("replay = %+v; want Replayed with the complete turn", replay)
	}

	executor.Close() // drain: a wrongly queued second run would show up below
	if got := len(models.recordedCalls()); got != 1 {
		t.Fatalf("Generate called %d times; want 1", got)
	}
	if got := len(store.Messages("s1")); got != 2 {
		t.Fatalf("stored messages = %d; want 2 (one user, one answer)", got)
	}
	if first.Message.ID == "" {
		t.Fatal("first Submit returned no message")
	}
}

func TestTurnServiceReturnsConflictForChangedReplay(t *testing.T) {
	service, store, _, executor := newTurnServiceForTest(t, "s1")
	defer executor.Close()

	request := syntheticAdmitRequest("r1")
	if _, err := service.Submit(ownerPrincipal, "s1", request, syntheticAdmitTime); err != nil {
		t.Fatal(err)
	}
	waitForTurnState(t, store, "s1", "r1", TurnStateComplete)

	changed := request
	changed.Content = "The report deadline is November 15."
	if _, err := service.Submit(ownerPrincipal, "s1", changed, syntheticAdmitTime); !errors.Is(err, ErrTurnRequestConflict) {
		t.Fatalf("changed replay: err = %v; want ErrTurnRequestConflict", err)
	}
}

func TestTurnServiceFailsTheTurnWhenSubmitIsRefused(t *testing.T) {
	service, store, models, executor := newTurnServiceForTest(t, "s1")
	executor.Close() // admission still succeeds; executor.Submit will refuse

	_, err := service.Submit(ownerPrincipal, "s1", syntheticAdmitRequest("r1"), syntheticAdmitTime)
	if !errors.Is(err, ErrExecutorClosed) {
		t.Fatalf("err = %v; want ErrExecutorClosed", err)
	}
	mustTurnState(t, store, "s1", "r1", TurnStateFailed)

	// The user message stays recorded, and the session is not left busy.
	if got := len(store.Messages("s1")); got != 1 {
		t.Fatalf("stored messages = %d; want the one user message", got)
	}
	mustAdmit(t, store, "s1", "r2")

	if got := len(models.recordedCalls()); got != 0 {
		t.Fatalf("Generate called %d times; want 0", got)
	}
}
