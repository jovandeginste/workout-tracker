package database

import "github.com/jovandeginste/workout-tracker/v2/pkg/track"

// The workout calculations live in pkg/track. These aliases keep the tracking
// types available where the database models use them.
type (
	MapPoint     = track.Point
	ExtraMetrics = track.ExtraMetrics
	Segment      = track.Segment
	SlopeKind    = track.SlopeKind
	Category     = track.Category

	WorkoutBreakdown = track.WorkoutBreakdown
)

const (
	SlopeKindClimb   = track.SlopeKindClimb
	SlopeKindDescent = track.SlopeKindDescent
	SlopeKindLift    = track.SlopeKindLift
	SlopeKindPause   = track.SlopeKindPause

	CategoryHorsCategorie = track.CategoryHorsCategorie
	Category1             = track.Category1
	Category2             = track.Category2
	Category3             = track.Category3
	Category4             = track.Category4
	Category5             = track.Category5
	Category6             = track.Category6
	CategoryUncategorized = track.CategoryUncategorized
)
