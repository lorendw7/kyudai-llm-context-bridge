package main

// S3-4a, first step: pass only the most recent turns to the model.

import (
	"fmt"
	"testing"
)

// pairedHistory returns q1, a1, ..., and the current question at the end.
func pairedHistory(completeTurns int) []Message {
	var history []Message
	for i := 1; i <= completeTurns; i++ {
		turn := fmt.Sprintf("t%d", i)
		history = append(history,
			historyMessage(fmt.Sprintf("q%d", i), uint64(2*i-1), turn, MessageRoleUser),
			historyMessage(fmt.Sprintf("a%d", i), uint64(2*i), turn, MessageRoleAssistant))
	}
	return append(history, historyMessage("now", uint64(2*completeTurns+1), "current", MessageRoleUser))
}

func TestRecentTurns(t *testing.T) {
	cases := []struct {
		name          string
		completeTurns int
		n             int
		want          []string
	}{
		{"the last turn of three", 3, 1, []string{"q3", "a3", "now"}},
		{"the last two turns of three", 3, 2, []string{"q2", "a2", "q3", "a3", "now"}},
		{"exactly as many turns as asked for", 3, 3, []string{"q1", "a1", "q2", "a2", "q3", "a3", "now"}},
		{"fewer turns than asked for", 1, 5, []string{"q1", "a1", "now"}},
		{"the first question of a conversation", 0, 2, []string{"now"}},
		{"no earlier turns wanted", 3, 0, []string{"now"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireMessageIDs(t, "recentTurns", recentTurns(pairedHistory(tc.completeTurns), tc.n), tc.want)
		})
	}
}

func TestRecentTurnsLeavesItsInputUnchanged(t *testing.T) {
	history := pairedHistory(2)
	recentTurns(history, 1)
	requireMessageIDs(t, "history afterwards", history, []string{"q1", "a1", "q2", "a2", "now"})
}
