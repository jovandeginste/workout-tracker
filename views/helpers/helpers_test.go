package helpers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/invopop/ctxi18n"
	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
	apptranslations "github.com/jovandeginste/workout-tracker/v2/translations"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBoolToHTML(t *testing.T) {
	assert.Equal(t, `<i class="text-green-500 icon-[fa-solid--check]"></i>`, BoolToHTML(true))
	assert.Equal(t, `<i class="text-rose-500 icon-[fa-solid--times]"></i>`, BoolToHTML(false))
}

func userLinkContext() context.Context {
	e := echo.New()

	_, _ = e.AddRoute(echo.Route{
		Method:  http.MethodGet,
		Path:    "/users/:id",
		Name:    "user-show",
		Handler: func(*echo.Context) error { return nil },
	})

	return context.WithValue(context.Background(), "echo", e)
}

func TestWorkoutTypesByCount_KeepsOtherUmbrella(t *testing.T) {
	custom := database.CustomWorkoutType("alpine climbing")
	types := WorkoutTypesByCount(map[database.WorkoutType]int{
		database.WorkoutTypeRunning: 3,
		custom:                      2,
	})

	assert.Equal(t, []database.WorkoutType{
		database.WorkoutTypeRunning,
		database.WorkoutTypeOther,
		custom,
	}, types)
}

func TestWorkoutTypesByCount_OmitsOtherWithoutWorkouts(t *testing.T) {
	types := WorkoutTypesByCount(map[database.WorkoutType]int{
		database.WorkoutTypeRunning: 1,
	})

	assert.Equal(t, []database.WorkoutType{database.WorkoutTypeRunning}, types)
}

func TestWorkoutTypeFilterName(t *testing.T) {
	require.NoError(t, ctxi18n.LoadWithDefault(apptranslations.FS(), "en"))

	ctx, err := ctxi18n.WithLocale(context.Background(), "en")
	require.NoError(t, err)

	assert.Equal(t, "other: alpine climbing", WorkoutTypeFilterName(ctx, database.CustomWorkoutType("alpine climbing")))
	assert.Equal(t, "running", WorkoutTypeFilterName(ctx, database.WorkoutTypeRunning))
}

func TestUserLink(t *testing.T) {
	ctx := userLinkContext()

	render := func(u *database.User) string {
		t.Helper()

		var b strings.Builder

		require.NoError(t, UserLink(u).Render(ctx, &b))

		return b.String()
	}

	t.Run("it renders nothing without a user", func(t *testing.T) {
		assert.Empty(t, render(nil))
	})

	t.Run("it renders nothing for a user without an ID", func(t *testing.T) {
		assert.Empty(t, render(&database.User{UserData: database.UserData{Username: "no-id"}}))
	})

	t.Run("it links the name of the user, with the username as tooltip", func(t *testing.T) {
		u := &database.User{UserData: database.UserData{Username: "jo@dwarfy.be", Name: "Jo Vandeginste"}}
		u.ID = 42

		body := render(u)

		assert.Contains(t, body, `href="/users/42"`)
		assert.Contains(t, body, `title="jo@dwarfy.be"`)
		assert.Contains(t, body, "Jo Vandeginste")
		assert.NotContains(t, body, "return")
	})

	t.Run("it falls back to the username without a name", func(t *testing.T) {
		u := &database.User{UserData: database.UserData{Username: "jo"}}
		u.ID = 42

		body := render(u)

		assert.Contains(t, body, `href="/users/42"`)
		assert.Contains(t, body, `title="jo"`)
		assert.GreaterOrEqual(t, strings.Count(body, "jo"), 2)
	})
}

func TestIsIOS(t *testing.T) {
	ctxWithUA := func(ua string) context.Context {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("User-Agent", ua)

		return context.WithValue(context.Background(), "request", req)
	}

	t.Run("desktop browsers are not iOS", func(t *testing.T) {
		assert.False(t, IsIOS(ctxWithUA("Mozilla/5.0 (X11; Linux x86_64) Gecko/20100101 Firefox/130.0")))
	})

	t.Run("iOS browsers are iOS", func(t *testing.T) {
		for _, ua := range []string{
			"Mozilla/5.0 (iPhone; CPU iPhone OS 18_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.4 Mobile/15E148 Safari/604.1",
			"Mozilla/5.0 (iPhone; CPU iPhone OS 18_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/126.0.6478.153 Mobile/15E148 Safari/604.1",
			"Mozilla/5.0 (iPad; CPU OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1",
		} {
			assert.True(t, IsIOS(ctxWithUA(ua)))
		}
	})

	t.Run("without a request it is not iOS", func(t *testing.T) {
		assert.False(t, IsIOS(context.Background()))
	})
}
