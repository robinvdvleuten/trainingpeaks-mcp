package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sync"

	"github.com/luikyv/go-oidc/pkg/goidc"
	"github.com/robinvdvleuten/trainingpeaks-mcp/internal/atomicfile"
)

const (
	oauthFileMode      = 0600
	maxOAuthSessionSet = 100
)

var errNotFound = errors.New("entity not found")

// fileStore keeps OAuth authorization and grant sessions in one JSON file, so
// issued tokens survive restarts. authnStore and grantStore expose it as the
// two go-oidc session managers.
type fileStore struct {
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

type authnStore struct{ *fileStore }

type grantStore struct{ *fileStore }

var (
	_ goidc.AuthnSessionManager = authnStore{}
	_ goidc.GrantSessionManager = grantStore{}
)

func openFileStore(path string) (*fileStore, error) {
	s := &fileStore{
		path:          path,
		authnSessions: make(map[string]*goidc.AuthnSession),
		grantSessions: make(map[string]*goidc.GrantSession),
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		s.reindexGrantsLocked()
		return s, nil
	}
	if err != nil {
		return nil, err
	}

	var file oauthSessionFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	if file.AuthnSessions != nil {
		s.authnSessions = file.AuthnSessions
	}
	if file.GrantSessions != nil {
		s.grantSessions = file.GrantSessions
	}
	s.pruneExpiredLocked()
	return s, os.Chmod(path, oauthFileMode)
}

// pruneExpiredLocked drops expired sessions so they cannot pin the store
// against the size cap, and rebuilds the grant indexes so they never point at
// a dropped session. Callers must hold the write lock.
func (s *fileStore) pruneExpiredLocked() {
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
	s.reindexGrantsLocked()
}

// reindexGrantsLocked rebuilds the token lookup indexes. Sessions are capped
// at maxOAuthSessionSet, so a full rebuild on (rare) writes keeps the (hot)
// reads O(1) without per-entry bookkeeping. Callers must hold the write lock.
func (s *fileStore) reindexGrantsLocked() {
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

func (s *fileStore) persistLocked() error {
	data, err := json.MarshalIndent(oauthSessionFile{
		AuthnSessions: s.authnSessions,
		GrantSessions: s.grantSessions,
	}, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(s.path, data, oauthFileMode)
}

// put stores a copy of session under id, evicting the oldest session when a
// new id would exceed the cap. Callers must hold the write lock.
func put[T any](s *fileStore, sessions map[string]*T, id string, session *T, createdAt func(*T) int) error {
	s.pruneExpiredLocked()
	if _, exists := sessions[id]; !exists && len(sessions) >= maxOAuthSessionSet {
		deleteOldest(sessions, createdAt)
	}
	cloned, err := clone(session)
	if err != nil {
		return err
	}
	sessions[id] = cloned
	return nil
}

func first[T any](s *fileStore, sessions map[string]*T, match func(*T) bool) (*T, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, session := range sessions {
		if match(session) {
			return clone(session)
		}
	}
	return nil, errNotFound
}

func (s authnStore) Save(_ context.Context, session *goidc.AuthnSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := put(s.fileStore, s.authnSessions, session.ID, session, func(as *goidc.AuthnSession) int { return as.CreatedAtTimestamp }); err != nil {
		return err
	}
	return s.persistLocked()
}

func (s authnStore) SessionByCallbackID(_ context.Context, callbackID string) (*goidc.AuthnSession, error) {
	return first(s.fileStore, s.authnSessions, func(as *goidc.AuthnSession) bool { return as.CallbackID == callbackID })
}

func (s authnStore) SessionByAuthCode(_ context.Context, code string) (*goidc.AuthnSession, error) {
	return first(s.fileStore, s.authnSessions, func(as *goidc.AuthnSession) bool { return as.AuthCode == code })
}

func (s authnStore) SessionByPushedAuthReqID(_ context.Context, id string) (*goidc.AuthnSession, error) {
	return first(s.fileStore, s.authnSessions, func(as *goidc.AuthnSession) bool { return as.PushedAuthReqID == id })
}

func (s authnStore) SessionByCIBAAuthID(_ context.Context, id string) (*goidc.AuthnSession, error) {
	return first(s.fileStore, s.authnSessions, func(as *goidc.AuthnSession) bool { return as.CIBAAuthID == id })
}

func (s authnStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.authnSessions, id)
	return s.persistLocked()
}

func (s grantStore) Save(_ context.Context, session *goidc.GrantSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := put(s.fileStore, s.grantSessions, session.ID, session, func(gs *goidc.GrantSession) int { return gs.CreatedAtTimestamp }); err != nil {
		return err
	}
	s.reindexGrantsLocked()
	return s.persistLocked()
}

func (s grantStore) SessionByTokenID(_ context.Context, tokenID string) (*goidc.GrantSession, error) {
	return s.indexed(s.grantsByTokenID, tokenID)
}

func (s grantStore) SessionByRefreshToken(_ context.Context, token string) (*goidc.GrantSession, error) {
	return s.indexed(s.grantsByRefreshToken, token)
}

func (s grantStore) indexed(index map[string]*goidc.GrantSession, key string) (*goidc.GrantSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if gs, ok := index[key]; ok && key != "" {
		return clone(gs)
	}
	return nil, errNotFound
}

func (s grantStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.grantSessions, id)
	s.reindexGrantsLocked()
	return s.persistLocked()
}

// DeleteByAuthCode removes the grant session issued for an authorization code;
// a code without one is not an error.
func (s grantStore) DeleteByAuthCode(_ context.Context, code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for id, gs := range s.grantSessions {
		if gs.AuthCode == code {
			delete(s.grantSessions, id)
			s.reindexGrantsLocked()
			return s.persistLocked()
		}
	}
	return nil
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

// clone deep-copies a session so callers can never mutate stored state.
func clone[T any](session *T) (*T, error) {
	if session == nil {
		return nil, nil
	}
	data, err := json.Marshal(session)
	if err != nil {
		return nil, err
	}
	var c T
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return &c, nil
}
