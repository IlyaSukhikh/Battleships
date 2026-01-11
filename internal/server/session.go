package server

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrNotYourTurn       = errors.New("not your turn")
	ErrInvalidTurnNumber = errors.New("turn number mismatch")
	ErrSessionExpired    = errors.New("session expired")
	ErrTooManyRequests   = errors.New("rate limit exceeded")
)

type TurnState int

const (
	MyTurn TurnState = iota
	EnemyTurn
)

type Session struct {
	SessionID   string
	OpponentID  string
	OpponentURL string

	CurrentTurn  TurnState
	TurnNumber   int // increments each full round
	LastActivity time.Time

	requestCount  int
	lastResetTime time.Time

	mutex sync.RWMutex
}

// NewSession creates a session
func NewSession(sessionID, opponentID, opponentURL string, myTurnFirst bool) *Session {
	turn := EnemyTurn
	if myTurnFirst {
		turn = MyTurn
	}

	return &Session{
		SessionID:     sessionID,
		OpponentID:    opponentID,
		OpponentURL:   opponentURL,
		CurrentTurn:   turn,
		TurnNumber:    0,
		LastActivity:  time.Now(),
		lastResetTime: time.Now(),
	}
}

// ValidateIncomingShot checks if enemy shot is legitimate (anti-cheat)
func (s *Session) ValidateIncomingShot(req *ShotRequest) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// 1. Check it's their turn
	if s.CurrentTurn != EnemyTurn {
		return ErrNotYourTurn
	}

	// 2. Validate turn number (prevents replay attacks)
	if req.TurnNumber != s.TurnNumber {
		return ErrInvalidTurnNumber
	}

	// 3. Check session timeout
	if time.Since(s.LastActivity) > 5*time.Minute {
		return ErrSessionExpired
	}

	// 4. Rate limiting
	if err := s.checkRateLimit(); err != nil {
		return err
	}

	s.LastActivity = time.Now()
	return nil
}

// ValidateOutgoingShot checks if we can shoot now
func (s *Session) ValidateOutgoingShot() error {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if s.CurrentTurn != MyTurn {
		return ErrNotYourTurn
	}

	return nil
}

// GetTurnInfo returns current turn state (read-only)
func (s *Session) GetTurnInfo() (TurnState, int) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.CurrentTurn, s.TurnNumber
}

func (s *Session) checkRateLimit() error {
	now := time.Now()

	if now.Sub(s.lastResetTime) > time.Second {
		s.requestCount = 0
		s.lastResetTime = now
	}

	s.requestCount++
	if s.requestCount > 2 { // max 2 requests per second
		return ErrTooManyRequests
	}

	return nil
}
