package main

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrSessionNotFound = errors.New("session not found")
	ErrSessionBusy     = errors.New("session has an active turn")
)

type turnKey struct {
	SessionID string
	RequestID string
}

type MemorySessionStore struct {
	mu       sync.Mutex
	sessions map[string]Session
	turns    map[turnKey]Turn
	messages map[string][]Message
}

func NewMemorySessionStore() *MemorySessionStore {
	return &MemorySessionStore{
		sessions: make(map[string]Session),
		turns:    make(map[turnKey]Turn),
		messages: make(map[string][]Message),
	}
}

func (s *MemorySessionStore) Add(session Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.sessions[session.ID]; exists {
		return errors.New("session already exists")
	}

	s.sessions[session.ID] = session
	return nil
}

func (s *MemorySessionStore) Get(id string) (Session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, exists := s.sessions[id]

	return session, exists
}

func (s *MemorySessionStore) ListOwned(
	principal Principal,
) []Session {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]Session, 0)

	for _, session := range s.sessions {
		if principal.CanAccessSession(session) {
			result = append(result, session)
		}
	}

	return result
}

func (s *MemorySessionStore) Messages(sessionID string) []Message {
	s.mu.Lock()
	defer s.mu.Unlock()

	stored := s.messages[sessionID]
	result := make([]Message, len(stored))
	copy(result, stored)

	return result
}

type AdmitResult struct {
	Turn     Turn
	Message  Message
	Revision uint64
	Replayed bool
}

func (s *MemorySessionStore) AdmitTurn(
	sessionID string,
	request CreateTurnRequest,
	messageID string,
	now time.Time,
) (AdmitResult, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	session, exists := s.sessions[sessionID]

	if !exists {
		return AdmitResult{}, ErrSessionNotFound
	}

	key := turnKey{SessionID: sessionID, RequestID: request.RequestID}
	if existing, found := s.turns[key]; found {
		if err := existing.CheckReplay(request); err != nil {
			return AdmitResult{}, err
		}
		return AdmitResult{
			Turn:     existing,
			Revision: session.Revision,
			Replayed: true,
		}, nil
	}

	for k, turn := range s.turns {
		if k.SessionID == sessionID && !turn.State.IsTerminal() {
			return AdmitResult{}, ErrSessionBusy
		}
	}

	turn, err := NewTurn(sessionID, request, now)

	if err != nil {
		return AdmitResult{}, err
	}

	message, err := NewMessage(
		messageID,
		sessionID,
		session.OwnerUserID,
		MessageRoleUser,
		request.Content,
		now,
	)

	if err != nil {
		return AdmitResult{}, err
	}

	message.Seq = uint64(len(s.messages[sessionID])) + 1

	session.Revision++

	s.turns[key] = turn
	s.messages[sessionID] = append(s.messages[sessionID], message)

	s.sessions[sessionID] = session

	return AdmitResult{
		Turn:     turn,
		Message:  message,
		Revision: session.Revision,
	}, nil
}
