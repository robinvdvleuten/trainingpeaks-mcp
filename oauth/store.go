package oauth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"sync"
	"time"

	"github.com/robinvdvleuten/trainingpeaks-mcp/internal/atomicfile"
)

const (
	oauthFileMode     = 0600
	maxStoredGrants   = 100
	maxUsedDigests    = 500
	maxPendingAuths   = 100
	authRequestTTL    = 10 * time.Minute
	authCodeTTL       = 2 * time.Minute
	refreshTokenTTL   = 180 * 24 * time.Hour
	accessTokenTTL    = time.Hour
	tokenEntropyBytes = 32
)

var errRefreshTokenReused = errors.New("refresh token reuse detected; grant family revoked")

type authRequest struct {
	ID            string
	CSRFToken     string
	ClientID      string
	RedirectURI   string
	Scope         string
	State         string
	CodeChallenge string
	ExpiresAt     time.Time
}

type authCode struct {
	Code          string
	ClientID      string
	RedirectURI   string
	Scope         string
	CodeChallenge string
	Subject       string
	ExpiresAt     time.Time
}

// refreshGrant is persisted to disk keyed by SHA-256(refresh_token), so raw
// refresh tokens are never stored in plaintext.
type refreshGrant struct {
	FamilyID  string    `json:"family_id"`
	ClientID  string    `json:"client_id"`
	Subject   string    `json:"subject"`
	Scope     string    `json:"scope"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// usedToken tracks rotated refresh-token digests so replay of an already-rotated
// token can revoke the entire grant family (OAuth 2.1 §4.3.1).
type usedToken struct {
	FamilyID  string    `json:"family_id"`
	UsedAt    time.Time `json:"used_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type grantFile struct {
	Grants map[string]refreshGrant `json:"grants,omitempty"`
	Used   map[string]usedToken    `json:"used,omitempty"`
}

type grantStore struct {
	path   string
	mu     sync.Mutex
	grants map[string]refreshGrant // sha256(active refresh token) -> grant
	used   map[string]usedToken    // sha256(rotated refresh token) -> family
	reqs   map[string]authRequest
	codes  map[string]authCode
}

func openGrantStore(path string) (*grantStore, error) {
	s := &grantStore{
		path:   path,
		grants: make(map[string]refreshGrant),
		used:   make(map[string]usedToken),
		reqs:   make(map[string]authRequest),
		codes:  make(map[string]authCode),
	}

	if path == "" {
		return s, nil
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}

	var file grantFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	if file.Grants != nil {
		s.grants = file.Grants
	}
	if file.Used != nil {
		s.used = file.Used
	}
	s.pruneLocked(time.Now())
	return s, os.Chmod(path, oauthFileMode)
}

func randomToken() (string, error) {
	buf := make([]byte, tokenEntropyBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *grantStore) createAuthRequest(req authRequest, now time.Time) (authRequest, error) {
	id, err := randomToken()
	if err != nil {
		return authRequest{}, err
	}
	csrf, err := randomToken()
	if err != nil {
		return authRequest{}, err
	}
	req.ID = id
	req.CSRFToken = csrf
	req.ExpiresAt = now.Add(authRequestTTL)

	s.mu.Lock()
	defer s.mu.Unlock()

	for k, v := range s.reqs {
		if now.After(v.ExpiresAt) {
			delete(s.reqs, k)
		}
	}
	if len(s.reqs) >= maxPendingAuths {
		var oldestKey string
		var oldestExp time.Time
		for k, v := range s.reqs {
			if oldestKey == "" || v.ExpiresAt.Before(oldestExp) {
				oldestKey = k
				oldestExp = v.ExpiresAt
			}
		}
		delete(s.reqs, oldestKey)
	}
	s.reqs[id] = req
	return req, nil
}

func (s *grantStore) getAuthRequest(id string, now time.Time) (authRequest, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	req, ok := s.reqs[id]
	if !ok || now.After(req.ExpiresAt) {
		delete(s.reqs, id)
		return authRequest{}, false
	}
	return req, true
}

func (s *grantStore) issueAuthCode(req authRequest, subject string, now time.Time) (string, error) {
	code, err := randomToken()
	if err != nil {
		return "", err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.reqs, req.ID)
	for k, v := range s.codes {
		if now.After(v.ExpiresAt) {
			delete(s.codes, k)
		}
	}
	s.codes[code] = authCode{
		Code:          code,
		ClientID:      req.ClientID,
		RedirectURI:   req.RedirectURI,
		Scope:         req.Scope,
		CodeChallenge: req.CodeChallenge,
		Subject:       subject,
		ExpiresAt:     now.Add(authCodeTTL),
	}
	return code, nil
}

func (s *grantStore) consumeAuthCode(code string, now time.Time) (authCode, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ac, ok := s.codes[code]
	delete(s.codes, code)
	if !ok || now.After(ac.ExpiresAt) {
		return authCode{}, false
	}
	return ac, true
}

func (s *grantStore) issueRefreshToken(clientID, subject, scope string, now time.Time) (string, error) {
	raw, err := randomToken()
	if err != nil {
		return "", err
	}
	familyID, err := randomToken()
	if err != nil {
		return "", err
	}
	digest := hashToken(raw)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.pruneLocked(now)
	if len(s.grants) >= maxStoredGrants {
		var oldestKey string
		var oldestCreated time.Time
		for k, g := range s.grants {
			if oldestKey == "" || g.CreatedAt.Before(oldestCreated) {
				oldestKey = k
				oldestCreated = g.CreatedAt
			}
		}
		delete(s.grants, oldestKey)
	}

	s.grants[digest] = refreshGrant{
		FamilyID:  familyID,
		ClientID:  clientID,
		Subject:   subject,
		Scope:     scope,
		CreatedAt: now,
		ExpiresAt: now.Add(refreshTokenTTL),
	}
	if err := s.persistLocked(); err != nil {
		delete(s.grants, digest)
		return "", err
	}
	return raw, nil
}

// rotateRefreshToken validates an existing refresh token, records its digest as
// used, and issues a replacement in the same family. If an already-rotated
// refresh token is replayed, every active token in its family is revoked
// immediately (OAuth 2.1 reuse detection).
func (s *grantStore) rotateRefreshToken(rawToken, clientID string, now time.Time) (refreshGrant, string, error) {
	oldDigest := hashToken(rawToken)

	s.mu.Lock()
	defer s.mu.Unlock()

	if prev, reused := s.used[oldDigest]; reused {
		// Revoke all active refresh grants in the compromised family.
		for k, g := range s.grants {
			if g.FamilyID == prev.FamilyID {
				delete(s.grants, k)
			}
		}
		_ = s.persistLocked()
		return refreshGrant{}, "", errRefreshTokenReused
	}

	grant, ok := s.grants[oldDigest]
	if !ok || now.After(grant.ExpiresAt) || grant.ClientID != clientID {
		if ok && now.After(grant.ExpiresAt) {
			delete(s.grants, oldDigest)
			_ = s.persistLocked()
		}
		return refreshGrant{}, "", errors.New("invalid refresh token")
	}

	nextRaw, err := randomToken()
	if err != nil {
		return refreshGrant{}, "", err
	}
	nextDigest := hashToken(nextRaw)

	s.pruneLocked(now)
	if len(s.used) >= maxUsedDigests {
		var oldestKey string
		var oldestUsed time.Time
		for k, u := range s.used {
			if oldestKey == "" || u.UsedAt.Before(oldestUsed) {
				oldestKey = k
				oldestUsed = u.UsedAt
			}
		}
		delete(s.used, oldestKey)
	}

	delete(s.grants, oldDigest)
	s.used[oldDigest] = usedToken{
		FamilyID:  grant.FamilyID,
		UsedAt:    now,
		ExpiresAt: grant.ExpiresAt,
	}
	s.grants[nextDigest] = refreshGrant{
		FamilyID:  grant.FamilyID,
		ClientID:  grant.ClientID,
		Subject:   grant.Subject,
		Scope:     grant.Scope,
		CreatedAt: now,
		ExpiresAt: now.Add(refreshTokenTTL),
	}
	if err := s.persistLocked(); err != nil {
		// Restore old state on disk failure so the client is not locked out.
		delete(s.grants, nextDigest)
		delete(s.used, oldDigest)
		s.grants[oldDigest] = grant
		return refreshGrant{}, "", err
	}
	return grant, nextRaw, nil
}

func (s *grantStore) pruneLocked(now time.Time) {
	for k, g := range s.grants {
		if now.After(g.ExpiresAt) {
			delete(s.grants, k)
		}
	}
	for k, u := range s.used {
		if now.After(u.ExpiresAt) {
			delete(s.used, k)
		}
	}
}

func (s *grantStore) persistLocked() error {
	if s.path == "" {
		return nil
	}
	data, err := json.MarshalIndent(grantFile{
		Grants: s.grants,
		Used:   s.used,
	}, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(s.path, data, oauthFileMode)
}
