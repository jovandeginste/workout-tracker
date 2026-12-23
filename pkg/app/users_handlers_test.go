package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUserRegisterHandler_IgnoresBoundProfileAndUserFields ensures registration
// only accepts the documented fields and can never address an existing profile
// or choose privileged account flags.
func TestUserRegisterHandler_IgnoresBoundProfileAndUserFields(t *testing.T) {
	a := configuredApp(t)

	victim := createUserWithProfile(t, a, "victim")
	victim.Profile.Theme = "dark"
	victim.Profile.Timezone = "Europe/Brussels"
	victim.Profile.APIActive = true
	require.NoError(t, victim.Profile.Save(a.db))

	victimProfileID := victim.Profile.ID
	require.NotZero(t, victimProfileID)

	body := fmt.Sprintf(
		`{"username":"new-user","name":"New User","password":"secret-password","admin":true,"active":true,"profile":{"ID":%d}}`,
		victimProfileID,
	)

	req := httptest.NewRequest(http.MethodPost, a.Reverse("user-register"), strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()

	a.echo.ServeHTTP(rec, req)

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("user-login"), rec.Header().Get("Location"))

	var gotVictimProfile database.Profile
	require.NoError(t, a.db.First(&gotVictimProfile, victimProfileID).Error)

	assert.Equal(t, victim.ID, gotVictimProfile.UserID, "victim profile must keep its owner")
	assert.Equal(t, "dark", gotVictimProfile.Theme)
	assert.Equal(t, "Europe/Brussels", gotVictimProfile.Timezone)
	assert.True(t, gotVictimProfile.APIActive)

	created, err := database.GetUser(a.db, "new-user")
	require.NoError(t, err)

	assert.False(t, created.Admin)
	assert.False(t, created.Active)
	assert.Equal(t, database.AuthSourceLocal, created.AuthSource)
	assert.NotZero(t, created.Profile.ID)
	assert.NotEqual(t, victimProfileID, created.Profile.ID)
	assert.Equal(t, created.ID, created.Profile.UserID)
	assert.Equal(t, "New User", created.Name)

	var victimProfiles int64
	require.NoError(t, a.db.Model(&database.Profile{}).Where("user_id = ?", victim.ID).Count(&victimProfiles).Error)
	assert.Equal(t, int64(1), victimProfiles)
}

func TestUserRegisterHandler_FormCreatesInactiveUserWithOwnProfile(t *testing.T) {
	a := configuredApp(t)

	rec := registerRequest(t, a, "form-user", "Form User", "secret-password")

	require.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, a.Reverse("user-login"), rec.Header().Get("Location"))

	created, err := database.GetUser(a.db, "form-user")
	require.NoError(t, err)

	assert.False(t, created.Admin)
	assert.False(t, created.Active)
	assert.NotEmpty(t, created.Password)
	assert.NotZero(t, created.Profile.ID)
	assert.Equal(t, created.ID, created.Profile.UserID)
}
