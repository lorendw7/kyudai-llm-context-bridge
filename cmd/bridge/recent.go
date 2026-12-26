package main

// recentTurns keeps the last n complete turns and the current message (S3-4a).
//
// history comes from buildHistory: question and answer in pairs, oldest
// first, and then the current question alone at the end. n is 0 or more.
//
// Core item, written by the user. The rules are fixed by recent_test.go.
func recentTurns(history []Message, n int) []Message {
	keep := n*2 + 1

	if len(history) <= keep {
		return history
	}

	return history[len(history)-keep:]
}
