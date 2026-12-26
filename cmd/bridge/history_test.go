package main

// L4-7 history tests. Shapes approved by the user on 2026-12-10
// (PLAN.md, L4-7 decisions U–Y):
//
//	Message.RequestID string // U: filled by AdmitTurn and CommitAnswer
//	func buildHistory(messages []Message, states map[string]TurnState,
//		currentRequestID string) []Message // V
//
// V keeps, in Seq order, the messages whose turn is complete plus the user
// message of the current turn. StartGenerating calls it inside its critical
// section. Failed and cancelled turns stay recorded in the store but are
// omitted from model input.

import (
	"fmt"
	"slices"
	"testing"
)

func historyMessage(id string, seq uint64, requestID string, role MessageRole) Message {
	userID := ""
	if role == MessageRoleUser {
		userID = "user-1"
	}
	return Message{
		ID:        id,
		SessionID: "s1",
		Seq:       seq,
		RequestID: requestID,
		UserID:    userID,
		Role:      role,
		Content:   "content of " + id,
		CreatedAt: syntheticAdmitTime,
	}
}

func messageIDs(messages []Message) []string {
	ids := make([]string, len(messages))
	for i, m := range messages {
		ids[i] = m.ID
	}
	return ids
}

func requireMessageIDs(t *testing.T, label string, got []Message, want []string) {
	t.Helper()
	if ids := messageIDs(got); !slices.Equal(ids, want) {
		t.Fatalf("%s = %v; want %v", label, ids, want)
	}
}

func TestBuildHistoryKeepsCompletedPairsAndCurrentMessage(t *testing.T) {
	user1 := historyMessage("user1", 1, "t1", MessageRoleUser)
	answer1 := historyMessage("answer1", 2, "t1", MessageRoleAssistant)
	failedUser := historyMessage("failed", 3, "t2", MessageRoleUser)
	user2 := historyMessage("user2", 4, "t3", MessageRoleUser)
	answer2 := historyMessage("answer2", 5, "t3", MessageRoleAssistant)
	cancelledUser := historyMessage("cancelled", 6, "t4", MessageRoleUser)
	unknownUser := historyMessage("unknown", 7, "t-unknown", MessageRoleUser)
	user3 := historyMessage("user3", 8, "t5", MessageRoleUser)

	cases := []struct {
		name     string
		messages []Message
		states   map[string]TurnState
		current  string
		want     []string
	}{
		{
			name:     "first turn: only the current message",
			messages: []Message{user1},
			states:   map[string]TurnState{"t1": TurnStateGenerating},
			current:  "t1",
			want:     []string{"user1"},
		},
		{
			name:     "nil states still keeps the current message",
			messages: []Message{user1},
			states:   nil,
			current:  "t1",
			want:     []string{"user1"},
		},
		{
			name:     "completed pair before the current message",
			messages: []Message{user1, answer1, user2},
			states:   map[string]TurnState{"t1": TurnStateComplete, "t3": TurnStateGenerating},
			current:  "t3",
			want:     []string{"user1", "answer1", "user2"},
		},
		{
			name:     "failed and cancelled user messages are omitted",
			messages: []Message{user1, answer1, failedUser, user2, answer2, cancelledUser, user3},
			states: map[string]TurnState{
				"t1": TurnStateComplete,
				"t2": TurnStateFailed,
				"t3": TurnStateComplete,
				"t4": TurnStateCancelled,
				"t5": TurnStateGenerating,
			},
			current: "t5",
			want:    []string{"user1", "answer1", "user2", "answer2", "user3"},
		},
		{
			name:     "a message whose turn is unknown is omitted",
			messages: []Message{user1, answer1, unknownUser, user3},
			states:   map[string]TurnState{"t1": TurnStateComplete, "t5": TurnStateGenerating},
			current:  "t5",
			want:     []string{"user1", "answer1", "user3"},
		},
		{
			name:     "a failed current turn is still the current message",
			messages: []Message{user1, answer1, user3},
			states:   map[string]TurnState{"t1": TurnStateComplete, "t5": TurnStateFailed},
			current:  "t5",
			want:     []string{"user1", "answer1", "user3"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := buildHistory(tc.messages, tc.states, tc.current)
			requireMessageIDs(t, "buildHistory", got, tc.want)
		})
	}
}

// StartGenerating passes the stored slice. Filtering it in place, for
// example with messages[:0], would overwrite the store's own record.
func TestBuildHistoryLeavesItsInputUnchanged(t *testing.T) {
	input := []Message{
		historyMessage("user1", 1, "t1", MessageRoleUser),
		historyMessage("failed", 2, "t2", MessageRoleUser),
		historyMessage("user2", 3, "t3", MessageRoleUser),
	}
	before := slices.Clone(input)
	states := map[string]TurnState{"t2": TurnStateFailed, "t1": TurnStateFailed, "t3": TurnStateGenerating}

	got := buildHistory(input, states, "t3")
	requireMessageIDs(t, "buildHistory", got, []string{"user2"})

	if !slices.Equal(input, before) {
		t.Fatalf("input changed:\n got  %+v\n want %+v", input, before)
	}
}

// The result goes to the model outside the lock. If it shared the backing
// array with the stored slice, a change to the result would change the store.
func TestBuildHistoryResultDoesNotShareInputStorage(t *testing.T) {
	input := []Message{
		historyMessage("user1", 1, "t1", MessageRoleUser),
		historyMessage("answer1", 2, "t1", MessageRoleAssistant),
		historyMessage("user2", 3, "t2", MessageRoleUser),
	}
	before := slices.Clone(input)
	states := map[string]TurnState{"t1": TurnStateComplete, "t2": TurnStateGenerating}

	got := buildHistory(input, states, "t2")
	requireMessageIDs(t, "buildHistory", got, []string{"user1", "answer1", "user2"})

	got[0].Content = "changed by the caller"
	if !slices.Equal(input, before) {
		t.Fatalf("changing the result changed the input: %+v", input)
	}
}

func TestAdmitTurnRecordsRequestIDOnUserMessage(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	result := mustAdmit(t, store, "s1", "r1")

	if result.Message.RequestID != "r1" {
		t.Fatalf("AdmitResult.Message.RequestID = %q; want r1", result.Message.RequestID)
	}
	stored := store.Messages("s1")
	if len(stored) != 1 || stored[0].RequestID != "r1" {
		t.Fatalf("stored messages = %+v; want one message with RequestID r1", stored)
	}
}

func TestCommitAnswerRecordsRequestIDOnAssistantMessage(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	mustAdmit(t, store, "s1", "r1")
	mustStartGenerating(t, store, "s1", "r1", syntheticDeadline)
	if _, err := store.CommitAnswer("s1", "r1", GenerateResult{Content: "Model A answer."},
		"a-r1", syntheticAdmitTime); err != nil {
		t.Fatal(err)
	}

	stored := store.Messages("s1")
	if len(stored) != 2 {
		t.Fatalf("stored %d messages; want 2", len(stored))
	}
	if stored[1].Role != MessageRoleAssistant || stored[1].RequestID != "r1" {
		t.Fatalf("assistant message = %+v; want RequestID r1", stored[1])
	}
}

func completeTurnInStore(t *testing.T, store *MemorySessionStore, sessionID, requestID string) {
	t.Helper()
	mustAdmit(t, store, sessionID, requestID)
	mustStartGenerating(t, store, sessionID, requestID, syntheticDeadline)
	if _, err := store.CommitAnswer(sessionID, requestID, GenerateResult{Content: "Answer to " + requestID},
		"a-"+sessionID+"-"+requestID, syntheticAdmitTime); err != nil {
		t.Fatalf("CommitAnswer(%s, %s): %v", sessionID, requestID, err)
	}
}

func startGeneratingIDs(t *testing.T, store *MemorySessionStore, sessionID, requestID string) []string {
	t.Helper()
	request, err := store.StartGenerating(sessionID, requestID, syntheticDeadline)
	if err != nil {
		t.Fatalf("StartGenerating(%s, %s): %v", sessionID, requestID, err)
	}
	return messageIDs(request.Messages)
}

func TestStartGeneratingOmitsFailedAndCancelledTurns(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1", "s2")

	completeTurnInStore(t, store, "s1", "r1")

	mustAdmit(t, store, "s1", "r2")
	mustStartGenerating(t, store, "s1", "r2", syntheticDeadline)
	if _, err := store.FailTurn("s1", "r2"); err != nil {
		t.Fatal(err)
	}

	mustAdmit(t, store, "s1", "r3")
	if _, err := store.CancelTurn("s1", "r3"); err != nil {
		t.Fatal(err)
	}

	completeTurnInStore(t, store, "s2", "r1") // another session's conversation

	mustAdmit(t, store, "s1", "r4")
	got := startGeneratingIDs(t, store, "s1", "r4")
	want := []string{"m-s1-r1", "a-s1-r1", "m-s1-r4"}
	if !slices.Equal(got, want) {
		t.Fatalf("model input = %v; want %v", got, want)
	}

	// The omitted user messages stay recorded.
	stored := messageIDs(store.Messages("s1"))
	wantStored := []string{"m-s1-r1", "a-s1-r1", "m-s1-r2", "m-s1-r3", "m-s1-r4"}
	if !slices.Equal(stored, wantStored) {
		t.Fatalf("stored messages = %v; want %v", stored, wantStored)
	}
}

func TestStartGeneratingAfterReplayHasCurrentMessageOnce(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1")
	completeTurnInStore(t, store, "s1", "r1")

	mustAdmit(t, store, "s1", "r2")
	replay := mustAdmit(t, store, "s1", "r2")
	if !replay.Replayed {
		t.Fatal("second AdmitTurn was not a replay")
	}

	got := startGeneratingIDs(t, store, "s1", "r2")
	want := []string{"m-s1-r1", "a-s1-r1", "m-s1-r2"}
	if !slices.Equal(got, want) {
		t.Fatalf("model input = %v; want %v", got, want)
	}
}

// Callers choose request IDs, so two sessions may use the same ones. Eight
// are used because a mix-up depends on map order and could miss a single one.
func TestSharedRequestIDsKeepTheirOwnSessionsState(t *testing.T) {
	store := newLimitedAdmitStore(t, 2, "s1", "s2")
	for i := range 8 {
		id := fmt.Sprintf("r%d", i)
		mustAdmit(t, store, "s1", id)
		mustStartGenerating(t, store, "s1", id, syntheticDeadline)
		if _, err := store.FailTurn("s1", id); err != nil {
			t.Fatal(err)
		}
		completeTurnInStore(t, store, "s2", id)
	}
	mustAdmit(t, store, "s1", "now")
	if got := startGeneratingIDs(t, store, "s1", "now"); !slices.Equal(got, []string{"m-s1-now"}) {
		t.Fatalf("model input = %v; want only the current message, every earlier turn failed", got)
	}
}
