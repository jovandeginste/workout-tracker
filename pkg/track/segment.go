package track

import "time"

type (
	// SlopeKind represents the type of slope or interruption detected.
	SlopeKind string
	// Category is the climb category of a detected segment.
	Category string
)

const (
	// Kinds of detected segments
	SlopeKindClimb   SlopeKind = "climb"
	SlopeKindDescent SlopeKind = "descent"
	SlopeKindLift    SlopeKind = "lift"
	SlopeKindPause   SlopeKind = "pause"

	// Climb categories
	CategoryHorsCategorie Category = "Hors Catégorie"
	Category1             Category = "Category 1"
	Category2             Category = "Category 2"
	Category3             Category = "Category 3"
	Category4             Category = "Category 4"
	Category5             Category = "Category 5"
	Category6             Category = "Category 6"
	CategoryUncategorized Category = "Uncategorized"
)

// Segment represents a detected climb, descent, lift or pause.
type Segment struct {
	Index    int           `json:"index"`
	Type     SlopeKind     `json:"type"`
	StartIdx int           `json:"start_idx"`
	Start    Point         `json:"start"`
	EndIdx   int           `json:"end_idx"`
	End      Point         `json:"end"`
	Gain     float64       `json:"gain,omitempty"`
	Length   float64       `json:"length_m"`
	AvgSlope float64       `json:"avg_slope"`
	Duration time.Duration `json:"duration"`
	Category Category      `json:"category"`
}

func (s *Segment) IsClimb() bool {
	return s.Type == SlopeKindClimb
}

func (s *Segment) AverageSpeed() float64 {
	if s.Duration == 0 {
		return 0
	}

	return s.Length / s.Duration.Seconds()
}

// ClassifyClimbCategory returns the climb category for a length and average
// slope.
func ClassifyClimbCategory(length, slope float64) Category {
	switch {
	case length >= 10000 && slope >= 0.06:
		return CategoryHorsCategorie
	case length >= 8000 && slope >= 0.05:
		return Category1
	case length >= 5000 && slope >= 0.04:
		return Category2
	case length >= 3000 && slope >= 0.03:
		return Category3
	case length >= 2000 && slope >= 0.03:
		return Category4
	case length >= 1000 && slope >= 0.02:
		return Category5
	case length >= 500 && slope >= 0.01:
		return Category6
	default:
		return CategoryUncategorized
	}
}
