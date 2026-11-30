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

	"github.com/jovandeginste/workout-tracker/v2/pkg/converters"
	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func createSuggestionWorkout(t *testing.T, a *App, u *database.User, name string, offset float64, day int) *database.Workout {
	t.Helper()

	w := &database.Workout{
		UserID: u.ID,
		Date:   time.Date(2025, 1, day, 10, 0, 0, 0, time.UTC),
		Name:   name,
		Type:   database.WorkoutTypeRunning,
	}
	require.NoError(t, a.db.Create(w).Error)

	points := make([]database.MapPoint, 12)

	for i := range points {
		points[i] = database.MapPoint{
			Lat:           50.85 + offset + float64(i)*0.001,
			Lng:           4.35,
			TotalDistance: float64(i) * 111.32,
		}
	}

	md := &database.MapData{
		WorkoutID: w.ID,
		Center:    database.MapCenter{Lat: points[0].Lat, Lng: points[0].Lng},
		WorkoutData: converters.WorkoutData{
			TotalDistance: points[len(points)-1].TotalDistance,
			TotalDuration: time.Hour,
		},
	}
	require.NoError(t, a.db.Create(md).Error)

	details := &database.MapDataDetails{MapDataID: md.ID, Points: points}
	require.NoError(t, a.db.Create(details).Error)

	return w
}

func TestRouteSegmentSuggestions(t *testing.T) {
	a := configuredApp(t)
	u := createUser(t, a, "owner", "owner", false)

	first := createSuggestionWorkout(t, a, u, "first route", 0, 1)
	second := createSuggestionWorkout(t, a, u, "second route", 0.00005, 2)

	status, body := renderAs(t, a, u, a.Reverse("route-segment-suggestions"), a.routeSegmentSuggestionsHandler)

	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "Common route segments")
	assert.Contains(t, body, "first route")
	assert.Contains(t, body, `id="min-distance-slider"`)
	assert.Contains(t, body, `id="max-distance-slider"`)
	assert.Contains(t, body, `name="max_distance"`)
	assert.Contains(t, body, `name="circular"`)
	assert.Contains(t, body, "Not circular")
	assert.Contains(t, body, a.Reverse("workout-route-segment", first.ID))
	assert.Contains(t, body, "circular=false")
	assert.Contains(t, body, "bidirectional=false")
	assert.NotContains(t, body, a.Reverse("workout-route-segment", second.ID))

	status, body = renderAs(t, a, u, a.Reverse("route-segment-suggestions")+"?circular=not-circular", a.routeSegmentSuggestionsHandler)
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "first route")

	status, body = renderAs(t, a, u, a.Reverse("route-segment-suggestions")+"?circular=circular", a.routeSegmentSuggestionsHandler)
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "No suggestions match the current filter.")
	assert.NotContains(t, body, "first route")

	status, body = renderAs(t, a, u, a.Reverse("route-segment-suggestions")+"?min_distance=5000", a.routeSegmentSuggestionsHandler)

	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "No suggestions match the current filter.")
	assert.NotContains(t, body, "first route")

	status, body = renderAs(t, a, u, a.Reverse("route-segment-suggestions")+"?max_distance=500", a.routeSegmentSuggestionsHandler)

	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "No suggestions match the current filter.")
	assert.NotContains(t, body, "first route")

	existingPoints := make([]database.MapPoint, 12)

	for i := range existingPoints {
		existingPoints[i] = database.MapPoint{
			Lat: 50.85 + float64(i)*0.001,
			Lng: 4.35,
		}
	}

	require.NoError(t, a.db.Create(&database.RouteSegment{Name: "existing segment", Checksum: []byte("existing segment"), Points: existingPoints}).Error)

	status, body = renderAs(t, a, u, a.Reverse("route-segment-suggestions"), a.routeSegmentSuggestionsHandler)

	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "No shared stretches found.")
	assert.NotContains(t, body, a.Reverse("workout-route-segment", first.ID))
}

func TestSuggestionDistanceSteps(t *testing.T) {
	assert.Equal(t, []float64{0, 500}, suggestionDistanceSteps(300))
	assert.Equal(t, []float64{0, 500, 1000}, suggestionDistanceSteps(900))
	assert.Equal(t, []float64{0, 500, 1000, 2000, 3000}, suggestionDistanceSteps(2500))
	assert.Equal(t, []float64{0, 500, 1000, 2000, 4000, 8000, 9000}, suggestionDistanceSteps(8100))
}

func TestCreateRouteSegment_KeepsSuggestionShapeFlags(t *testing.T) {
	a := configuredApp(t)
	u := createUser(t, a, "owner", "owner", false)
	w := createSuggestionWorkout(t, a, u, "first route", 0, 1)

	target := a.Reverse("workout-route-segment", w.ID) + "?start=1&end=12&circular=true&bidirectional=true"
	status, body := renderAs(t, a, u, target, a.workoutsCreateRouteSegmentHandler, echo.PathValue{Name: "id", Value: strconv.FormatUint(w.ID, 10)})

	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `type="checkbox"`)
	assert.Contains(t, body, `id="circular"`)
	assert.Contains(t, body, `id="bidirectional"`)
	assert.Contains(t, body, "checked")

	form := url.Values{
		"name":          {"segment"},
		"start":         {"1"},
		"end":           {"12"},
		"circular":      {"true"},
		"bidirectional": {"true"},
	}

	req := httptest.NewRequest(http.MethodPost, a.Reverse("workout-route-segment-create", w.ID), strings.NewReader(form.Encode()))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationForm)
	rec := httptest.NewRecorder()

	c := a.echo.NewContext(req, rec)
	a.setContext(c)
	a.setCurrentUser(c, u)
	c.SetRequest(c.Request().WithContext(context.WithValue(c.Request().Context(), "user_info", u)))
	c.SetPathValues(echo.PathValues{{Name: "id", Value: strconv.FormatUint(w.ID, 10)}})

	s := sessionLoadAndSave(a.sessionManager)
	require.NoError(t, s(a.workoutsCreateRouteSegmentFromWorkoutHandler)(c))
	assert.Equal(t, http.StatusFound, rec.Code)

	var segment database.RouteSegment
	require.NoError(t, a.db.First(&segment).Error)
	assert.True(t, segment.Circular)
	assert.True(t, segment.Bidirectional)
}
