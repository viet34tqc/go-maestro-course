package stack

import (
	"context"
	"golang.org/x/oauth2"
	"net/url"
	"testing"
)

func TestOIDCInputsRejectBeforeNetwork(t *testing.T) {
	for _, in := range []OIDCInputs{{Issuer: "http://issuer.test", RedirectURL: "https://api.test/callback", ClientID: "course"}, {Issuer: "https://issuer.test", RedirectURL: "https://api.test/callback"}} {
		if _, err := NewOIDCBoundary(context.Background(), in); err == nil {
			t.Fatal("unsafe configuration accepted")
		}
	}
	b := &OIDCBoundary{}
	if token, id, err := b.ExchangeVerified(context.Background(), "code", "verifier", ""); err == nil || token != nil || id != nil {
		t.Fatal("invalid callback accepted")
	}
}
func TestOIDCAuthorizationParameters(t *testing.T) {
	b := &OIDCBoundary{Config: oauth2.Config{ClientID: "course", RedirectURL: "https://api.test/callback", Endpoint: oauth2.Endpoint{AuthURL: "https://issuer.test/auth"}, Scopes: []string{"openid"}}}
	pkce := oauth2.GenerateVerifier()
	raw, err := b.LoginURL("random-state", "random-nonce", pkce)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("response_type") != "code" || q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") != oauth2.S256ChallengeFromVerifier(pkce) || q.Get("nonce") != "random-nonce" || q.Get("state") != "random-state" {
		t.Fatal(q)
	}
	if _, err = b.LoginURL("", "nonce", pkce); err == nil {
		t.Fatal("missing state")
	}
}
