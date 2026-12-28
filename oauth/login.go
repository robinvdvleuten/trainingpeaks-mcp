package oauth

import (
	"crypto/sha256"
	"crypto/subtle"
	"html/template"
	"net/http"
	"sync"
	"time"
)

// failedLoginDelay slows password guessing: wrong attempts are handled one at
// a time and each holds the lock this long.
var failedLoginDelay = 2 * time.Second

var loginPage = template.Must(template.New("login").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Authorize TrainingPeaks MCP</title>
</head>
<body style="font-family: system-ui, sans-serif; max-width: 26rem; margin: 4rem auto; padding: 0 1rem; line-height: 1.5">
<h1 style="font-size: 1.25rem">Authorize access to TrainingPeaks MCP</h1>
<p>An MCP client (<code>{{.ClientID}}</code>) wants to access this server's TrainingPeaks data. Enter the server's OAuth approval password to approve it.</p>
{{if .Error}}<p role="alert" style="color: #b00020">{{.Error}}</p>{{end}}
<form method="post" action="{{.Action}}">
<input type="hidden" name="request_id" value="{{.RequestID}}">
<label for="password">Approval password</label><br>
<input id="password" name="password" type="password" autocomplete="current-password" required autofocus style="width: 100%; padding: .5rem; margin: .25rem 0 1rem; box-sizing: border-box">
<button type="submit" style="padding: .5rem 1rem">Approve</button>
</form>
</body>
</html>
`))

type passwordChecker struct {
	want [sha256.Size]byte
	mu   sync.Mutex
}

func newPasswordChecker(password string) *passwordChecker {
	return &passwordChecker{want: sha256.Sum256([]byte(password))}
}

func (c *passwordChecker) verify(candidate string) bool {
	sum := sha256.Sum256([]byte(candidate))
	// Hashing first keeps the comparison constant-time regardless of length.
	if subtle.ConstantTimeCompare(sum[:], c.want[:]) == 1 {
		return true
	}
	c.mu.Lock()
	time.Sleep(failedLoginDelay)
	c.mu.Unlock()
	return false
}

func renderLoginPage(w http.ResponseWriter, action, requestID, clientID, errMsg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'")
	if errMsg != "" {
		w.WriteHeader(http.StatusUnauthorized)
	}
	_ = loginPage.Execute(w, struct {
		Action    string
		RequestID string
		ClientID  string
		Error     string
	}{
		Action:    action,
		RequestID: requestID,
		ClientID:  clientID,
		Error:     errMsg,
	})
}
