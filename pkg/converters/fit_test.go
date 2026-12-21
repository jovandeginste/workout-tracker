package converters

import (
	"bytes"
	"testing"
	"time"

	"github.com/muktihari/fit/encoder"
	"github.com/muktihari/fit/profile/filedef"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/spf13/cast"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tkrajina/gpxgo/gpx"
)

func parseFitActivity(t *testing.T, manufacturer typedef.Manufacturer, altitudes []float64) []gpx.GPXPoint {
	t.Helper()

	start := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	act := filedef.NewActivity()
	act.FileId.Manufacturer = manufacturer
	act.FileId.TimeCreated = start

	for i, altitude := range altitudes {
		act.Records = append(act.Records, mesgdef.NewRecord(nil).
			SetTimestamp(start.Add(time.Duration(i)*time.Second)).
			SetPositionLatDegrees(51+float64(i)*0.00001).
			SetPositionLongDegrees(4).
			SetEnhancedAltitudeScaled(altitude))
	}

	end := start.Add(time.Duration(len(altitudes)-1) * time.Second)
	act.Sessions = append(act.Sessions, mesgdef.NewSession(nil).
		SetTimestamp(end).SetStartTime(start).SetSport(typedef.SportRunning).
		SetTotalElapsedTimeScaled(float64(len(altitudes)-1)).
		SetTotalTimerTimeScaled(float64(len(altitudes)-1)))
	act.Activity = mesgdef.NewActivity(nil).SetTimestamp(end).SetNumSessions(1)

	f := act.ToFIT(nil)
	var buf bytes.Buffer
	require.NoError(t, encoder.New(&buf).Encode(&f))

	g, err := ParseFit(buf.Bytes())
	require.NoError(t, err)
	require.Len(t, g.Tracks, 1)
	require.Len(t, g.Tracks[0].Segments, 1)

	return g.Tracks[0].Segments[0].Points
}

func pointExtensionValue(t *testing.T, p gpx.GPXPoint, key string) float64 {
	t.Helper()

	for _, node := range p.Extensions.Nodes {
		if node.XMLName.Local == key {
			value, err := cast.ToFloat64E(node.Data)
			require.NoError(t, err)

			return value
		}
	}

	t.Fatalf("extension %q not found", key)

	return 0
}

func TestParseFitMergesDuplicateTimestampRecords(t *testing.T) {
	start := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	act := filedef.NewActivity()
	act.FileId.Manufacturer = typedef.ManufacturerStrava
	act.FileId.TimeCreated = start

	first := start.Add(time.Minute)
	second := first.Add(10 * time.Second)

	// Some devices export two records per timestamp: one with position and
	// speed, and one with the cumulative distance.
	act.Records = []*mesgdef.Record{
		mesgdef.NewRecord(nil).SetTimestamp(first).
			SetPositionLatDegrees(51).SetPositionLongDegrees(4).
			SetEnhancedSpeedScaled(2.5),
		mesgdef.NewRecord(nil).SetTimestamp(first).SetDistanceScaled(0),
		mesgdef.NewRecord(nil).SetTimestamp(second).
			SetPositionLatDegrees(51.0001).SetPositionLongDegrees(4).
			SetEnhancedSpeedScaled(2.5),
		mesgdef.NewRecord(nil).SetTimestamp(second).SetDistanceScaled(25),
	}

	act.Sessions = append(act.Sessions, mesgdef.NewSession(nil).
		SetTimestamp(second).SetStartTime(first).SetSport(typedef.SportRunning).
		SetTotalElapsedTimeScaled(10).SetTotalTimerTimeScaled(10).
		SetTotalDistanceScaled(25))
	act.Activity = mesgdef.NewActivity(nil).SetTimestamp(second).SetNumSessions(1)

	f := act.ToFIT(nil)
	var buf bytes.Buffer
	require.NoError(t, encoder.New(&buf).Encode(&f))

	g, err := ParseFit(buf.Bytes())
	require.NoError(t, err)
	require.Len(t, g.Tracks, 1)
	require.Len(t, g.Tracks[0].Segments, 1)

	points := g.Tracks[0].Segments[0].Points
	require.Len(t, points, 2)

	assert.Equal(t, first, points[0].Timestamp)
	assert.InDelta(t, 51, points[0].Latitude, 0.00001)
	assert.InDelta(t, 4, points[0].Longitude, 0.00001)
	assert.InDelta(t, 2.5, pointExtensionValue(t, points[0], "speed"), 0.001)
	assert.InDelta(t, 0, pointExtensionValue(t, points[0], "distance"), 0.001)

	assert.Equal(t, second, points[1].Timestamp)
	assert.InDelta(t, 51.0001, points[1].Latitude, 0.00001)
	assert.InDelta(t, 4, points[1].Longitude, 0.00001)
	assert.InDelta(t, 2.5, pointExtensionValue(t, points[1], "speed"), 0.001)
	assert.InDelta(t, 25, pointExtensionValue(t, points[1], "distance"), 0.001)
}

func TestParseFitSmoothsStravaElevationNoise(t *testing.T) {
	altitudes := []float64{50, 20, 50, 20, 50, 20, 50, 20, 50, 20, 50}

	strava := parseFitActivity(t, typedef.ManufacturerStrava, altitudes)
	require.Len(t, strava, len(altitudes))

	expected := 0.0
	for _, altitude := range altitudes {
		expected += altitude
	}
	expected /= float64(len(altitudes))

	for _, point := range strava {
		require.True(t, point.Elevation.NotNull())
		assert.InDelta(t, expected, point.Elevation.Value(), 0.001)
	}

	garmin := parseFitActivity(t, typedef.ManufacturerGarmin, altitudes)
	require.Len(t, garmin, len(altitudes))

	for i, point := range garmin {
		require.True(t, point.Elevation.NotNull())
		assert.InDelta(t, altitudes[i], point.Elevation.Value(), 0.001)
	}
}
