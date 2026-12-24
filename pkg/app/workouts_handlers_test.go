package app

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkoutListHidesActionsForOtherUsersWorkouts(t *testing.T) {
	a := configuredApp(t)

	owner := createUser(t, a, "owner", "Owner", false)
	viewer := createUser(t, a, "viewer", "Viewer", false)
	w := createAPIWorkout(t, a, owner, "shared workout", database.WorkoutTypeRunning, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC))

	target := a.Reverse("workouts") + "?username=" + owner.Username

	_, body := renderAs(t, a, viewer, target, a.workoutsHandler)
	assert.Contains(t, body, w.Name)
	assert.NotContains(t, body, a.Reverse("workout-edit", w.ID))
	assert.NotContains(t, body, a.Reverse("workout-delete-confirm", w.ID))

	_, body = renderAs(t, a, owner, a.Reverse("workouts"), a.workoutsHandler)
	assert.Contains(t, body, w.Name)
	assert.Contains(t, body, a.Reverse("workout-delete-confirm", w.ID))
}

func TestWorkoutDeleteConfirmForOtherUsersWorkout(t *testing.T) {
	a := configuredApp(t)

	owner := createUser(t, a, "owner", "Owner", false)
	other := createUser(t, a, "other", "Other", false)
	w := createAPIWorkout(t, a, owner, "someone else's workout", database.WorkoutTypeRunning, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC))

	params := echo.PathValue{Name: "id", Value: strconv.FormatUint(w.ID, 10)}

	t.Run("HTMX requests redirect the whole page", func(t *testing.T) {
		c, rec := newTestContext(t, a, a.Reverse("workout-delete-confirm", w.ID), other)
		c.Request().Header.Set("HX-Request", "true")
		c.SetPathValues(echo.PathValues{params})

		s := sessionLoadAndSave(a.sessionManager)
		require.NoError(t, s(a.workoutsDeleteConfirmHandler)(c))

		assert.Equal(t, a.Reverse("workouts"), rec.Header().Get("Hx-Redirect"))
		assert.NotContains(t, rec.Body.String(), "modalConfirmDelete")
		assert.NotContains(t, rec.Body.String(), "<html")
	})

	t.Run("regular requests keep the redirect", func(t *testing.T) {
		c, rec := newTestContext(t, a, a.Reverse("workout-delete-confirm", w.ID), other)
		c.SetPathValues(echo.PathValues{params})

		s := sessionLoadAndSave(a.sessionManager)
		require.NoError(t, s(a.workoutsDeleteConfirmHandler)(c))

		assert.Equal(t, http.StatusFound, rec.Code)
		assert.Equal(t, a.Reverse("workouts"), rec.Header().Get("Location"))
		assert.Empty(t, rec.Header().Get("Hx-Redirect"))
	})
}
