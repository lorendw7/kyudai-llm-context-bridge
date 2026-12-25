package main

import (
	"errors"
	"slices"
	"sync"
	"time"
)

var (
	ErrSessionNotFound    = errors.New("session not found")
	ErrSessionBusy        = errors.New("session has an active turn")
	ErrExecutorFull       = errors.New("too many turns are waiting")
	ErrTurnNotFound       = errors.New("turn not found")
	ErrGenerationDeadline = errors.New("generation deadline passed")
)

type turnKey struct {
	SessionID string
	RequestID string
}

type MemorySessionStore struct {
	mu         sync.Mutex
	sessions   map[string]Session
	turns      map[turnKey]Turn
	messages   map[string][]Message
	maxWaiting int
}

func NewMemorySessionStore() *MemorySessionStore {
	return &MemorySessionStore{
		sessions: make(map[string]Session),
		turns:    make(map[turnKey]Turn),
		messages: make(map[string][]Message),
	}
}

func NewMemorySessionStoreWithLimit(maxWaiting int) (*MemorySessionStore, error) {
	if maxWaiting < 1 {
		return nil, errors.New("waiting limit must be at least 1")
	}

	store := NewMemorySessionStore()
	store.maxWaiting = maxWaiting

	return store, nil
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

func (s *MemorySessionStore) GetTurn(sessionID string, requestID string) (Turn, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	turn, exists := s.turns[turnKey{SessionID: sessionID, RequestID: requestID}]

	return turn, exists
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

	if s.maxWaiting > 0 {
		waiting := 0
		for _, turn := range s.turns {
			if turn.State == TurnStateAccepted {
				waiting++
			}
		}
		if waiting >= s.maxWaiting {
			return AdmitResult{}, ErrExecutorFull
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
	message.RequestID = request.RequestID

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

func (s *MemorySessionStore) StartGenerating(
	sessionID string,
	requestID string,
	deadline time.Time,
) (GenerateRequest, error) {

	if deadline.IsZero() {
		return GenerateRequest{}, errors.New("generation deadline is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	key := turnKey{SessionID: sessionID, RequestID: requestID}
	turn, exists := s.turns[key]
	if !exists {
		return GenerateRequest{}, ErrTurnNotFound
	}

	next, err := turn.WithState(TurnStateGenerating)

	if err != nil {
		return GenerateRequest{}, err
	}

	next.Deadline = deadline
	s.turns[key] = next

	// L4-7 decision V: the model reads completed pairs plus the current
	// user message, chosen inside this critical section.
	history := buildHistory(s.messages[sessionID], s.turnStatesLocked(sessionID), requestID)

	return GenerateRequest{
		ModelID:  turn.ModelID,
		Messages: history,
	}, nil
}

func (s *MemorySessionStore) CommitAnswer(
	sessionID string,
	requestID string,
	result GenerateResult,
	messageID string,
	now time.Time,
) (Turn, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	key := turnKey{SessionID: sessionID, RequestID: requestID}

	turn, exists := s.turns[key]

	if !exists {
		return Turn{}, ErrTurnNotFound
	}

	saved, err := turn.WithState(TurnStateAnswerSaved)
	if err != nil {
		return Turn{}, err
	}

	if !now.Before(turn.Deadline) {
		failed, err := turn.WithState(TurnStateFailed)
		if err != nil {
			return Turn{}, err
		}
		s.turns[key] = failed
		return failed, ErrGenerationDeadline
	}

	compete, err := saved.WithState(TurnStateComplete)
	if err != nil {
		return Turn{}, err
	}

	message, err := NewMessage(
		messageID,
		sessionID,
		"",
		MessageRoleAssistant,
		result.Content,
		now,
	)
	if err != nil {
		return Turn{}, err
	}

	session, exists := s.sessions[sessionID]
	if !exists {
		return Turn{}, ErrSessionNotFound
	}

	message.Seq = uint64(len(s.messages[sessionID])) + 1
	message.RequestID = requestID

	session.Revision++

	s.turns[key] = compete

	s.messages[sessionID] = append(s.messages[sessionID], message)
	s.sessions[sessionID] = session

	return compete, nil
}

func (s *MemorySessionStore) FailTurn(
	sessionID string,
	requestID string,
) (Turn, error) {
	return s.FailTurnBecause(sessionID, requestID, "")
}

// FailTurnBecause is FailTurn with a short code the caller can read (S2-4).
func (s *MemorySessionStore) FailTurnBecause(
	sessionID string,
	requestID string,
	code string,
) (Turn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := turnKey{SessionID: sessionID, RequestID: requestID}
	turn, exists := s.turns[key]
	if !exists {
		return Turn{}, ErrTurnNotFound
	}

	failed, err := turn.WithState(TurnStateFailed)
	if err != nil {
		return Turn{}, err
	}

	failed.FailureCode = code
	s.turns[key] = failed

	return failed, nil
}

func (s *MemorySessionStore) CancelTurn(
	sessionID string,
	requestID string,
) (Turn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := turnKey{SessionID: sessionID, RequestID: requestID}

	turn, exits := s.turns[key]
	if !exits {
		return Turn{}, ErrTurnNotFound
	}

	cancelled, err := turn.WithState(TurnStateCancelled)
	if err != nil {
		return turn, nil
	}

	s.turns[key] = cancelled
	return cancelled, nil
}

// turnStatesLocked maps each request ID of one session to its turn state.
// Request IDs are chosen by callers, so two sessions may share one; only
// this session's turns are read. The caller holds s.mu.
func (s *MemorySessionStore) turnStatesLocked(sessionID string) map[string]TurnState {
	states := make(map[string]TurnState)
	for key, turn := range s.turns {
		if key.SessionID == sessionID {
			states[key.RequestID] = turn.State
		}
	}
	return states
}

// TurnWithAnswer returns a turn and, once its answer has been saved, the
// assistant message for it, both read under one lock (L4-8 lookup).
func (s *MemorySessionStore) TurnWithAnswer(sessionID string, requestID string) (Turn, *Message, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	turn, exists := s.turns[turnKey{SessionID: sessionID, RequestID: requestID}]
	if !exists {
		return Turn{}, nil, false
	}
	for _, m := range s.messages[sessionID] {
		if m.RequestID == requestID && m.Role == MessageRoleAssistant {
			answer := m
			return turn, &answer, true
		}
	}
	return turn, nil, true
}

// Conversation is everything recorded for one session, for people to read.
// Unlike the model input it keeps messages of failed and cancelled turns.
type Conversation struct {
	Session  Session
	Messages []Message
	States   map[string]TurnState
}

// Conversation copies a session's record under one lock (L4-8 reload).
func (s *MemorySessionStore) Conversation(sessionID string) (Conversation, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, exists := s.sessions[sessionID]
	if !exists {
		return Conversation{}, false
	}
	return Conversation{
		Session:  session,
		Messages: slices.Clone(s.messages[sessionID]),
		States:   s.turnStatesLocked(sessionID),
	}, true
}
