package app

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAutoImportDisabledByDefault(t *testing.T) {
	a := configuredApp(t)

	assert.False(t, a.Config.AutoImportEnabled)
}

func TestAutoImportForUserSkipsWhenDisabled(t *testing.T) {
	a := configuredApp(t)
	u := createUserWithProfile(t, a, "auto-import-user")

	dir := t.TempDir()
	u.Profile.AutoImportDirectory = dir
	require.NoError(t, u.Profile.Save(a.db))

	path := filepath.Join(dir, "old-run.gpx")
	require.NoError(t, os.WriteFile(path, []byte("<gpx></gpx>"), 0o600))

	old := time.Now().Add(-2 * time.Minute)
	require.NoError(t, os.Chtimes(path, old, old))

	require.NoError(t, a.autoImportForUser(a.logger, u.ID))

	_, err := os.Stat(path)
	require.NoError(t, err, "disabled auto-import must not move files")
}

func TestUserProfileUpdate_PreservesAutoImportDirectoryWhenDisabled(t *testing.T) {
	a := configuredApp(t)
	u := createUserWithProfile(t, a, "profile-user")

	u.Profile.AutoImportDirectory = "/imports/original/"
	require.NoError(t, u.Profile.Save(a.db))

	rec := postJSONAs(t, a, u, a.Reverse("user-profile-update"), `{"auto_import_directory":"/imports/other/"}`)
	require.Equal(t, http.StatusFound, rec.Code)

	var got database.Profile
	require.NoError(t, a.db.First(&got, u.Profile.ID).Error)
	assert.Equal(t, "/imports/original/", got.AutoImportDirectory)

	a.Config.AutoImportEnabled = true

	rec = postJSONAs(t, a, u, a.Reverse("user-profile-update"), `{"auto_import_directory":"/imports/other/"}`)
	require.Equal(t, http.StatusFound, rec.Code)

	require.NoError(t, a.db.First(&got, u.Profile.ID).Error)
	assert.Equal(t, "/imports/other/", got.AutoImportDirectory)
}

func TestUserProfilePage_ShowsAutoImportOnlyWhenEnabled(t *testing.T) {
	a := configuredApp(t)
	u := createUserWithProfile(t, a, "profile-user")

	_, body := renderAs(t, a, u, a.Reverse("user-profile"), a.userProfileHandler)
	assert.NotContains(t, body, `name="auto_import_directory"`)

	a.Config.AutoImportEnabled = true

	_, body = renderAs(t, a, u, a.Reverse("user-profile"), a.userProfileHandler)
	assert.Contains(t, body, `name="auto_import_directory"`)
}

func TestAutoImportEnabledFromEnv(t *testing.T) {
	t.Setenv("WT_AUTO_IMPORT_ENABLED", "true")

	a := configuredApp(t)

	assert.True(t, a.Config.AutoImportEnabled)
	assert.True(t, a.Config.Overrides.AutoImportEnabled)
}

func TestAdminPageShowsAutoImportWarning(t *testing.T) {
	a := configuredApp(t)

	c, rec := newTestContext(t, a, a.Reverse("admin"), defaultUser(a.db))
	s := sessionLoadAndSave(a.sessionManager)
	h := s(a.adminRootHandler)

	require.NoError(t, h(c))
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "Users can configure their own auto-import directories.")
}

func TestRoute_AdminConfigUpdateAutoImportEnabled(t *testing.T) {
	a := configuredApp(t)

	postConfig := func(body string) {
		t.Helper()

		req := httptest.NewRequest(http.MethodPost, a.Reverse("admin-config-update"), strings.NewReader(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		c := a.echo.NewContext(req, rec)
		a.setContext(c)

		s := sessionLoadAndSave(a.sessionManager)
		h := s(a.adminConfigUpdateHandler)

		require.NoError(t, h(c))
		assert.Equal(t, http.StatusFound, rec.Code)
	}

	postConfig(url.Values{"auto_import_enabled": {"true"}}.Encode())
	assert.True(t, a.Config.AutoImportEnabled)

	var stored database.Config
	require.NoError(t, a.db.First(&stored).Error)
	assert.True(t, stored.AutoImportEnabled)

	postConfig("")
	assert.False(t, a.Config.AutoImportEnabled)

	require.NoError(t, a.db.First(&stored).Error)
	assert.False(t, stored.AutoImportEnabled)
}
