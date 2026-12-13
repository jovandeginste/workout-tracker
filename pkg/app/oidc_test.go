package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/jovandeginste/workout-tracker/v2/pkg/auth"
	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type fakeOIDC struct {
	loginURL string
	identity *auth.Identity
	verifier string
	err      error
	calls    int
}

func (f *fakeOIDC) LoginURL(_ context.Context, state, nonce string) (string, string, error) {
	return f.loginURL + "?state=" + url.QueryEscape(state) + "&nonce=" + url.QueryEscape(nonce), "verifier-1", nil
}

func (f *fakeOIDC) Exchange(_ context.Context, _, _, verifier string) (*auth.Identity, error) {
	f.calls++
	f.verifier = verifier

	return f.identity, f.err
}

// responseCookies returns the cookies of a recorder. It reads the raw headers
// because the recorder's Result may have been snapshotted before the session
// middleware wrote its cookie.
func responseCookies(rec *httptest.ResponseRecorder) []*http.Cookie {
	var cookies []*http.Cookie

	for _, raw := range rec.Header().Values("Set-Cookie") {
		cookie, err := http.ParseSetCookie(raw)
		if err == nil {
			cookies = append(cookies, cookie)
		}
	}

	return cookies
}

// startOIDCLogin performs the first leg and returns the state and the session
// cookies needed for the callback request.
func startOIDCLogin(t *testing.T, a *App) (string, []*http.Cookie) {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, a.Reverse("user-oauth-login"), nil)
	rec := httptest.NewRecorder()
	a.echo.ServeHTTP(rec, req)

	require.Equal(t, http.StatusFound, rec.Code)

	location, err := url.Parse(rec.Header().Get("Location"))
	require.NoError(t, err)
	require.NotEmpty(t, location.Query().Get("state"))

	cookies := responseCookies(rec)
	require.NotEmpty(t, cookies)

	return location.Query().Get("state"), cookies
}

func oidcCallback(t *testing.T, a *App, state string, cookies []*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	query := url.Values{"code": {"code-1"}, "state": {state}}
	req := httptest.NewRequest(http.MethodGet, a.Reverse("user-oauth-callback")+"?"+query.Encode(), nil)

	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	rec := httptest.NewRecorder()
	a.echo.ServeHTTP(rec, req)

	return rec
}

func TestOAuthLoginRedirectsToProvider(t *testing.T) {
	a := configuredApp(t)
	a.oidcAuth = &fakeOIDC{loginURL: "https://idp.example.com/authorize"}

	state, cookies := startOIDCLogin(t, a)
	require.NotEmpty(t, state)
	require.NotEmpty(t, cookies)
}

func TestOAuthCallbackCreatesUser(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCAutoCreate = true
	a.Config.OIDCDefaultActive = true
	a.Config.OIDCAdminGroup = "admins"

	fake := &fakeOIDC{identity: &auth.Identity{Username: "oidc-user", Name: "OIDC User", Admin: true}}
	a.oidcAuth = fake

	state, cookies := startOIDCLogin(t, a)
	rec := oidcCallback(t, a, state, cookies)

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("dashboard"), rec.Header().Get("Location"))
	assert.Equal(t, 1, fake.calls)
	assert.Equal(t, "verifier-1", fake.verifier, "the PKCE verifier from the login must reach the exchange")
	require.NotEmpty(t, responseCookies(rec))

	u, err := database.GetUser(a.db, "oidc-user")
	require.NoError(t, err)
	assert.Equal(t, database.AuthSourceOIDC, u.AuthSource)
	assert.Equal(t, "OIDC User", u.Name)
	assert.True(t, u.Admin)
	assert.True(t, u.Active)
	assert.Empty(t, u.Password)
}

func TestOAuthCallbackRejectsInvalidState(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCAutoCreate = true
	a.oidcAuth = &fakeOIDC{identity: &auth.Identity{Username: "oidc-user", Name: "OIDC User"}}

	_, cookies := startOIDCLogin(t, a)
	rec := oidcCallback(t, a, "wrong-state", cookies)

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("user-login"), rec.Header().Get("Location"))

	_, err := database.GetUser(a.db, "oidc-user")
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestOAuthCallbackWithoutAutoCreate(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCAutoCreate = false
	a.oidcAuth = &fakeOIDC{identity: &auth.Identity{Username: "oidc-user", Name: "OIDC User"}}

	state, cookies := startOIDCLogin(t, a)
	rec := oidcCallback(t, a, state, cookies)

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("user-login"), rec.Header().Get("Location"))

	_, err := database.GetUser(a.db, "oidc-user")
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestOAuthCallbackDoesNotTakeOverLocalUser(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCAutoCreate = true
	local := createLocalUser(t, a, "jo")
	a.oidcAuth = &fakeOIDC{identity: &auth.Identity{Username: "jo", Name: "Jo from OIDC"}}

	state, cookies := startOIDCLogin(t, a)
	rec := oidcCallback(t, a, state, cookies)

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("user-login"), rec.Header().Get("Location"))

	stored, err := database.GetUser(a.db, "jo")
	require.NoError(t, err)
	assert.Equal(t, database.AuthSourceLocal, stored.AuthSource)
	assert.True(t, stored.ValidLogin(testLocalPassword))
	assert.NotEqual(t, "Jo from OIDC", stored.Name)
	assert.NotEmpty(t, local.Password)
}

func TestOAuthCallbackProviderError(t *testing.T) {
	a := configuredApp(t)
	a.oidcAuth = &fakeOIDC{identity: &auth.Identity{Username: "oidc-user", Name: "OIDC User"}}

	state, cookies := startOIDCLogin(t, a)
	query := url.Values{"error": {"access_denied"}, "state": {state}}
	req := httptest.NewRequest(http.MethodGet, a.Reverse("user-oauth-callback")+"?"+query.Encode(), nil)

	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	rec := httptest.NewRecorder()
	a.echo.ServeHTTP(rec, req)

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("user-login"), rec.Header().Get("Location"))
}

func TestOAuthCallbackExchangeFailure(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCAutoCreate = true
	a.oidcAuth = &fakeOIDC{err: errors.New("token exchange failed")}

	state, cookies := startOIDCLogin(t, a)
	rec := oidcCallback(t, a, state, cookies)

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("user-login"), rec.Header().Get("Location"))
}

func TestLoginPageShowsOIDCButton(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCEnabled = true
	a.Config.OIDCName = "Authelia"

	req := httptest.NewRequest(http.MethodGet, a.Reverse("user-login"), nil)
	rec := httptest.NewRecorder()
	a.echo.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	body := rec.Body.String()
	assert.Contains(t, body, "Authelia")
	assert.Contains(t, body, a.Reverse("user-oauth-login"))
}

func TestLoginPageShowsCustomOIDCButton(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCEnabled = true
	a.Config.OIDCName = "Authelia"
	a.Config.OIDCButtonText = "Continue with SSO"
	a.Config.OIDCButtonImage = "https://idp.example.com/logo.svg"

	req := httptest.NewRequest(http.MethodGet, a.Reverse("user-login"), nil)
	rec := httptest.NewRecorder()
	a.echo.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	body := rec.Body.String()
	assert.Contains(t, body, "Continue with SSO")
	assert.Contains(t, body, "https://idp.example.com/logo.svg")
	assert.NotContains(t, body, "Log in with Authelia", "the override replaces the default text")
}

func TestConfigureOIDCRejectsInvalidButtonImage(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCEnabled = true
	a.Config.OIDCIssuer = "https://issuer.example.com"
	a.Config.OIDCClientID = "client"
	a.Config.OIDCRedirectURL = "https://app.example.com/user/oauth/callback"

	for _, image := range []string{"javascript:alert(1)", "//evil.example.com/logo.svg", "logo.svg"} {
		a.Config.OIDCButtonImage = image

		require.Error(t, a.configureOIDC(), image)
	}
}

func TestConfigureOIDCAcceptsValidButtonImage(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCEnabled = true
	a.Config.OIDCIssuer = "https://issuer.example.com"
	a.Config.OIDCClientID = "client"
	a.Config.OIDCRedirectURL = "https://app.example.com/user/oauth/callback"

	for _, image := range []string{"/assets/logo.svg", "https://idp.example.com/logo.svg"} {
		a.Config.OIDCButtonImage = image

		require.NoError(t, a.configureOIDC(), image)
	}
}

func TestLoginPageAutoRedirectsToOIDC(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCAutoRedirect = true
	a.oidcAuth = &fakeOIDC{loginURL: "https://idp.example.com/authorize"}

	req := httptest.NewRequest(http.MethodGet, a.Reverse("user-login"), nil)
	rec := httptest.NewRecorder()
	a.echo.ServeHTTP(rec, req)

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("user-oauth-login"), rec.Header().Get("Location"))
}

func TestLoginPageAutoRedirectKeepsManualLogin(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCEnabled = true
	a.Config.OIDCAutoRedirect = true
	a.oidcAuth = &fakeOIDC{loginURL: "https://idp.example.com/authorize"}

	req := httptest.NewRequest(http.MethodGet, a.Reverse("user-login")+"?manual=1", nil)
	rec := httptest.NewRecorder()
	a.echo.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), a.Reverse("user-oauth-login"))
}

func TestLoginPageAutoRedirectNeedsProvider(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCAutoRedirect = true

	req := httptest.NewRequest(http.MethodGet, a.Reverse("user-login"), nil)
	rec := httptest.NewRecorder()
	a.echo.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code, "without a configured provider the form must stay")
}

func TestOAuthLoginFailureSuppressesAutoRedirect(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCAutoRedirect = true

	req := httptest.NewRequest(http.MethodGet, a.Reverse("user-oauth-login"), nil)
	rec := httptest.NewRecorder()
	a.echo.ServeHTTP(rec, req)

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("user-login")+"?manual=1", rec.Header().Get("Location"),
		"a failing provider must not bounce the visitor back to itself")
}

func TestConfigureOIDCRequiresIssuer(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCEnabled = true
	a.Config.OIDCRedirectURL = "https://app.example.com/user/oauth/callback"

	require.Error(t, a.configureOIDC())
}

func TestOIDCLogoutRedirectsToProviderLogout(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCEnabled = true
	a.Config.OIDCLogoutURL = "https://keycloak.example.com/realms/home/protocol/openid-connect/logout"

	u := createExternalTestUser(t, a, "oidc-user", database.AuthSourceOIDC)
	rec := logoutRequest(t, a, userTokenCookie(t, a, u))

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Config.OIDCLogoutURL, rec.Header().Get("Location"))
}

func TestConfigureOIDCRejectsInvalidLogoutURL(t *testing.T) {
	a := configuredApp(t)
	a.Config.OIDCEnabled = true
	a.Config.OIDCIssuer = "https://issuer.example.com"
	a.Config.OIDCClientID = "client"
	a.Config.OIDCRedirectURL = "https://app.example.com/user/oauth/callback"
	a.Config.OIDCLogoutURL = "javascript:alert(1)"

	require.Error(t, a.configureOIDC())
}
