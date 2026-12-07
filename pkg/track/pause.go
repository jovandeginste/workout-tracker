package track

import "time"

// MinPauseDuration is the shortest gap that is shown as a pause. Shorter gaps
// between GPX track segments are usually GPS dropouts, not real pauses.
const MinPauseDuration = 5 * time.Second

// DetectPauses turns consecutive paused points into segments. A pause that
// starts between two points (a GPX segment boundary) is represented by the
// first point after the gap being marked as paused.
func DetectPauses(points []Point) []Segment {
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

		if duration < MinPauseDuration {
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

// TotalPauseDuration returns the sum of the detected pause segments.
func TotalPauseDuration(pauses []Segment) time.Duration {
	duration := time.Duration(0)
	for _, pause := range pauses {
		duration += pause.Duration
	}

	return duration
}
