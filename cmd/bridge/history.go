package main

// buildHistory chooses the messages the model reads for the current turn
// (L4-7 decision V): messages of complete turns, plus the current turn's
// user message, in Seq order. It never modifies messages and returns a
// slice with its own storage.
func buildHistory(messages []Message, states map[string]TurnState, currentRequestID string) []Message {
	res := make([]Message, 0)
	for _, m := range messages {
		if states[m.RequestID] == TurnStateComplete || (m.RequestID == currentRequestID && m.Role == MessageRoleUser) {
			res = append(res, m)
		}
	}

	return res
}
