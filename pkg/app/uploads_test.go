package app

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type uploadFile struct {
	name, content string
}

func uploadGPX(day int) string {
	return strings.ReplaceAll(
		testGPX,
		"2025-01-03T10:00:00Z",
		fmt.Sprintf("2025-01-%02dT10:00:00Z", day),
	)
}

func uploadAs(t *testing.T, a *App, u *database.User, target string, fields map[string]string, files []uploadFile) (*httptest.ResponseRecorder, []*http.Cookie) {
	t.Helper()

	tokenReq := httptest.NewRequest(http.MethodGet, "/", nil)
	tokenRec := httptest.NewRecorder()
	require.NoError(t, a.createToken(u, a.echo.NewContext(tokenReq, tokenRec)))
	tokenCookies := tokenRec.Result().Cookies()
	require.NotEmpty(t, tokenCookies)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, value := range fields {
		require.NoError(t, writer.WriteField(key, value))
	}

	for _, file := range files {
		part, err := writer.CreateFormFile("file", file.name)
		require.NoError(t, err)
		_, err = part.Write([]byte(file.content))
		require.NoError(t, err)
	}

	require.NoError(t, writer.Close())

	req := httptest.NewRequest(http.MethodPost, target, &body)
	req.Header.Set(echo.HeaderContentType, writer.FormDataContentType())

	for _, cookie := range tokenCookies {
		req.AddCookie(cookie)
	}

	rec := httptest.NewRecorder()
	a.echo.ServeHTTP(rec, req)

	cookies := append([]*http.Cookie{}, tokenCookies...)
	cookies = append(cookies, responseCookies(rec)...)

	return rec, cookies
}

func uploadedPageBody(t *testing.T, a *App, target string, fields map[string]string, files []uploadFile) string {
	t.Helper()

	u := createUserWithProfile(t, a, "uploader")

	rec, cookies := uploadAs(t, a, u, target, fields, files)
	require.Equal(t, http.StatusFound, rec.Code)

	pageReq := httptest.NewRequest(http.MethodGet, rec.Header().Get("Location"), nil)
	for _, cookie := range cookies {
		pageReq.AddCookie(cookie)
	}

	pageRec := httptest.NewRecorder()
	a.echo.ServeHTTP(pageRec, pageReq)
	require.Equal(t, http.StatusOK, pageRec.Code)

	return pageRec.Body.String()
}

func TestWorkoutUploadCreatesToastPerAlert(t *testing.T) {
	t.Run("errors", func(t *testing.T) {
		a := configuredApp(t)

		body := uploadedPageBody(
			t,
			a,
			a.Reverse("workouts-create"),
			map[string]string{"type": "running"},
			[]uploadFile{
				{name: "first.gpx", content: "not a gpx file"},
				{name: "second.gpx", content: "also not a gpx file"},
			},
		)

		assert.Equal(t, 2, strings.Count(body, `class="alert-card alert-card-error"`))
		assert.NotContains(t, body, "Encountered 2 problems")
	})

	t.Run("notices", func(t *testing.T) {
		a := configuredApp(t)

		body := uploadedPageBody(
			t,
			a,
			a.Reverse("workouts-create"),
			map[string]string{"type": "running"},
			[]uploadFile{
				{name: "first.gpx", content: uploadGPX(3)},
				{name: "second.gpx", content: uploadGPX(4)},
			},
		)

		assert.Equal(t, 2, strings.Count(body, `class="alert-card alert-card-success"`))
		assert.Contains(t, body, `data-label-dismiss-success="Dismiss successes"`)
		assert.Contains(t, body, `data-label-dismiss-notifications="Dismiss notifications"`)
		assert.NotContains(t, body, "Added 2 new workouts")
	})
}

func TestRouteSegmentUploadCreatesToastPerAlert(t *testing.T) {
	t.Run("errors", func(t *testing.T) {
		a := configuredApp(t)

		body := uploadedPageBody(
			t,
			a,
			a.Reverse("route-segments-create"),
			nil,
			[]uploadFile{
				{name: "first.gpx", content: "not a gpx file"},
				{name: "second.gpx", content: "also not a gpx file"},
			},
		)

		assert.Equal(t, 2, strings.Count(body, `class="alert-card alert-card-error"`))
		assert.NotContains(t, body, "Encountered 2 problems")
	})

	t.Run("notices", func(t *testing.T) {
		a := configuredApp(t)

		body := uploadedPageBody(
			t,
			a,
			a.Reverse("route-segments-create"),
			nil,
			[]uploadFile{
				{name: "first.gpx", content: uploadGPX(3)},
				{name: "second.gpx", content: uploadGPX(4)},
			},
		)

		assert.Equal(t, 2, strings.Count(body, `class="alert-card alert-card-success"`))
		assert.NotContains(t, body, "Added 2 new route segments")
	})
}
