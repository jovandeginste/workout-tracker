package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestOIDCExchangeVerifiesSignedToken runs the real verification pipeline
// against a provider serving discovery, keys and a signed ID token.
func TestOIDCExchangeVerifiesSignedToken(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	const keyID = "test-key-1"

	var server *httptest.Server

	publicKey := jose.JSONWebKey{Key: privateKey.Public(), KeyID: keyID, Algorithm: string(jose.RS256), Use: "sig"}

	var rawIDToken string

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{
			"issuer": %q,
			"authorization_endpoint": %q,
			"token_endpoint": %q,
			"jwks_uri": %q,
			"id_token_signing_alg_values_supported": ["RS256"]
		}`, server.URL, server.URL+"/auth", server.URL+"/token", server.URL+"/keys")
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		keys, err := json.Marshal(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{publicKey}})
		if err != nil {
			t.Error(err)

			return
		}

		fmt.Fprint(w, string(keys))
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"access_token":"a","token_type":"Bearer","id_token":%q}`, rawIDToken)
	})

	server = httptest.NewServer(mux)
	t.Cleanup(server.Close)

	claims := map[string]any{
		"iss":                server.URL,
		"sub":                "abc",
		"aud":                "client",
		"exp":                time.Now().Add(5 * time.Minute).Unix(),
		"iat":                time.Now().Unix(),
		"nonce":              "nonce-1",
		"preferred_username": "jo",
		"name":               "Jo",
		"groups":             []string{"admins"},
	}

	payload, err := json.Marshal(claims)
	require.NoError(t, err)

	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: privateKey},
		(&jose.SignerOptions{}).WithType("JWT").WithHeader(jose.HeaderKey("kid"), keyID))
	require.NoError(t, err)

	signed, err := signer.Sign(payload)
	require.NoError(t, err)

	rawIDToken, err = signed.CompactSerialize()
	require.NoError(t, err)

	provider, err := NewOIDCLazy(OIDCConfig{
		Issuer:       server.URL,
		ClientID:     "client",
		ClientSecret: "secret",
		RedirectURL:  "https://app.example.com/callback",
	})
	require.NoError(t, err)

	identity, err := provider.Exchange(context.Background(), "code", "nonce-1", "verifier-1")
	require.NoError(t, err)
	assert.Equal(t, &Identity{Username: "jo", Name: "Jo"}, identity)

	_, err = provider.Exchange(context.Background(), "code", "wrong-nonce", "verifier-1")
	require.Error(t, err, "the nonce must match")
}
