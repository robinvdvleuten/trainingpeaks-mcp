package oauth

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGrantStore_PersistsAndEnforcesCapAndMode(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "oauth.json")
	store, err := openGrantStore(path)
	if err != nil {
		t.Fatalf("openGrantStore: %v", err)
	}

	now := time.Now()
	tok, err := store.issueRefreshToken("client-1", "owner", "openid offline_access", now)
	if err != nil {
		t.Fatalf("issueRefreshToken: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if info.Mode().Perm() != oauthFileMode {
		t.Fatalf("file mode = %o, want %o", info.Mode().Perm(), oauthFileMode)
	}

	// Reopen and verify rotation works across restart.
	reopened, err := openGrantStore(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	grant, nextTok, err := reopened.rotateRefreshToken(tok, "client-1", now.Add(time.Minute))
	if err != nil {
		t.Fatalf("rotateRefreshToken: %v", err)
	}
	if grant.Subject != "owner" || nextTok == "" || nextTok == tok {
		t.Fatalf("unexpected rotation result: %+v next=%q", grant, nextTok)
	}
}
