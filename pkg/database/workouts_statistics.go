package database

import "github.com/jovandeginste/workout-tracker/v2/pkg/track"

// StatisticsPer splits the workout into items of count units, given in meters,
// miles, seconds, minutes or hours.
func (w *Workout) StatisticsPer(count float64, unit string) (track.WorkoutBreakdown, error) {
	var points []track.Point

	if details := w.Details(); details != nil {
		points = details.Points
	}

	return track.Breakdown(points, count, unit)
}
