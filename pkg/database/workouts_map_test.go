package database

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tkrajina/gpxgo/gpx"
)

func altitudeTestGPX(creator, metadataName, trackName string) *gpx.GPX {
	g := &gpx.GPX{Creator: creator, Name: metadataName}
	g.AppendTrack(&gpx.GPXTrack{Name: trackName})

	return g
}

func TestCorrectAltitude(t *testing.T) {
	openTracks := altitudeTestGPX("OpenTracks", "", "")
	gaiaGPS := altitudeTestGPX("GaiaGPS", "", "")

	// GAIA GPS and OpenTracks export ellipsoidal height; southern latitudes
	// must also be converted. At this Australian location EGM96 lowers the
	// height by ~41 m.
	assert.InDelta(t, 7.05, correctAltitude(openTracks, -27.479, 153.091, 48.2), 0.5)
	assert.InDelta(t, 325.6, correctAltitude(gaiaGPS, 32.805, -117.037, 291.5), 1)
	assert.InDelta(t, 279.0, correctAltitude(openTracks, 48.189, 16.306, 323.7), 1)

	// Older FitoTrack exports used ellipsoidal height.
	oldFitoTrack := altitudeTestGPX("FitoTrack", "7 apr 2026 16:08:16", "7 apr 2026 16:08:16")
	assert.InDelta(t, 7.05, correctAltitude(oldFitoTrack, -27.479, 153.091, 48.2), 0.5)

	// FitoTrack v16+ exports MSL height, with different metadata markers.
	newFitoTrackV16 := altitudeTestGPX("FitoTrack", "Workout(id=123, uuid=abc)", "")
	newFitoTrackV163 := altitudeTestGPX("FitoTrack", "", "")
	newFitoTrackComment := altitudeTestGPX("FitoTrack", "Morning_Run", "Morning Run")
	assert.InDelta(t, 6.5, correctAltitude(newFitoTrackV16, 50.974, 4.632, 6.5), 0.001)
	assert.InDelta(t, 6.5, correctAltitude(newFitoTrackV163, 50.974, 4.632, 6.5), 0.001)
	assert.InDelta(t, 6.5, correctAltitude(newFitoTrackComment, 50.974, 4.632, 6.5), 0.001)

	// These sources already report height above mean sea level.
	mslSources := []struct {
		creator string
		alt     float64
	}{
		{"Garmin Desktop App", 149.3},
		{"hammerhead", -4.3},
		{"Samsung Health_0.2", 148.9},
		{"unknown", 800},
	}

	for _, source := range mslSources {
		g := altitudeTestGPX(source.creator, "", "")
		assert.InDelta(t, source.alt, correctAltitude(g, 51.8, 10.6, source.alt), 0.001)
	}
}

func TestCorrectAltitudeWrapsLongitude(t *testing.T) {
	openTracks := altitudeTestGPX("OpenTracks", "", "")
	gaiaGPS := altitudeTestGPX("GaiaGPS", "", "")

	// Southern latitude, with longitudes above 180/360 and below 0/-180.
	const (
		lat  = -27.479
		alt  = 48.2
		want = 7.05
	)

	for _, lon := range []float64{
		153.091,
		513.091,  // > 360
		873.091,  // > 720
		-206.909, // < -180
		-566.909, // < -360
	} {
		t.Run(fmt.Sprintf("lon=%.3f", lon), func(t *testing.T) {
			assert.InDelta(t, want, correctAltitude(openTracks, lat, lon, alt), 0.5)
		})
	}

	// Negative longitudes around Europe with positive/over-wound equivalents.
	wantEurope := correctAltitude(gaiaGPS, 50.0, -1.257, 50)
	for _, lon := range []float64{358.743, 718.743, -361.257, -721.257} {
		t.Run(fmt.Sprintf("europe lon=%.3f", lon), func(t *testing.T) {
			assert.InDelta(t, wantEurope, correctAltitude(gaiaGPS, 50.0, lon, 50), 0.0001)
		})
	}
}

func TestCorrectAltitudeOutOfRangeLatitudeFallsBack(t *testing.T) {
	openTracks := altitudeTestGPX("OpenTracks", "", "")

	for _, lat := range []float64{90.5, 180, 360, -90.5, -180, -360} {
		t.Run(fmt.Sprintf("lat=%.1f", lat), func(t *testing.T) {
			assert.InDelta(t, 48.2, correctAltitude(openTracks, lat, 153.091, 48.2), 0.0001)
		})
	}
}

func TestFitoTrackV16AltitudeIsMSL(t *testing.T) {
	content, err := os.ReadFile("testdata/fitotrack-msl.gpx")
	require.NoError(t, err)

	workouts, err := NewWorkout(defaultUser(), WorkoutTypeAutoDetect, "", "fitotrack-msl.gpx", content)
	require.NoError(t, err)
	require.Len(t, workouts, 1)

	points := workouts[0].Details().Points
	require.NotEmpty(t, points)

	var total float64
	for _, point := range points {
		elevation := point.ExtraMetrics["elevation"]
		assert.Greater(t, elevation, 0.0)
		assert.Less(t, elevation, 20.0)
		total += elevation
	}

	assert.InDelta(t, 6.35, total/float64(len(points)), 0.2)
}

func TestGpxAsMapDataKeepsSubSecondIntervals(t *testing.T) {
	g := &gpx.GPX{}
	start := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)

	for i := range 5 {
		g.AppendPoint(&gpx.GPXPoint{
			Point:     gpx.Point{Latitude: 50 + float64(i)*0.0001, Longitude: 4},
			Timestamp: start.Add(time.Duration(i) * 1500 * time.Millisecond),
		})
	}

	data := gpxAsMapData(g, WorkoutTypeRunning, false, false)

	assert.Equal(t, 6*time.Second, data.TotalDuration)
}
