package oauth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func testRSAKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	return key
}

func pkcePair() (verifier, challenge string) {
	verifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk-extra-entropy-12345"
	sum := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	return verifier, challenge
}

func extractRequestID(t *testing.T, html string) string {
	t.Helper()
	re := regexp.MustCompile(`name="request_id" value="([^"]+)"`)
	m := re.FindStringSubmatch(html)
	if len(m) != 2 {
		t.Fatalf("request_id input not found in HTML:\n%s", html)
	}
	return m[1]
}

func extractCSRFCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == csrfCookieName {
			return c
		}
	}
	t.Fatalf("CSRF cookie %q not set in response", csrfCookieName)
	return nil
}

func TestProvider_FullPKCEAndRefreshReuseRevocation(t *testing.T) {
	oldDelay := failedLoginDelay
	failedLoginDelay = time.Millisecond
	t.Cleanup(func() { failedLoginDelay = oldDelay })

	key := testRSAKey(t)
	storePath := filepath.Join(t.TempDir(), "oauth.json")
	redirectURI := "https://claude.ai/api/mcp/auth_callback"
	issuer := "https://mcp.example.com"

	p, err := NewProvider(issuer, key, "my-client", []string{redirectURI}, "s3cr3t", storePath)
	if err != nil {
		t.Fatalf("NewProvider: %v", err)
	}

	// 1. Discovery metadata (both RFC 8414 and OIDC) + JWKS.
	for _, path := range []string{metadataEndpoint, oidcEndpoint} {
		rec := httptest.NewRecorder()
		p.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d", path, rec.Code)
		}
		var meta map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &meta); err != nil {
			t.Fatalf("decode %s: %v", path, err)
		}
		if meta["issuer"] != issuer || meta["authorization_response_iss_parameter_supported"] != true {
			t.Fatalf("unexpected metadata: %+v", meta)
		}
	}

	jwksRec := httptest.NewRecorder()
	p.ServeHTTP(jwksRec, httptest.NewRequest(http.MethodGet, jwksEndpoint, nil))
	if jwksRec.Code != http.StatusOK || !strings.Contains(jwksRec.Body.String(), `"kty":"RSA"`) {
		t.Fatalf("unexpected JWKS response: %d %s", jwksRec.Code, jwksRec.Body.String())
	}

	// 2. GET /authorize renders approval form and sets HttpOnly SameSite=Lax Secure CSRF cookie.
	verifier, challenge := pkcePair()
	authURL := authorizeEndpoint + "?" + url.Values{
		"client_id":             {"my-client"},
		"redirect_uri":          {redirectURI},
		"response_type":         {"code"},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		"scope":                 {"openid offline_access"},
		"state":                 {"xyz"},
	}.Encode()

	rec := httptest.NewRecorder()
	p.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, authURL, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /authorize = %d: %s", rec.Code, rec.Body.String())
	}
	reqID := extractRequestID(t, rec.Body.String())
	csrfCookie := extractCSRFCookie(t, rec)
	if !csrfCookie.HttpOnly || !csrfCookie.Secure || csrfCookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("weak CSRF cookie attributes: %+v", csrfCookie)
	}

	// 3. POST /authorize WITHOUT CSRF cookie must be rejected with 403 (login-CSRF defense).
	okForm := url.Values{"request_id": {reqID}, "password": {"s3cr3t"}}.Encode()
	noCookieReq := httptest.NewRequest(http.MethodPost, authorizeEndpoint, strings.NewReader(okForm))
	noCookieReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	p.ServeHTTP(rec, noCookieReq)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST /authorize without CSRF cookie = %d, want 403", rec.Code)
	}

	// 4. Wrong password with valid CSRF cookie returns 401 and keeps request active.
	wrongForm := url.Values{"request_id": {reqID}, "password": {"wrong"}}.Encode()
	req := httptest.NewRequest(http.MethodPost, authorizeEndpoint, strings.NewReader(wrongForm))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(csrfCookie)
	rec = httptest.NewRecorder()
	p.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "Wrong password") {
		t.Fatalf("wrong password response = %d: %s", rec.Code, rec.Body.String())
	}

	// 5. Correct password with valid CSRF cookie redirects with code, state, and RFC 9207 iss.
	req = httptest.NewRequest(http.MethodPost, authorizeEndpoint, strings.NewReader(okForm))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(csrfCookie)
	rec = httptest.NewRecorder()
	p.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("POST /authorize = %d: %s", rec.Code, rec.Body.String())
	}
	loc, err := url.Parse(rec.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse Location: %v", err)
	}
	code := loc.Query().Get("code")
	if code == "" || loc.Query().Get("state") != "xyz" || loc.Query().Get("iss") != issuer {
		t.Fatalf("unexpected redirect location: %s", loc)
	}

	// 6. Exchange code with valid PKCE verifier.
	tokenForm := url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {"my-client"},
		"redirect_uri":  {redirectURI},
		"code":          {code},
		"code_verifier": {verifier},
	}.Encode()
	req = httptest.NewRequest(http.MethodPost, tokenEndpoint, strings.NewReader(tokenForm))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	p.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /token = %d: %s", rec.Code, rec.Body.String())
	}

	var tokResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		TokenType    string `json:"token_type"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &tokResp); err != nil {
		t.Fatalf("decode token response: %v", err)
	}
	if tokResp.AccessToken == "" || tokResp.RefreshToken == "" || tokResp.TokenType != "Bearer" {
		t.Fatalf("incomplete token response: %+v", tokResp)
	}

	// 7. Replaying authorization code fails.
	req = httptest.NewRequest(http.MethodPost, tokenEndpoint, strings.NewReader(tokenForm))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	p.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("replayed auth code = %d, want 400", rec.Code)
	}

	// 8. Stateless access token validates cleanly via go-jose/v4.
	info, err := p.ValidateToken(context.Background(), tokResp.AccessToken)
	if err != nil {
		t.Fatalf("ValidateToken: %v", err)
	}
	if info.UserID != "owner" {
		t.Fatalf("UserID = %q, want owner", info.UserID)
	}

	// 9. Refresh token is stored hashed on disk, never plaintext.
	rawFile, err := os.ReadFile(storePath)
	if err != nil {
		t.Fatalf("read store file: %v", err)
	}
	if strings.Contains(string(rawFile), tokResp.RefreshToken) {
		t.Fatal("raw refresh token leaked in plaintext on disk")
	}

	// 10. Restarting Provider preserves refresh tokens and rotates R1 -> R2.
	p2, err := NewProvider(issuer, key, "my-client", []string{redirectURI}, "s3cr3t", storePath)
	if err != nil {
		t.Fatalf("reopened NewProvider: %v", err)
	}
	refresh := func(tok string) *httptest.ResponseRecorder {
		form := url.Values{
			"grant_type":    {"refresh_token"},
			"client_id":     {"my-client"},
			"refresh_token": {tok},
		}.Encode()
		r := httptest.NewRequest(http.MethodPost, tokenEndpoint, strings.NewReader(form))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		p2.ServeHTTP(w, r)
		return w
	}

	rec = refresh(tokResp.RefreshToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("first refresh = %d: %s", rec.Code, rec.Body.String())
	}
	var rotated struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &rotated); err != nil {
		t.Fatalf("decode rotated refresh: %v", err)
	}
	if rotated.RefreshToken == "" || rotated.RefreshToken == tokResp.RefreshToken {
		t.Fatal("refresh token was not rotated")
	}

	// 11. Replaying old refresh token R1 MUST fail AND revoke active sibling R2 (OAuth 2.1 reuse detection).
	if replayRec := refresh(tokResp.RefreshToken); replayRec.Code != http.StatusBadRequest {
		t.Fatalf("replayed R1 = %d, want 400", replayRec.Code)
	}
	if siblingRec := refresh(rotated.RefreshToken); siblingRec.Code != http.StatusBadRequest {
		t.Fatalf("active sibling R2 after R1 replay = %d, want 400 (family must be revoked)", siblingRec.Code)
	}
}

func TestProvider_RejectsBadRequestsAndTokens(t *testing.T) {
	t.Parallel()
	key := testRSAKey(t)
	otherKey := testRSAKey(t)
	issuer := "https://mcp.example.com"
	p, err := NewProvider(issuer, key, "client-1", []string{"https://ok.example/cb"}, "pass", "")
	if err != nil {
		t.Fatalf("NewProvider: %v", err)
	}

	// Untrusted redirect_uri returns 400 (not a redirect).
	rec := httptest.NewRecorder()
	p.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/authorize?client_id=client-1&redirect_uri=https://evil.example/cb&response_type=code&code_challenge=abc&code_challenge_method=S256", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("untrusted redirect_uri = %d, want 400", rec.Code)
	}

	// Token signed by a different RSA key fails validation.
	forged, err := signAccessToken(otherKey, signingKeyID, issuer, "owner", "client-1", "openid", "jti-1", time.Now())
	if err != nil {
		t.Fatalf("signAccessToken: %v", err)
	}
	if _, err := p.ValidateToken(context.Background(), forged); err == nil {
		t.Fatal("expected forged token to fail validation")
	}

	// Expired token fails validation.
	expired, err := signAccessToken(key, signingKeyID, issuer, "owner", "client-1", "openid", "jti-2", time.Now().Add(-2*time.Hour))
	if err != nil {
		t.Fatalf("signAccessToken: %v", err)
	}
	if _, err := p.ValidateToken(context.Background(), expired); err == nil {
		t.Fatal("expected expired token to fail validation")
	}

	// alg:none token fails validation.
	noneHeader := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	nonePayload := base64.RawURLEncoding.EncodeToString([]byte(`{"iss":"https://mcp.example.com","sub":"owner","exp":9999999999}`))
	if _, err := p.ValidateToken(context.Background(), noneHeader+"."+nonePayload+"."); err == nil {
		t.Fatal("expected alg=none token to fail validation")
	}
}

func TestVerifyPKCES256_EnforcesRFC7636Charset(t *testing.T) {
	t.Parallel()

	badVerifier := strings.Repeat("a", 42) + "$" // '$' is not in [A-Za-z0-9\-._~]
	sum := sha256.Sum256([]byte(badVerifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	if verifyPKCES256(badVerifier, challenge) {
		t.Fatal("expected non-RFC7636 verifier character to be rejected")
	}

	v, c := pkcePair()
	if !verifyPKCES256(v, c) {
		t.Fatal("expected valid RFC7636 verifier to pass")
	}
}

func TestProvider_ConstructorValidation(t *testing.T) {
	t.Parallel()
	key := testRSAKey(t)

	if _, err := NewProvider("", key, "c", []string{"https://cb"}, "pw", ""); err == nil {
		t.Error("expected error for empty issuer")
	}
	if _, err := NewProvider("https://iss", nil, "c", []string{"https://cb"}, "pw", ""); err == nil {
		t.Error("expected error for nil key")
	}
	if _, err := NewProvider("https://iss", key, "", []string{"https://cb"}, "pw", ""); err == nil {
		t.Error("expected error for empty clientID")
	}
	if _, err := NewProvider("https://iss", key, "c", nil, "pw", ""); err == nil {
		t.Error("expected error for empty redirectURIs")
	}
	if _, err := NewProvider("https://iss", key, "c", []string{"https://cb"}, "", ""); err == nil {
		t.Error("expected error for empty ownerPassword")
	}
}
