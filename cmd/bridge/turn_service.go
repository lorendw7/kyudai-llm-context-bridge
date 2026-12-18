package main

import (
	"errors"
	"time"
)

// ownedSession returns the session only when principal owns it. A missing
// session and another owner's session give the same ErrSessionNotFound, so a
// caller cannot learn which session IDs exist (L4-7 decision W). The store
// itself stays unaware of principals (decision G).
func ownedSession(store *MemorySessionStore, principal Principal, sessionID string) (Session, error) {
	session, exists := store.Get(sessionID)
	if !exists || !principal.CanAccessSession(session) {
		return Session{}, ErrSessionNotFound
	}
	return session, nil
}

// TurnService is the use case behind "send a message" (L4-7 decision X).
type TurnService struct {
	store    *MemorySessionStore
	executor *Executor
}

// Submit checks ownership, admits the turn and hands a new turn to the
// executor. A replay returns the stored result without running again. If the
// executor refuses a newly admitted turn, the turn is marked failed so the
// session does not stay busy (decision Y).
func (s TurnService) Submit(
	principal Principal,
	sessionID string,
	request CreateTurnRequest,
	now time.Time,
) (AdmitResult, error) {
	if _, err := ownedSession(s.store, principal, sessionID); err != nil {
		return AdmitResult{}, err
	}

	// Random bytes are read outside the store's critical section.
	messageID, err := newSessionID()
	if err != nil {
		return AdmitResult{}, err
	}

	result, err := s.store.AdmitTurn(sessionID, request, messageID, now)
	if err != nil {
		return AdmitResult{}, err
	}
	if result.Replayed {
		return result, nil
	}

	if err := s.executor.Submit(sessionID, request.RequestID); err != nil {
		if _, failErr := s.store.FailTurn(sessionID, request.RequestID); failErr != nil {
			return AdmitResult{}, errors.Join(err, failErr)
		}
		return AdmitResult{}, err
	}
	return result, nil
}

// Lookup returns the turn and, once saved, its answer. It is how a caller
// that lost the submit response learns the outcome (L4-8).
func (s TurnService) Lookup(principal Principal, sessionID string, requestID string) (Turn, *Message, error) {
	if _, err := ownedSession(s.store, principal, sessionID); err != nil {
		return Turn{}, nil, err
	}
	turn, answer, exists := s.store.TurnWithAnswer(sessionID, requestID)
	if !exists {
		return Turn{}, nil, ErrTurnNotFound
	}
	return turn, answer, nil
}

// Cancel cancels an accepted or generating turn and returns the turn as it
// stands afterwards. A finished turn is returned unchanged (decision Q).
func (s TurnService) Cancel(principal Principal, sessionID string, requestID string) (Turn, *Message, error) {
	if _, err := ownedSession(s.store, principal, sessionID); err != nil {
		return Turn{}, nil, err
	}
	if _, err := s.executor.Cancel(sessionID, requestID); err != nil {
		return Turn{}, nil, err
	}
	turn, answer, exists := s.store.TurnWithAnswer(sessionID, requestID)
	if !exists {
		return Turn{}, nil, ErrTurnNotFound
	}
	return turn, answer, nil
}

// Conversation returns the owner's whole record of one session.
func (s TurnService) Conversation(principal Principal, sessionID string) (Conversation, error) {
	if _, err := ownedSession(s.store, principal, sessionID); err != nil {
		return Conversation{}, err
	}
	conversation, exists := s.store.Conversation(sessionID)
	if !exists {
		return Conversation{}, ErrSessionNotFound
	}
	return conversation, nil
}
