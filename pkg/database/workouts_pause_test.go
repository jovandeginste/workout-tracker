package database

import (
	"os"
	"testing"
	"time"

	"github.com/jovandeginste/workout-tracker/v2/pkg/converters"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMapPointPausedIsNotMoving(t *testing.T) {
	point := MapPoint{
		Distance: 100,
		Duration: 10 * time.Second,
		Paused:   true,
	}

	assert.False(t, point.IsMoving())
}

func TestGpxSegmentBoundaryCreatesPause(t *testing.T) {
	content := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <name>segment test</name>
    <trkseg>
      <trkpt lat="50.0000" lon="4.0000"><time>2025-01-01T08:00:00Z</time></trkpt>
      <trkpt lat="50.0010" lon="4.0000"><time>2025-01-01T08:00:10Z</time></trkpt>
    </trkseg>
    <trkseg>
      <trkpt lat="50.0100" lon="4.0000"><time>2025-01-01T08:10:00Z</time></trkpt>
      <trkpt lat="50.0110" lon="4.0000"><time>2025-01-01T08:10:10Z</time></trkpt>
    </trkseg>
  </trk>
</gpx>`)

	workouts, err := NewWorkout(AnonymousUser(), WorkoutTypeCycling, "", "segment-test.gpx", content)
	require.NoError(t, err)
	require.Len(t, workouts, 1)

	w := workouts[0]
	points := w.Details().Points

	require.Len(t, points, 4)

	// The straight line between the two GPX segments must not be added to the
	// distance. Only the two short segments count.
	assert.InDelta(t, 222.4, w.TotalDistance(), 2)

	require.Len(t, w.Data.Pauses, 1)

	pause := w.Data.Pauses[0]
	assert.Equal(t, SlopeKindPause, pause.Type)
	assert.Equal(t, 1, pause.StartIdx)
	assert.Equal(t, 2, pause.EndIdx)
	assert.InDelta(t, (9*time.Minute + 50*time.Second).Seconds(), pause.Duration.Seconds(), 1)
	assert.True(t, points[2].Paused)
	assert.Zero(t, points[2].Distance)
	assert.InDelta(t, (9*time.Minute + 50*time.Second).Seconds(), points[2].Duration.Seconds(), 0.01)
	assert.InDelta(t, (9*time.Minute + 50*time.Second).Seconds(), w.PauseDuration().Seconds(), 1)
}

func TestFitTimerPausesAreDetected(t *testing.T) {
	content, err := os.ReadFile("testdata/issues/issue-0671-example-ferry.fit")
	require.NoError(t, err)

	workouts, err := NewWorkout(AnonymousUser(), WorkoutTypeCycling, "", "issue-0671-example-ferry.fit", content)
	require.NoError(t, err)
	require.Len(t, workouts, 1)

	w := workouts[0]
	points := w.Details().Points

	assert.InDelta(t, 6787.64, w.TotalDistance(), 0.01)
	assert.InDelta(t, (80*time.Minute + 44*time.Second).Seconds(), w.PauseDuration().Seconds(), 2)
	assert.Greater(t, w.AverageSpeedNoPause(), 4.0)

	require.NotEmpty(t, w.Data.Pauses)

	// The ferry crossing is the long gap between 08:33:50 and 09:29:16.
	var ferry *Segment

	for i := range w.Data.Pauses {
		if w.Data.Pauses[i].Duration >= 55*time.Minute {
			ferry = &w.Data.Pauses[i]

			break
		}
	}

	require.NotNil(t, ferry)
	assert.Equal(t, 559, ferry.StartIdx)
	assert.Equal(t, 560, ferry.EndIdx)
	assert.InDelta(t, (55 * time.Minute).Seconds(), ferry.Duration.Seconds(), 60)
	assert.True(t, points[560].Paused)
	assert.Zero(t, points[560].Distance)
	assert.InDelta(t, (55 * time.Minute).Seconds(), points[560].Duration.Seconds(), 60)

	// Without the device totals, the geometry must also skip the ferry jump.
	// Before pause handling this was about 25.6 km.
	g, err := converters.ParseFit(content)
	require.NoError(t, err)

	data := gpxAsMapData(g, WorkoutTypeCycling, false, true)
	assert.Greater(t, data.TotalDistance, 6000.0)
	assert.Less(t, data.TotalDistance, 7000.0)
	assert.Greater(t, data.PauseDuration, 80*time.Minute)
}
