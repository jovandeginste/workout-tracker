package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUpdateExtraMetricsIgnoresAllZeroMetrics(t *testing.T) {
	points := []MapPoint{
		{ExtraMetrics: ExtraMetrics{
			"heart-rate":          0,
			"cadence":             0,
			"elevation":           0,
			"trackpointextension": 0,
		}},
		{ExtraMetrics: ExtraMetrics{"speed": 4.2}},
	}

	m := &MapData{Details: &MapDataDetails{Points: points}}
	m.UpdateExtraMetrics()

	assert.Equal(t, []string{"speed"}, m.ExtraMetrics)
	assert.NotContains(t, m.Details.Points[0].ExtraMetrics, "heart-rate")
}

func TestUpdateExtraMetricsKeepsMeaningfulHeartRate(t *testing.T) {
	points := []MapPoint{
		{ExtraMetrics: ExtraMetrics{"heart-rate": 0}},
		{ExtraMetrics: ExtraMetrics{"heart-rate": 142}},
	}

	m := &MapData{Details: &MapDataDetails{Points: points}}
	m.UpdateExtraMetrics()

	assert.Equal(t, []string{"heart-rate"}, m.ExtraMetrics)
	assert.NotContains(t, m.Details.Points[0].ExtraMetrics, "heart-rate")
	assert.Equal(t, 142.0, m.Details.Points[1].ExtraMetrics.Get("heart-rate"))
}

func TestUpdateExtraMetricsKeepsZeroCadenceWithRealReadings(t *testing.T) {
	points := []MapPoint{
		{ExtraMetrics: ExtraMetrics{"cadence": 0}},
		{ExtraMetrics: ExtraMetrics{"cadence": 80}},
	}

	m := &MapData{Details: &MapDataDetails{Points: points}}
	m.UpdateExtraMetrics()

	assert.Equal(t, []string{"cadence"}, m.ExtraMetrics)
	assert.Equal(t, 0.0, m.Details.Points[0].ExtraMetrics.Get("cadence"))
}
