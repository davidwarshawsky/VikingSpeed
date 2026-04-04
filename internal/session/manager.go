package session

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Errors
var (
	ErrSessionNotFound     = errors.New("session not found")
	ErrSessionExpired      = errors.New("session expired")
	ErrInvalidSession      = errors.New("invalid session")
	ErrSessionAlreadyExists = errors.New("session already exists")
)

// Session represents a user session
type Session struct {
	ID        string                 `json:"id"`
	UserID    string                 `json:"user_id"`
	CreatedAt time.Time              `json:"created_at"`
	ExpiresAt time.Time              `json:"expires_at"`
	Metadata  map[string]interface{} `json:"metadata"`
	Active    bool                   `json:"active"`
}

// SessionManager manages user sessions
type SessionManager struct {
	sessions map[string]*Session
	timeout  time.Duration
	mu      sync.RWMutex
}

// NewSessionManager creates a new session manager
func NewSessionManager(timeout time.Duration) *SessionManager {
	return &SessionManager{
		sessions: make(map[string]*Session),
		timeout:  timeout,
	}
}

// CreateSession creates a new session
func (sm *SessionManager) CreateSession(ctx context.Context, userID string, metadata map[string]interface{}) (*Session, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	// Generate session ID
	sessionID := uuid.New().String()

	// Create session
	now := time.Now()
	session := &Session{
		ID:        sessionID,
		UserID:    userID,
		CreatedAt: now,
		ExpiresAt: now.Add(sm.timeout),
		Metadata:  metadata,
		Active:    true,
	}

	sm.sessions[sessionID] = session
	return session, nil
}

// GetSession retrieves a session by ID
func (sm *SessionManager) GetSession(ctx context.Context, sessionID string) (*Session, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	session, exists := sm.sessions[sessionID]
	if !exists {
		return nil, ErrSessionNotFound
	}

	// Check if session is expired
	if time.Now().After(session.ExpiresAt) {
		return nil, ErrSessionExpired
	}

	if !session.Active {
		return nil, ErrInvalidSession
	}

	return session, nil
}

// UpdateSession updates session metadata
func (sm *SessionManager) UpdateSession(ctx context.Context, sessionID string, metadata map[string]interface{}) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	session, exists := sm.sessions[sessionID]
	if !exists {
		return ErrSessionNotFound
	}

	// Extend session expiration
	session.ExpiresAt = time.Now().Add(sm.timeout)

	// Update metadata
	if session.Metadata == nil {
		session.Metadata = make(map[string]interface{})
	}
	for key, value := range metadata {
		session.Metadata[key] = value
	}

	return nil
}

// ExtendSession extends session expiration
func (sm *SessionManager) ExtendSession(ctx context.Context, sessionID string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	session, exists := sm.sessions[sessionID]
	if !exists {
		return ErrSessionNotFound
	}

	session.ExpiresAt = time.Now().Add(sm.timeout)
	return nil
}

// DeactivateSession deactivates a session
func (sm *SessionManager) DeactivateSession(ctx context.Context, sessionID string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	session, exists := sm.sessions[sessionID]
	if !exists {
		return ErrSessionNotFound
	}

	session.Active = false
	return nil
}

// DeleteSession deletes a session
func (sm *SessionManager) DeleteSession(ctx context.Context, sessionID string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if _, exists := sm.sessions[sessionID]; !exists {
		return ErrSessionNotFound
	}

	delete(sm.sessions, sessionID)
	return nil
}

// CleanupExpiredSessions removes expired sessions
func (sm *SessionManager) CleanupExpiredSessions(ctx context.Context) int {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	now := time.Now()
	cleaned := 0

	for id, session := range sm.sessions {
		if now.After(session.ExpiresAt) || !session.Active {
			delete(sm.sessions, id)
			cleaned++
		}
	}

	return cleaned
}

// ListSessions lists all active sessions for a user
func (sm *SessionManager) ListSessions(ctx context.Context, userID string) ([]*Session, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	var userSessions []*Session
	now := time.Now()

	for _, session := range sm.sessions {
		if session.UserID == userID && session.Active && now.Before(session.ExpiresAt) {
			userSessions = append(userSessions, session)
		}
	}

	return userSessions, nil
}

// CountActiveSessions returns the number of active sessions
func (sm *SessionManager) CountActiveSessions(ctx context.Context) int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	count := 0
	now := time.Now()

	for _, session := range sm.sessions {
		if session.Active && now.Before(session.ExpiresAt) {
			count++
		}
	}

	return count
}