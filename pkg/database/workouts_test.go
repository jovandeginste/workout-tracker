package database

import (
	"archive/zip"
	"bytes"
	"testing"
	"time"

	"github.com/jovandeginste/workout-tracker/v2/pkg/geocoder"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tkrajina/gpxgo/gpx"
)

func init() { //nolint:gochecknoinits
	goOffline()
}

func goOffline() {
	geocoder.ForceOffline()
}

func TestNewWorkout_RejectsCustomType(t *testing.T) {
	_, err := NewWorkout(defaultUser(), CustomWorkoutType("climbing"), "", "file.gpx", nil)
	require.Error(t, err)
}

func defaultWorkout(t *testing.T) *Workout {
	t.Helper()

	if gpxFS == nil {
		populateGPXFS()
	}

	u := defaultUser()
	f1, err := gpxFS.ReadFile("sample1.gpx")
	require.NoError(t, err)

	w, err := NewWorkout(
		u,
		WorkoutTypeAutoDetect,
		"some notes",
		"file.gpx",
		f1,
	)

	require.NoError(t, err)
	assert.Len(t, w, 1)

	return w[0]
}

func TestWorkoutTypeFromGPXMetadata(t *testing.T) {
	tests := []struct {
		name      string
		trackName string
		trackType string
		dataName  string
		expected  WorkoutType
		found     bool
	}{
		{name: "track type", trackType: "cycling", expected: WorkoutTypeCycling, found: true},
		{name: "track name", trackName: "Skiing", expected: WorkoutTypeSkiing, found: true},
		{name: "workout name", dataName: "Running 2024-05-01", expected: WorkoutTypeRunning, found: true},
		{name: "unknown", trackName: "Activity", dataName: "Activity", expected: WorkoutTypeAutoDetect},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := &gpx.GPX{
				Tracks: []gpx.GPXTrack{{Name: tt.trackName, Type: tt.trackType}},
			}

			workoutType, found := workoutTypeFromGPXMetadata(g, tt.dataName)

			assert.Equal(t, tt.expected, workoutType)
			assert.Equal(t, tt.found, found)
		})
	}
}

func TestWorkout_ParseWithType(t *testing.T) {
	u := defaultUser()
	f1, err := gpxFS.ReadFile("sample1.gpx")
	require.NoError(t, err)

	w, err := NewWorkout(
		u,
		WorkoutTypeWalking,
		"some notes",
		"file.gpx",
		f1,
	)

	require.NoError(t, err)

	assert.NotNil(t, w)
	assert.Len(t, w, 1)
	assert.Equal(t, WorkoutTypeWalking, w[0].Type)
}

func TestWorkout_Parse(t *testing.T) {
	w := defaultWorkout(t)

	assert.NotNil(t, w)
	assert.Equal(t, WorkoutTypeRunning, w.Type)
	assert.Equal(t, "Garmin Connect", w.Data.Creator)
	assert.Equal(t, "some notes", w.Notes)
	assert.InDelta(t, 39, w.Data.Center.Lat, 1)
	assert.InDelta(t, -77, w.Data.Center.Lng, 1)

	assert.Len(t, w.Data.Details.Points, 206)
	assert.InDelta(t, 3125, w.Data.TotalDistance, 1)
	assert.InDelta(t, 3096, w.Data.TotalDistance2D, 1)
	assert.InDelta(t, 3.297, w.Data.AverageSpeed, 0.01)
	assert.InDelta(t, 3.297, w.Data.AverageSpeedNoPause, 0.01)
	assert.Equal(t, "Some name", w.Name)
	assert.Nil(t, w.Data.Address)
}

func TestWorkout_UpdateData(t *testing.T) {
	db := createMemoryDB(t)
	w := defaultWorkout(t)

	require.NoError(t, w.Save(db))

	ud := w.UpdatedAt
	d := w.Data
	assert.NotZero(t, d.Details.MapDataID)
	assert.NotZero(t, w.Data.Details.MapDataID)

	d.CalculateSlopes(w.Type)

	w.setData(dummyMapData())
	require.NoError(t, w.Save(db))

	assert.NotEqual(t, d, w.Data)
	assert.NotEqual(t, ud, w.UpdatedAt)
	ud = w.UpdatedAt

	require.NoError(t, w.UpdateData(db))
	assert.Equal(t, d.Details.Points, w.Data.Details.Points)
	assert.NotEqual(t, ud, w.UpdatedAt)
}

func TestWorkout_IgnoreElevation(t *testing.T) {
	populateGPXFS()

	db := createMemoryDB(t)
	w := defaultWorkout(t)

	require.NoError(t, w.Save(db))
	require.False(t, w.IgnoreElevation)

	distance3D := w.TotalDistance()
	distance2D := w.TotalDistance2D()
	up := w.TotalUp()

	require.Greater(t, distance3D, distance2D)
	require.Greater(t, up, 0.0)

	w.SetIgnoreElevation(true)
	require.True(t, w.Dirty)

	require.NoError(t, w.UpdateData(db))
	assert.InDelta(t, distance2D, w.TotalDistance(), 0.001)
	assert.InDelta(t, w.TotalDistance2D(), w.TotalDistance(), 0.001)
	assert.Zero(t, w.TotalUp())
	assert.Zero(t, w.TotalDown())
	assert.False(t, w.HasElevation())
	assert.Empty(t, w.Data.Climbs)

	w.SetIgnoreElevation(false)
	require.True(t, w.Dirty)

	require.NoError(t, w.UpdateData(db))
	assert.InDelta(t, distance3D, w.TotalDistance(), 0.001)
	assert.Greater(t, w.TotalUp(), 0.0)
}

func TestWorkout_IgnoreElevationStatistics(t *testing.T) {
	populateGPXFS()

	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	f, err := gpxFS.ReadFile("sample1.gpx")
	require.NoError(t, err)

	workouts, err := NewWorkout(u, WorkoutTypeRunning, "", "sample1.gpx", f)
	require.NoError(t, err)
	require.Len(t, workouts, 1)

	w := workouts[0]
	require.NoError(t, w.Save(db))

	w.SetIgnoreElevation(true)
	require.NoError(t, w.UpdateData(db))

	totals, err := u.GetTotals(WorkoutTypeRunning, u)
	require.NoError(t, err)
	assert.InDelta(t, w.TotalDistance2D(), totals.Distance, 0.001)
	assert.Zero(t, totals.Up)
}

func TestWorkout_SaveAndGet(t *testing.T) {
	db := createMemoryDB(t)
	w := defaultWorkout(t)

	assert.Zero(t, w.UpdatedAt)
	require.NoError(t, w.Save(db))
	assert.NotZero(t, w.UpdatedAt)

	newW, err := GetWorkoutDetails(db, w.ID)
	require.NoError(t, err)
	assert.Equal(t, w.ID, newW.ID)
	assert.Equal(t, w.Data.Details.Points, newW.Data.Details.Points)
}

func TestWorkout_Recreate(t *testing.T) {
	db := createMemoryDB(t)
	w := defaultWorkout(t)

	assert.Zero(t, w.UpdatedAt)
	require.NoError(t, w.Save(db))
	assert.NotZero(t, w.UpdatedAt)

	require.NoError(t, w.Delete(db))

	ws, err := GetWorkouts(db)
	require.NoError(t, err)
	assert.Empty(t, ws)

	require.NoError(t, w.Save(db))

	ws, err = GetWorkouts(db)
	require.NoError(t, err)
	assert.Len(t, ws, 1)
}

func TestGetWorkouts_SkipsTrackPoints(t *testing.T) {
	db := createMemoryDB(t)
	w := defaultWorkout(t)

	require.NoError(t, w.Save(db))

	ws, err := GetWorkouts(db)
	require.NoError(t, err)
	require.Len(t, ws, 1)
	require.NotNil(t, ws[0].Data)
	assert.Nil(t, ws[0].Data.Details, "a list must not load the track points")
	assert.NotZero(t, ws[0].TotalDistance())

	details, err := GetWorkoutDetails(db, w.ID)
	require.NoError(t, err)
	require.NotNil(t, details.Data.Details)
	assert.NotEmpty(t, details.Data.Details.Points)
}

func TestMaxSpeedForPoints_UsesDistanceWindow(t *testing.T) {
	points := []MapPoint{
		{TotalDistance2D: 0, TotalDuration: 0},
		{TotalDistance2D: 1, TotalDuration: time.Second},
		{TotalDistance2D: 2, TotalDuration: time.Second + 100*time.Millisecond},
		{TotalDistance2D: 22, TotalDuration: 21*time.Second + 100*time.Millisecond},
		{TotalDistance2D: 42, TotalDuration: 41*time.Second + 100*time.Millisecond},
	}

	assert.InDelta(t, 1.81, maxSpeedForPoints(points, 1), 0.01)
	assert.InDelta(t, 1.0, maxSpeedForPoints(points, 20), 0.01)
}

func TestNewWorkout_ZipDetectsEachWorkoutType(t *testing.T) {
	track := func(kind string) string {
		return `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1"><trk><name>` + kind + `</name><type>` + kind + `</type><trkseg>
<trkpt lat="51.0000" lon="4.0000"><time>2026-10-05T07:00:00Z</time></trkpt>
<trkpt lat="51.0100" lon="4.0000"><time>2026-10-05T07:05:00Z</time></trkpt>
</trkseg></trk></gpx>`
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, kind := range []string{"running", "cycling"} {
		f, err := zw.Create(kind + ".gpx")
		require.NoError(t, err)
		_, err = f.Write([]byte(track(kind)))
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())

	w, err := NewWorkout(defaultUser(), WorkoutTypeAutoDetect, "", "both.zip", buf.Bytes())
	require.NoError(t, err)
	require.Len(t, w, 2)
	assert.Equal(t, WorkoutTypeRunning, w[0].Type)
	assert.Equal(t, WorkoutTypeCycling, w[1].Type)
}
