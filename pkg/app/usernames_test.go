package app

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUsernames_WorkoutListShowsUsername(t *testing.T) {
	a := configuredApp(t)

	u := defaultUser(a.db)
	require.NoError(t, u.Save(a.db))

	createAPIWorkout(t, a, u, "my workout", database.WorkoutTypeRunning, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC))

	_, body := renderAs(t, a, u, a.Reverse("workouts"), a.workoutsHandler)

	assert.Contains(t, body, u.Username)
	assert.Contains(t, body, "my workout")
	assert.Contains(t, body, `class="workout-users`)
	assert.Contains(t, body, `name="username"`)
	assert.NotContains(t, body, `id="username_all" name="username" value="" checked`)
	assert.Contains(t, body, `id="username_`+strconv.FormatUint(u.ID, 10)+`" name="username" value="`+u.Username+`" checked`)
	assert.Contains(t, body, `class="selectable-pill pill-compact current-user" title="`+u.Username+`"`)
	assert.Contains(t, body, `data-user-id="`+strconv.FormatUint(u.ID, 10)+`"`)
	assert.Contains(t, body, `data-workout-filter`)
	assert.Contains(t, body, `data-filter-reset`)
	assert.Contains(t, body, `/views/filters.js`)
}

func TestUsernames_WorkoutShowShowsUsernameAndName(t *testing.T) {
	a := configuredApp(t)

	u := defaultUser(a.db)
	require.NoError(t, u.Save(a.db))

	w := createAPIWorkout(t, a, u, "my workout", database.WorkoutTypeRunning, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC))

	_, body := renderAs(t, a, u, a.Reverse("workout-show", w.ID), a.workoutsShowHandler,
		echo.PathValue{Name: "id", Value: strconv.FormatUint(w.ID, 10)})

	assert.Contains(t, body, u.Username)
	assert.Contains(t, body, u.Name)
}

func TestUsernames_WorkoutListFiltersByUsername(t *testing.T) {
	a := configuredApp(t)

	me := defaultUser(a.db)
	require.NoError(t, me.Save(a.db))

	other := createUser(t, a, "other-user", "Other Name", false)

	createAPIWorkout(t, a, me, "my workout", database.WorkoutTypeRunning, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC))
	createAPIWorkout(t, a, other, "other workout", database.WorkoutTypeRunning, time.Date(2025, 1, 2, 10, 0, 0, 0, time.UTC))

	t.Run("without a username it defaults to the current user", func(t *testing.T) {
		_, body := renderAs(t, a, me, a.Reverse("workouts"), a.workoutsHandler)

		assert.Contains(t, body, "my workout")
		assert.NotContains(t, body, "other workout")
	})

	t.Run("with an explicitly empty username it shows all visible workouts", func(t *testing.T) {
		_, body := renderAs(t, a, me, a.Reverse("workouts")+"?username=", a.workoutsHandler)

		assert.Contains(t, body, "my workout")
		assert.Contains(t, body, "other workout")
		assert.Contains(t, body, `id="username_all" name="username" value="" checked`)
	})

	t.Run("with a username it shows the workouts of that user", func(t *testing.T) {
		target := a.Reverse("workouts") + "?username=" + other.Username
		_, body := renderAs(t, a, me, target, a.workoutsHandler)

		assert.Contains(t, body, "other workout")
		assert.NotContains(t, body, "my workout")

		allPill := strings.Index(body, `id="username_all"`)
		mePill := strings.Index(body, `id="username_`+strconv.FormatUint(me.ID, 10)+`"`)
		otherPill := strings.Index(body, `id="username_`+strconv.FormatUint(other.ID, 10)+`"`)
		assert.Less(t, allPill, mePill)
		assert.Less(t, mePill, otherPill)
	})

	t.Run("with multiple usernames it shows the workouts of those users", func(t *testing.T) {
		target := a.Reverse("workouts") + "?username=" + me.Username + "&username=" + other.Username
		_, body := renderAs(t, a, me, target, a.workoutsHandler)

		assert.Contains(t, body, "my workout")
		assert.Contains(t, body, "other workout")
	})

	t.Run("with an unknown username it shows an empty list and a message", func(t *testing.T) {
		target := a.Reverse("workouts") + "?username=does-not-exist"
		_, body := renderAs(t, a, me, target, a.workoutsHandler)

		assert.Contains(t, body, "No user found with username does-not-exist")
		assert.NotContains(t, body, "my workout")
		assert.NotContains(t, body, "other workout")
	})
}

func TestUsernames_StatisticsUserFilter(t *testing.T) {
	a := configuredApp(t)

	me := defaultUser(a.db)
	require.NoError(t, me.Save(a.db))

	other := createUser(t, a, "other-user", "Other Name", false)

	createAPIWorkout(t, a, me, "my workout", database.WorkoutTypeRunning, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC))
	createAPIWorkout(t, a, other, "other workout", database.WorkoutTypeRunning, time.Date(2025, 1, 2, 10, 0, 0, 0, time.UTC))

	_, body := renderAs(t, a, me, a.Reverse("statistics"), a.statisticsHandler)

	assert.Contains(t, body, `class="workout-users`)
	assert.NotContains(t, body, `id="username_all" name="username" value="" checked`)
	assert.Contains(t, body, `id="username_`+strconv.FormatUint(me.ID, 10)+`" name="username" value="`+me.Username+`" checked`)
	assert.Contains(t, body, `id="username_`+strconv.FormatUint(other.ID, 10)+`" name="username" value="`+other.Username+`"`)
	assert.Contains(t, body, `class="selectable-pill pill-compact current-user" title="`+me.Username+`"`)
	assert.Contains(t, body, `data-filter-reset`)
	assert.Contains(t, body, `/views/filters.js`)

	_, body = renderAs(t, a, me, a.Reverse("statistics")+"?username=", a.statisticsHandler)

	assert.Contains(t, body, `id="username_all" name="username" value="" checked`)

	target := a.Reverse("statistics") + "?username=" + other.Username
	_, body = renderAs(t, a, me, target, a.statisticsHandler)

	assert.Contains(t, body, `id="username_`+strconv.FormatUint(other.ID, 10)+`" name="username" value="`+other.Username+`" checked`)
}

func TestUsernames_StatisticsPersonalTrendSplitsByUser(t *testing.T) {
	a := configuredApp(t)

	me := defaultUser(a.db)
	require.NoError(t, me.Save(a.db))

	other := createUser(t, a, "other-user", "Other Name", false)

	myWorkout := createAPIWorkout(t, a, me, "my workout", database.WorkoutTypeRunning, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC))
	otherWorkout := createAPIWorkout(t, a, other, "other workout", database.WorkoutTypeRunning, time.Date(2025, 1, 2, 10, 0, 0, 0, time.UTC))

	segment := &database.RouteSegment{Name: "test segment", Checksum: []byte("test-segment")}
	require.NoError(t, a.db.Create(segment).Error)

	for _, workout := range []*database.Workout{myWorkout, otherWorkout} {
		match := &database.RouteSegmentMatch{
			RouteSegmentID: segment.ID,
			WorkoutID:      workout.ID,
			Distance:       1000,
			Duration:       time.Minute,
		}
		require.NoError(t, a.db.Create(match).Error)
	}

	_, body := renderAs(t, a, me, a.Reverse("statistics"), a.statisticsHandler)

	// The default filter shows only the current user.
	assert.Equal(t, 1, strings.Count(body, "<route-segment-trend-stat"))

	_, body = renderAs(t, a, me, a.Reverse("statistics")+"?username=", a.statisticsHandler)

	assert.Equal(t, 2, strings.Count(body, "<route-segment-trend-stat"))
	assert.Contains(t, body, me.DisplayName())
	assert.Contains(t, body, other.DisplayName())

	target := a.Reverse("statistics") + "?username=" + other.Username
	_, body = renderAs(t, a, me, target, a.statisticsHandler)

	assert.Equal(t, 1, strings.Count(body, "<route-segment-trend-stat"))

	require.NoError(t, a.db.Model(otherWorkout).Update("private", true).Error)

	_, body = renderAs(t, a, me, a.Reverse("statistics")+"?username=", a.statisticsHandler)

	assert.Equal(t, 1, strings.Count(body, "<route-segment-trend-stat"))

	admin := createUser(t, a, "admin-user", "Admin", true)

	_, body = renderAs(t, a, admin, a.Reverse("statistics")+"?username=", a.statisticsHandler)

	assert.Equal(t, 2, strings.Count(body, "<route-segment-trend-stat"))

	_, body = renderAs(t, a, admin, a.Reverse("statistics"), a.statisticsHandler)

	// The admin has no workouts of their own, so the default filter shows none.
	assert.Equal(t, 0, strings.Count(body, "<route-segment-trend-stat"))
}

func TestUsernames_HeatmapUserFilter(t *testing.T) {
	a := configuredApp(t)

	me := defaultUser(a.db)
	require.NoError(t, me.Save(a.db))

	other := createUser(t, a, "other-user", "Other Name", false)

	_, body := renderAs(t, a, me, a.Reverse("heatmap"), a.heatmapHandler)

	assert.Contains(t, body, `class="workout-users`)
	assert.NotContains(t, body, `id="username_all" name="username" value="" checked`)
	assert.Contains(t, body, `id="username_`+strconv.FormatUint(me.ID, 10)+`" name="username" value="`+me.Username+`" checked`)
	assert.Contains(t, body, `class="selectable-pill pill-compact current-user" title="`+me.Username+`"`)
	assert.Contains(t, body, `data-filter-reset`)
	assert.Contains(t, body, `/views/filters.js`)
	assert.Contains(t, body, `id="username_`+strconv.FormatUint(other.ID, 10)+`" name="username" value="`+other.Username+`"`)
	assert.Contains(t, body, `id="since" name="since"`)
	assert.Contains(t, body, `value="forever" selected`)

	_, body = renderAs(t, a, me, a.Reverse("heatmap")+"?username=", a.heatmapHandler)

	assert.Contains(t, body, `id="username_all" name="username" value="" checked`)

	target := a.Reverse("heatmap") + "?username=" + other.Username
	_, body = renderAs(t, a, me, target, a.heatmapHandler)

	assert.Contains(t, body, `id="username_`+strconv.FormatUint(other.ID, 10)+`" name="username" value="`+other.Username+`" checked`)
}

func TestUsernames_HeatmapAPIFiltersByUsername(t *testing.T) {
	a := configuredApp(t)

	me := defaultUser(a.db)
	require.NoError(t, me.Save(a.db))

	other := createUser(t, a, "other-user", "Other Name", false)

	addHeatmapPoints := func(workout *database.Workout, points []database.HeatmapPoint) {
		t.Helper()

		var mapData database.MapData
		require.NoError(t, a.db.Where("workout_id = ?", workout.ID).First(&mapData).Error)
		require.NoError(t, a.db.Create(&database.MapDataDetails{
			MapDataID:     mapData.ID,
			HeatmapPoints: points,
		}).Error)
	}

	myWorkout := createAPIWorkout(t, a, me, "my workout", database.WorkoutTypeRunning, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC))
	otherWorkout := createAPIWorkout(t, a, other, "other workout", database.WorkoutTypeRunning, time.Date(2025, 1, 2, 10, 0, 0, 0, time.UTC))

	addHeatmapPoints(myWorkout, []database.HeatmapPoint{{50.1, 4.1}})
	addHeatmapPoints(otherWorkout, []database.HeatmapPoint{{51.1, 5.1}})

	for _, workout := range []*database.Workout{myWorkout, otherWorkout} {
		require.NoError(t, a.db.Model(&database.MapData{}).
			Where("workout_id = ?", workout.ID).
			Updates(&database.MapData{Center: database.MapCenter{Lat: 50.1, Lng: 4.1, TZ: "UTC"}}).Error)
	}

	_, body := renderAs(t, a, me, a.Reverse("api-workouts-coordinates"), a.apiCoordinates)

	assert.Contains(t, body, "50.1")
	assert.Contains(t, body, "51.1")

	target := a.Reverse("api-workouts-coordinates") + "?username=" + other.Username
	_, body = renderAs(t, a, me, target, a.apiCoordinates)

	assert.NotContains(t, body, "50.1")
	assert.Contains(t, body, "51.1")

	_, body = renderAs(t, a, me, a.Reverse("api-workouts-centers"), a.apiCenters)

	assert.Contains(t, body, "my workout")
	assert.Contains(t, body, "other workout")
	assert.Contains(t, body, me.DisplayName())
	assert.Contains(t, body, other.DisplayName())

	target = a.Reverse("api-workouts-centers") + "?username=" + other.Username
	_, body = renderAs(t, a, me, target, a.apiCenters)

	assert.NotContains(t, body, "my workout")
	assert.Contains(t, body, "other workout")
	assert.NotContains(t, body, me.DisplayName())
	assert.Contains(t, body, other.DisplayName())
}

func TestUsernames_HeatmapAPIFiltersBySince(t *testing.T) {
	a := configuredApp(t)

	me := defaultUser(a.db)
	require.NoError(t, me.Save(a.db))

	addHeatmapPoints := func(workout *database.Workout, points []database.HeatmapPoint) {
		t.Helper()

		var mapData database.MapData
		require.NoError(t, a.db.Where("workout_id = ?", workout.ID).First(&mapData).Error)
		require.NoError(t, a.db.Create(&database.MapDataDetails{
			MapDataID:     mapData.ID,
			HeatmapPoints: points,
		}).Error)

		require.NoError(t, a.db.Model(&database.MapData{}).
			Where("id = ?", mapData.ID).
			Updates(&database.MapData{Center: database.MapCenter{Lat: points[0][0], Lng: points[0][1], TZ: "UTC"}}).Error)
	}

	recentWorkout := createAPIWorkout(t, a, me, "recent workout", database.WorkoutTypeRunning, time.Now().AddDate(0, -1, 0))
	oldWorkout := createAPIWorkout(t, a, me, "old workout", database.WorkoutTypeRunning, time.Now().AddDate(-2, 0, 0))

	addHeatmapPoints(recentWorkout, []database.HeatmapPoint{{50.1, 4.1}})
	addHeatmapPoints(oldWorkout, []database.HeatmapPoint{{52.1, 6.1}})

	target := a.Reverse("api-workouts-coordinates") + "?since=1+year"
	_, body := renderAs(t, a, me, target, a.apiCoordinates)

	assert.Contains(t, body, "50.1")
	assert.NotContains(t, body, "52.1")

	target = a.Reverse("api-workouts-centers") + "?since=1+year"
	_, body = renderAs(t, a, me, target, a.apiCenters)

	assert.Contains(t, body, "recent workout")
	assert.NotContains(t, body, "old workout")
}

func TestUsernames_UserSuggestions(t *testing.T) {
	a := configuredApp(t)

	me := defaultUser(a.db)
	require.NoError(t, me.Save(a.db))

	other := createUser(t, a, "other-user", "Other Name", false)

	t.Run("without a query it suggests all users", func(t *testing.T) {
		_, body := renderAs(t, a, me, a.Reverse("user-suggest"), a.userSuggestHandler)

		assert.Contains(t, body, `value="`+me.Username+`"`)
		assert.Contains(t, body, `value="`+other.Username+`"`)
	})

	t.Run("it matches on the username", func(t *testing.T) {
		target := a.Reverse("user-suggest") + "?username=other"
		_, body := renderAs(t, a, me, target, a.userSuggestHandler)

		assert.Contains(t, body, `value="`+other.Username+`"`)
		assert.NotContains(t, body, `value="`+me.Username+`"`)
	})

	t.Run("it matches on the name", func(t *testing.T) {
		target := a.Reverse("user-suggest") + "?username=Other+Name"
		_, body := renderAs(t, a, me, target, a.userSuggestHandler)

		assert.Contains(t, body, `value="`+other.Username+`"`)
		assert.NotContains(t, body, `value="`+me.Username+`"`)
	})

	t.Run("it filters out unknown users", func(t *testing.T) {
		target := a.Reverse("user-suggest") + "?username=does-not-exist"
		_, body := renderAs(t, a, me, target, a.userSuggestHandler)

		assert.NotContains(t, body, "<option")
	})

	t.Run("it is reachable through the router", func(t *testing.T) {
		tokenReq := httptest.NewRequest(http.MethodGet, "/", nil)
		tokenRec := httptest.NewRecorder()
		require.NoError(t, a.createToken(me, a.echo.NewContext(tokenReq, tokenRec)))

		cookies := tokenRec.Result().Cookies()
		require.Len(t, cookies, 1)

		req := httptest.NewRequest(http.MethodGet, a.Reverse("user-suggest")+"?username=other", nil)
		req.AddCookie(cookies[0])
		rec := httptest.NewRecorder()

		a.echo.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `value="`+other.Username+`"`)
	})
}

func TestUsernames_EquipmentListShowsUsername(t *testing.T) {
	a := configuredApp(t)

	u := defaultUser(a.db)
	require.NoError(t, u.Save(a.db))

	e := &database.Equipment{UserID: u.ID, Name: "my bike"}
	require.NoError(t, a.db.Create(e).Error)

	_, body := renderAs(t, a, u, a.Reverse("equipment"), a.equipmentHandler)

	assert.Contains(t, body, u.Username)
	assert.Contains(t, body, "my bike")
	assert.Contains(t, body, `name="username"`)
}
