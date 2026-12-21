package oauth

import (
	"crypto/sha256"
	"crypto/subtle"
	"html/template"
	"net/http"
	"sync"
	"time"

	"github.com/luikyv/go-oidc/pkg/goidc"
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
<h1 style="font-size: 1.25rem">Authorize access to TrainingPeaks</h1>
<p>An MCP client wants to use this server's TrainingPeaks account. Enter that account's TrainingPeaks password to approve it.</p>
{{if .Error}}<p role="alert" style="color: #b00020">{{.Error}}</p>{{end}}
<form method="post" action="{{.Action}}">
<label for="password">TrainingPeaks password</label><br>
<input id="password" name="password" type="password" autocomplete="current-password" required autofocus style="width: 100%; padding: .5rem; margin: .25rem 0 1rem; box-sizing: border-box">
<button type="submit" style="padding: .5rem 1rem">Approve</button>
</form>
</body>
</html>
`))

// ownerLogin approves a client only after the user enters password, so
// knowing the client ID is not enough to reach the TrainingPeaks account.
func ownerLogin(issuer, password string) goidc.AuthnFunc {
	want := sha256.Sum256([]byte(password))
	var mu sync.Mutex

	return func(w http.ResponseWriter, r *http.Request, as *goidc.AuthnSession) (goidc.Status, error) {
		got := r.PostFormValue("password")
		if got != "" {
			sum := sha256.Sum256([]byte(got))
			// Hashing first keeps the comparison constant-time regardless of length.
			if subtle.ConstantTimeCompare(sum[:], want[:]) == 1 {
				as.Subject = "owner"
				as.GrantScopes(as.Scopes)
				return goidc.StatusSuccess, nil
			}
			mu.Lock()
			time.Sleep(failedLoginDelay)
			mu.Unlock()
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'")
		data := struct{ Action, Error string }{Action: issuer + authorizeEndpoint + "/" + as.CallbackID}
		if got != "" {
			data.Error = "Wrong password."
		}
		if err := loginPage.Execute(w, data); err != nil {
			return goidc.StatusFailure, err
		}
		return goidc.StatusInProgress, nil
	}
}
