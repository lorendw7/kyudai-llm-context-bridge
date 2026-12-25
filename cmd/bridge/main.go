package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Research-phase values (S2-3 proposal). Their production values are part of
// L4-9. One worker matches one local GPU; the timeout leaves room for the
// first call, which loads the model into memory.
const (
	generationWorkers = 1
	maxWaitingTurns   = 8
	generationTimeout = 5 * time.Minute
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintln(w, `{"status":"ok","service":"context-bridge"}`)
}

func newHandler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)

	return mux
}

func newAPIHandler(
	auth TokenAuthenticator,
	store *MemorySessionStore,
	allowlist ModelAllowlist,
) http.Handler {
	return newAPIMux(auth, store, allowlist)
}

// newAPIHandlerWithTurns adds the L4-8 turn routes. main wires it in S2-3
// together with the Ollama adapter, so no fake model enters the real program
// (user decision, 2026-12-17).
func newAPIHandlerWithTurns(
	auth TokenAuthenticator,
	allowlist ModelAllowlist,
	turns TurnService,
) http.Handler {
	mux := newAPIMux(auth, turns.store, allowlist)
	registerTurnRoutes(mux, auth, allowlist, turns)
	return mux
}

func newAPIMux(
	auth TokenAuthenticator,
	store *MemorySessionStore,
	allowlist ModelAllowlist,
) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)
	mux.Handle("POST /v1/sessions",
		auth.RequireAuth(newCreateSessionHandler(store)))

	mux.Handle("GET /v1/sessions",
		auth.RequireAuth(newListSessionsHandler(store)))

	mux.Handle("GET /v1/sessions/{id}",
		auth.RequireAuth(newGetSessionHandler(store)))

	mux.Handle("GET /v1/models",
		auth.RequireAuth(newListModelsHandler(allowlist)))

	return mux
}

func main() {
	auth, err := authFromEnvironment()
	if err != nil {
		log.Fatal("Invalid authentication configuration: ", err)
	}

	allowlist, err := modelsFromEnvironment()
	if err != nil {
		log.Fatal("Invalid model configuration: ", err)
	}

	address, err := listenAddressFromEnvironment()
	if err != nil {
		log.Fatal("Invalid listen configuration: ", err)
	}

	models, err := ollamaFromEnvironment()
	if err != nil {
		log.Fatal("Invalid Ollama configuration: ", err)
	}

	contextTokens, err := contextTokensFromEnvironment()
	if err != nil {
		log.Fatal("Invalid context configuration: ", err)
	}

	store, err := NewMemorySessionStoreWithLimit(maxWaitingTurns)
	if err != nil {
		log.Fatal("Invalid store configuration: ", err)
	}

	executor, err := NewExecutor(store, withBudget(models, contextTokens), generationWorkers, generationTimeout)
	if err != nil {
		log.Fatal("Invalid executor configuration: ", err)
	}

	handler := newAPIHandlerWithTurns(auth, allowlist, TurnService{store: store, executor: executor})

	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal("Cannot listen: ", err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM)

	fmt.Println("Starting Bridge at http://" + listener.Addr().String())

	err = serve(ctx, newServer(handler), listener, shutdownTimeout)
	stop()
	// HTTP has stopped admitting; finish queued turns before exiting. Turns at
	// shutdown are settled properly in L4-9.
	executor.Close()

	if err != nil {
		log.Fatal("Server stopped: ", err)
	}

	fmt.Println("Bridge stopped")
}
