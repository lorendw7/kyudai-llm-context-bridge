package main

// L4-6 store tests: the generation deadline and explicit cancellation.
// Shapes approved by the user on 2026-12-08 (PLAN.md, L4-6 decisions L–T):
//
//	type Turn struct { ...; Deadline time.Time }   // set by StartGenerating
//	func (s *MemorySessionStore) StartGenerating(sessionID, requestID string,
//		deadline time.Time) (GenerateRequest, error)
//	var ErrGenerationDeadline error
//	func (s *MemorySessionStore) CancelTurn(sessionID, requestID string) (Turn, error)
//
// L: the deadline counts from the move to generating.
// M: CommitAnswer at or after the deadline marks the turn failed inside the
//    same critical section and writes no message.
// P: "at or after" means !now.Before(turn.Deadline).
// Q: CancelTurn moves accepted or generating to cancelled. From any other
//    state it changes nothing and returns the current turn with a nil error.
//
// Times are passed in explicitly, so these tests never sleep.

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// syntheticDeadline is far enough after syntheticAdmitTime that the L4-5
// tests, which commit a minute after admission, stay inside it.
var syntheticDeadline = syntheticAdmitTime.Add(time.Hour)

func mustStartGenerating(t *testing.T, store *MemorySessionStore, sessionID, requestID string, deadline time.Time) {
	t.Helper()
	if _, err := store.StartGenerating(sessionID, requestID, deadline); err != nil {
		t.Fatalf("StartGenerating(%s, %s): %v", sessionID, requestID, err)
	}
}

// placeTurnState puts a turn into a state that no store operation reaches
// yet, through the package-private map (as in the L4-5 recovery test).
func placeTurnState(t *testing.T, store *MemorySessionStore, sessionID, requestID string, state TurnState) {
	t.Helper()
	key := turnKey{SessionID: sessionID, RequestID: requestID}
	store.mu.Lock()
	defer store.mu.Unlock()
	turn, ok := store.turns[key]
	if !ok {
		t.Fatalf("turn %s/%s missing", sessionID, requestID)
	}
	turn.State = state
	store.turns[key] = turn
}

func TestStartGeneratingRecordsDeadline(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	mustAdmit(t, store, "s1", "r1")

	accepted, _ := store.GetTurn("s1", "r1")
	if !accepted.Deadline.IsZero() {
		t.Fatalf("accepted turn already has a deadline: %v", accepted.Deadline)
	}

	mustStartGenerating(t, store, "s1", "r1", syntheticDeadline)
	turn, _ := store.GetTurn("s1", "r1")
	if !turn.Deadline.Equal(syntheticDeadline) {
		t.Fatalf("Deadline = %v; want %v", turn.Deadline, syntheticDeadline)
	}
}

// A zero deadline would make every later commit count as late, so it is
// refused before anything changes.
func TestStartGeneratingRejectsZeroDeadline(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	mustAdmit(t, store, "s1", "r1")

	if _, err := store.StartGenerating("s1", "r1", time.Time{}); err == nil {
		t.Fatal("StartGenerating accepted a zero deadline")
	}
	mustTurnState(t, store, "s1", "r1", TurnStateAccepted)
	if turn, _ := store.GetTurn("s1", "r1"); !turn.Deadline.IsZero() {
		t.Fatalf("refused call still recorded a deadline: %v", turn.Deadline)
	}
}

func TestCommitAnswerJustBeforeDeadlineCompletes(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	mustAdmit(t, store, "s1", "r1")
	mustStartGenerating(t, store, "s1", "r1", syntheticDeadline)

	turn, err := store.CommitAnswer("s1", "r1", GenerateResult{Content: "November 15."},
		"a1", syntheticDeadline.Add(-time.Nanosecond))
	if err != nil || turn.State != TurnStateComplete {
		t.Fatalf("CommitAnswer one nanosecond early = %+v, %v; want complete", turn.State, err)
	}
	if got := len(store.Messages("s1")); got != 2 {
		t.Fatalf("messages = %d; want 2", got)
	}
}

// Decision M: the late answer is discarded and the turn becomes failed in
// the same call, so nothing can slip in between.
func TestCommitAnswerAtOrAfterDeadlineFailsAndWritesNothing(t *testing.T) {
	for name, now := range map[string]time.Time{
		"exactly at the deadline": syntheticDeadline,
		"after the deadline":      syntheticDeadline.Add(time.Second),
	} {
		t.Run(name, func(t *testing.T) {
			store := newLimitedAdmitStore(t, 2, "s1")
			mustAdmit(t, store, "s1", "r1")
			mustStartGenerating(t, store, "s1", "r1", syntheticDeadline)
			before := takeAdmitSnapshot(t, store, "s1")

			_, err := store.CommitAnswer("s1", "r1", GenerateResult{Content: "late answer"}, "a1", now)
			if !errors.Is(err, ErrGenerationDeadline) {
				t.Fatalf("err = %v; want ErrGenerationDeadline", err)
			}
			requireUnchanged(t, store, "s1", before)
			mustTurnState(t, store, "s1", "r1", TurnStateFailed)

			// The turn is terminal now: a second late answer cannot write.
			if _, err := store.CommitAnswer("s1", "r1", GenerateResult{Content: "later"}, "a2", now); !errors.Is(err, ErrInvalidTurnTransition) {
				t.Fatalf("second commit: err = %v; want ErrInvalidTurnTransition", err)
			}
			requireUnchanged(t, store, "s1", before)
			mustAdmit(t, store, "s1", "r2") // failed frees the session
		})
	}
}

func TestCancelTurnFromAcceptedFreesSessionAndWaitingSlot(t *testing.T) {
	store := newLimitedAdmitStore(t, 1, "s1", "s2")
	mustAdmit(t, store, "s1", "r1")
	if _, err := store.AdmitTurn("s2", syntheticAdmitRequest("r1"), "m-s2", syntheticAdmitTime); !errors.Is(err, ErrExecutorFull) {
		t.Fatalf("precondition: err = %v; want ErrExecutorFull", err)
	}
	before := takeAdmitSnapshot(t, store, "s1")

	turn, err := store.CancelTurn("s1", "r1")
	if err != nil || turn.State != TurnStateCancelled {
		t.Fatalf("CancelTurn = %+v, %v; want cancelled", turn.State, err)
	}
	// The user message stays recorded; cancelling writes nothing new.
	requireUnchanged(t, store, "s1", before)

	// A worker that picks the turn up later must not start it.
	if _, err := store.StartGenerating("s1", "r1", syntheticDeadline); !errors.Is(err, ErrInvalidTurnTransition) {
		t.Fatalf("StartGenerating after cancel: err = %v; want ErrInvalidTurnTransition", err)
	}
	mustAdmit(t, store, "s2", "r1") // the waiting slot is free

	// Release that slot again, then check that s1 itself is no longer busy.
	if _, err := store.CancelTurn("s2", "r1"); err != nil {
		t.Fatal(err)
	}
	mustAdmit(t, store, "s1", "r2")
}

func TestCancelTurnFromGeneratingBlocksLaterAnswer(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	mustAdmit(t, store, "s1", "r1")
	mustStartGenerating(t, store, "s1", "r1", syntheticDeadline)
	before := takeAdmitSnapshot(t, store, "s1")

	turn, err := store.CancelTurn("s1", "r1")
	if err != nil || turn.State != TurnStateCancelled {
		t.Fatalf("CancelTurn = %+v, %v; want cancelled", turn.State, err)
	}

	// The model answers in time, but the cancel already won.
	if _, err := store.CommitAnswer("s1", "r1", GenerateResult{Content: "November 15."}, "a1", syntheticAdmitTime); !errors.Is(err, ErrInvalidTurnTransition) {
		t.Fatalf("commit after cancel: err = %v; want ErrInvalidTurnTransition", err)
	}
	// The executor's FailTurn after that must not turn cancelled into failed.
	if _, err := store.FailTurn("s1", "r1"); !errors.Is(err, ErrInvalidTurnTransition) {
		t.Fatalf("FailTurn after cancel: err = %v; want ErrInvalidTurnTransition", err)
	}
	requireUnchanged(t, store, "s1", before)
	mustTurnState(t, store, "s1", "r1", TurnStateCancelled)
}

// Decision Q: cancelling is best effort. Where the transition table has no
// edge to cancelled, nothing changes and the authoritative state comes back.
func TestCancelTurnLeavesOtherStatesUnchanged(t *testing.T) {
	setups := map[TurnState]func(t *testing.T, store *MemorySessionStore){
		TurnStateComplete: func(t *testing.T, store *MemorySessionStore) {
			mustStartGenerating(t, store, "s1", "r1", syntheticDeadline)
			if _, err := store.CommitAnswer("s1", "r1", GenerateResult{Content: "November 15."}, "a1", syntheticAdmitTime); err != nil {
				t.Fatal(err)
			}
		},
		TurnStateFailed: func(t *testing.T, store *MemorySessionStore) {
			mustStartGenerating(t, store, "s1", "r1", syntheticDeadline)
			if _, err := store.FailTurn("s1", "r1"); err != nil {
				t.Fatal(err)
			}
		},
		TurnStateCancelled: func(t *testing.T, store *MemorySessionStore) {
			if _, err := store.CancelTurn("s1", "r1"); err != nil {
				t.Fatal(err)
			}
		},
		TurnStateAnswerSaved: func(t *testing.T, store *MemorySessionStore) {
			placeTurnState(t, store, "s1", "r1", TurnStateAnswerSaved)
		},
		TurnStateMemoryPending: func(t *testing.T, store *MemorySessionStore) {
			placeTurnState(t, store, "s1", "r1", TurnStateMemoryPending)
		},
		TurnStateRecoveryRequired: func(t *testing.T, store *MemorySessionStore) {
			placeTurnState(t, store, "s1", "r1", TurnStateRecoveryRequired)
		},
	}
	for state, setup := range setups {
		t.Run(string(state), func(t *testing.T) {
			store := newLimitedAdmitStore(t, 2, "s1")
			mustAdmit(t, store, "s1", "r1")
			setup(t, store)
			before := takeAdmitSnapshot(t, store, "s1")

			turn, err := store.CancelTurn("s1", "r1")
			if err != nil {
				t.Fatalf("CancelTurn: err = %v; want nil", err)
			}
			if turn.State != state {
				t.Fatalf("returned state = %s; want %s", turn.State, state)
			}
			requireUnchanged(t, store, "s1", before)
			mustTurnState(t, store, "s1", "r1", state)
		})
	}
}

func TestCancelTurnUnknown(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	if _, err := store.CancelTurn("s1", "missing"); !errors.Is(err, ErrTurnNotFound) {
		t.Fatalf("unknown request: err = %v; want ErrTurnNotFound", err)
	}
	if _, err := store.CancelTurn("missing", "r1"); !errors.Is(err, ErrTurnNotFound) {
		t.Fatalf("unknown session: err = %v; want ErrTurnNotFound", err)
	}
}

// Contract: replaying the original ID and payload after cancellation returns
// the cancelled turn and admits nothing new.
func TestReplayAfterCancelReturnsCancelledTurn(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	mustAdmit(t, store, "s1", "r1")
	if _, err := store.CancelTurn("s1", "r1"); err != nil {
		t.Fatal(err)
	}
	before := takeAdmitSnapshot(t, store, "s1")

	result, err := store.AdmitTurn("s1", syntheticAdmitRequest("r1"), "m-replay", syntheticAdmitTime)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if !result.Replayed || result.Turn.State != TurnStateCancelled {
		t.Fatalf("replay = Replayed %v, state %s; want true, cancelled", result.Replayed, result.Turn.State)
	}
	requireUnchanged(t, store, "s1", before)
}

// The deadline, a cancel and an answer can arrive together. The store lock
// decides one winner, and the loser changes nothing.
func TestDeadlineCancelAndAnswerRaces(t *testing.T) {
	cases := []struct {
		name       string
		commitAt   time.Time
		commitWins TurnState // final state when the commit takes the lock first
	}{
		{"late answer against cancel", syntheticDeadline.Add(time.Second), TurnStateFailed},
		{"timely answer against cancel", syntheticAdmitTime, TurnStateComplete},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			seen := map[TurnState]int{}
			for round := 0; round < 50; round++ {
				store := newLimitedAdmitStore(t, 2, "s1")
				mustAdmit(t, store, "s1", "r1")
				mustStartGenerating(t, store, "s1", "r1", syntheticDeadline)

				var (
					wg        sync.WaitGroup
					commitErr error
					cancelled Turn
					cancelErr error
				)
				start := make(chan struct{})
				wg.Add(2)
				go func() {
					defer wg.Done()
					<-start
					_, commitErr = store.CommitAnswer("s1", "r1", GenerateResult{Content: "November 15."}, "a1", tc.commitAt)
				}()
				go func() {
					defer wg.Done()
					<-start
					cancelled, cancelErr = store.CancelTurn("s1", "r1")
				}()
				close(start)
				wg.Wait()

				if cancelErr != nil {
					t.Fatalf("round %d: CancelTurn err = %v", round, cancelErr)
				}
				final, _ := store.GetTurn("s1", "r1")
				if cancelled.State != final.State {
					t.Fatalf("round %d: CancelTurn returned %s but the store holds %s", round, cancelled.State, final.State)
				}
				messages := len(store.Messages("s1"))
				switch final.State {
				case TurnStateCancelled:
					if !errors.Is(commitErr, ErrInvalidTurnTransition) || messages != 1 {
						t.Fatalf("round %d: cancel won but commit err = %v, messages = %d", round, commitErr, messages)
					}
				case tc.commitWins:
					wantMessages := 1
					if tc.commitWins == TurnStateComplete {
						wantMessages = 2
						if commitErr != nil {
							t.Fatalf("round %d: answer saved but commit err = %v", round, commitErr)
						}
					} else if !errors.Is(commitErr, ErrGenerationDeadline) {
						t.Fatalf("round %d: deadline won but commit err = %v", round, commitErr)
					}
					if messages != wantMessages {
						t.Fatalf("round %d: final %s with %d messages; want %d", round, final.State, messages, wantMessages)
					}
				default:
					t.Fatalf("round %d: final state %s; want cancelled or %s", round, final.State, tc.commitWins)
				}
				seen[final.State]++
			}
			t.Logf("winners over 50 rounds: %v", seen)
		})
	}
}
