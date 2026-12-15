package database

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// detectRouteSegments finds stretches of track that are used by at least two
// workouts. It works directly on the workout point lists, unlike the cached
// production path on User.
func detectRouteSegments(workouts []*Workout) []*RouteSegmentSuggestion {
	return detectRouteSegmentsFromTracks(prepareDetectionTracks(workouts), nil)
}

func prepareDetectionTracks(workouts []*Workout) []*detectionTrack {
	tracks := make([]*detectionTrack, 0, len(workouts))

	for _, workout := range workouts {
		if workout == nil || !workout.Type.IsLocation() {
			continue
		}

		var samples []detectionSample

		if workout.Data != nil && workout.Data.Details != nil && len(workout.Data.Details.DetectionPoints) > 0 {
			samples = detectionSamplesFromCachePoints(workout.Data.Details.DetectionPoints)
		} else {
			if !workout.HasTracks() {
				continue
			}

			samples = detectionSamples(workout.Data.Details.Points)
		}

		if len(samples) < 2 {
			continue
		}

		// Keep only the metadata: the full point list can be very large and is
		// no longer needed once the track is sampled.
		tracks = append(tracks, &detectionTrack{
			workout: detectionWorkout(workout.ID, workout.Name, workout.Type, workout.CustomType, workout.Date, workout.UserID),
			samples: samples,
		})
	}

	return tracks
}

func detectionTestWorkout(id uint64, name string, offset float64, pointCount int) *Workout {
	points := make([]MapPoint, pointCount)

	for i := range pointCount {
		points[i] = MapPoint{
			Lat: 50.85 + offset + float64(i)*0.001,
			Lng: 4.35,
		}

		if i > 0 {
			points[i].Distance2D = 111.32
			points[i].TotalDistance2D = float64(i) * 111.32
		}

		points[i].TotalDistance = float64(i) * 111.32
	}

	return &Workout{
		Model: Model{ID: id},
		Name:  name,
		Type:  WorkoutTypeRunning,
		Date:  time.Date(2025, 1, int(id), 10, 0, 0, 0, time.UTC),
		Data: &MapData{
			Center:  MapCenter{Lat: points[0].Lat, Lng: points[0].Lng},
			Details: &MapDataDetails{Points: points},
		},
	}
}

func detectionLoopWorkout(id uint64, name string, laps int) *Workout {
	corners := [][2]float64{
		{50.8500, 4.3500},
		{50.8500, 4.3540},
		{50.8530, 4.3540},
		{50.8530, 4.3500},
	}

	points := make([]MapPoint, 0, len(corners)*laps+1)
	for range laps {
		for _, corner := range corners {
			points = append(points, MapPoint{Lat: corner[0], Lng: corner[1]})
		}
	}

	points = append(points, MapPoint{Lat: corners[0][0], Lng: corners[0][1]})

	return &Workout{
		Model: Model{ID: id},
		Name:  name,
		Type:  WorkoutTypeRunning,
		Date:  time.Date(2025, 1, int(id), 10, 0, 0, 0, time.UTC),
		Data: &MapData{
			Center:  MapCenter{Lat: points[0].Lat, Lng: points[0].Lng},
			Details: &MapDataDetails{Points: points},
		},
	}
}

func detectionLoopWithTailWorkout(id uint64, name string) *Workout {
	workout := detectionLoopWorkout(id, name, 1)

	workout.Data.Details.Points = append(workout.Data.Details.Points,
		MapPoint{Lat: 50.8498, Lng: 4.3497},
		MapPoint{Lat: 50.8496, Lng: 4.3501},
		MapPoint{Lat: 50.8499, Lng: 4.3503},
	)

	return workout
}

func detectionConnectorLoopWorkout(id uint64, name string, laps int) *Workout {
	workout := detectionLoopWorkout(id, name, laps)

	prefix := [2]MapPoint{
		{Lat: 50.840, Lng: 4.350},
		{Lat: 50.845, Lng: 4.350},
	}

	suffix := [2]MapPoint{
		{Lat: 50.845, Lng: 4.350},
		{Lat: 50.840, Lng: 4.350},
	}

	points := make([]MapPoint, 0, len(prefix)+len(workout.Data.Details.Points)+len(suffix))
	points = append(points, prefix[:]...)
	points = append(points, workout.Data.Details.Points...)
	points = append(points, suffix[:]...)

	workout.Data.Details.Points = points
	workout.Data.Center = MapCenter{Lat: points[0].Lat, Lng: points[0].Lng}

	return workout
}

func TestDetectRouteSegments_TrimsRepeatedLoops(t *testing.T) {
	workouts := []*Workout{
		detectionLoopWorkout(1, "six laps", 6),
		detectionLoopWorkout(2, "one lap", 1),
	}

	suggestions := detectRouteSegments(workouts)
	require.NotEmpty(t, suggestions)

	assert.Equal(t, 2, suggestions[0].SharedBy)
	assert.Greater(t, suggestions[0].Distance, segmentDetectionMinMeters)
	assert.Less(t, suggestions[0].Distance, 2000.0)
	assert.True(t, suggestions[0].Circular)
}

func TestDetectRouteSegments_TrimsRepeatedLoopAfterConnector(t *testing.T) {
	workouts := []*Workout{
		detectionConnectorLoopWorkout(1, "six laps", 6),
		detectionConnectorLoopWorkout(2, "one lap", 1),
	}

	suggestions := detectRouteSegments(workouts)
	require.NotEmpty(t, suggestions)

	assert.Equal(t, 2, suggestions[0].SharedBy)
	assert.Less(t, suggestions[0].Distance, 4500.0)
}

func TestDetectRouteSegments_TrimsTailAfterLoopClosure(t *testing.T) {
	workouts := []*Workout{
		detectionLoopWithTailWorkout(1, "loop with tail"),
		detectionLoopWithTailWorkout(2, "loop with tail"),
	}

	suggestions := detectRouteSegments(workouts)
	require.NotEmpty(t, suggestions)

	var circular *RouteSegmentSuggestion

	for _, suggestion := range suggestions {
		if suggestion.Circular {
			circular = suggestion

			break
		}
	}

	require.NotNil(t, circular)
	assert.Equal(t, 5, circular.End, "the loop closes after the fifth point")
}

func TestTrimCircularEndPicksClosestPoint(t *testing.T) {
	samples := []detectionSample{
		{lat: 50.0, lng: 4.0, distance: 0, index: 0},
		{lat: 50.01, lng: 4.0, distance: 1200, index: 1},
		{lat: 50.00027, lng: 4.0, distance: 2000, index: 2}, // ~30m from the start
		{lat: 50.00018, lng: 4.0, distance: 2020, index: 3}, // ~20m from the start
		{lat: 50.00002, lng: 4.0, distance: 2030, index: 4}, // ~2m from the start
	}

	assert.Equal(t, 5, trimCircularEnd(samples, 0, len(samples)))
}

func TestNewDetectionCandidate_TrimsLoopCandidate(t *testing.T) {
	samples := []detectionSample{
		{lat: 50.0, lng: 4.0, distance: 0, index: 0},
		{lat: 50.01, lng: 4.0, distance: 1200, index: 1},
		{lat: 50.00027, lng: 4.0, distance: 2000, index: 2}, // ~30m from the start
		{lat: 50.00018, lng: 4.0, distance: 2020, index: 3}, // ~20m from the start
		{lat: 50.00002, lng: 4.0, distance: 2030, index: 4}, // ~2m from the start
		{lat: 50.000315, lng: 4.0, distance: 2050, index: 5},
	}

	grid := newDetectionGrid(samples[0].lat, segmentDetectionCellMeters)
	support := map[detectionCell]int{}

	for _, sample := range samples {
		support[grid.cell(sample.lat, sample.lng)] = 2
	}

	track := &detectionTrack{
		workout: detectionTestWorkout(1, "loop", 0, len(samples)),
		samples: samples,
	}

	candidate := newDetectionCandidate(track, 0, len(samples), grid, grid, support, true)
	require.NotNil(t, candidate)
	assert.Equal(t, 5, candidate.End)
}

func detectionOutAndBackWorkout(id uint64, name string) *Workout {
	points := []MapPoint{
		{Lat: 50.850, Lng: 4.350},
		{Lat: 50.855, Lng: 4.350},
		{Lat: 50.860, Lng: 4.350},
		{Lat: 50.855, Lng: 4.350},
		{Lat: 50.850, Lng: 4.350},
	}

	return &Workout{
		Model: Model{ID: id},
		Name:  name,
		Type:  WorkoutTypeRunning,
		Date:  time.Date(2025, 1, int(id), 10, 0, 0, 0, time.UTC),
		Data: &MapData{
			Center:  MapCenter{Lat: points[0].Lat, Lng: points[0].Lng},
			Details: &MapDataDetails{Points: points},
		},
	}
}

func TestDetectRouteSegments_ChoosesSmallestFittingWorkout(t *testing.T) {
	small := detectionLoopWorkout(1, "small", 1)
	big := detectionConnectorLoopWorkout(2, "big", 1)

	suggestions := detectRouteSegments([]*Workout{big, small})
	require.NotEmpty(t, suggestions)

	assert.Equal(t, small.ID, suggestions[0].WorkoutID)
	assert.Equal(t, "small", suggestions[0].WorkoutName)
	assert.Less(t, suggestions[0].Distance, 2000.0)
}

func TestDetectRouteSegments_KeepsOutAndBack(t *testing.T) {
	workouts := []*Workout{
		detectionOutAndBackWorkout(1, "first"),
		detectionOutAndBackWorkout(2, "second"),
	}

	suggestions := detectRouteSegments(workouts)
	require.NotEmpty(t, suggestions)

	assert.Greater(t, suggestions[0].Distance, 2000.0)
	assert.False(t, suggestions[0].Circular)
}

func TestDetectionPointsCache_RoundTrip(t *testing.T) {
	points := detectionTestWorkout(1, "track", 0, 12).Data.Details.Points
	want := detectionSamples(points)

	cache := detectionPointsFor(points)
	assert.Equal(t, want, detectionSamplesFromCachePoints(cache))

	raw, err := json.Marshal(cache)
	require.NoError(t, err)

	got, err := detectionSamplesFromCache(raw)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestDetectRouteSegments_FindsSharedTrack(t *testing.T) {
	workouts := []*Workout{
		detectionTestWorkout(1, "first", 0, 12),
		detectionTestWorkout(2, "second", 0.00005, 12),
		detectionTestWorkout(3, "third", -0.00005, 12),
		detectionTestWorkout(4, "unrelated", 0.02, 12),
	}

	suggestions := detectRouteSegments(workouts)
	require.NotEmpty(t, suggestions)

	suggestion := suggestions[0]
	assert.Equal(t, 3, suggestion.SharedBy)
	assert.Greater(t, suggestion.Distance, segmentDetectionMinMeters)
	assert.GreaterOrEqual(t, suggestion.Start, 1)
	assert.Greater(t, suggestion.End, suggestion.Start)
	assert.Equal(t, WorkoutTypeRunning, suggestion.WorkoutType)
}

func TestDetectRouteSegments_UsesCustomSubtype(t *testing.T) {
	workouts := []*Workout{
		detectionTestWorkout(1, "first", 0, 12),
		detectionTestWorkout(2, "second", 0.00005, 12),
		detectionTestWorkout(3, "third", -0.00005, 12),
	}

	for _, w := range workouts {
		w.Type = WorkoutTypeOther
		w.CustomType = "alpine climbing"
	}

	suggestions := detectRouteSegments(workouts)
	require.NotEmpty(t, suggestions)

	assert.Equal(t, CustomWorkoutType("alpine climbing"), suggestions[0].WorkoutType)
}

func TestDetectRouteSegments_DeduplicatesRepeatedTracks(t *testing.T) {
	workouts := []*Workout{
		detectionTestWorkout(1, "first", 0, 12),
		detectionTestWorkout(2, "second", 0, 12),
		detectionTestWorkout(3, "third", 0, 12),
	}

	suggestions := detectRouteSegments(workouts)
	require.Len(t, suggestions, 1)
	assert.Equal(t, 3, suggestions[0].SharedBy)
}

func TestDetectRouteSegments_IgnoresUnsharedTracks(t *testing.T) {
	workouts := []*Workout{
		detectionTestWorkout(1, "first", 0, 12),
		detectionTestWorkout(2, "far away", 0.05, 12),
	}

	assert.Empty(t, detectRouteSegments(workouts))
}

func TestDetectRouteSegments_IgnoresShortTracks(t *testing.T) {
	workouts := []*Workout{
		detectionTestWorkout(1, "first", 0, 2),
		detectionTestWorkout(2, "second", 0, 2),
	}

	assert.Empty(t, detectRouteSegments(workouts))
}

func TestDetectRouteSegments_IgnoresNonLocationWorkouts(t *testing.T) {
	workout := detectionTestWorkout(1, "first", 0, 12)
	workout.Type = WorkoutTypeWeightLifting

	assert.Empty(t, detectRouteSegments([]*Workout{workout, detectionTestWorkout(2, "second", 0, 12)}))
}

func TestDetectRouteSegments_IgnoresExistingRouteSegment(t *testing.T) {
	workouts := []*Workout{
		detectionTestWorkout(1, "first", 0, 12),
		detectionTestWorkout(2, "second", 0, 12),
	}

	tracks := prepareDetectionTracks(workouts)
	existing := []*RouteSegment{{Points: workouts[0].Data.Details.Points}}

	assert.Empty(t, detectRouteSegmentsFromTracks(tracks, existing))
}

func TestDetectRouteSegments_KeepsSuggestionsForUnrelatedRouteSegment(t *testing.T) {
	workouts := []*Workout{
		detectionTestWorkout(1, "first", 0, 12),
		detectionTestWorkout(2, "second", 0, 12),
	}

	tracks := prepareDetectionTracks(workouts)
	existing := []*RouteSegment{
		{Points: detectionTestWorkout(3, "far away", 0.05, 12).Data.Details.Points},
	}

	assert.NotEmpty(t, detectRouteSegmentsFromTracks(tracks, existing))
}

func TestNewDetectionCandidate_StopsBeforeInterpolatedPoint(t *testing.T) {
	samples := []detectionSample{
		{lat: 50.0, lng: 4.0, distance: 0, index: 0},
		{lat: 50.01, lng: 4.0, distance: 1200, index: 1},
		{lat: 50.00018, lng: 4.0, distance: 2000, index: 2},  // ~20m from the start
		{lat: 50.00024, lng: 4.0, distance: 2020, index: 3},  // ~27m from the start
		{lat: 50.000001, lng: 4.0, distance: 2030, index: 4}, // interpolated, ~0m from the start
		{lat: 50.00027, lng: 4.0, distance: 2040, index: 4},  // ~30m from the start
	}

	grid := newDetectionGrid(samples[0].lat, segmentDetectionCellMeters)
	support := map[detectionCell]int{}

	for _, sample := range samples {
		support[grid.cell(sample.lat, sample.lng)] = 2
	}

	track := &detectionTrack{
		workout: detectionTestWorkout(1, "loop", 0, len(samples)),
		samples: samples,
	}

	candidate := newDetectionCandidate(track, 0, len(samples), grid, grid, support, true)
	require.NotNil(t, candidate)
	assert.Equal(t, 3, candidate.End)
}

func TestExtendCircularEndStopsWhenFarther(t *testing.T) {
	samples := []detectionSample{
		{lat: 50.0, lng: 4.0, distance: 0, index: 0},
		{lat: 50.01, lng: 4.0, distance: 1200, index: 1},
		{lat: 50.00018, lng: 4.0, distance: 2000, index: 2}, // ~20m from the start
		{lat: 50.00010, lng: 4.0, distance: 2020, index: 3}, // ~11m from the start
		{lat: 50.00002, lng: 4.0, distance: 2030, index: 4}, // ~2m from the start
		{lat: 50.00020, lng: 4.0, distance: 2040, index: 5}, // ~22m from the start
	}

	assert.Equal(t, 5, extendCircularEnd(samples, 0, 4))
}
