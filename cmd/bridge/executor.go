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

	mu     sync.Mutex
	closed bool
	wg     sync.WaitGroup
}

func (e *Executor) work() {
	defer e.wg.Done()

	for key := range e.queue {
		e.run(key)
	}
}

func (e *Executor) run(key turnKey) {
	request, err := e.store.StartGenerating(key.SessionID, key.RequestID)
	if err != nil {
		return
	}

	result, err := e.client.Generate(context.Background(), request)
	if err != nil {
		e.store.FailTurn(key.SessionID, key.RequestID)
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

	if store.maxWaiting < 1 {
		return nil, errors.New("store must have a waiting limit")
	}

	e := &Executor{
		store:  store,
		client: client,
		queue:  make(chan turnKey, store.maxWaiting),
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

	select {
	case e.queue <- turnKey{
		SessionID: sessionID,
		RequestID: requestID,
	}:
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
