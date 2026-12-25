package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"time"
)

// Turn bodies carry conversation text, so they may be larger than the 4 KiB
// session-creation body (L4-8 decision, 2026-12-17).
const maxTurnBodyBytes = 64 << 10

// apiError is the one error envelope every route returns. It never carries
// stack traces or prompt text. request_id and state appear only when known.
type apiError struct {
	Code      string    `json:"code"`
	RequestID string    `json:"request_id,omitempty"`
	Retryable bool      `json:"retryable"`
	State     TurnState `json:"state,omitempty"`
}

func writeAPIError(w http.ResponseWriter, status int, e apiError) {
	body, err := json.Marshal(e)
	if err != nil {
		// apiError holds only strings and a bool; this cannot happen.
		body = []byte(`{"code":"internal_error","retryable":false}`)
		status = http.StatusInternalServerError
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(body, '\n'))
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, apiError{Code: "response_encoding_failed"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(body, '\n'))
}

// turnErrorEnvelope maps a domain error to its status and envelope. Only
// errors that may clear by waiting (a full queue, a restart) are retryable.
// A busy session is not: the caller must not resubmit on its own.
func turnErrorEnvelope(err error) (int, apiError) {
	switch {
	case errors.Is(err, ErrSessionNotFound):
		return http.StatusNotFound, apiError{Code: "session_not_found"}
	case errors.Is(err, ErrTurnNotFound):
		return http.StatusNotFound, apiError{Code: "turn_not_found"}
	case errors.Is(err, ErrTurnRequestConflict):
		return http.StatusConflict, apiError{Code: "request_conflict"}
	case errors.Is(err, ErrSessionBusy):
		return http.StatusConflict, apiError{Code: "session_busy"}
	case errors.Is(err, ErrExecutorFull):
		return http.StatusServiceUnavailable, apiError{Code: "executor_full", Retryable: true}
	case errors.Is(err, ErrExecutorClosed):
		return http.StatusServiceUnavailable, apiError{Code: "executor_closed", Retryable: true}
	default:
		return http.StatusInternalServerError, apiError{Code: "internal_error"}
	}
}

// MessageResponse is one recorded message, with the state of its turn so a
// client can mark failed or cancelled messages.
type MessageResponse struct {
	ID        string      `json:"id"`
	Seq       uint64      `json:"seq"`
	RequestID string      `json:"request_id"`
	Role      MessageRole `json:"role"`
	Content   string      `json:"content"`
	CreatedAt time.Time   `json:"created_at"`
	TurnState TurnState   `json:"turn_state"`
}

// TurnResponse answers submit, lookup and cancel. Answer is present once the
// model's answer has been saved.
type TurnResponse struct {
	SessionID string           `json:"session_id"`
	RequestID string           `json:"request_id"`
	ModelID   string           `json:"model_id"`
	State     TurnState        `json:"state"`
	CreatedAt time.Time        `json:"created_at"`
	Answer    *MessageResponse `json:"answer,omitempty"`
	// FailureCode says why a turn failed, when known (S2-4).
	FailureCode string `json:"failure_code,omitempty"`
}

// ConversationResponse answers the reload route.
type ConversationResponse struct {
	SessionID string            `json:"session_id"`
	Revision  uint64            `json:"revision"`
	Messages  []MessageResponse `json:"messages"`
}

func newMessageResponse(m Message, state TurnState) MessageResponse {
	return MessageResponse{
		ID:        m.ID,
		Seq:       m.Seq,
		RequestID: m.RequestID,
		Role:      m.Role,
		Content:   m.Content,
		CreatedAt: m.CreatedAt,
		TurnState: state,
	}
}

func newTurnResponse(turn Turn, answer *Message) TurnResponse {
	response := TurnResponse{
		SessionID: turn.SessionID,
		RequestID: turn.RequestID,
		ModelID:   turn.ModelID,
		State:     turn.State,
		CreatedAt: turn.CreatedAt,

		FailureCode: turn.FailureCode,
	}
	if answer != nil {
		message := newMessageResponse(*answer, turn.State)
		response.Answer = &message
	}
	return response
}

func newConversationResponse(c Conversation) ConversationResponse {
	response := ConversationResponse{
		SessionID: c.Session.ID,
		Revision:  c.Session.Revision,
		Messages:  make([]MessageResponse, 0, len(c.Messages)),
	}
	for _, m := range c.Messages {
		response.Messages = append(response.Messages, newMessageResponse(m, c.States[m.RequestID]))
	}
	return response
}

func turnLocation(sessionID string, requestID string) string {
	return "/v1/sessions/" + url.PathEscape(sessionID) + "/turns/" + url.PathEscape(requestID)
}

// turnHandlers holds the four L4-8 routes. Ownership is checked inside
// TurnService, so a handler only translates between HTTP and the use case.
type turnHandlers struct {
	service   TurnService
	allowlist ModelAllowlist
}

func registerTurnRoutes(mux *http.ServeMux, auth TokenAuthenticator, allowlist ModelAllowlist, turns TurnService) {
	h := turnHandlers{service: turns, allowlist: allowlist}
	mux.Handle("POST /v1/sessions/{id}/messages", auth.RequireAuth(h.submit))
	mux.Handle("GET /v1/sessions/{id}/turns/{request_id}", auth.RequireAuth(h.lookup))
	mux.Handle("POST /v1/sessions/{id}/turns/{request_id}/cancel", auth.RequireAuth(h.cancel))
	mux.Handle("GET /v1/sessions/{id}/messages", auth.RequireAuth(h.conversation))
}

func (h turnHandlers) writeTurnError(w http.ResponseWriter, sessionID string, requestID string, err error) {
	status, envelope := turnErrorEnvelope(err)
	envelope.RequestID = requestID
	if envelope.Code == "request_conflict" {
		// Ownership was already checked by Submit before it found the conflict.
		if turn, exists := h.service.store.GetTurn(sessionID, requestID); exists {
			envelope.State = turn.State
		}
	}
	writeAPIError(w, status, envelope)
}

func (h turnHandlers) submit(w http.ResponseWriter, r *http.Request, principal Principal) {
	sessionID := r.PathValue("id")
	r.Body = http.MaxBytesReader(w, r.Body, maxTurnBodyBytes)

	var request CreateTurnRequest
	if err := decodeOneJSONValue(r.Body, &request); err != nil {
		writeSessionBodyError(w, err)
		return
	}
	if err := request.Validate(); err != nil {
		writeAPIError(w, http.StatusUnprocessableEntity, apiError{Code: "invalid_request", RequestID: request.RequestID})
		return
	}
	if !h.allowlist.Allows(request.ModelID) {
		writeAPIError(w, http.StatusUnprocessableEntity, apiError{Code: "model_not_allowed", RequestID: request.RequestID})
		return
	}

	result, err := h.service.Submit(principal, sessionID, request, time.Now().UTC())
	if err != nil {
		h.writeTurnError(w, sessionID, request.RequestID, err)
		return
	}

	if !result.Replayed {
		w.Header().Set("Location", turnLocation(sessionID, request.RequestID))
		writeJSON(w, http.StatusAccepted, newTurnResponse(result.Turn, nil))
		return
	}

	// A replay reports the turn as it stands now, with its answer if saved.
	turn, answer, err := h.service.Lookup(principal, sessionID, request.RequestID)
	if err != nil {
		h.writeTurnError(w, sessionID, request.RequestID, err)
		return
	}
	writeJSON(w, http.StatusOK, newTurnResponse(turn, answer))
}

func (h turnHandlers) lookup(w http.ResponseWriter, r *http.Request, principal Principal) {
	sessionID, requestID := r.PathValue("id"), r.PathValue("request_id")
	turn, answer, err := h.service.Lookup(principal, sessionID, requestID)
	if err != nil {
		h.writeTurnError(w, sessionID, requestID, err)
		return
	}
	writeJSON(w, http.StatusOK, newTurnResponse(turn, answer))
}

func (h turnHandlers) cancel(w http.ResponseWriter, r *http.Request, principal Principal) {
	sessionID, requestID := r.PathValue("id"), r.PathValue("request_id")
	turn, answer, err := h.service.Cancel(principal, sessionID, requestID)
	if err != nil {
		h.writeTurnError(w, sessionID, requestID, err)
		return
	}
	writeJSON(w, http.StatusOK, newTurnResponse(turn, answer))
}

func (h turnHandlers) conversation(w http.ResponseWriter, r *http.Request, principal Principal) {
	sessionID := r.PathValue("id")
	conversation, err := h.service.Conversation(principal, sessionID)
	if err != nil {
		h.writeTurnError(w, sessionID, "", err)
		return
	}
	writeJSON(w, http.StatusOK, newConversationResponse(conversation))
}
