package app

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestClient(t *testing.T, a *App) (*http.Client, *httptest.Server) {
	t.Helper()

	jar, err := cookiejar.New(nil)
	require.NoError(t, err)

	ts := httptest.NewServer(a.echo)
	t.Cleanup(ts.Close)

	return &http.Client{Jar: jar}, ts
}

func testRequest(t *testing.T, client *http.Client, method, target string, form url.Values) (int, string) {
	t.Helper()

	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}

	req, err := http.NewRequest(method, target, body)
	require.NoError(t, err)

	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	res, err := client.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()

	b, err := io.ReadAll(res.Body)
	require.NoError(t, err)

	return res.StatusCode, string(b)
}

func createPasswordUser(t *testing.T, a *App, username, name string, admin bool) *database.User {
	t.Helper()

	u := defaultUser(a.db)
	u.Username = username
	u.Name = name
	u.Admin = admin
	u.Active = true
	require.NoError(t, u.SetPassword("test-password"))
	require.NoError(t, u.Create(a.db))

	return u
}

func signInTestClient(t *testing.T, client *http.Client, ts *httptest.Server, a *App, username string) string {
	t.Helper()

	status, body := testRequest(t, client, http.MethodPost, ts.URL+a.Reverse("user-signin"), url.Values{
		"username": {username},
		"password": {"test-password"},
	})
	require.Equal(t, http.StatusOK, status)

	return body
}

func TestAdminImpersonate(t *testing.T) {
	t.Setenv("WT_COMPRESS", "0")
	a := configuredApp(t)

	admin := createPasswordUser(t, a, "boss", "Admin", true)
	target := createPasswordUser(t, a, "target", "Target User", false)

	client, ts := newTestClient(t, a)
	body := signInTestClient(t, client, ts, a, admin.Username)
	assert.Contains(t, body, "Dashboard for Admin")
	assert.NotContains(t, body, "Stop impersonating")

	status, body := testRequest(t, client, http.MethodGet, ts.URL+a.Reverse("admin"), nil)
	require.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, a.Reverse("admin-user-impersonate", target.ID))

	status, body = testRequest(t, client, http.MethodPost, ts.URL+a.Reverse("admin-user-impersonate", target.ID), nil)
	require.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "Dashboard for Target User")
	assert.Contains(t, body, `title="target"`)
	assert.Contains(t, body, `title="Stop impersonating"`)
	assert.NotContains(t, body, ">Impersonating<")
	assert.Contains(t, body, "impersonate-pill")
	assert.Contains(t, body, a.Reverse("user-stop-impersonating"))

	status, _ = testRequest(t, client, http.MethodPost, ts.URL+a.Reverse("user-stop-impersonating"), nil)
	require.Equal(t, http.StatusOK, status)

	status, body = testRequest(t, client, http.MethodGet, ts.URL+a.Reverse("dashboard"), nil)
	require.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "Dashboard for Admin")
	assert.NotContains(t, body, "Stop impersonating")
}

func TestAdminImpersonateRequiresAdmin(t *testing.T) {
	a := configuredApp(t)

	admin := createPasswordUser(t, a, "boss", "Admin", true)
	target := createPasswordUser(t, a, "target", "Target User", false)

	client, ts := newTestClient(t, a)
	signInTestClient(t, client, ts, a, target.Username)

	status, body := testRequest(t, client, http.MethodPost, ts.URL+a.Reverse("admin-user-impersonate", admin.ID), nil)
	require.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "Dashboard for Target User")
	assert.NotContains(t, body, "Dashboard for Admin")
}
