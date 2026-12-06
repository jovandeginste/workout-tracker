package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomWorkoutTypeAppearsInStatisticsAndFilters(t *testing.T) {
	a := configuredApp(t)

	u := createUser(t, a, "owner", "owner", false)
	w := createAPIWorkout(t, a, u, "climb", database.WorkoutTypeOther, time.Now().AddDate(0, -1, 0))
	require.NoError(t, a.db.Model(w).Update("custom_type", "alpine climbing").Error)

	status, body := renderAs(t, a, u, a.Reverse("statistics")+"?since=forever", a.statisticsHandler)
	require.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "alpine climbing")

	status, body = renderAs(t, a, u, a.Reverse("workouts"), a.workoutsHandler)
	require.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "alpine climbing")
}

func TestCustomWorkoutSubtypeIsStoredSeparately(t *testing.T) {
	a := configuredApp(t)

	owner := createUser(t, a, "owner", "owner", false)
	w := createAPIWorkout(t, a, owner, "workout", database.WorkoutTypeRunning, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC))

	update := func(form url.Values) *database.Workout {
		t.Helper()

		req := httptest.NewRequest(http.MethodPost, a.Reverse("workout-update", w.ID), strings.NewReader(form.Encode()))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationForm)
		rec := httptest.NewRecorder()

		c := a.echo.NewContext(req, rec)
		a.setContext(c)
		a.setCurrentUser(c, owner)
		c.SetRequest(c.Request().WithContext(context.WithValue(c.Request().Context(), "user_info", owner)))
		c.SetPathValues(echo.PathValues{{Name: "id", Value: strconv.FormatUint(w.ID, 10)}})

		s := sessionLoadAndSave(a.sessionManager)
		require.NoError(t, s(a.workoutsUpdateHandler)(c))

		var stored database.Workout
		require.NoError(t, a.db.First(&stored, w.ID).Error)

		return &stored
	}

	stored := update(url.Values{
		"name":        {"workout"},
		"type":        {database.WorkoutTypeOther.String()},
		"custom_type": {"alpine climbing"},
	})

	custom := database.CustomWorkoutType("alpine climbing")
	assert.Equal(t, database.WorkoutTypeOther, stored.Type)
	assert.True(t, stored.HasCustomType())
	assert.Equal(t, "alpine climbing", stored.CustomType)
	assert.Equal(t, custom, stored.DisplayType())

	stored = update(url.Values{
		"name": {"workout"},
		"type": {database.WorkoutTypeRunning.String()},
	})

	assert.Equal(t, database.WorkoutTypeRunning, stored.Type)
	assert.False(t, stored.HasCustomType())
	assert.Empty(t, stored.CustomType)
	assert.Equal(t, database.WorkoutTypeRunning, stored.DisplayType())
}
