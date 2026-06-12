// Package oauth provides OAuth 2.0 / OpenID Connect server functionality.
package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sync"

	"github.com/luikyv/go-oidc/pkg/goidc"
)

const (
	oauthFileMode      = 0600
	maxOAuthSessionSet = 100
)

// FileOAuthStore stores OAuth authorization and grant sessions in a JSON file.
type FileOAuthStore struct {
	store *oauthFileStore
}

// FileAuthnSessionStore stores OAuth authorization sessions in a JSON file.
type FileAuthnSessionStore struct {
	store *oauthFileStore
}

// FileGrantSessionStore stores OAuth grant sessions in a JSON file.
type FileGrantSessionStore struct {
	store *oauthFileStore
}

type oauthFileStore struct {
	path          string
	mu            sync.RWMutex
	authnSessions map[string]*goidc.AuthnSession
	grantSessions map[string]*goidc.GrantSession

	// Indexes for the per-request hot path: every MCP call validates its
	// bearer token, which looks up a grant session by token or refresh token.
	grantsByTokenID      map[string]*goidc.GrantSession
	grantsByRefreshToken map[string]*goidc.GrantSession
}

type oauthSessionFile struct {
	AuthnSessions map[string]*goidc.AuthnSession `json:"authn_sessions,omitempty"`
	GrantSessions map[string]*goidc.GrantSession `json:"grant_sessions,omitempty"`
}

// NewFileOAuthStore creates a shared file-backed OAuth session store.
func NewFileOAuthStore(path string) (*FileOAuthStore, error) {
	store, err := newOAuthFileStore(path)
	if err != nil {
		return nil, err
	}
	return &FileOAuthStore{store: store}, nil
}

// NewFileGrantSessionStore creates a file-backed grant session store.
func NewFileGrantSessionStore(path string) (*FileGrantSessionStore, error) {
	store, err := newOAuthFileStore(path)
	if err != nil {
		return nil, err
	}
	return &FileGrantSessionStore{store: store}, nil
}

// AuthnSessionStore returns the authn session manager backed by this file.
func (s *FileOAuthStore) AuthnSessionStore() *FileAuthnSessionStore {
	return &FileAuthnSessionStore{store: s.store}
}

// GrantSessionStore returns the grant session manager backed by this file.
func (s *FileOAuthStore) GrantSessionStore() *FileGrantSessionStore {
	return &FileGrantSessionStore{store: s.store}
}

func newOAuthFileStore(path string) (*oauthFileStore, error) {
	store := &oauthFileStore{
		path:          path,
		authnSessions: make(map[string]*goidc.AuthnSession),
		grantSessions: make(map[string]*goidc.GrantSession),
	}
	if err := store.load(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *oauthFileStore) load() error {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}

	var file oauthSessionFile
	if err := json.Unmarshal(data, &file); err != nil {
		return err
	}

	if file.AuthnSessions != nil {
		s.authnSessions = file.AuthnSessions
	}
	if file.GrantSessions != nil {
		s.grantSessions = file.GrantSessions
	}
	s.pruneExpiredLocked()
	s.reindexGrantsLocked()
	return os.Chmod(s.path, oauthFileMode)
}

// pruneExpiredLocked drops expired sessions so they cannot pin the store
// against the size cap. Callers must hold the write lock.
func (s *oauthFileStore) pruneExpiredLocked() {
	for id, session := range s.authnSessions {
		if session.IsExpired() {
			delete(s.authnSessions, id)
		}
	}
	for id, session := range s.grantSessions {
		if session.IsExpired() {
			delete(s.grantSessions, id)
		}
	}
}

// reindexGrantsLocked rebuilds the token lookup indexes. Sessions are capped
// at maxOAuthSessionSet, so a full rebuild on (rare) writes keeps the (hot)
// reads O(1) without per-entry bookkeeping. Callers must hold the write lock.
func (s *oauthFileStore) reindexGrantsLocked() {
	s.grantsByTokenID = make(map[string]*goidc.GrantSession, len(s.grantSessions))
	s.grantsByRefreshToken = make(map[string]*goidc.GrantSession, len(s.grantSessions))
	for _, gs := range s.grantSessions {
		if gs.TokenID != "" {
			s.grantsByTokenID[gs.TokenID] = gs
		}
		if gs.RefreshToken != "" {
			s.grantsByRefreshToken[gs.RefreshToken] = gs
		}
	}
}

// Save persists an authentication session.
func (s *FileAuthnSessionStore) Save(_ context.Context, session *goidc.AuthnSession) error {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()

	s.store.pruneExpiredLocked()
	if _, exists := s.store.authnSessions[session.ID]; !exists && len(s.store.authnSessions) >= maxOAuthSessionSet {
		deleteOldest(s.store.authnSessions, func(session *goidc.AuthnSession) int {
			return session.CreatedAtTimestamp
		})
	}

	cloned, err := cloneSession(session)
	if err != nil {
		return err
	}
	s.store.authnSessions[session.ID] = cloned
	s.store.reindexGrantsLocked()
	return s.store.persistLocked()
}

// SessionByCallbackID retrieves an authentication session by callback ID.
func (s *FileAuthnSessionStore) SessionByCallbackID(_ context.Context, callbackID string) (*goidc.AuthnSession, error) {
	return s.firstSession(func(session *goidc.AuthnSession) bool {
		return session.CallbackID == callbackID
	})
}

// SessionByAuthCode retrieves an authentication session by authorization code.
func (s *FileAuthnSessionStore) SessionByAuthCode(_ context.Context, authorizationCode string) (*goidc.AuthnSession, error) {
	return s.firstSession(func(session *goidc.AuthnSession) bool {
		return session.AuthCode == authorizationCode
	})
}

// SessionByPushedAuthReqID retrieves an authentication session by pushed authorization request ID.
func (s *FileAuthnSessionStore) SessionByPushedAuthReqID(_ context.Context, id string) (*goidc.AuthnSession, error) {
	return s.firstSession(func(session *goidc.AuthnSession) bool {
		return session.PushedAuthReqID == id
	})
}

// SessionByCIBAAuthID retrieves an authentication session by CIBA auth ID.
func (s *FileAuthnSessionStore) SessionByCIBAAuthID(_ context.Context, id string) (*goidc.AuthnSession, error) {
	return s.firstSession(func(session *goidc.AuthnSession) bool {
		return session.CIBAAuthID == id
	})
}

// Delete removes an authentication session by ID.
func (s *FileAuthnSessionStore) Delete(_ context.Context, id string) error {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()

	delete(s.store.authnSessions, id)
	return s.store.persistLocked()
}

func (s *FileAuthnSessionStore) firstSession(condition func(*goidc.AuthnSession) bool) (*goidc.AuthnSession, error) {
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()

	for _, session := range s.store.authnSessions {
		if condition(session) {
			return cloneSession(session)
		}
	}
	return nil, errors.New("entity not found")
}

// Save persists a grant session.
func (s *FileGrantSessionStore) Save(_ context.Context, grantSession *goidc.GrantSession) error {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()

	s.store.pruneExpiredLocked()
	if _, exists := s.store.grantSessions[grantSession.ID]; !exists && len(s.store.grantSessions) >= maxOAuthSessionSet {
		deleteOldest(s.store.grantSessions, func(session *goidc.GrantSession) int {
			return session.CreatedAtTimestamp
		})
	}

	cloned, err := cloneGrantSession(grantSession)
	if err != nil {
		return err
	}
	s.store.grantSessions[grantSession.ID] = cloned
	s.store.reindexGrantsLocked()
	return s.store.persistLocked()
}

// SessionByTokenID retrieves a grant session by access token ID.
func (s *FileGrantSessionStore) SessionByTokenID(_ context.Context, tokenID string) (*goidc.GrantSession, error) {
	return s.indexedSession(s.store.grantsByTokenID, tokenID)
}

// SessionByRefreshToken retrieves a grant session by refresh token.
func (s *FileGrantSessionStore) SessionByRefreshToken(_ context.Context, token string) (*goidc.GrantSession, error) {
	return s.indexedSession(s.store.grantsByRefreshToken, token)
}

func (s *FileGrantSessionStore) indexedSession(index map[string]*goidc.GrantSession, key string) (*goidc.GrantSession, error) {
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()

	if key != "" {
		if gs, ok := index[key]; ok {
			return cloneGrantSession(gs)
		}
	}
	return nil, errors.New("entity not found")
}

// Delete removes a grant session by ID.
func (s *FileGrantSessionStore) Delete(_ context.Context, id string) error {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()

	delete(s.store.grantSessions, id)
	s.store.reindexGrantsLocked()
	return s.store.persistLocked()
}

// DeleteByAuthCode removes a grant session associated with an authorization code.
func (s *FileGrantSessionStore) DeleteByAuthCode(ctx context.Context, code string) error {
	grantSession, err := s.firstSession(func(gs *goidc.GrantSession) bool {
		return gs.AuthCode == code
	})
	if err != nil {
		return nil
	}

	return s.Delete(ctx, grantSession.ID)
}

func (s *FileGrantSessionStore) firstSession(condition func(*goidc.GrantSession) bool) (*goidc.GrantSession, error) {
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()

	for _, grantSession := range s.store.grantSessions {
		if condition(grantSession) {
			return cloneGrantSession(grantSession)
		}
	}
	return nil, errors.New("entity not found")
}

func (s *oauthFileStore) persistLocked() error {
	data, err := json.MarshalIndent(oauthSessionFile{
		AuthnSessions: s.authnSessions,
		GrantSessions: s.grantSessions,
	}, "", "  ")
	if err != nil {
		return err
	}

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, oauthFileMode); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return err
	}
	return os.Chmod(s.path, oauthFileMode)
}

func deleteOldest[T any](sessions map[string]*T, createdAt func(*T) int) {
	var oldestID string
	var oldestCreatedAt int
	for id, session := range sessions {
		if oldestID == "" || createdAt(session) < oldestCreatedAt {
			oldestID = id
			oldestCreatedAt = createdAt(session)
		}
	}
	delete(sessions, oldestID)
}

func cloneSession(session *goidc.AuthnSession) (*goidc.AuthnSession, error) {
	if session == nil {
		return nil, nil
	}
	data, err := json.Marshal(session)
	if err != nil {
		return nil, err
	}
	var clone goidc.AuthnSession
	if err := json.Unmarshal(data, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

func cloneGrantSession(grantSession *goidc.GrantSession) (*goidc.GrantSession, error) {
	if grantSession == nil {
		return nil, nil
	}
	data, err := json.Marshal(grantSession)
	if err != nil {
		return nil, err
	}
	var clone goidc.GrantSession
	if err := json.Unmarshal(data, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

var _ goidc.AuthnSessionManager = (*FileAuthnSessionStore)(nil)
var _ goidc.GrantSessionManager = (*FileGrantSessionStore)(nil)
