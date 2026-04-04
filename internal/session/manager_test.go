package session

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionManager(t *testing.T) {
	t.Run("Session lifecycle", func(t *testing.T) {
		sm := NewSessionManager(30 * time.Minute)
		ctx := context.Background()

		// Create session
		session, err := sm.CreateSession(ctx, "user1", map[string]interface{}{"role": "admin"})
		require.NoError(t, err)
		require.NotNil(t, session)
		assert.Equal(t, "user1", session.UserID)
		assert.True(t, session.Active)
		assert.NotEmpty(t, session.ID)

		// Get session
		retrieved, err := sm.GetSession(ctx, session.ID)
		require.NoError(t, err)
		require.NotNil(t, retrieved)
		assert.Equal(t, session.ID, retrieved.ID)

		// Update session
		require.NoError(t, sm.UpdateSession(ctx, session.ID, map[string]interface{}{"updated": true}))
		updated, err := sm.GetSession(ctx, session.ID)
		require.NoError(t, err)
		assert.True(t, updated.Metadata["updated"].(bool))

		// Extend session
		require.NoError(t, sm.ExtendSession(ctx, session.ID))

		// Deactivate session
		require.NoError(t, sm.DeactivateSession(ctx, session.ID))
		_, err = sm.GetSession(ctx, session.ID)
		assert.Error(t, err)
		assert.Equal(t, ErrInvalidSession, err)

		// Delete session
		require.NoError(t, sm.DeleteSession(ctx, session.ID))
		_, err = sm.GetSession(ctx, session.ID)
		assert.Error(t, err)
		assert.Equal(t, ErrSessionNotFound, err)
	})

	t.Run("Session expiration", func(t *testing.T) {
		sm := NewSessionManager(1 * time.Millisecond) // Very short timeout
		ctx := context.Background()

		// Create session
		session, err := sm.CreateSession(ctx, "user1", nil)
		require.NoError(t, err)

		// Session should be valid immediately
		_, err = sm.GetSession(ctx, session.ID)
		require.NoError(t, err)

		// Wait for expiration
		time.Sleep(2 * time.Millisecond)

		// Session should be expired
		_, err = sm.GetSession(ctx, session.ID)
		assert.Error(t, err)
		assert.Equal(t, ErrSessionExpired, err)
	})

	t.Run("Session management", func(t *testing.T) {
		sm := NewSessionManager(30 * time.Minute)
		ctx := context.Background()

		// Create multiple sessions
		for i := 0; i < 5; i++ {
			_, err := sm.CreateSession(ctx, "user1", map[string]interface{}{"index": i})
			require.NoError(t, err)
		}

		// List sessions
		sessions, err := sm.ListSessions(ctx, "user1")
		require.NoError(t, err)
		assert.Len(t, sessions, 5)

		// Count active sessions
		count := sm.CountActiveSessions(ctx)
		assert.Equal(t, 5, count)

		// Cleanup expired sessions (none should be expired)
		cleaned := sm.CleanupExpiredSessions(ctx)
		assert.Equal(t, 0, cleaned)

		// Deactivate some sessions
		require.NoError(t, sm.DeactivateSession(ctx, sessions[0].ID))
		require.NoError(t, sm.DeactivateSession(ctx, sessions[1].ID))

		// Count should reflect only active sessions
		activeCount := sm.CountActiveSessions(ctx)
		assert.Equal(t, 3, activeCount)

		// Cleanup should remove inactive sessions
		cleaned = sm.CleanupExpiredSessions(ctx)
		assert.Equal(t, 2, cleaned)
	})

	t.Run("Error cases", func(t *testing.T) {
		sm := NewSessionManager(30 * time.Minute)
		ctx := context.Background()

		// Get non-existent session
		_, err := sm.GetSession(ctx, "nonexistent")
		assert.Error(t, err)
		assert.Equal(t, ErrSessionNotFound, err)

		// Update non-existent session
		err = sm.UpdateSession(ctx, "nonexistent", nil)
		assert.Error(t, err)
		assert.Equal(t, ErrSessionNotFound, err)

		// Extend non-existent session
		err = sm.ExtendSession(ctx, "nonexistent")
		assert.Error(t, err)
		assert.Equal(t, ErrSessionNotFound, err)

		// Deactivate non-existent session
		err = sm.DeactivateSession(ctx, "nonexistent")
		assert.Error(t, err)
		assert.Equal(t, ErrSessionNotFound, err)

		// Delete non-existent session
		err = sm.DeleteSession(ctx, "nonexistent")
		assert.Error(t, err)
		assert.Equal(t, ErrSessionNotFound, err)
	})

	t.Run("Concurrent access", func(t *testing.T) {
		sm := NewSessionManager(30 * time.Minute)
		ctx := context.Background()

		// Create session
		session, err := sm.CreateSession(ctx, "user1", nil)
		require.NoError(t, err)

		// Concurrent reads should be safe
		done := make(chan bool, 10)
		for i := 0; i < 10; i++ {
			go func() {
				for j := 0; j < 100; j++ {
					_, _ = sm.GetSession(ctx, session.ID)
				}
				done <- true
			}()
		}

		// Wait for all goroutines to complete
		for i := 0; i < 10; i++ {
			<-done
		}

		// Session should still be valid
		_, err = sm.GetSession(ctx, session.ID)
		require.NoError(t, err)
	})
}