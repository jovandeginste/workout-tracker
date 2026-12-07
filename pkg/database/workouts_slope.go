package database

import "github.com/jovandeginste/workout-tracker/v2/pkg/track"

// CalculateSlopes analyzes the workout points and populates m.Climbs with
// detected slope segments.
func (m *MapData) CalculateSlopes(wt WorkoutType) {
	if m.Details == nil {
		return
	}

	m.Climbs = track.DetectSlopes(m.Details.Points, track.SlopeOptions{
		Climbs:        wt.AreClimbsRelevant(),
		Descents:      wt.AreDescentsRelevant(),
		MaxDeltaMeter: wt.MaxDeltaMeter(),
	})
}
