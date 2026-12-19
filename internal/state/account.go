package state

import (
	"context"
	"fmt"
	"sync"
)

// SessionSnapshot captures an immutable account scope identity and cancellable
// context at the moment a background task is started.
type SessionSnapshot struct {
	Epoch  uint64
	UserID int64
	Ctx    context.Context
}

// AccountScope isolates background tasks and deduplicates per-page content
// requests within the active account session.
type AccountScope struct {
	mu       sync.Mutex
	epoch    uint64
	userID   int64
	ctx      context.Context
	cancel   context.CancelFunc
	inFlight map[string]bool
}

// NewAccountScope creates an initialized scope bound to parent and userID.
func NewAccountScope(parent context.Context, userID int64) *AccountScope {
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	return &AccountScope{
		epoch:    1,
		userID:   userID,
		ctx:      ctx,
		cancel:   cancel,
		inFlight: map[string]bool{},
	}
}

// Snapshot returns the active session snapshot.
func (s *AccountScope) Snapshot() SessionSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return SessionSnapshot{
		Epoch:  s.epoch,
		UserID: s.userID,
		Ctx:    s.ctx,
	}
}

// Reset transitions to a new account session, cancelling all in-flight tasks
// from the previous session and clearing per-request deduplication state.
func (s *AccountScope) Reset(parent context.Context, userID int64) SessionSnapshot {
	if parent == nil {
		parent = context.Background()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
	s.epoch++
	s.userID = userID
	s.ctx, s.cancel = context.WithCancel(parent)
	s.inFlight = map[string]bool{}
	return SessionSnapshot{
		Epoch:  s.epoch,
		UserID: s.userID,
		Ctx:    s.ctx,
	}
}

// Matches reports whether snap still belongs to the active account session.
func (s *AccountScope) Matches(snap SessionSnapshot) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return snap.Epoch != 0 && snap.Epoch == s.epoch && snap.UserID == s.userID
}

// BeginRequest deduplicates content requests by (account, kind, arg) without
// blocking unrelated pages or login verification.
func (s *AccountScope) BeginRequest(kind, arg string) (string, SessionSnapshot, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := fmt.Sprintf("%d:%s:%s", s.userID, kind, arg)
	if s.inFlight[key] {
		return key, SessionSnapshot{}, false
	}
	s.inFlight[key] = true
	return key, SessionSnapshot{
		Epoch:  s.epoch,
		UserID: s.userID,
		Ctx:    s.ctx,
	}, true
}

// EndRequest clears an in-flight content request if its session is still active.
func (s *AccountScope) EndRequest(snap SessionSnapshot, key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if snap.Epoch == s.epoch && snap.UserID == s.userID {
		delete(s.inFlight, key)
	}
}

// IsRequestBusy reports whether a specific (kind, arg) request is currently
// in-flight for the active account.
func (s *AccountScope) IsRequestBusy(kind, arg string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := fmt.Sprintf("%d:%s:%s", s.userID, kind, arg)
	return s.inFlight[key]
}

// Close cancels the active session context.
func (s *AccountScope) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
}
