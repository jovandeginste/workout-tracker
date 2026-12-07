package database

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRouteSegment_Parse(t *testing.T) {
	{
		rs, err := NewRouteSegment("", "meer.gpx", []byte(meer))
		assert.NoError(t, err)
		assert.NotNil(t, rs)
		assert.InDelta(t, 1850.0, rs.TotalDistance, 40)
		assert.False(t, rs.Center.IsZero())
		assert.NotEmpty(t, rs.AddressString)
	}

	{
		rs, err := NewRouteSegment("", "finsepiste.gpx", []byte(finsepiste))
		assert.NoError(t, err)
		assert.NotNil(t, rs)
		assert.InDelta(t, 970.0, rs.TotalDistance, 10)
	}
}

func TestRouteSegmentFromPoints_IncludesEnd(t *testing.T) {
	workout := detectionTestWorkout(1, "track", 0, 12)

	content, err := RouteSegmentFromPoints(workout, &RoutSegmentCreationParams{
		Name:  "segment",
		Start: 2,
		End:   5,
	})
	require.NoError(t, err)

	assert.Equal(t, 4, strings.Count(string(content), "<trkpt"))

	_, err = RouteSegmentFromPoints(workout, &RoutSegmentCreationParams{Start: 5, End: 5})
	assert.ErrorIs(t, err, ErrInvalidData)
}

func TestRouteSegment_FindMatches(t *testing.T) {
	rs, err := NewRouteSegment("", "finsepiste.gpx", []byte(finsepiste))
	assert.NoError(t, err)

	w1, err := NewWorkout(AnonymousUser(), WorkoutTypeAutoDetect, "", "match.gpx", []byte(trackGPX))
	assert.NoError(t, err)
	assert.Len(t, w1, 1)

	w1_1 := w1[0]
	assert.True(t, w1_1.Type.IsLocation())
	assert.True(t, w1_1.HasTracks())

	w2, err := NewWorkout(AnonymousUser(), WorkoutTypeAutoDetect, "", "nomatch.gpx", []byte(GpxSample1))
	assert.NoError(t, err)
	assert.Len(t, w2, 1)

	w2_1 := w2[0]
	assert.True(t, w2_1.Type.IsLocation())
	assert.True(t, w2_1.HasTracks())

	workouts := []*Workout{w1_1, w2_1}
	matches := rs.FindMatches(workouts)

	if !assert.Len(t, matches, 1) {
		return
	}

	assert.Len(t, matches[0].Workout.Data.Details.Points, 158)
}

func TestRouteSegment_RouteSegmentMatchesForUserID(t *testing.T) {
	rs := &RouteSegment{
		RouteSegmentMatches: []*RouteSegmentMatch{
			{Workout: &Workout{UserID: 1}},
			{Workout: &Workout{UserID: 2}},
			{Workout: nil},
			nil,
			{Workout: &Workout{UserID: 1}},
		},
	}

	matches := rs.RouteSegmentMatchesForUserID(1)

	if !assert.Len(t, matches, 2) {
		return
	}

	assert.Equal(t, uint64(1), matches[0].Workout.UserID)
	assert.Equal(t, uint64(1), matches[1].Workout.UserID)
}

func TestRouteSegment_StartingPoints_NoMatch(t *testing.T) {
	rs, err := NewRouteSegment("", "finsepiste.gpx", []byte(finsepiste))
	assert.NoError(t, err)

	w, err := NewWorkout(AnonymousUser(), WorkoutTypeAutoDetect, "", "nomatch.gpx", []byte(GpxSample1))
	assert.NoError(t, err)
	assert.Len(t, w, 1)

	w1 := w[0]
	sp := rs.StartingPoints(w1)
	assert.Empty(t, sp)
}

func TestRouteSegment_StartingPoints_Match(t *testing.T) {
	rs, err := NewRouteSegment("", "finsepiste.gpx", []byte(finsepiste))
	assert.NoError(t, err)

	w, err := NewWorkout(AnonymousUser(), WorkoutTypeAutoDetect, "", "match.gpx", []byte(trackGPX))
	assert.NoError(t, err)
	assert.Len(t, w, 1)

	w1 := w[0]
	sp := rs.StartingPoints(w1)
	assert.NotEmpty(t, sp)
	maxDeltaMeter := w1.Type.MaxDeltaMeter()

	for _, p := range sp {
		assert.Less(t, rs.Points[0].DistanceTo(&w1.Data.Details.Points[p]), maxDeltaMeter)
	}
}

func TestRouteSegment_StartingPoints_MatchSegment(t *testing.T) {
	rs, err := NewRouteSegment("", "finsepiste.gpx", []byte(finsepiste))
	assert.NoError(t, err)

	w, err := NewWorkout(AnonymousUser(), WorkoutTypeAutoDetect, "", "match.gpx", []byte(trackGPX))
	assert.NoError(t, err)
	assert.Len(t, w, 1)

	w1 := w[0]
	sp := rs.StartingPoints(w1)
	assert.NotEmpty(t, sp)

	{
		last, ok := rs.MatchSegment(w1, 3, true)
		assert.Zero(t, last)
		assert.False(t, ok)
	}

	{
		last, ok := rs.MatchSegment(w1, 4, true)
		assert.NotZero(t, last)
		assert.True(t, ok)
	}
}

func TestRouteSegment_Match(t *testing.T) {
	rs, err := NewRouteSegment("", "finsepiste.gpx", []byte(finsepiste))
	assert.NoError(t, err)

	w, err := NewWorkout(AnonymousUser(), WorkoutTypeAutoDetect, "", "match.gpx", []byte(trackGPX))
	assert.NoError(t, err)
	assert.Len(t, w, 1)

	w1 := w[0]
	rsm := rs.Match(w1)
	if !assert.NotNil(t, rsm) {
		return
	}

	assert.Greater(t, rsm.Distance, 900.0)
	assert.True(t, rsm.MatchesDistance(rs.TotalDistance))
}
