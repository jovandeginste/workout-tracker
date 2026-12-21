package user

import (
	"testing"
	"time"

	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBodyData_Metric(t *testing.T) {
	body := BodyData{WeightUnit: "kg", HeightUnit: "cm"}

	assert.Equal(t, 1.0, body.WeightFactor())
	assert.Equal(t, "78.5", body.Weight(78.5))
	assert.Equal(t, "+0.4", body.WeightDelta(0.4))
	assert.Equal(t, "-1.2", body.WeightDelta(-1.2))
	assert.Equal(t, "82.0", body.Length(82))
	assert.Equal(t, "0.48", body.Ratio(0.48))
}

func TestBodyData_Imperial(t *testing.T) {
	body := BodyData{WeightUnit: "lbs", HeightUnit: "in"}

	assert.InDelta(t, 2.2046, body.WeightFactor(), 0.001)
	assert.Equal(t, "173.1", body.Weight(78.5))
	assert.Equal(t, "+0.9", body.WeightDelta(0.4))
	assert.Equal(t, "32.3", body.Length(82))
}

func TestBodyChartPoints(t *testing.T) {
	date := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)

	points := BodyChartPoints([]database.BodyPoint{
		{Date: date, Value: 78.456},
	}, 2.2046)

	require.Len(t, points, 1)
	assert.Equal(t, float64(date.UnixMilli()), points[0][0])
	assert.InDelta(t, 172.96, points[0][1], 0.001)
}

func TestBodyChangeSeries(t *testing.T) {
	date := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)

	series := BodyChangeSeries([]*database.BodySeries{
		{
			User:   &database.User{UserData: database.UserData{Username: "jo"}},
			Points: []database.BodyPoint{{Date: date, Value: -2.5}},
		},
		{
			User:   nil,
			Points: []database.BodyPoint{{Date: date, Value: -2.5}},
		},
		{
			User:   &database.User{UserData: database.UserData{Username: "empty"}},
			Points: nil,
		},
	})

	require.Len(t, series, 1)
	assert.Equal(t, "jo", series[0].Name)
	assert.Equal(t, [][2]float64{{float64(date.UnixMilli()), -2.5}}, series[0].Data)
}

func TestBodyData_HasComparison(t *testing.T) {
	assert.False(t, BodyData{}.HasComparison())
	assert.False(t, BodyData{Comparison: []*database.BodySeries{{}}}.HasComparison())
	assert.True(t, BodyData{Comparison: []*database.BodySeries{{}, {}}}.HasComparison())
}

func TestLineTypes(t *testing.T) {
	assert.Equal(t, []string{"line", "line"}, LineTypes(2))
	assert.Empty(t, LineTypes(0))
}
