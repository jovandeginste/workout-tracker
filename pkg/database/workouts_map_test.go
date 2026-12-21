package database

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/tkrajina/gpxgo/gpx"
)

func TestCorrectAltitude(t *testing.T) {
	// FitoTrack exports ellipsoidal height; southern latitudes must also be
	// converted. At this Australian location EGM96 lowers the height by ~41 m.
	got := correctAltitude("FitoTrack", -27.479, 153.091, 48.2)
	assert.InDelta(t, 7.05, got, 0.5)

	// GAIA GPS and OpenTracks also export ellipsoidal height.
	assert.InDelta(t, 325.6, correctAltitude("GaiaGPS", 32.805, -117.037, 291.5), 1)
	assert.InDelta(t, 279.0, correctAltitude("OpenTracks", 48.189, 16.306, 323.7), 1)

	// These sources already report height above mean sea level.
	assert.InDelta(t, 149.3, correctAltitude("Garmin Desktop App", 53.084, -2.236, 149.3), 0.001)
	assert.InDelta(t, -4.3, correctAltitude("hammerhead", 54.6, 11.31, -4.3), 0.001)
	assert.InDelta(t, 148.9, correctAltitude("Samsung Health_0.2", 43.711, -79.298, 148.9), 0.001)
	assert.InDelta(t, 800, correctAltitude("unknown", 51.8, 10.6, 800), 0.001)
}

func TestCorrectAltitudeWrapsLongitude(t *testing.T) {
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
			assert.InDelta(t, want, correctAltitude("FitoTrack", lat, lon, alt), 0.5)
		})
	}

	// Negative longitudes around Europe with positive/over-wound equivalents.
	wantEurope := correctAltitude("GaiaGPS", 50.0, -1.257, 50)
	for _, lon := range []float64{358.743, 718.743, -361.257, -721.257} {
		t.Run(fmt.Sprintf("europe lon=%.3f", lon), func(t *testing.T) {
			assert.InDelta(t, wantEurope, correctAltitude("GaiaGPS", 50.0, lon, 50), 0.0001)
		})
	}
}

func TestCorrectAltitudeOutOfRangeLatitudeFallsBack(t *testing.T) {
	for _, lat := range []float64{90.5, 180, 360, -90.5, -180, -360} {
		t.Run(fmt.Sprintf("lat=%.1f", lat), func(t *testing.T) {
			assert.InDelta(t, 48.2, correctAltitude("FitoTrack", lat, 153.091, 48.2), 0.0001)
		})
	}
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
