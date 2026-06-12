package oauth

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/luikyv/go-oidc/pkg/goidc"
)

func TestFileGrantSessionStore_MissingFileStartsEmpty(t *testing.T) {
	t.Parallel()

	store, err := NewFileGrantSessionStore(filepath.Join(t.TempDir(), "oauth.json"))
	if err != nil {
		t.Fatalf("NewFileGrantSessionStore returned error: %v", err)
	}

	_, err = store.SessionByTokenID(t.Context(), "missing")
	if err == nil {
		t.Fatal("SessionByTokenID returned nil error for missing session")
	}
}

func TestFileGrantSessionStore_SavePersistsAndLoads(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "oauth.json")
	store, err := NewFileGrantSessionStore(path)
	if err != nil {
		t.Fatalf("NewFileGrantSessionStore returned error: %v", err)
	}

	want := testGrantSession("grant-1", "token-1", "refresh-1", "code-1", 100)
	if err := store.Save(t.Context(), want); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat returned error: %v", err)
	}
	if got := info.Mode().Perm(); got != oauthFileMode {
		t.Fatalf("file mode = %v, want %v", got, os.FileMode(oauthFileMode))
	}

	reloaded, err := NewFileGrantSessionStore(path)
	if err != nil {
		t.Fatalf("NewFileGrantSessionStore returned error: %v", err)
	}

	got, err := reloaded.SessionByTokenID(t.Context(), "token-1")
	if err != nil {
		t.Fatalf("SessionByTokenID returned error: %v", err)
	}
	if got.ID != want.ID || got.RefreshToken != want.RefreshToken || got.AuthCode != want.AuthCode {
		t.Fatalf("loaded session = %+v, want %+v", got, want)
	}
}

func TestFileGrantSessionStore_LoadCorrectsExistingFileMode(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "oauth.json")
	store, err := NewFileGrantSessionStore(path)
	if err != nil {
		t.Fatalf("NewFileGrantSessionStore returned error: %v", err)
	}
	if err := store.Save(t.Context(), testGrantSession("grant-1", "token-1", "refresh-1", "code-1", 100)); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatalf("Chmod returned error: %v", err)
	}

	if _, err := NewFileGrantSessionStore(path); err != nil {
		t.Fatalf("NewFileGrantSessionStore returned error: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat returned error: %v", err)
	}
	if got := info.Mode().Perm(); got != oauthFileMode {
		t.Fatalf("file mode = %v, want %v", got, os.FileMode(oauthFileMode))
	}
}

func TestFileOAuthStore_AuthnSessionPersistsAndLoadsByAuthCode(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "oauth.json")
	store, err := NewFileOAuthStore(path)
	if err != nil {
		t.Fatalf("NewFileOAuthStore returned error: %v", err)
	}

	want := testAuthnSession("authn-1", "callback-1", "code-1", 100)
	if err := store.AuthnSessionStore().Save(t.Context(), want); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	reloaded, err := NewFileOAuthStore(path)
	if err != nil {
		t.Fatalf("NewFileOAuthStore returned error: %v", err)
	}

	got, err := reloaded.AuthnSessionStore().SessionByAuthCode(t.Context(), "code-1")
	if err != nil {
		t.Fatalf("SessionByAuthCode returned error: %v", err)
	}
	if got.ID != want.ID || got.CallbackID != want.CallbackID || got.AuthCode != want.AuthCode {
		t.Fatalf("loaded session = %+v, want %+v", got, want)
	}
}

func TestFileOAuthStore_AuthnSessionDeletePersists(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "oauth.json")
	store, err := NewFileOAuthStore(path)
	if err != nil {
		t.Fatalf("NewFileOAuthStore returned error: %v", err)
	}
	authnStore := store.AuthnSessionStore()
	if err := authnStore.Save(t.Context(), testAuthnSession("authn-1", "callback-1", "code-1", 100)); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if err := authnStore.Delete(t.Context(), "authn-1"); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}

	reloaded, err := NewFileOAuthStore(path)
	if err != nil {
		t.Fatalf("NewFileOAuthStore returned error: %v", err)
	}
	_, err = reloaded.AuthnSessionStore().SessionByAuthCode(t.Context(), "code-1")
	if err == nil {
		t.Fatal("SessionByAuthCode returned nil error after delete")
	}
}

func TestFileGrantSessionStore_SessionByRefreshToken(t *testing.T) {
	t.Parallel()

	store, err := NewFileGrantSessionStore(filepath.Join(t.TempDir(), "oauth.json"))
	if err != nil {
		t.Fatalf("NewFileGrantSessionStore returned error: %v", err)
	}
	if err := store.Save(t.Context(), testGrantSession("grant-1", "token-1", "refresh-1", "code-1", 100)); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	got, err := store.SessionByRefreshToken(t.Context(), "refresh-1")
	if err != nil {
		t.Fatalf("SessionByRefreshToken returned error: %v", err)
	}
	if got.ID != "grant-1" {
		t.Fatalf("session ID = %q, want %q", got.ID, "grant-1")
	}
}

func TestFileGrantSessionStore_DeletePersists(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "oauth.json")
	store, err := NewFileGrantSessionStore(path)
	if err != nil {
		t.Fatalf("NewFileGrantSessionStore returned error: %v", err)
	}
	if err := store.Save(t.Context(), testGrantSession("grant-1", "token-1", "refresh-1", "code-1", 100)); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if err := store.Delete(t.Context(), "grant-1"); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}

	reloaded, err := NewFileGrantSessionStore(path)
	if err != nil {
		t.Fatalf("NewFileGrantSessionStore returned error: %v", err)
	}
	_, err = reloaded.SessionByTokenID(t.Context(), "token-1")
	if err == nil {
		t.Fatal("SessionByTokenID returned nil error after delete")
	}
}

func TestFileGrantSessionStore_DeleteByAuthCodePersists(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "oauth.json")
	store, err := NewFileGrantSessionStore(path)
	if err != nil {
		t.Fatalf("NewFileGrantSessionStore returned error: %v", err)
	}
	if err := store.Save(t.Context(), testGrantSession("grant-1", "token-1", "refresh-1", "code-1", 100)); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if err := store.DeleteByAuthCode(t.Context(), "code-1"); err != nil {
		t.Fatalf("DeleteByAuthCode returned error: %v", err)
	}

	reloaded, err := NewFileGrantSessionStore(path)
	if err != nil {
		t.Fatalf("NewFileGrantSessionStore returned error: %v", err)
	}
	_, err = reloaded.SessionByTokenID(t.Context(), "token-1")
	if err == nil {
		t.Fatal("SessionByTokenID returned nil error after delete by auth code")
	}
}

func TestFileGrantSessionStore_PrunesOldestSession(t *testing.T) {
	t.Parallel()

	store, err := NewFileGrantSessionStore(filepath.Join(t.TempDir(), "oauth.json"))
	if err != nil {
		t.Fatalf("NewFileGrantSessionStore returned error: %v", err)
	}

	for i := 0; i < maxOAuthSessionSet+1; i++ {
		session := testGrantSession(
			fmt.Sprintf("grant-%d", i),
			fmt.Sprintf("token-%d", i),
			fmt.Sprintf("refresh-%d", i),
			fmt.Sprintf("code-%d", i),
			i,
		)
		if err := store.Save(t.Context(), session); err != nil {
			t.Fatalf("Save returned error: %v", err)
		}
	}

	if _, err := store.SessionByTokenID(t.Context(), "token-0"); err == nil {
		t.Fatal("oldest session still exists after pruning")
	}
	if _, err := store.SessionByTokenID(t.Context(), fmt.Sprintf("token-%d", maxOAuthSessionSet)); err != nil {
		t.Fatalf("newest session missing after pruning: %v", err)
	}
}

func TestFileGrantSessionStore_InvalidJSONReturnsError(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "oauth.json")
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	if _, err := NewFileGrantSessionStore(path); err == nil {
		t.Fatal("NewFileGrantSessionStore returned nil error for invalid JSON")
	}
}

func TestFileGrantSessionStore_ReturnsDeepCopies(t *testing.T) {
	t.Parallel()

	store, err := NewFileGrantSessionStore(filepath.Join(t.TempDir(), "oauth.json"))
	if err != nil {
		t.Fatalf("NewFileGrantSessionStore returned error: %v", err)
	}
	if err := store.Save(t.Context(), testGrantSession("grant-1", "token-1", "refresh-1", "code-1", 100)); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	got, err := store.SessionByTokenID(t.Context(), "token-1")
	if err != nil {
		t.Fatalf("SessionByTokenID returned error: %v", err)
	}
	got.AdditionalTokenClaims["role"] = "mutated"

	gotAgain, err := store.SessionByTokenID(t.Context(), "token-1")
	if err != nil {
		t.Fatalf("SessionByTokenID returned error: %v", err)
	}
	if gotAgain.AdditionalTokenClaims["role"] != "owner" {
		t.Fatalf("stored claim was mutated: %v", gotAgain.AdditionalTokenClaims["role"])
	}
}

func TestFileGrantSessionStore_DeleteByMissingAuthCodeIsNoop(t *testing.T) {
	t.Parallel()

	store, err := NewFileGrantSessionStore(filepath.Join(t.TempDir(), "oauth.json"))
	if err != nil {
		t.Fatalf("NewFileGrantSessionStore returned error: %v", err)
	}

	if err := store.DeleteByAuthCode(t.Context(), "missing"); err != nil {
		t.Fatalf("DeleteByAuthCode returned error: %v", err)
	}
}

func TestFileGrantSessionStore_LookupReturnsNotFoundError(t *testing.T) {
	t.Parallel()

	store, err := NewFileGrantSessionStore(filepath.Join(t.TempDir(), "oauth.json"))
	if err != nil {
		t.Fatalf("NewFileGrantSessionStore returned error: %v", err)
	}

	_, err = store.SessionByRefreshToken(t.Context(), "missing")
	if err == nil {
		t.Fatal("SessionByRefreshToken returned nil error for missing session")
	}
	if errors.Is(err, os.ErrNotExist) {
		t.Fatalf("SessionByRefreshToken returned filesystem error, want entity-not-found style error: %v", err)
	}
}

// testGrantSession builds an unexpired grant session; createdAt is an offset
// from the current time so eviction-ordering tests keep working.
func testGrantSession(id, tokenID, refreshToken, authCode string, createdAt int) *goidc.GrantSession {
	createdAt += int(time.Now().Unix())
	return &goidc.GrantSession{
		ID:                          id,
		TokenID:                     tokenID,
		RefreshToken:                refreshToken,
		AuthCode:                    authCode,
		CreatedAtTimestamp:          createdAt,
		LastTokenExpiresAtTimestamp: createdAt + 100,
		ExpiresAtTimestamp:          createdAt + 200,
		GrantInfo: goidc.GrantInfo{
			Subject:       "owner",
			ClientID:      "test-client",
			ActiveScopes:  "openid offline_access",
			GrantedScopes: "openid offline_access",
			AdditionalTokenClaims: map[string]any{
				"role": "owner",
			},
		},
	}
}

// testAuthnSession builds an unexpired authn session; createdAt is an offset
// from the current time so eviction-ordering tests keep working.
func testAuthnSession(id, callbackID, authCode string, createdAt int) *goidc.AuthnSession {
	createdAt += int(time.Now().Unix())
	return &goidc.AuthnSession{
		ID:                 id,
		Subject:            "owner",
		ClientID:           "test-client",
		CallbackID:         callbackID,
		AuthCode:           authCode,
		GrantedScopes:      "openid offline_access",
		ExpiresAtTimestamp: createdAt + 100,
		CreatedAtTimestamp: createdAt,
		AuthorizationParameters: goidc.AuthorizationParameters{
			RedirectURI:         "https://chatgpt.com/connector_platform_oauth_redirect",
			CodeChallenge:       "challenge",
			CodeChallengeMethod: goidc.CodeChallengeMethodSHA256,
		},
		AdditionalTokenClaims: map[string]any{
			"role": "owner",
		},
	}
}
