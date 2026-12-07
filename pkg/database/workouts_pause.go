package database

import (
	"time"

	"github.com/tkrajina/gpxgo/gpx"
)

// pauseMinDuration is the shortest gap that is shown as a pause. Shorter gaps
// between GPX track segments are usually GPS dropouts, not real pauses.
const pauseMinDuration = 5 * time.Second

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

	for _, track := range g.Tracks {
		for _, segment := range track.Segments {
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
	value, ok := extensionValue(pt.Extensions, "paused")

	return ok && value > 0
}

// buildPauses turns consecutive paused points into segments. A pause that
// starts between two points (a GPX segment boundary) is represented by the
// first point after the gap being marked as paused.
func buildPauses(points []MapPoint) []Segment {
	pauses := []Segment{}

	for i := 0; i < len(points); {
		if !points[i].Paused {
			i++

			continue
		}

		start := i
		for i < len(points) && points[i].Paused {
			i++
		}
		end := i - 1

		duration := time.Duration(0)
		for j := start; j <= end; j++ {
			duration += points[j].Duration
		}

		if duration < pauseMinDuration {
			continue
		}

		startIdx := max(0, start-1)

		pauses = append(pauses, Segment{
			Index:    len(pauses) + 1,
			Type:     SlopeKindPause,
			StartIdx: startIdx,
			EndIdx:   end,
			Start:    points[startIdx],
			End:      points[end],
			Duration: duration,
			Category: CategoryUncategorized,
		})
	}

	return pauses
}

// totalPauseDuration returns the sum of the detected pause segments.
func totalPauseDuration(pauses []Segment) time.Duration {
	duration := time.Duration(0)
	for _, pause := range pauses {
		duration += pause.Duration
	}

	return duration
}
