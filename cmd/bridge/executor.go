package main

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrExecutorClosed = errors.New("executor is closed")

type Executor struct {
	store  *MemorySessionStore
	client ModelClient
	queue  chan turnKey

	generationTimeout time.Duration

	mu      sync.Mutex
	closed  bool
	cancels map[turnKey]context.CancelFunc
	wg      sync.WaitGroup
}

func (e *Executor) work() {
	defer e.wg.Done()

	for key := range e.queue {
		e.run(key)
	}
}

func (e *Executor) run(key turnKey) {
	deadline := time.Now().Add(e.generationTimeout)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	e.mu.Lock()
	e.cancels[key] = cancel
	e.mu.Unlock()

	defer func() {
		e.mu.Lock()
		delete(e.cancels, key)
		e.mu.Unlock()
	}()

	request, err := e.store.StartGenerating(key.SessionID, key.RequestID, deadline)

	if err != nil {
		return
	}

	result, err := e.client.Generate(ctx, request)
	if err != nil {
		code := ""
		if errors.Is(err, ErrContextTooLong) {
			code = "context_too_long"
		}
		e.store.FailTurnBecause(key.SessionID, key.RequestID, code)
		return
	}

	messageID, err := newSessionID()
	if err != nil {
		e.store.FailTurn(key.SessionID, key.RequestID)
		return
	}

	_, err = e.store.CommitAnswer(
		key.SessionID,
		key.RequestID,
		result,
		messageID,
		time.Now(),
	)

	if err != nil {
		e.store.FailTurn(key.SessionID, key.RequestID)
	}

}

func NewExecutor(
	store *MemorySessionStore,
	client ModelClient,
	workers int,
	generationTimeout time.Duration,
) (*Executor, error) {
	if store == nil {
		return nil, errors.New("store is required")
	}

	if client == nil {
		return nil, errors.New("model client is required")
	}

	if workers < 1 {
		return nil, errors.New("at least one worker is required")
	}

	if generationTimeout <= 0 {
		return nil, errors.New("generation timeout must be positive")
	}

	if store.maxWaiting < 1 {
		return nil, errors.New("store must have a waiting limit")
	}

	e := &Executor{
		store:             store,
		client:            client,
		queue:             make(chan turnKey, store.maxWaiting),
		generationTimeout: generationTimeout,
		cancels:           make(map[turnKey]context.CancelFunc),
	}

	for i := 0; i < workers; i++ {
		e.wg.Add(1)
		go e.work()
	}

	return e, nil
}

func (e *Executor) Submit(sessionID string, requestID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return ErrExecutorClosed
	}

	key := turnKey{SessionID: sessionID, RequestID: requestID}
	select {
	case e.queue <- key:
		return nil
	default:
	}

	// A cancelled turn keeps its place until a worker reaches it. Take the
	// queue out, put back only the turns still waiting, in order, and try once
	// more. Only Submit sends, under e.mu, so putting them back cannot block.
	var waiting []turnKey
	for drained := false; !drained; {
		select {
		case queued := <-e.queue:
			turn, exists := e.store.GetTurn(queued.SessionID, queued.RequestID)
			if exists && turn.State == TurnStateAccepted {
				waiting = append(waiting, queued)
			}
		default:
			drained = true
		}
	}
	for _, queued := range waiting {
		e.queue <- queued
	}
	select {
	case e.queue <- key:
		return nil
	default:
		return ErrExecutorFull
	}
}

func (e *Executor) Close() {
	e.mu.Lock()
	if !e.closed {
		e.closed = true
		close(e.queue)
	}

	e.mu.Unlock()

	e.wg.Wait()
}

func (e *Executor) Cancel(sessionID string, requestID string) (Turn, error) {
	turn, err := e.store.CancelTurn(sessionID, requestID)

	if err != nil {
		return Turn{}, err
	}

	if turn.State == TurnStateCancelled {
		key := turnKey{SessionID: sessionID, RequestID: requestID}

		e.mu.Lock()
		cancel, running := e.cancels[key]
		e.mu.Unlock()

		if running {
			cancel()
		}
	}

	return turn, nil
}
