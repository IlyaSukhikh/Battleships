package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func (t *HTTPTransport) Start(addr string) error {

	mux := http.NewServeMux()

	mux.HandleFunc("/handshake", t.handleHandshake)
	mux.HandleFunc("/shot", t.handleShot)

	t.server = &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	if err := t.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("❌ Server error: %v\n", err)
	}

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
		http.Error(w, "Game already in progress", http.StatusForbidden)
	}

	t.session = NewSession(sessionID, req.PlayerID, "", true)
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
		t.session = NewSession(result.SessionID, result.OpponentID, result.OpponentURL, true)
		return result, nil

	case <-time.After(5 * time.Minute):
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
		Response:  w,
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
