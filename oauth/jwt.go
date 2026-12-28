package oauth

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

const jwtClockSkew = 30 * time.Second

type accessTokenClaims struct {
	jwt.Claims
	Scope    string `json:"scope,omitempty"`
	ClientID string `json:"client_id,omitempty"`
}

func (c *accessTokenClaims) scopes() []string {
	return strings.Fields(c.Scope)
}

func rsaPublicJWKS(pub *rsa.PublicKey, kid string) jose.JSONWebKeySet {
	return jose.JSONWebKeySet{
		Keys: []jose.JSONWebKey{{
			Key:       pub,
			KeyID:     kid,
			Algorithm: string(jose.RS256),
			Use:       "sig",
		}},
	}
}

func signAccessToken(key *rsa.PrivateKey, kid, issuer, subject, clientID, scope, jti string, now time.Time) (string, error) {
	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.RS256, Key: key},
		(&jose.SignerOptions{}).WithType("JWT").WithHeader(jose.HeaderKey("kid"), kid),
	)
	if err != nil {
		return "", fmt.Errorf("create JWT signer: %w", err)
	}

	claims := accessTokenClaims{
		Claims: jwt.Claims{
			Issuer:    issuer,
			Subject:   subject,
			Audience:  jwt.Audience{issuer},
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Expiry:    jwt.NewNumericDate(now.Add(accessTokenTTL)),
			ID:        jti,
		},
		Scope:    scope,
		ClientID: clientID,
	}

	return jwt.Signed(signer).Claims(claims).Serialize()
}

func verifyAccessToken(raw string, pub *rsa.PublicKey, kid, issuer string, now time.Time) (*accessTokenClaims, error) {
	parsed, err := jwt.ParseSigned(raw, []jose.SignatureAlgorithm{jose.RS256})
	if err != nil {
		return nil, fmt.Errorf("parse JWT: %w", err)
	}
	if len(parsed.Headers) == 0 {
		return nil, errors.New("JWT missing header")
	}
	if hdrKid := parsed.Headers[0].KeyID; hdrKid != "" && hdrKid != kid {
		return nil, fmt.Errorf("unknown key id %q", hdrKid)
	}

	var claims accessTokenClaims
	if err := parsed.Claims(pub, &claims); err != nil {
		return nil, fmt.Errorf("verify JWT signature: %w", err)
	}
	if claims.Expiry == nil {
		return nil, errors.New("token missing exp claim")
	}
	if err := claims.ValidateWithLeeway(jwt.Expected{
		Issuer:      issuer,
		AnyAudience: jwt.Audience{issuer},
		Time:        now,
	}, jwtClockSkew); err != nil {
		return nil, err
	}
	return &claims, nil
}
