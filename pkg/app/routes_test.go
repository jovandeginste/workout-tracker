package app

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func configuredApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("WT_DATABASE_DRIVER", "memory")

	a := defaultApp(t)

	require.NoError(t, a.Configure())

	return a
}

func newTestContext(t *testing.T, a *App, target string, u *database.User) (*echo.Context, *httptest.ResponseRecorder) {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, target, nil)
	rec := httptest.NewRecorder()

	c := a.echo.NewContext(req, rec)
	a.setContext(c)

	if u != nil {
		a.setCurrentUser(c, u)
	}

	return c, rec
}

func defaultUser(db *gorm.DB) *database.User {
	u := &database.User{
		UserData: database.UserData{
			Username: "my-username",
			Name:     "my-name",
			Active:   true,
		},
		UserSecrets: database.UserSecrets{
			Password: "my-password",
		},
	}

	u.SetDB(db)

	return u
}

func TestSlogLoggerRedactsAPIKey(t *testing.T) {
	var logs bytes.Buffer

	e := echo.New()
	e.Use(slogLogger(slog.New(slog.NewJSONHandler(&logs, nil))))
	e.GET("/api/v1/import", func(c *echo.Context) error {
		return c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/import?api-key=super-secret-key&program=fitotrack", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.NotContains(t, logs.String(), "super-secret-key")
	assert.Contains(t, logs.String(), "api-key=REDACTED")
}

func TestRoute_HealthCheck(t *testing.T) {
	t.Run("should pass health check", func(t *testing.T) {
		a := configuredApp(t)
		req := httptest.NewRequest(http.MethodGet, a.Reverse("health"), nil)
		rec := httptest.NewRecorder()

		a.echo.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "OK", rec.Body.String())
	})
}

func TestRoute_DashboardWebRoot(t *testing.T) {
	tests := []struct {
		name    string
		webRoot string
		path    string
	}{
		{name: "default", path: "/"},
		{name: "root slash", webRoot: "/", path: "/"},
		{name: "prefix", webRoot: "/wot", path: "/wot"},
		{name: "prefix trailing slash", webRoot: "/wot/", path: "/wot"},
		{name: "nested prefix", webRoot: "fitness/workouts", path: "/fitness/workouts"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("WT_WEB_ROOT", tt.webRoot)
			a := configuredApp(t)
			assert.Equal(t, tt.path, a.Reverse("dashboard"))

			u := defaultUser(a.db)
			require.NoError(t, u.Save(a.db))
			tokenReq := httptest.NewRequest(http.MethodGet, tt.path, nil)
			tokenRec := httptest.NewRecorder()
			require.NoError(t, a.createToken(u, a.echo.NewContext(tokenReq, tokenRec)))
			tokenResponse := tokenRec.Result()
			defer tokenResponse.Body.Close()
			cookies := tokenResponse.Cookies()
			require.Len(t, cookies, 1)

			paths := []string{tt.path}
			if tt.path != "/" {
				paths = append(paths, tt.path+"/")
			}

			for _, requestPath := range paths {
				t.Run(requestPath, func(t *testing.T) {
					req := httptest.NewRequest(http.MethodGet, requestPath, nil)
					rec := httptest.NewRecorder()
					a.echo.ServeHTTP(rec, req)
					assert.Equal(t, http.StatusFound, rec.Code)
					assert.Equal(t, a.Reverse("user-signout"), rec.Header().Get("Location"))

					req = httptest.NewRequest(http.MethodGet, requestPath, nil)
					req.AddCookie(cookies[0])
					rec = httptest.NewRecorder()
					a.echo.ServeHTTP(rec, req)
					assert.Equal(t, http.StatusOK, rec.Code)
					assert.Contains(t, rec.Body.String(), "Dashboard for my-name")
					assert.Contains(t, rec.Body.String(), `title="my-username"`)
				})
			}
		})
	}
}

func TestRoute_UserRender(t *testing.T) {
	t.Run("should render for the user", func(t *testing.T) {
		a := configuredApp(t)

		req := httptest.NewRequest(http.MethodGet, a.Reverse("dashboard"), nil)
		rec := httptest.NewRecorder()

		c := a.echo.NewContext(req, rec)
		a.setContext(c)
		a.setCurrentUser(c, defaultUser(a.db))

		s := sessionLoadAndSave(a.sessionManager)
		h := s(a.dashboardHandler)

		require.NoError(t, h(c))
		assert.Empty(t, c.Get("errors"))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), "Dashboard for my-name")
		assert.Contains(t, rec.Body.String(), `title="my-username"`)
	})
}

func TestRoute_UserRenderLang(t *testing.T) {
	langTests := map[string]string{
		"en": "Dashboard for",
		"nl": "Dashboard voor",
	}

	for lang, expected := range langTests {
		t.Run("should render in "+lang+" for the user", func(t *testing.T) {
			a := configuredApp(t)

			req := httptest.NewRequest(http.MethodGet, a.Reverse("dashboard"), nil)
			rec := httptest.NewRecorder()

			req.Header.Set("Accept-Language", lang)

			c := a.echo.NewContext(req, rec)
			a.setContext(c)
			a.setCurrentUser(c, defaultUser(a.db))

			s := sessionLoadAndSave(a.sessionManager)
			h := s(a.dashboardHandler)

			require.NoError(t, h(c))
			assert.Empty(t, c.Get("errors"))
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Contains(t, rec.Body.String(), expected+" my-name")
			assert.Contains(t, rec.Body.String(), `title="my-username"`)
		})
	}
}

func TestRoute_NoUserRedirect(t *testing.T) {
	t.Run("should redirect", func(t *testing.T) {
		a := configuredApp(t)

		req := httptest.NewRequest(http.MethodGet, a.Reverse("dashboard"), nil)
		rec := httptest.NewRecorder()

		c := a.echo.NewContext(req, rec)
		a.setContext(c)
		s := sessionLoadAndSave(a.sessionManager)
		h := s(a.ValidateUserMiddleware(a.dashboardHandler))

		require.NoError(t, h(c))
		assert.Equal(t, http.StatusFound, rec.Code)
	})
}

func TestRoute_NoUserAccessLogin(t *testing.T) {
	t.Run("should render a login page", func(t *testing.T) {
		a := configuredApp(t)

		req := httptest.NewRequest(http.MethodGet, a.Reverse("user-login"), nil)
		rec := httptest.NewRecorder()

		c := a.echo.NewContext(req, rec)
		a.setContext(c)

		s := sessionLoadAndSave(a.sessionManager)
		h := s(a.userLoginHandler)

		require.NoError(t, h(c))
		assert.Empty(t, c.Get("errors"))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `<button id="signin" type="submit">`)
	})
}

func TestRoute_AdminConfigUpdateLoginCustomText(t *testing.T) {
	a := configuredApp(t)
	form := url.Values{
		"login_custom_text":     {"# Welcome\n\nPlease **contact** the administrator."},
		"registration_disabled": {"true"},
	}

	req := httptest.NewRequest(http.MethodPost, a.Reverse("admin-config-update"), strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	c := a.echo.NewContext(req, rec)
	a.setContext(c)

	s := sessionLoadAndSave(a.sessionManager)
	h := s(a.adminConfigUpdateHandler)

	require.NoError(t, h(c))
	assert.Equal(t, http.StatusFound, rec.Code)
	assert.True(t, a.Config.RegistrationDisabled)
	assert.Equal(t, "# Welcome\n\nPlease **contact** the administrator.", a.Config.LoginCustomText)
}

func TestRoute_AdminConfigUpdateWithOverriddenLoginCustomText(t *testing.T) {
	a := configuredApp(t)
	a.Config.LoginCustomText = "# Stored in the database"
	require.NoError(t, a.Config.Save(a.db))

	t.Setenv("WT_LOGIN_CUSTOM_TEXT", "# Overridden by the environment")
	require.NoError(t, a.ResetConfiguration())
	assert.True(t, a.Config.Overrides.LoginCustomText)

	form := url.Values{
		"registration_disabled": {"true"},
	}

	req := httptest.NewRequest(http.MethodPost, a.Reverse("admin-config-update"), strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	c := a.echo.NewContext(req, rec)
	a.setContext(c)

	s := sessionLoadAndSave(a.sessionManager)
	h := s(a.adminConfigUpdateHandler)

	require.NoError(t, h(c))
	assert.Equal(t, http.StatusFound, rec.Code)
	assert.True(t, a.Config.RegistrationDisabled)
	assert.Equal(t, "# Overridden by the environment", a.Config.LoginCustomText)

	var stored database.Config
	require.NoError(t, a.db.First(&stored).Error)
	assert.True(t, stored.RegistrationDisabled)
	assert.Equal(t, "# Stored in the database", stored.LoginCustomText)
}

func TestRoute_AdminConfigUpdateUnchecksRegistration(t *testing.T) {
	a := configuredApp(t)
	a.Config.RegistrationDisabled = true
	require.NoError(t, a.Config.Save(a.db))
	require.NoError(t, a.ResetConfiguration())
	assert.True(t, a.Config.RegistrationDisabled)

	req := httptest.NewRequest(http.MethodPost, a.Reverse("admin-config-update"), strings.NewReader(""))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	c := a.echo.NewContext(req, rec)
	a.setContext(c)

	s := sessionLoadAndSave(a.sessionManager)
	h := s(a.adminConfigUpdateHandler)

	require.NoError(t, h(c))
	assert.Equal(t, http.StatusFound, rec.Code)
	assert.False(t, a.Config.RegistrationDisabled)
}

func TestRoute_AdminConfigOverridesDisabled(t *testing.T) {
	a := configuredApp(t)
	t.Setenv("WT_LOGIN_CUSTOM_TEXT", "# Overridden by the environment")
	require.NoError(t, a.ResetConfiguration())

	c, rec := newTestContext(t, a, a.Reverse("admin"), defaultUser(a.db))

	s := sessionLoadAndSave(a.sessionManager)
	h := s(a.adminRootHandler)

	require.NoError(t, h(c))
	assert.Equal(t, http.StatusOK, rec.Code)

	body := rec.Body.String()
	assert.Contains(t, body, `id="login_custom_text"`)
	assert.Contains(t, body, "disabled")
	assert.Contains(t, body, "managed by the configuration file")
}

func TestRoute_NoUserAccessLoginCustomText(t *testing.T) {
	a := configuredApp(t)
	a.Config.LoginCustomText = "# Welcome\n\nPlease **contact** the administrator."

	c, rec := newTestContext(t, a, a.Reverse("user-login"), nil)

	s := sessionLoadAndSave(a.sessionManager)
	h := s(a.userLoginHandler)

	require.NoError(t, h(c))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "<h1>Welcome</h1>")
	assert.Contains(t, rec.Body.String(), "<strong>contact</strong>")
}

func TestRoute_NoUserAccessLoginLang(t *testing.T) {
	langTests := map[string]string{
		"en": "Sign in",
		"nl": "Aanmelden",
	}

	for lang, expected := range langTests {
		t.Run("should render login page in "+lang, func(t *testing.T) {
			a := configuredApp(t)

			req := httptest.NewRequest(http.MethodGet, a.Reverse("user-login"), nil)
			rec := httptest.NewRecorder()

			req.Header.Set("Accept-Language", lang)

			c := a.echo.NewContext(req, rec)
			a.setContext(c)

			s := sessionLoadAndSave(a.sessionManager)
			h := s(a.userLoginHandler)

			require.NoError(t, h(c))
			assert.Empty(t, c.Get("errors"))
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Contains(t, rec.Body.String(), expected)
		})
	}
}

func TestLangFromContextString_PrefixMatching(t *testing.T) {
	a := configuredApp(t)

	tests := []struct {
		acceptLanguage string
		expectedMatch  string
	}{
		// Direct matches
		{"nl", "nl"},
		{"en", "en"},
		{"pt-BR", "pt-BR"},
		{"zh-Hans", "zh-Hans"},
		{"nb-NO", "nb-NO"},

		// Prefix matches (e.g. requesting nl-BE when only nl is supported, or pt-PT when only pt is supported, or pt-BR, etc.)
		{"nl-BE", "nl"}, // nl-BE is not directly supported, matches prefix "nl"
		{"en-GB", "en"}, // en-GB matches prefix "en"
		{"es-MX", "es"}, // es-MX matches prefix "es"
		{"de-CH", "de"}, // de-CH matches prefix "de"
		{"pt-PT", "pt"}, // pt-PT matches prefix "pt" (since "pt" is in helpers.SupportedLanguages)

		// Ordered priority (first match wins or is preferred)
		{"nl-BE,en-US;q=0.8", "nl,en"},
		{"fr-CH,nl-NL;q=0.9", "fr,nl"},
	}

	for _, tt := range tests {
		t.Run(tt.acceptLanguage, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Accept-Language", tt.acceptLanguage)
			rec := httptest.NewRecorder()
			c := a.echo.NewContext(req, rec)

			actual := a.langFromContextString(c)
			assert.Equal(t, tt.expectedMatch, actual)
		})
	}
}

func TestRoute_UserExportAll(t *testing.T) {
	t.Run("should export all files as a zip", func(t *testing.T) {
		a := configuredApp(t)

		u := defaultUser(a.db)
		require.NoError(t, u.Save(a.db))

		workout := &database.Workout{
			UserID: u.ID,
			Name:   "Morning Run",
			GPX: &database.GPXData{
				Filename: "run.gpx",
				Content:  []byte("<gpx>test</gpx>"),
				Checksum: []byte("checksum-123"),
			},
		}
		require.NoError(t, a.db.Save(workout).Error)

		req := httptest.NewRequest(http.MethodGet, a.Reverse("user-export-all"), nil)
		rec := httptest.NewRecorder()

		c := a.echo.NewContext(req, rec)
		a.setContext(c)
		a.setCurrentUser(c, u)

		s := sessionLoadAndSave(a.sessionManager)
		h := s(a.userExportAllHandler)

		require.NoError(t, h(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/zip", rec.Header().Get("Content-Type"))
		assert.Contains(t, rec.Header().Get("Content-Disposition"), "attachment; filename=\"workouts-export.zip\"")

		bodyBytes := rec.Body.Bytes()
		assert.NotEmpty(t, bodyBytes)
	})
}
