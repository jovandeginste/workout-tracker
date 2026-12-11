package app

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// createUserWithProfile creates a user and its profile, and reloads it so all
// identifiers are the ones the database assigned.
func createUserWithProfile(t *testing.T, a *App, username string) *database.User {
	t.Helper()

	u := defaultUser(a.db)
	u.Username = username
	u.Name = username

	require.NoError(t, u.Save(a.db))

	u.Profile.UserID = u.ID
	require.NoError(t, u.Profile.Save(a.db))

	loaded, err := database.GetUser(a.db, username)
	require.NoError(t, err)

	return loaded
}

// postJSONAs sends a JSON body through the real router with the user's token.
func postJSONAs(t *testing.T, a *App, u *database.User, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	tokenReq := httptest.NewRequest(http.MethodGet, "/", nil)
	tokenRec := httptest.NewRecorder()
	require.NoError(t, a.createToken(u, a.echo.NewContext(tokenReq, tokenRec)))

	cookies := tokenRec.Result().Cookies()
	require.NotEmpty(t, cookies)

	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	rec := httptest.NewRecorder()
	a.echo.ServeHTTP(rec, req)

	return rec
}

func TestRouteSegmentConfigMalformedForm(t *testing.T) {
	a := configuredApp(t)
	u := defaultUser(a.db)
	original := u.Profile.RouteSegmentConfig
	req := httptest.NewRequest(http.MethodPost, "/user/profile/route-segment-config",
		strings.NewReader("route_segment_trend_period=30&invalid=%zz"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	c := a.echo.NewContext(req, rec)
	a.setCurrentUser(c, u)

	require.NoError(t, a.userProfileRouteSegmentConfigUpdateHandler(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Empty(t, rec.Body.String())
	assert.Equal(t, original, u.Profile.RouteSegmentConfig)
}

func TestRouteSegmentConfigSaveFailure(t *testing.T) {
	a := configuredApp(t)
	u := defaultUser(a.db)
	require.NoError(t, u.Save(a.db))
	require.NoError(t, u.Profile.Save(a.db))
	require.NoError(t, a.db.Callback().Update().Before("gorm:update").Register("test:fail_profile_save", func(db *gorm.DB) {
		db.AddError(errors.New("internal persistence details"))
	}))
	req := httptest.NewRequest(http.MethodPost, "/user/profile/route-segment-config",
		strings.NewReader("route_segment_trend_period=30"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	c := a.echo.NewContext(req, rec)
	a.setCurrentUser(c, u)

	require.NoError(t, a.userProfileRouteSegmentConfigUpdateHandler(c))
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Empty(t, rec.Body.String())
}

// TestUserProfileUpdateHandler_IgnoresForeignPrimaryKey covers #957: a JSON body
// must never be able to address another user's profile row.
func TestUserProfileUpdateHandler_IgnoresForeignPrimaryKey(t *testing.T) {
	a := configuredApp(t)

	attacker := createUserWithProfile(t, a, "attacker")
	victim := createUserWithProfile(t, a, "victim")

	victim.Profile.Theme = "dark"
	victim.Profile.Timezone = "Europe/Brussels"
	require.NoError(t, victim.Profile.Save(a.db))

	victimProfileID := victim.Profile.ID
	require.NotZero(t, victimProfileID)
	require.NotEqual(t, victimProfileID, attacker.Profile.ID)

	body := fmt.Sprintf(`{"ID":%d,"userID":%d,"theme":"pwned","timezone":"Europe/Nowhere"}`, victimProfileID, attacker.ID)

	rec := postJSONAs(t, a, attacker, a.Reverse("user-profile-update"), body)
	require.Equal(t, http.StatusFound, rec.Code)

	var got database.Profile
	require.NoError(t, a.db.First(&got, victimProfileID).Error)

	assert.Equal(t, victim.ID, got.UserID, "victim profile must keep its owner")
	assert.Equal(t, "dark", got.Theme, "victim profile must keep its theme")
	assert.Equal(t, "Europe/Brussels", got.Timezone, "victim profile must keep its timezone")

	var owner database.Profile
	require.NoError(t, a.db.First(&owner, attacker.Profile.ID).Error)
	assert.Equal(t, "pwned", owner.Theme, "the caller's own profile is still updated")

	var profiles int64
	require.NoError(t, a.db.Model(&database.Profile{}).Where("user_id = ?", attacker.ID).Count(&profiles).Error)
	assert.Equal(t, int64(1), profiles, "the caller must not gain a second profile")
}
