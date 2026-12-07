package database

import (
	"github.com/jovandeginste/workout-tracker/v2/pkg/track"
	"github.com/tkrajina/gpxgo/gpx"
)

// gpxPointWithSegment is a track point with a flag that marks the first point
// of a GPX track segment. Segment boundaries are where a pause can occur.
type gpxPointWithSegment struct {
	Point      gpx.GPXPoint
	NewSegment bool
}

// gpxPointsBySegment flattens the tracks of a GPX file while preserving the
// segment boundaries.
func gpxPointsBySegment(g *gpx.GPX) []gpxPointWithSegment {
	if g == nil {
		return nil
	}

	var points []gpxPointWithSegment

	for _, trk := range g.Tracks {
		for _, segment := range trk.Segments {
			for i, point := range segment.Points {
				points = append(points, gpxPointWithSegment{
					Point:      point,
					NewSegment: i == 0,
				})
			}
		}
	}

	return points
}

// pointPauseFlag reports whether the recording device marked this point as
// recorded while the timer was paused.
func pointPauseFlag(pt *gpx.GPXPoint) bool {
	value, ok := track.ExtensionValue(pt.Extensions, "paused")

	return ok && value > 0
}
