package auth

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
)

func TestNewOIDCValidation(t *testing.T) {
	ctx := context.Background()

	_, err := NewOIDC(ctx, OIDCConfig{ClientID: "client", RedirectURL: "https://app/callback"})
	require.Error(t, err)

	_, err = NewOIDC(ctx, OIDCConfig{Issuer: "https://issuer.example.com", RedirectURL: "https://app/callback"})
	require.Error(t, err)

	_, err = NewOIDC(ctx, OIDCConfig{Issuer: "https://issuer.example.com", ClientID: "client"})
	require.Error(t, err)
}

func testDiscoveryServer(t *testing.T) *httptest.Server {
	t.Helper()

	var server *httptest.Server

	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/.well-known/openid-configuration" {
			http.NotFound(w, r)

			return
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{
			"issuer": %q,
			"authorization_endpoint": %q,
			"token_endpoint": %q,
			"jwks_uri": %q,
			"id_token_signing_alg_values_supported": ["RS256"]
		}`, server.URL, server.URL+"/auth", server.URL+"/token", server.URL+"/keys")
	}))
	t.Cleanup(server.Close)

	return server
}

func TestOIDCLoginURL(t *testing.T) {
	server := testDiscoveryServer(t)

	o, err := NewOIDC(context.Background(), OIDCConfig{
		Issuer:       server.URL,
		ClientID:     "test-client",
		ClientSecret: "secret",
		RedirectURL:  "https://app.example.com/user/oauth/callback",
	})
	require.NoError(t, err)

	url, verifier := o.LoginURL("state-1", "nonce-1")
	assert.Contains(t, url, server.URL+"/auth")
	assert.Contains(t, url, "client_id=test-client")
	assert.Contains(t, url, "redirect_uri=https%3A%2F%2Fapp.example.com%2Fuser%2Foauth%2Fcallback")
	assert.Contains(t, url, "response_type=code")
	assert.Contains(t, url, "state=state-1")
	assert.Contains(t, url, "nonce=nonce-1")
	assert.Contains(t, url, "scope=openid+profile+email")
	assert.Contains(t, url, "code_challenge="+oauth2.S256ChallengeFromVerifier(verifier))
	assert.Contains(t, url, "code_challenge_method=S256")
	assert.NotEmpty(t, verifier)
}

func TestOIDCIdentity(t *testing.T) {
	o := &OIDC{cfg: normalizeOIDCConfig(OIDCConfig{})}

	identity, err := o.identity(map[string]any{
		"preferred_username": "jo",
		"name":               "Jo Vandeginste",
		"groups":             []any{"users", "workout-admins"},
	})
	require.NoError(t, err)
	assert.Equal(t, &Identity{Username: "jo", Name: "Jo Vandeginste"}, identity)
}

func TestOIDCIdentityFallsBackToEmail(t *testing.T) {
	o := &OIDC{cfg: normalizeOIDCConfig(OIDCConfig{})}

	identity, err := o.identity(map[string]any{"email": "jo@example.com"})
	require.NoError(t, err)
	assert.Equal(t, "jo@example.com", identity.Username)
	assert.Equal(t, "jo@example.com", identity.Name)
}

func TestOIDCIdentityFallsBackToSubject(t *testing.T) {
	o := &OIDC{cfg: normalizeOIDCConfig(OIDCConfig{})}

	identity, err := o.identity(map[string]any{"sub": "abc-123"})
	require.NoError(t, err)
	assert.Equal(t, "abc-123", identity.Username)
}

func TestOIDCIdentityWithoutUsername(t *testing.T) {
	o := &OIDC{cfg: normalizeOIDCConfig(OIDCConfig{})}

	_, err := o.identity(map[string]any{"name": "Nobody"})
	require.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestOIDCIdentityGroups(t *testing.T) {
	o := &OIDC{cfg: normalizeOIDCConfig(OIDCConfig{
		RequiredGroup: "users",
		AdminGroup:    "admins",
	})}

	identity, err := o.identity(map[string]any{
		"preferred_username": "jo",
		"groups":             "users,admins",
	})
	require.NoError(t, err)
	assert.True(t, identity.Admin)

	_, err = o.identity(map[string]any{
		"preferred_username": "jo",
		"groups":             []any{"admins"},
	})
	require.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestOIDCIdentityTruncatesName(t *testing.T) {
	o := &OIDC{cfg: normalizeOIDCConfig(OIDCConfig{})}

	long := strings.Repeat("a", 70)

	identity, err := o.identity(map[string]any{
		"preferred_username": "jo",
		"name":               long,
	})
	require.NoError(t, err)
	assert.Len(t, []rune(identity.Name), oidcNameMaximumLength)
}

func tokenServer(t *testing.T, body string) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)

	return server
}

func testOIDC(server *httptest.Server, verify tokenVerifier) *OIDC {
	return &OIDC{
		cfg: normalizeOIDCConfig(OIDCConfig{}),
		oauth: oauth2.Config{
			ClientID:     "client",
			ClientSecret: "secret",
			Endpoint:     oauth2.Endpoint{TokenURL: server.URL},
			RedirectURL:  "https://app.example.com/callback",
		},
		verify: verify,
	}
}

func TestOIDCExchange(t *testing.T) {
	server := tokenServer(t, `{"access_token":"access","token_type":"Bearer","id_token":"raw-token"}`)

	o := testOIDC(server, func(context.Context, string) (string, map[string]any, error) {
		return "nonce-1", map[string]any{"preferred_username": "jo", "name": "Jo"}, nil
	})

	identity, err := o.Exchange(context.Background(), "code-1", "nonce-1", "verifier-1")
	require.NoError(t, err)
	assert.Equal(t, &Identity{Username: "jo", Name: "Jo"}, identity)
}

func TestOIDCExchangeSendsPKCEVerifier(t *testing.T) {
	var gotVerifier string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()

		gotVerifier = r.PostForm.Get("code_verifier")

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"access_token":"access","token_type":"Bearer","id_token":"raw-token"}`)
	}))
	t.Cleanup(server.Close)

	o := testOIDC(server, func(context.Context, string) (string, map[string]any, error) {
		return "nonce-1", map[string]any{"preferred_username": "jo"}, nil
	})

	_, err := o.Exchange(context.Background(), "code-1", "nonce-1", "verifier-1")
	require.NoError(t, err)
	assert.Equal(t, "verifier-1", gotVerifier, "the PKCE verifier must be sent in the token request")
}

func TestOIDCExchangeNonceMismatch(t *testing.T) {
	server := tokenServer(t, `{"access_token":"access","token_type":"Bearer","id_token":"raw-token"}`)

	o := testOIDC(server, func(context.Context, string) (string, map[string]any, error) {
		return "other-nonce", map[string]any{"preferred_username": "jo"}, nil
	})

	_, err := o.Exchange(context.Background(), "code-1", "nonce-1", "verifier-1")
	require.Error(t, err)
}

func TestOIDCExchangeWithoutIDToken(t *testing.T) {
	server := tokenServer(t, `{"access_token":"access","token_type":"Bearer"}`)

	o := testOIDC(server, func(context.Context, string) (string, map[string]any, error) {
		return "nonce-1", map[string]any{"preferred_username": "jo"}, nil
	})

	_, err := o.Exchange(context.Background(), "code-1", "nonce-1", "verifier-1")
	require.Error(t, err)
}
