package stack

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/url"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// OIDCInputs are server configuration, never arbitrary callback query parameters.
type OIDCInputs struct{ Issuer, ClientID, ClientSecret, RedirectURL string }

type OIDCBoundary struct {
	Config   oauth2.Config
	Verifier *oidc.IDTokenVerifier
}

// NewOIDCBoundary performs provider discovery using the official library.
// This constructor contacts the configured issuer; tests do not run live discovery.
func NewOIDCBoundary(ctx context.Context, in OIDCInputs) (*OIDCBoundary, error) {
	for _, raw := range []string{in.Issuer, in.RedirectURL} {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Fragment != "" {
			return nil, errors.New("HTTPS issuer and registered callback required")
		}
	}
	if in.ClientID == "" {
		return nil, errors.New("client ID required")
	}
	provider, err := oidc.NewProvider(ctx, in.Issuer)
	if err != nil {
		return nil, errors.New("provider discovery failed")
	}
	return &OIDCBoundary{
		Config:   oauth2.Config{ClientID: in.ClientID, ClientSecret: in.ClientSecret, RedirectURL: in.RedirectURL, Endpoint: provider.Endpoint(), Scopes: []string{oidc.ScopeOpenID, "profile"}},
		Verifier: provider.Verifier(&oidc.Config{ClientID: in.ClientID}),
	}, nil
}

// LoginURL requires cryptographically random state/nonce and oauth2.GenerateVerifier().
// Caller persists a TTL-bounded, one-use record bound to this browser before redirect.
func (b *OIDCBoundary) LoginURL(state, nonce, pkceVerifier string) (string, error) {
	if state == "" || nonce == "" || len(pkceVerifier) < 43 || len(pkceVerifier) > 128 {
		return "", errors.New("valid login attempt required")
	}
	return b.Config.AuthCodeURL(state, oauth2.S256ChallengeOption(pkceVerifier), oidc.Nonce(nonce)), nil
}

// ExchangeVerified runs only after atomic, browser-bound state consumption.
// It never establishes a session or returns tokens until ID-token verification succeeds.
func (b *OIDCBoundary) ExchangeVerified(ctx context.Context, code, pkceVerifier, expectedNonce string) (*oauth2.Token, *oidc.IDToken, error) {
	if b.Verifier == nil || code == "" || pkceVerifier == "" || expectedNonce == "" {
		return nil, nil, errors.New("verified callback inputs required")
	}
	tokens, err := b.Config.Exchange(ctx, code, oauth2.VerifierOption(pkceVerifier))
	if err != nil {
		return nil, nil, errors.New("token exchange failed")
	}
	rawIDToken, ok := tokens.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return nil, nil, errors.New("ID token required")
	}
	idToken, err := b.Verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, nil, errors.New("ID token verification failed")
	}
	if subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(expectedNonce)) != 1 {
		return nil, nil, errors.New("ID token nonce mismatch")
	}
	return tokens, idToken, nil
}
