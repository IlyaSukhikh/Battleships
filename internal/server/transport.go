package server

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"battleships/internal/game"
)

type MessageType string

var (
	ErrFailToGetIP = errors.New("fail to get local ip adress")
)

type HandshakeRequest struct {
	PlayerID string `json:"player_id"`
	Addr     string `json:"addr"`
}

type HandshakeResponse struct {
	PlayerID  string `json:"player_id"`
	SessionID string `json:"session_id"` // shared session identifier
}

type ShotRequest struct {
	SessionID  string     `json:"session_id"`
	TurnNumber int        `json:"turn_number"` // anti-cheat: must match expected
	Point      game.Point `json:"point"`
	Timestamp  int64      `json:"timestamp"`
}

type ShotResponse struct {
	SessionID string          `json:"session_id"`
	Result    game.ShotResult `json:"result"` // hit/miss/sunk
}

type HTTPTransport struct {
	session *Session
	server  *http.Server
	client  *http.Client

	incomingShots   chan ShotEvent
	handshakeResult chan *HandshakeResult // NEW: signal handshake completed

	mutex sync.RWMutex
}

func NewHTTPTransport() *HTTPTransport {
	return &HTTPTransport{
		client:          &http.Client{Timeout: 10 * time.Second},
		incomingShots:   make(chan ShotEvent, 10),
		handshakeResult: make(chan *HandshakeResult),
	}
}

func (t *HTTPTransport) Connect(opponentURL string) (*ConnectionResult, error) {

	err := ValidateAddress(opponentURL)

	if err != nil {
		return nil, err
	}

	localAddr, err := GenerateLocalAdress()

	if err != nil {
		return nil, err
	}

	req := HandshakeRequest{
		PlayerID: t.generatePlayerID(),
		Addr:     localAddr,
	}

	resp, err := t.postJSON(opponentURL+"/handshake", req)
	if err != nil {
		return nil, err
	}

	var handshakeResp HandshakeResponse
	err = json.Unmarshal(resp, &handshakeResp)

	if err != nil {
		return nil, err
	}

	t.Start(localAddr)

	t.session = NewSession(
		handshakeResp.SessionID,
		handshakeResp.PlayerID,
		opponentURL,
		false,
	)

	return &ConnectionResult{
		SessionID:  handshakeResp.SessionID,
		OpponentID: handshakeResp.PlayerID,
	}, nil
}

func (t *HTTPTransport) RespondToShot(w http.ResponseWriter, result game.ShotResult) {

	resp := ShotResponse{
		SessionID: t.session.SessionID,
		Result:    result,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

func (t *HTTPTransport) SendShot(p game.Point) (game.ShotResult, error) {
	if err := t.session.ValidateOutgoingShot(); err != nil {
		return "", err
	}

	req := ShotRequest{
		SessionID:  t.session.SessionID,
		TurnNumber: t.session.TurnNumber,
		Point:      p,
		Timestamp:  time.Now().Unix(),
	}

	respData, err := t.postJSON(t.session.OpponentURL+"/shot", req)
	if err != nil {
		return "", err
	}

	var resp ShotResponse
	json.Unmarshal(respData, &resp)

	return resp.Result, nil
}

func (t *HTTPTransport) postJSON(url string, data interface{}) ([]byte, error) {
	// Marshal data to JSON
	body, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON: %w", err)
	}

	// Create POST request
	resp, err := t.client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return respBody, nil
}

func (t *HTTPTransport) generatePlayerID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80

	// random uuid
	return hex.EncodeToString(bytes)
}

// New types
type ConnectionResult struct {
	SessionID  string
	OpponentID string
}

type ShotEvent struct {
	Point     game.Point
	SessionID string
	Response  http.ResponseWriter // To send response after app processes
}

func ValidateAddress(addr string) error {

	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid address format: %w (expected IP:port)", err)
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return fmt.Errorf("invalid port: %s", portStr)
	}

	if port < 1 || port > 65535 {
		return fmt.Errorf("port out of range: %d (must be 1-65535)", port)
	}

	if net.ParseIP(host) == nil && !isValidHostname(host) {
		return fmt.Errorf("invalid host: %s", host)
	}

	return nil
}

func isValidHostname(host string) bool {

	if host == "localhost" {
		return true
	}

	if len(host) > 253 {
		return false
	}

	for _, char := range host {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '.' || char == '-') {
			return false
		}
	}

	return true
}

func GenerateLocalAdress() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}

	var localIP string

	for _, address := range addrs {
		if ipnet, ok := address.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				localIP = ipnet.IP.String()
			}
		}
	}

	if localIP == "" {
		return "", ErrFailToGetIP
	}

	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return "", err
	}
	defer listener.Close()

	addr := listener.Addr().(*net.TCPAddr)
	port := addr.Port

	return localIP + ":" + strconv.Itoa(port), nil
}
