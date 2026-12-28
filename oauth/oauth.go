// Package oauth provides authentication for the HTTP MCP server:
//   - Provider: a lightweight single-user OAuth 2.1 + PKCE authorization server
//     using go-jose/v4 for stateless RS256 JWT access tokens and rotating
//     SHA-256-hashed refresh tokens with reuse detection.
//   - ExternalVerifier: an OIDC/JWKS bearer token validator powered by
//     coreos/go-oidc/v3 for delegating auth to an external identity provider.
package oauth

import (
	"context"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
)

const (
	authorizeEndpoint = "/authorize"
	tokenEndpoint     = "/token"
	jwksEndpoint      = "/.well-known/jwks.json"
	metadataEndpoint  = "/.well-known/oauth-authorization-server"
	oidcEndpoint      = "/.well-known/openid-configuration"
	signingKeyID      = "mcp-key-1"
	csrfCookieName    = "tp_mcp_auth_csrf"
)

// Scopes are the scopes the built-in OAuth server advertises; offline_access
// yields a rotating refresh token.
var Scopes = []string{"openid", "offline_access"}

// Provider is a lightweight single-user OAuth 2.1 + PKCE authorization server.
// Access tokens are stateless RS256 JWTs signed and verified via go-jose/v4;
// refresh tokens are persisted hashed on disk with family revocation on reuse.
type Provider struct {
	issuer       string
	privateKey   *rsa.PrivateKey
	clientID     string
	redirectURIs []string
	checker      *passwordChecker
	store        *grantStore
	handler      http.Handler
	now          func() time.Time
}

// NewProvider creates the built-in OAuth 2.1 authorization server.
// ownerPassword is the dedicated approval passphrase entered on /authorize
// (independent from TrainingPeaks credentials).
func NewProvider(issuer string, privateKey *rsa.PrivateKey, clientID string, redirectURIs []string, ownerPassword, storePath string) (*Provider, error) {
	issuer = strings.TrimRight(issuer, "/")
	if issuer == "" {
		return nil, errors.New("issuer is required")
	}
	if privateKey == nil {
		return nil, errors.New("private key is required")
	}
	if clientID == "" {
		return nil, errors.New("client ID is required")
	}
	if len(redirectURIs) == 0 {
		return nil, errors.New("at least one redirect URI is required")
	}
	if ownerPassword == "" {
		return nil, errors.New("OAuth approval password is required")
	}
	store, err := openGrantStore(storePath)
	if err != nil {
		return nil, err
	}

	p := &Provider{
		issuer:       issuer,
		privateKey:   privateKey,
		clientID:     clientID,
		redirectURIs: slices.Clone(redirectURIs),
		checker:      newPasswordChecker(ownerPassword),
		store:        store,
		now:          time.Now,
	}

	mux := http.NewServeMux()
	mux.HandleFunc(metadataEndpoint, p.handleMetadata)
	mux.HandleFunc(oidcEndpoint, p.handleMetadata)
	mux.HandleFunc(jwksEndpoint, p.handleJWKS)
	mux.HandleFunc(authorizeEndpoint, p.handleAuthorize)
	mux.HandleFunc(tokenEndpoint, p.handleToken)
	p.handler = mux

	return p, nil
}

// ServeHTTP serves the OAuth discovery, JWKS, authorize, and token endpoints.
func (p *Provider) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.handler.ServeHTTP(w, r)
}

// AuthorizationServers returns the issuer URL advertised in Protected Resource Metadata.
func (p *Provider) AuthorizationServers() []string {
	return []string{p.issuer}
}

// ValidateToken verifies a stateless RS256 access token issued by this provider.
func (p *Provider) ValidateToken(_ context.Context, token string) (*auth.TokenInfo, error) {
	claims, err := verifyAccessToken(token, &p.privateKey.PublicKey, signingKeyID, p.issuer, p.now())
	if err != nil {
		return nil, err
	}
	return &auth.TokenInfo{
		UserID:     claims.Subject,
		Expiration: claims.Expiry.Time(),
		Scopes:     claims.scopes(),
	}, nil
}

func (p *Provider) handleMetadata(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	meta := map[string]any{
		"issuer":                                         p.issuer,
		"authorization_endpoint":                         p.issuer + authorizeEndpoint,
		"token_endpoint":                                 p.issuer + tokenEndpoint,
		"jwks_uri":                                       p.issuer + jwksEndpoint,
		"response_types_supported":                       []string{"code"},
		"grant_types_supported":                          []string{"authorization_code", "refresh_token"},
		"token_endpoint_auth_methods_supported":          []string{"none"},
		"code_challenge_methods_supported":               []string{"S256"},
		"scopes_supported":                               Scopes,
		"authorization_response_iss_parameter_supported": true,
	}
	writeJSON(w, http.StatusOK, meta)
}

func (p *Provider) handleJWKS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, rsaPublicJWKS(&p.privateKey.PublicKey, signingKeyID))
}

func (p *Provider) handleAuthorize(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		p.handleAuthorizeGET(w, r)
	case http.MethodPost:
		p.handleAuthorizePOST(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (p *Provider) handleAuthorizeGET(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	clientID := q.Get("client_id")
	redirectURI := q.Get("redirect_uri")

	// Never redirect errors to an untrusted redirect_uri or unknown client.
	if clientID != p.clientID {
		http.Error(w, "invalid client_id", http.StatusBadRequest)
		return
	}
	if !slices.Contains(p.redirectURIs, redirectURI) {
		http.Error(w, "invalid redirect_uri", http.StatusBadRequest)
		return
	}

	state := q.Get("state")
	if q.Get("response_type") != "code" {
		p.redirectError(w, r, redirectURI, "unsupported_response_type", "response_type must be code", state)
		return
	}
	challenge := q.Get("code_challenge")
	if challenge == "" || q.Get("code_challenge_method") != "S256" {
		p.redirectError(w, r, redirectURI, "invalid_request", "PKCE S256 code_challenge is required", state)
		return
	}

	scope := filterScopes(q.Get("scope"))
	req, err := p.store.createAuthRequest(authRequest{
		ClientID:      clientID,
		RedirectURI:   redirectURI,
		Scope:         scope,
		State:         state,
		CodeChallenge: challenge,
	}, p.now())
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Bind the pending authorization request to this browser session via an
	// HttpOnly SameSite=Lax cookie to defend against login-CSRF.
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookieName,
		Value:    req.CSRFToken,
		Path:     authorizeEndpoint,
		MaxAge:   int(authRequestTTL.Seconds()),
		HttpOnly: true,
		Secure:   strings.HasPrefix(p.issuer, "https://"),
		SameSite: http.SameSiteLaxMode,
	})

	renderLoginPage(w, p.issuer+authorizeEndpoint, req.ID, clientID, "")
}

func (p *Provider) handleAuthorizePOST(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form submission", http.StatusBadRequest)
		return
	}
	reqID := r.PostFormValue("request_id")
	req, ok := p.store.getAuthRequest(reqID, p.now())
	if !ok {
		http.Error(w, "authorization request expired; please restart from your MCP client", http.StatusBadRequest)
		return
	}

	csrfCookie, err := r.Cookie(csrfCookieName)
	if err != nil || subtle.ConstantTimeCompare([]byte(csrfCookie.Value), []byte(req.CSRFToken)) != 1 {
		http.Error(w, "invalid authorization session; please restart from your MCP client", http.StatusForbidden)
		return
	}

	password := r.PostFormValue("password")
	if !p.checker.verify(password) {
		renderLoginPage(w, p.issuer+authorizeEndpoint, req.ID, req.ClientID, "Wrong password.")
		return
	}

	code, err := p.store.issueAuthCode(req, "owner", p.now())
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Clear the one-shot CSRF cookie.
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookieName,
		Value:    "",
		Path:     authorizeEndpoint,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   strings.HasPrefix(p.issuer, "https://"),
		SameSite: http.SameSiteLaxMode,
	})

	target, err := url.Parse(req.RedirectURI)
	if err != nil {
		http.Error(w, "invalid redirect_uri", http.StatusBadRequest)
		return
	}
	params := target.Query()
	params.Set("code", code)
	params.Set("iss", p.issuer) // RFC 9207 mix-up protection
	if req.State != "" {
		params.Set("state", req.State)
	}
	target.RawQuery = params.Encode()

	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, target.String(), http.StatusFound)
}

func (p *Provider) handleToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "malformed form body")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")

	clientID := r.PostFormValue("client_id")
	if clientID != p.clientID {
		writeOAuthError(w, http.StatusUnauthorized, "invalid_client", "unknown client_id")
		return
	}

	switch r.PostFormValue("grant_type") {
	case "authorization_code":
		p.handleAuthCodeGrant(w, r)
	case "refresh_token":
		p.handleRefreshGrant(w, r)
	default:
		writeOAuthError(w, http.StatusBadRequest, "unsupported_grant_type", "supported grants: authorization_code, refresh_token")
	}
}

func (p *Provider) handleAuthCodeGrant(w http.ResponseWriter, r *http.Request) {
	now := p.now()
	code := r.PostFormValue("code")
	redirectURI := r.PostFormValue("redirect_uri")
	verifier := r.PostFormValue("code_verifier")

	ac, ok := p.store.consumeAuthCode(code, now)
	if !ok {
		writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "invalid or expired authorization code")
		return
	}
	if ac.ClientID != p.clientID || ac.RedirectURI != redirectURI {
		writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "client_id or redirect_uri mismatch")
		return
	}
	if !verifyPKCES256(verifier, ac.CodeChallenge) {
		writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "invalid PKCE code_verifier")
		return
	}

	accessToken, err := p.mintAccessToken(ac.Subject, ac.Scope, now)
	if err != nil {
		writeOAuthError(w, http.StatusInternalServerError, "server_error", "failed to sign token")
		return
	}

	resp := map[string]any{
		"access_token": accessToken,
		"token_type":   "Bearer",
		"expires_in":   int(accessTokenTTL.Seconds()),
		"scope":        ac.Scope,
	}

	if slices.Contains(strings.Fields(ac.Scope), "offline_access") {
		refreshToken, err := p.store.issueRefreshToken(ac.ClientID, ac.Subject, ac.Scope, now)
		if err != nil {
			writeOAuthError(w, http.StatusInternalServerError, "server_error", "failed to persist refresh token")
			return
		}
		resp["refresh_token"] = refreshToken
	}

	writeJSON(w, http.StatusOK, resp)
}

func (p *Provider) handleRefreshGrant(w http.ResponseWriter, r *http.Request) {
	now := p.now()
	rawRefresh := r.PostFormValue("refresh_token")
	if rawRefresh == "" {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "refresh_token is required")
		return
	}

	grant, nextRefresh, err := p.store.rotateRefreshToken(rawRefresh, p.clientID, now)
	if err != nil {
		writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "invalid or expired refresh token")
		return
	}

	accessToken, err := p.mintAccessToken(grant.Subject, grant.Scope, now)
	if err != nil {
		writeOAuthError(w, http.StatusInternalServerError, "server_error", "failed to sign token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"access_token":  accessToken,
		"token_type":    "Bearer",
		"expires_in":    int(accessTokenTTL.Seconds()),
		"scope":         grant.Scope,
		"refresh_token": nextRefresh,
	})
}

func (p *Provider) mintAccessToken(subject, scope string, now time.Time) (string, error) {
	jti, err := randomToken()
	if err != nil {
		return "", err
	}
	return signAccessToken(p.privateKey, signingKeyID, p.issuer, subject, p.clientID, scope, jti, now)
}

// verifyPKCES256 validates verifier length and RFC 7636 unreserved character set
// ([A-Za-z0-9\-._~]) before checking S256 digest equality in constant time.
func verifyPKCES256(verifier, challenge string) bool {
	if len(verifier) < 43 || len(verifier) > 128 {
		return false
	}
	for i := 0; i < len(verifier); i++ {
		c := verifier[i]
		valid := (c >= 'A' && c <= 'Z') ||
			(c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') ||
			c == '-' || c == '.' || c == '_' || c == '~'
		if !valid {
			return false
		}
	}
	sum := sha256.Sum256([]byte(verifier))
	computed := base64.RawURLEncoding.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(computed), []byte(challenge)) == 1
}

func filterScopes(requested string) string {
	var granted []string
	for _, s := range strings.Fields(requested) {
		if slices.Contains(Scopes, s) && !slices.Contains(granted, s) {
			granted = append(granted, s)
		}
	}
	if len(granted) == 0 {
		return "openid"
	}
	return strings.Join(granted, " ")
}

func (p *Provider) redirectError(w http.ResponseWriter, r *http.Request, redirectURI, code, desc, state string) {
	target, err := url.Parse(redirectURI)
	if err != nil {
		http.Error(w, desc, http.StatusBadRequest)
		return
	}
	params := target.Query()
	params.Set("error", code)
	params.Set("error_description", desc)
	params.Set("iss", p.issuer)
	if state != "" {
		params.Set("state", state)
	}
	target.RawQuery = params.Encode()
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, target.String(), http.StatusFound)
}

func writeOAuthError(w http.ResponseWriter, status int, code, desc string) {
	writeJSON(w, status, map[string]string{
		"error":             code,
		"error_description": desc,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
