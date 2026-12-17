package main

// L4-4 acceptance tests for atomic turn admission.
// Shapes agreed with the user on 2026-12-02 (PLAN.md, L4-4 decisions A–G):
//
//	func (s *MemorySessionStore) AdmitTurn(sessionID string, request CreateTurnRequest,
//		messageID string, now time.Time) (AdmitResult, error)
//	type AdmitResult struct { Turn Turn; Message Message; Revision uint64; Replayed bool }
//	func (s *MemorySessionStore) Messages(sessionID string) []Message // copy, in Seq order
//	var ErrSessionNotFound, ErrSessionBusy error; Message.Seq uint64
//
// The tests assert only through these methods and Get, never through private fields.

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

var syntheticAdmitTime = time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)

func syntheticAdmitRequest(requestID string) CreateTurnRequest {
	return CreateTurnRequest{
		SchemaVersion: "1",
		RequestID:     requestID,
		ModelID:       "local-model-a",
		Content:       "The report deadline is November 12.",
	}
}

func newAdmitStore(t *testing.T, sessionIDs ...string) *MemorySessionStore {
	t.Helper()
	store := NewMemorySessionStore()
	for _, id := range sessionIDs {
		if err := store.Add(syntheticSession(t, id)); err != nil {
			t.Fatal(err)
		}
	}
	return store
}

// snapshot captures everything a refused request must leave untouched.
type admitSnapshot struct {
	revision uint64
	messages []Message
}

func takeAdmitSnapshot(t *testing.T, store *MemorySessionStore, sessionID string) admitSnapshot {
	t.Helper()
	session, ok := store.Get(sessionID)
	if !ok {
		t.Fatalf("session %q missing", sessionID)
	}
	return admitSnapshot{revision: session.Revision, messages: store.Messages(sessionID)}
}

func requireUnchanged(t *testing.T, store *MemorySessionStore, sessionID string, before admitSnapshot) {
	t.Helper()
	after := takeAdmitSnapshot(t, store, sessionID)
	if after.revision != before.revision {
		t.Fatalf("revision changed from %d to %d", before.revision, after.revision)
	}
	if len(after.messages) != len(before.messages) {
		t.Fatalf("message count changed from %d to %d", len(before.messages), len(after.messages))
	}
	for i := range before.messages {
		if after.messages[i] != before.messages[i] {
			t.Fatalf("message %d changed: %+v -> %+v", i, before.messages[i], after.messages[i])
		}
	}
}

func TestAdmitTurnFirstRequestWritesTurnMessageAndRevision(t *testing.T) {
	store := newAdmitStore(t, "s1")
	request := syntheticAdmitRequest("r1")

	got, err := store.AdmitTurn("s1", request, "m1", syntheticAdmitTime)
	if err != nil {
		t.Fatalf("AdmitTurn: %v", err)
	}
	if got.Replayed {
		t.Fatal("first admission reported Replayed = true")
	}
	if got.Turn.SessionID != "s1" || got.Turn.RequestID != "r1" || got.Turn.State != TurnStateAccepted {
		t.Fatalf("turn = %+v; want s1/r1/accepted", got.Turn)
	}
	if got.Revision != 2 {
		t.Fatalf("Revision = %d; want 2 (1 at creation + one user message)", got.Revision)
	}

	want := Message{
		ID: "m1", SessionID: "s1", UserID: "user-1", Role: MessageRoleUser,
		Content: request.Content, CreatedAt: syntheticAdmitTime, Seq: 1, RequestID: "r1",
	}
	if got.Message != want {
		t.Fatalf("Message = %+v\nwant      %+v", got.Message, want)
	}

	session, _ := store.Get("s1")
	if session.Revision != 2 {
		t.Fatalf("stored session revision = %d; want 2", session.Revision)
	}
	messages := store.Messages("s1")
	if len(messages) != 1 || messages[0] != want {
		t.Fatalf("Messages = %+v; want [%+v]", messages, want)
	}
}

func TestAdmitTurnReplayReturnsSameTurnWithoutWriting(t *testing.T) {
	store := newAdmitStore(t, "s1")
	first, err := store.AdmitTurn("s1", syntheticAdmitRequest("r1"), "m1", syntheticAdmitTime)
	if err != nil {
		t.Fatal(err)
	}
	before := takeAdmitSnapshot(t, store, "s1")

	// A replay arrives later with a fresh message ID; that ID must be discarded.
	again, err := store.AdmitTurn("s1", syntheticAdmitRequest("r1"), "m-unused",
		syntheticAdmitTime.Add(time.Second))
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if !again.Replayed {
		t.Fatal("replay reported Replayed = false")
	}
	if again.Turn != first.Turn {
		t.Fatalf("replay turn = %+v; want %+v", again.Turn, first.Turn)
	}
	if again.Revision != 2 {
		t.Fatalf("replay Revision = %d; want 2", again.Revision)
	}
	requireUnchanged(t, store, "s1", before)
}

func TestAdmitTurnRefusalsWriteNothing(t *testing.T) {
	changedContent := syntheticAdmitRequest("r1")
	changedContent.Content = "The report deadline is November 15."
	changedModel := syntheticAdmitRequest("r1")
	changedModel.ModelID = "local-model-b"
	invalid := syntheticAdmitRequest("r3")
	invalid.Content = "   "

	tests := []struct {
		name      string
		request   CreateTurnRequest
		messageID string
		now       time.Time
		wantIs    error // nil means "any non-nil error"
	}{
		{"changed content with active ID is conflict, not busy", changedContent, "m2", syntheticAdmitTime, ErrTurnRequestConflict},
		{"changed model with active ID is conflict", changedModel, "m2", syntheticAdmitTime, ErrTurnRequestConflict},
		{"different ID while active is busy", syntheticAdmitRequest("r2"), "m2", syntheticAdmitTime, ErrSessionBusy},
		{"invalid request", invalid, "m2", syntheticAdmitTime, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := newAdmitStore(t, "s1")
			if _, err := store.AdmitTurn("s1", syntheticAdmitRequest("r1"), "m1", syntheticAdmitTime); err != nil {
				t.Fatal(err)
			}
			before := takeAdmitSnapshot(t, store, "s1")

			_, err := store.AdmitTurn("s1", tc.request, tc.messageID, tc.now)
			if err == nil {
				t.Fatal("AdmitTurn succeeded; want an error")
			}
			if tc.wantIs != nil && !errors.Is(err, tc.wantIs) {
				t.Fatalf("err = %v; want errors.Is(err, %v)", err, tc.wantIs)
			}
			requireUnchanged(t, store, "s1", before)
		})
	}
}

// A replay never uses the message ID or time, so argument validation is
// exercised only on a first request in an otherwise empty session.
func TestAdmitTurnInvalidFirstRequestWritesNothing(t *testing.T) {
	invalid := syntheticAdmitRequest("r1")
	invalid.SchemaVersion = "2"

	tests := []struct {
		name      string
		request   CreateTurnRequest
		messageID string
		now       time.Time
	}{
		{"unsupported schema version", invalid, "m1", syntheticAdmitTime},
		{"empty message ID", syntheticAdmitRequest("r1"), "", syntheticAdmitTime},
		{"zero time", syntheticAdmitRequest("r1"), "m1", time.Time{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := newAdmitStore(t, "s1")
			before := takeAdmitSnapshot(t, store, "s1")

			if _, err := store.AdmitTurn("s1", tc.request, tc.messageID, tc.now); err == nil {
				t.Fatal("invalid first request admitted")
			}
			requireUnchanged(t, store, "s1", before)

			// The refusal must not leave a half-written turn that makes the session busy.
			if _, err := store.AdmitTurn("s1", syntheticAdmitRequest("r2"), "m2", syntheticAdmitTime); err != nil {
				t.Fatalf("valid request after a refusal: %v", err)
			}
		})
	}
}

func TestAdmitTurnUnknownSession(t *testing.T) {
	store := newAdmitStore(t, "s1")
	_, err := store.AdmitTurn("missing", syntheticAdmitRequest("r1"), "m1", syntheticAdmitTime)
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("err = %v; want ErrSessionNotFound", err)
	}
	if got := store.Messages("missing"); len(got) != 0 {
		t.Fatalf("Messages(missing) = %+v; want empty", got)
	}
	if _, ok := store.Get("missing"); ok {
		t.Fatal("AdmitTurn created a session")
	}
}

func TestAdmitTurnSessionsAreIndependent(t *testing.T) {
	store := newAdmitStore(t, "s1", "s2")
	if _, err := store.AdmitTurn("s1", syntheticAdmitRequest("r1"), "m1", syntheticAdmitTime); err != nil {
		t.Fatal(err)
	}
	got, err := store.AdmitTurn("s2", syntheticAdmitRequest("r2"), "m2", syntheticAdmitTime)
	if err != nil {
		t.Fatalf("active turn in s1 blocked s2: %v", err)
	}
	if got.Message.Seq != 1 || got.Revision != 2 {
		t.Fatalf("s2 Seq/Revision = %d/%d; want 1/2 (per-session counters)", got.Message.Seq, got.Revision)
	}
}

func TestMessagesReturnsACopy(t *testing.T) {
	store := newAdmitStore(t, "s1")
	if _, err := store.AdmitTurn("s1", syntheticAdmitRequest("r1"), "m1", syntheticAdmitTime); err != nil {
		t.Fatal(err)
	}
	first := store.Messages("s1")
	first[0].Content = "changed by caller"
	if again := store.Messages("s1"); again[0].Content != syntheticAdmitRequest("r1").Content {
		t.Fatal("modifying the returned slice changed stored messages")
	}
}

// The L4-4 question: 32 identical r1 requests and one r2 request arrive at once.
// Either ID may win the lock; the test never assumes r1 wins.
func TestAdmitTurnConcurrentReplayAndCompetingRequest(t *testing.T) {
	const replays = 32

	for round := 0; round < 20; round++ {
		store := newAdmitStore(t, "s1")

		type outcome struct {
			requestID string
			result    AdmitResult
			err       error
		}
		outcomes := make(chan outcome, replays+1)
		start := make(chan struct{})
		var wg sync.WaitGroup

		launch := func(requestID, messageID string) {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				r, err := store.AdmitTurn("s1", syntheticAdmitRequest(requestID), messageID, syntheticAdmitTime)
				outcomes <- outcome{requestID, r, err}
			}()
		}
		for i := 0; i < replays; i++ {
			launch("r1", fmt.Sprintf("m-r1-%d", i))
		}
		launch("r2", "m-r2")

		close(start)
		wg.Wait()
		close(outcomes)

		admitted := map[string][]AdmitResult{}
		busy := map[string]int{}
		for o := range outcomes {
			switch {
			case o.err == nil:
				admitted[o.requestID] = append(admitted[o.requestID], o.result)
			case errors.Is(o.err, ErrSessionBusy):
				busy[o.requestID]++
			default:
				t.Fatalf("round %d: %s: unexpected error %v", round, o.requestID, o.err)
			}
		}

		if len(admitted) != 1 {
			t.Fatalf("round %d: admitted IDs = %d; want exactly 1", round, len(admitted))
		}
		var winner string
		for id := range admitted {
			winner = id
		}
		loser, loserCount, winnerCount := "r2", 1, replays
		if winner == "r2" {
			loser, loserCount, winnerCount = "r1", replays, 1
		}

		results := admitted[winner]
		if len(results) != winnerCount || busy[winner] != 0 {
			t.Fatalf("round %d: winner %s admitted %d, busy %d; want %d, 0",
				round, winner, len(results), busy[winner], winnerCount)
		}
		if busy[loser] != loserCount {
			t.Fatalf("round %d: loser %s busy %d; want %d", round, loser, busy[loser], loserCount)
		}

		fresh := 0
		for _, r := range results {
			if !r.Replayed {
				fresh++
			}
			if r.Turn != results[0].Turn {
				t.Fatalf("round %d: different turns returned for %s", round, winner)
			}
			if r.Revision != 2 {
				t.Fatalf("round %d: Revision = %d; want 2", round, r.Revision)
			}
		}
		if fresh != 1 {
			t.Fatalf("round %d: %d results had Replayed = false; want 1", round, fresh)
		}

		messages := store.Messages("s1")
		if len(messages) != 1 || messages[0].Seq != 1 {
			t.Fatalf("round %d: messages = %+v; want one with Seq 1", round, messages)
		}
		if session, _ := store.Get("s1"); session.Revision != 2 {
			t.Fatalf("round %d: session revision = %d; want 2", round, session.Revision)
		}
	}
}
