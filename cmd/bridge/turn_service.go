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
