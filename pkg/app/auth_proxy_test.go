package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func configureTestProxyAuth(t *testing.T, a *App) {
	t.Helper()

	a.Config.AuthProxyEnabled = true
	a.Config.AuthProxyTrustedProxies = "127.0.0.1/32"
	a.Config.AuthProxyHeader = "Remote-User"
	a.Config.AuthProxyNameHeader = "Remote-Name"
	a.Config.AuthProxyGroupsHeader = "Remote-Groups"
	a.Config.AuthProxyAutoCreate = true
	a.Config.AuthProxyDefaultActive = true

	require.NoError(t, a.configureAuthProxy())
}

func proxyLogin(t *testing.T, a *App, remoteAddr string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, a.Reverse("user-login"), nil)
	req.RemoteAddr = remoteAddr

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	rec := httptest.NewRecorder()
	a.echo.ServeHTTP(rec, req)

	return rec
}

func TestProxyLoginCreatesUser(t *testing.T) {
	a := configuredApp(t)
	configureTestProxyAuth(t, a)
	a.Config.AuthProxyAdminGroup = "admins"
	require.NoError(t, a.configureAuthProxy())

	rec := proxyLogin(t, a, "127.0.0.1:1234", map[string]string{
		"Remote-User":   "proxy-user",
		"Remote-Name":   "Proxy User",
		"Remote-Groups": "users,admins",
	})

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("dashboard"), rec.Header().Get("Location"))

	u, err := database.GetUser(a.db, "proxy-user")
	require.NoError(t, err)
	assert.Equal(t, database.AuthSourceProxy, u.AuthSource)
	assert.Equal(t, "Proxy User", u.Name)
	assert.True(t, u.Admin)
	assert.True(t, u.Active)
	assert.Empty(t, u.Password)
}

func TestProxyLoginWithoutHeaderShowsLoginPage(t *testing.T) {
	a := configuredApp(t)
	configureTestProxyAuth(t, a)

	rec := proxyLogin(t, a, "127.0.0.1:1234", nil)

	require.Equal(t, http.StatusOK, rec.Code)

	_, err := database.GetUser(a.db, "proxy-user")
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestProxyLoginRejectsUntrustedAddress(t *testing.T) {
	a := configuredApp(t)
	configureTestProxyAuth(t, a)

	rec := proxyLogin(t, a, "192.0.2.10:1234", map[string]string{"Remote-User": "proxy-user"})

	require.Equal(t, http.StatusOK, rec.Code)

	_, err := database.GetUser(a.db, "proxy-user")
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestProxyLoginRequiredGroup(t *testing.T) {
	a := configuredApp(t)
	configureTestProxyAuth(t, a)
	a.Config.AuthProxyRequiredGroup = "users"
	require.NoError(t, a.configureAuthProxy())

	rec := proxyLogin(t, a, "127.0.0.1:1234", map[string]string{
		"Remote-User":   "proxy-user",
		"Remote-Groups": "other",
	})

	require.Equal(t, http.StatusOK, rec.Code)

	_, err := database.GetUser(a.db, "proxy-user")
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestProxyLoginWithoutAutoCreate(t *testing.T) {
	a := configuredApp(t)
	configureTestProxyAuth(t, a)
	a.Config.AuthProxyAutoCreate = false
	require.NoError(t, a.configureAuthProxy())

	rec := proxyLogin(t, a, "127.0.0.1:1234", map[string]string{"Remote-User": "proxy-user"})

	require.Equal(t, http.StatusOK, rec.Code)

	_, err := database.GetUser(a.db, "proxy-user")
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestProxyLoginDoesNotTakeOverLocalUser(t *testing.T) {
	a := configuredApp(t)
	configureTestProxyAuth(t, a)

	local := createLocalUser(t, a, "jo")

	rec := proxyLogin(t, a, "127.0.0.1:1234", map[string]string{"Remote-User": "jo", "Remote-Name": "Proxy Jo"})

	require.Equal(t, http.StatusOK, rec.Code)

	stored, err := database.GetUser(a.db, "jo")
	require.NoError(t, err)
	assert.Equal(t, database.AuthSourceLocal, stored.AuthSource)
	assert.True(t, stored.ValidLogin(testLocalPassword))
	assert.NotEqual(t, "Proxy Jo", stored.Name)
	assert.NotEmpty(t, local.Password)
}

func TestConfigureAuthProxyRequiresTrustedProxies(t *testing.T) {
	a := configuredApp(t)
	a.Config.AuthProxyEnabled = true
	a.Config.AuthProxyTrustedProxies = ""

	require.Error(t, a.configureAuthProxy())
}

func TestConfigureAuthProxyInvalidCIDR(t *testing.T) {
	a := configuredApp(t)
	a.Config.AuthProxyEnabled = true
	a.Config.AuthProxyTrustedProxies = "not-a-network"

	require.Error(t, a.configureAuthProxy())
}

func logoutRequest(t *testing.T, a *App, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, a.Reverse("user-signout"), nil)

	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	rec := httptest.NewRecorder()
	a.echo.ServeHTTP(rec, req)

	return rec
}

func createExternalTestUser(t *testing.T, a *App, username, source string) *database.User {
	t.Helper()

	u := defaultUser(a.db)
	u.Username = username
	u.Name = username
	u.AuthSource = source
	u.Active = true

	require.NoError(t, u.Create(a.db))

	return u
}

func userTokenCookie(t *testing.T, a *App, u *database.User) *http.Cookie {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	require.NoError(t, a.createToken(u, a.echo.NewContext(req, rec)))

	cookies := responseCookies(rec)
	require.NotEmpty(t, cookies)

	return cookies[0]
}

func TestProxyLogoutRedirectsToProviderLogout(t *testing.T) {
	a := configuredApp(t)
	configureTestProxyAuth(t, a)
	a.Config.AuthProxyLogoutURL = "https://auth.example.com/logout"

	u := createExternalTestUser(t, a, "proxy-user", database.AuthSourceProxy)
	rec := logoutRequest(t, a, userTokenCookie(t, a, u))

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, "https://auth.example.com/logout", rec.Header().Get("Location"))
}

func TestProxyLogoutWithoutProviderLogoutReturnsToLogin(t *testing.T) {
	a := configuredApp(t)
	configureTestProxyAuth(t, a)

	u := createExternalTestUser(t, a, "proxy-user", database.AuthSourceProxy)
	rec := logoutRequest(t, a, userTokenCookie(t, a, u))

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("user-login"), rec.Header().Get("Location"))
}

func TestProxyLogoutForLocalUserReturnsToLogin(t *testing.T) {
	a := configuredApp(t)
	configureTestProxyAuth(t, a)
	a.Config.AuthProxyLogoutURL = "https://auth.example.com/logout"

	local := createLocalUser(t, a, "local-user")
	rec := logoutRequest(t, a, userTokenCookie(t, a, local))

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("user-login"), rec.Header().Get("Location"), "a local user must not be logged out of the proxy")
}

func TestConfigureAuthProxyInvalidLogoutURL(t *testing.T) {
	a := configuredApp(t)
	a.Config.AuthProxyEnabled = true
	a.Config.AuthProxyTrustedProxies = "127.0.0.1/32"
	a.Config.AuthProxyLogoutURL = "javascript:alert(1)"

	require.Error(t, a.configureAuthProxy())
}
