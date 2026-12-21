package session

import (
	"encoding/json"
	"os"

	"github.com/robinvdvleuten/trainingpeaks-mcp/internal/atomicfile"
	"golang.org/x/oauth2"
)

// tokenFile stores a token in a JSON file readable only by its owner.
type tokenFile string

func (f tokenFile) Load() (*oauth2.Token, error) {
	data, err := os.ReadFile(string(f))
	if err != nil {
		return nil, err
	}

	var token oauth2.Token
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, err
	}

	return &token, nil
}

func (f tokenFile) Save(token *oauth2.Token) error {
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(string(f), data, 0600)
}
