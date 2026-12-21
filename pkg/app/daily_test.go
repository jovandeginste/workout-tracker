package app

import (
	"net/http"
	"testing"
	"time"

	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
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
