package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"battleships/internal/game"
)

func (t *HTTPTransport) Start(addr string) error {

	mux := http.NewServeMux()

	mux.HandleFunc("/handshake", t.handleHandshake)
	mux.HandleFunc("/shot", t.handleShot)

	t.server = &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  game.HTTPReadTimeout,
		WriteTimeout: game.HTTPWriteTimeout,
	}

	// Run server in background goroutine
	go func() {
		if err := t.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("❌ Server error: %v\n", err)
		}
	}()

	// Give server a moment to start listening
	time.Sleep(game.ServerStartupDelay)

	return nil
}

func (t *HTTPTransport) handleHandshake(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req HandshakeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.PlayerID == "" {
		http.Error(w, "Missing player ID", http.StatusBadRequest)
		return
	}

	sessionID := t.generateSessionID()
	myPlayerID := t.generatePlayerID()

	t.mutex.Lock()

	if t.session != nil {
		t.mutex.Unlock()
		http.Error(w, "Game already in progress", http.StatusForbidden)
		return
	}

	t.session = NewSession(sessionID, req.PlayerID, req.Addr, true)
	t.mutex.Unlock()

	resp := HandshakeResponse{
		PlayerID:  myPlayerID,
		SessionID: sessionID,
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		fmt.Printf("❌ Failed to encode response: %v\n", err)
		return
	}

	result := &HandshakeResult{
		SessionID:  sessionID,
		OpponentID: req.PlayerID,
	}

	t.handshakeResult <- result
}

func (t *HTTPTransport) WaitForHandshake() (*HandshakeResult, error) {
	fmt.Println("⏳ Waiting for opponent handshake...")

	select {
	case result := <-t.handshakeResult:
		// Session is already created in handleHandshake, just return result
		return result, nil

	case <-time.After(game.HandshakeTimeout):
		return nil, fmt.Errorf("handshake timeout after 5 minutes")
	}
}

func (t *HTTPTransport) handleShot(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	t.mutex.RLock()
	if t.session == nil {
		t.mutex.RUnlock()
		http.Error(w, "No active session", http.StatusPreconditionFailed)
		return
	}
	t.mutex.RUnlock()

	var req ShotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.SessionID != t.session.SessionID {
		http.Error(w, "Invalid session ID", http.StatusForbidden)
		return
	}

	shotEvent := ShotEvent{
		Point:     req.Point,
		SessionID: req.SessionID,
		RespondFn: func(result game.ShotResult) error {
			resp := ShotResponse{
				SessionID: req.SessionID,
				Result:    result,
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			return json.NewEncoder(w).Encode(resp)
		},
	}

	t.incomingShots <- shotEvent
}

func (t *HTTPTransport) generateSessionID() string {
	return fmt.Sprintf("session_%d", time.Now().UnixNano())
}

func (t *HTTPTransport) IncomingShots() <-chan ShotEvent {
	return t.incomingShots
}

func (t *HTTPTransport) Close() error {
	if t.server != nil {
		return t.server.Close()
	}
	return nil
}

type HandshakeResult struct {
	SessionID   string
	OpponentID  string
	OpponentURL string
}
