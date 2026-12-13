package auth

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testOIDCLazyConfig(serverURL string) OIDCConfig {
	return OIDCConfig{
		Issuer:       serverURL,
		ClientID:     "test-client",
		ClientSecret: "secret",
		RedirectURL:  "https://app.example.com/user/oauth/callback",
	}
}

func TestOIDCLazyValidation(t *testing.T) {
	_, err := NewOIDCLazy(OIDCConfig{})
	require.Error(t, err)

	_, err = NewOIDCLazy(OIDCConfig{Issuer: "https://issuer.example.com", ClientID: "client"})
	require.Error(t, err)
}

func TestOIDCLazyDiscoversOnFirstUse(t *testing.T) {
	server := testDiscoveryServer(t)

	o, err := NewOIDCLazy(testOIDCLazyConfig(server.URL))
	require.NoError(t, err)

	url, _, err := o.LoginURL(context.Background(), "state-1", "nonce-1")
	require.NoError(t, err)
	assert.Contains(t, url, server.URL+"/auth")
	assert.Contains(t, url, "client_id=test-client")
	assert.Contains(t, url, "state=state-1")
	assert.Contains(t, url, "nonce=nonce-1")
}

func TestOIDCLazyRetriesAfterDiscoveryFailure(t *testing.T) {
	var fail atomic.Bool

	fail.Store(true)

	var server *httptest.Server

	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			w.WriteHeader(http.StatusInternalServerError)

			return
		}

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

	o, err := NewOIDCLazy(testOIDCLazyConfig(server.URL))
	require.NoError(t, err)
	o.retryInterval = 0

	_, _, err = o.LoginURL(context.Background(), "state-1", "nonce-1")
	require.Error(t, err, "construction succeeds, discovery failure surfaces on first use")

	fail.Store(false)

	url, _, err := o.LoginURL(context.Background(), "state-1", "nonce-1")
	require.NoError(t, err, "a later attempt retries discovery")
	assert.Contains(t, url, server.URL+"/auth")
}

func TestOIDCLazyCachesDiscoveryFailure(t *testing.T) {
	var hits int

	var mu sync.Mutex

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()

		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	o, err := NewOIDCLazy(testOIDCLazyConfig(server.URL))
	require.NoError(t, err)
	o.retryInterval = time.Hour

	_, _, err = o.LoginURL(context.Background(), "state-1", "nonce-1")
	require.Error(t, err)

	_, _, err = o.LoginURL(context.Background(), "state-1", "nonce-1")
	require.Error(t, err)

	mu.Lock()
	defer mu.Unlock()

	assert.Equal(t, 1, hits, "a recent failure is returned without another discovery attempt")
}
