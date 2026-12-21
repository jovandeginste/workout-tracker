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
