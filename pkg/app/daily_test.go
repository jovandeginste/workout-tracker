package app

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/datatypes"
)

func TestRoute_DailyBodyMetrics(t *testing.T) {
	a := configuredApp(t)

	u := defaultUser(a.db)
	require.NoError(t, u.Save(a.db))

	now := time.Now()

	measurements := []*database.Measurement{
		{UserID: u.ID, Date: datatypes.Date(now.AddDate(0, 0, -10)), Weight: 80, Height: 180},
		{UserID: u.ID, Date: datatypes.Date(now.AddDate(0, 0, -3)), Weight: 78, Waist: 90},
	}

	for _, m := range measurements {
		require.NoError(t, m.Save(a.db))
	}

	c, rec := newTestContext(t, a, a.Reverse("daily"), u)

	s := sessionLoadAndSave(a.sessionManager)
	require.NoError(t, s(a.dailyHandler)(c))
	require.Equal(t, http.StatusOK, rec.Code)

	body := rec.Body.String()

	// The trend chart and the waist chart are rendered as web components.
	assert.Contains(t, body, `id="body-content"`)
	assert.Contains(t, body, "<wt-body-chart")
	assert.Contains(t, body, "Waist")

	// The current weight, the trend and the waist ratio are in the summary.
	assert.Contains(t, body, "78.0")
	assert.Contains(t, body, "0.50")
	assert.Contains(t, body, "increased ratio")
}

func TestRoute_DailyBodyMetricsWithoutMeasurements(t *testing.T) {
	a := configuredApp(t)

	u := defaultUser(a.db)
	require.NoError(t, u.Save(a.db))

	c, rec := newTestContext(t, a, a.Reverse("daily"), u)

	s := sessionLoadAndSave(a.sessionManager)
	require.NoError(t, s(a.dailyHandler)(c))
	require.Equal(t, http.StatusOK, rec.Code)

	body := rec.Body.String()

	assert.Contains(t, body, "No measurements in this period.")
	assert.NotContains(t, body, "<wt-body-chart")
}

func TestRoute_DailyBodyMetricsComparison(t *testing.T) {
	a := configuredApp(t)

	me := defaultUser(a.db)
	require.NoError(t, me.Save(a.db))

	other := &database.User{
		UserData:    database.UserData{Username: "other", Name: "Other", Active: true},
		UserSecrets: database.UserSecrets{Password: "my-password"},
	}
	other.SetDB(a.db)
	require.NoError(t, other.Save(a.db))

	other.Profile.UserID = other.ID
	other.Profile.ShareMeasurements = true
	require.NoError(t, other.Profile.Save(a.db))

	now := time.Now()

	for _, m := range []*database.Measurement{
		{UserID: me.ID, Date: datatypes.Date(now.AddDate(0, 0, -10)), Weight: 80},
		{UserID: me.ID, Date: datatypes.Date(now.AddDate(0, 0, -3)), Weight: 78},
		{UserID: other.ID, Date: datatypes.Date(now.AddDate(0, 0, -10)), Weight: 60},
		{UserID: other.ID, Date: datatypes.Date(now.AddDate(0, 0, -3)), Weight: 61},
	} {
		require.NoError(t, m.Save(a.db))
	}

	c, rec := newTestContext(t, a, a.Reverse("daily"), me)

	s := sessionLoadAndSave(a.sessionManager)
	require.NoError(t, s(a.dailyHandler)(c))
	require.Equal(t, http.StatusOK, rec.Code)

	body := rec.Body.String()

	// Two users with a trend each, so the comparison chart shows up.
	assert.Contains(t, body, "Comparison")
	assert.Contains(t, body, `&#34;name&#34;:&#34;other&#34;`)
}

func dailyRequest(t *testing.T, a *App, u *database.User, method, target string, form url.Values, htmx bool, pathValues echo.PathValues) (*echo.Context, *httptest.ResponseRecorder) {
	t.Helper()

	var body *strings.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	} else {
		body = strings.NewReader("")
	}

	req := httptest.NewRequest(method, target, body)
	if form != nil {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationForm)
	}

	if htmx {
		req.Header.Set("HX-Request", "true")
	}

	rec := httptest.NewRecorder()
	c := a.echo.NewContext(req, rec)
	a.setContext(c)
	a.setCurrentUser(c, u)
	if len(pathValues) > 0 {
		c.SetPathValues(pathValues)
	}

	return c, rec
}

func TestRoute_DailyMeasurementHTMXUpsert(t *testing.T) {
	a := configuredApp(t)

	u := defaultUser(a.db)
	require.NoError(t, u.Save(a.db))

	today := time.Now().In(u.Timezone()).Format("2006-01-02")
	s := sessionLoadAndSave(a.sessionManager)

	submit := func(weight string) *httptest.ResponseRecorder {
		form := url.Values{
			"date":   {today},
			"weight": {weight},
			"height": {"180"},
			"waist":  {"90"},
			"steps":  {"1000"},
			"count":  {"20"},
			"since":  {"1 month"},
		}

		c, rec := dailyRequest(t, a, u, http.MethodPost, a.Reverse("daily-update"), form, true, nil)
		require.NoError(t, s(a.dailyUpdateHandler)(c))
		assert.Equal(t, http.StatusOK, rec.Code)

		return rec
	}

	body := submit("80").Body.String()
	assert.Contains(t, body, `id="daily-content"`)
	assert.Contains(t, body, "80.0")

	body = submit("75").Body.String()
	assert.Contains(t, body, "75.0")

	var measurements []*database.Measurement
	require.NoError(t, a.db.Where("user_id = ?", u.ID).Find(&measurements).Error)
	require.Len(t, measurements, 1)
	assert.InDelta(t, 75, measurements[0].Weight, 0.01)
}

func TestRoute_DailyMeasurementDeleteModalHTMX(t *testing.T) {
	a := configuredApp(t)

	u := defaultUser(a.db)
	require.NoError(t, u.Save(a.db))

	m := &database.Measurement{UserID: u.ID, Date: datatypes.Date(time.Now()), Weight: 80}
	require.NoError(t, m.Save(a.db))

	// The measurements page loads the modal container and the modal trigger.
	c, rec := newTestContext(t, a, a.Reverse("daily"), u)
	s := sessionLoadAndSave(a.sessionManager)
	require.NoError(t, s(a.dailyHandler)(c))
	require.Equal(t, http.StatusOK, rec.Code)

	page := rec.Body.String()
	assert.Contains(t, page, `id="modal-container"`)
	assert.Contains(t, page, a.Reverse("daily-delete-confirm", m.DateString()))
	assert.NotContains(t, page, "hx-confirm")

	pathValues := echo.PathValues{{Name: "date", Value: m.DateString()}}

	c, rec = dailyRequest(t, a, u, http.MethodGet, a.Reverse("daily-delete-confirm", m.DateString()), nil, true, pathValues)
	require.NoError(t, s(a.dailyDeleteConfirmHandler)(c))
	require.Equal(t, http.StatusOK, rec.Code)

	modal := rec.Body.String()
	assert.Contains(t, modal, `id="modalConfirmDelete"`)
	assert.Contains(t, modal, a.Reverse("daily-delete", m.DateString()))

	c, rec = dailyRequest(t, a, u, http.MethodPost, a.Reverse("daily-delete", m.DateString()), url.Values{}, true, pathValues)
	require.NoError(t, s(a.dailyDeleteHandler)(c))
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Empty(t, rec.Header().Get("Hx-Redirect"))
	assert.Contains(t, rec.Body.String(), `id="daily-content"`)
	assert.Contains(t, rec.Body.String(), `id="modal-container"`)
	assert.Contains(t, rec.Body.String(), "No measurements found")

	var count int64
	require.NoError(t, a.db.Model(&database.Measurement{}).Where("user_id = ?", u.ID).Count(&count).Error)
	assert.Zero(t, count)
}
