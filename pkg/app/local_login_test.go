package app

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/jovandeginste/workout-tracker/v2/pkg/auth"
	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func registerRequest(t *testing.T, a *App, username, name, password string) *httptest.ResponseRecorder {
	t.Helper()

	form := url.Values{"username": {username}, "name": {name}, "password": {password}}
	req := httptest.NewRequest(http.MethodPost, a.Reverse("user-register"), strings.NewReader(form.Encode()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationForm)
	rec := httptest.NewRecorder()

	a.echo.ServeHTTP(rec, req)

	return rec
}

func loginPage(t *testing.T, a *App) string {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, a.Reverse("user-login"), nil)
	rec := httptest.NewRecorder()
	a.echo.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	return rec.Body.String()
}

func TestLocalLoginDisabledRefusesPasswordSignIn(t *testing.T) {
	a := configuredApp(t)
	createLocalUser(t, a, "jo")
	a.Config.LocalLoginDisabled = true

	rec := loginRequest(t, a, "jo", testLocalPassword)

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("user-login"), rec.Header().Get("Location"))

	for _, cookie := range responseCookies(rec) {
		assert.NotEqual(t, "token", cookie.Name, "a refused sign-in must not start a session")
	}
}

func TestLocalLoginDisabledKeepsDirectorySignIn(t *testing.T) {
	a := configuredApp(t)
	a.Config.LocalLoginDisabled = true
	a.Config.LDAPAutoCreate = true
	a.Config.LDAPDefaultActive = true
	a.ldapAuth = &fakeLDAP{identity: &auth.Identity{Username: "ldap-user", Name: "LDAP User"}}

	rec := loginRequest(t, a, "ldap-user", "secret")

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("dashboard"), rec.Header().Get("Location"))
}

func TestLocalLoginDisabledRefusesRegistration(t *testing.T) {
	a := configuredApp(t)
	a.Config.LocalLoginDisabled = true

	rec := registerRequest(t, a, "new-user", "New User", "secret-password")

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("user-login"), rec.Header().Get("Location"))

	_, err := database.GetUser(a.db, "new-user")
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestLoginPageHidesLocalFormsWhenDisabled(t *testing.T) {
	a := configuredApp(t)
	a.Config.LocalLoginDisabled = true

	body := loginPage(t, a)

	assert.NotContains(t, body, `id="signin"`)
	assert.NotContains(t, body, `id="register"`)
	assert.Contains(t, body, "cannot sign in with a password")
}

func TestLoginPageKeepsSignInForDirectoryWhenLocalDisabled(t *testing.T) {
	a := configuredApp(t)
	a.Config.LocalLoginDisabled = true
	a.Config.LDAPEnabled = true
	a.ldapAuth = &fakeLDAP{}

	body := loginPage(t, a)

	assert.Contains(t, body, `id="signin"`, "directory accounts still need the password form")
	assert.NotContains(t, body, `id="register"`)
	assert.Contains(t, body, "cannot sign in with a password")
}

func TestAdminUserEditWarnsWhenLocalLoginDisabled(t *testing.T) {
	a := configuredApp(t)
	a.Config.LocalLoginDisabled = true
	u := createLocalUser(t, a, "jo")

	rec := adminGetRequest(t, a, a.Reverse("admin-user-edit", strconv.FormatUint(u.ID, 10)))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "Local sign-in is disabled")
}

func TestAdminUserEditHasNoWarningWhenLocalLoginEnabled(t *testing.T) {
	a := configuredApp(t)
	u := createLocalUser(t, a, "jo")

	rec := adminGetRequest(t, a, a.Reverse("admin-user-edit", strconv.FormatUint(u.ID, 10)))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.NotContains(t, rec.Body.String(), "Local sign-in is disabled")
}

func TestAdminUserEditHasNoLocalWarningForExternalUser(t *testing.T) {
	a := configuredApp(t)
	a.Config.LocalLoginDisabled = true

	u := createExternalTestUser(t, a, "oidc-user", database.AuthSourceOIDC)

	rec := adminGetRequest(t, a, a.Reverse("admin-user-edit", strconv.FormatUint(u.ID, 10)))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.NotContains(t, rec.Body.String(), "Local sign-in is disabled")
}

func TestLocalLoginEnabledByDefault(t *testing.T) {
	a := configuredApp(t)
	createLocalUser(t, a, "jo")

	rec := loginRequest(t, a, "jo", testLocalPassword)

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("dashboard"), rec.Header().Get("Location"))
	assert.NotEmpty(t, responseCookies(rec))
}
