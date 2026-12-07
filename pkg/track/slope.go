package track

import (
	"cmp"
	"math"
	"slices"
	"time"
)

const (
	// State machine states for the detector logic
	stateSearching       slopeState = "SEARCHING"
	stateInSegment       slopeState = "IN_SEGMENT"
	stateEvaluatingPause slopeState = "EVALUATING_PAUSE"

	// Thresholds from Python code
	startClimbThreshold   float64 = 0.02
	endClimbThreshold     float64 = 0.01
	maxPauseLengthMeters  float64 = 200.0
	maxPauseDescentMeters float64 = 10.0
	minGain               float64 = 20.0
	minLength             float64 = 300.0
)

type slopeState string

// SlopeOptions selects the segments to detect.
type SlopeOptions struct {
	Climbs        bool    // Detect climbs
	Descents      bool    // Detect descents
	MaxDeltaMeter float64 // Maximum distance between points for the slope calculation
}

// DetectSlopes analyzes the workout points and returns the requested climb and
// descent segments, ordered by their position on the track.
func DetectSlopes(points []Point, opts SlopeOptions) []Segment {
	slopes := make([]Segment, 0)

	if opts.Climbs {
		slopes = append(slopes, detectSignificantSegments(points, SlopeKindClimb, opts.MaxDeltaMeter)...)
	}

	if opts.Descents {
		slopes = append(slopes, detectSignificantSegments(points, SlopeKindDescent, opts.MaxDeltaMeter)...)
	}

	slices.SortFunc(slopes, func(a, b Segment) int {
		return cmp.Compare(a.Start.TotalDistance, b.Start.TotalDistance)
	})

	return slopes
}

// detector holds the state for the segment detection process.
type detector struct {
	segments  []Segment
	kind      SlopeKind
	slopeSign float64
	state     slopeState

	currentSegmentPoints []*Point

	startIdx      int
	pauseStartIdx int
	pauseLength   float64
	pauseDescent  float64
}

// newDetector initializes a new detector for a given kind.
func newDetector(kind SlopeKind) *detector {
	slopeSign := 1.0
	if kind != SlopeKindClimb {
		slopeSign = -1.0
	}

	return &detector{
		kind:      kind,
		slopeSign: slopeSign,
		state:     stateSearching,
	}
}

// smoothSlopeGrades computes a weighted average slope at each point.
func smoothSlopeGrades(points []Point, windowMeters float64, maxDeltaMeter float64) {
	for i := range points {
		centerDist := points[i].TotalDistance
		var weightedSlopeSum, totalWeight float64

		for j := range points {
			distDiff := points[j].TotalDistance - centerDist
			distFromCenter := math.Abs(distDiff)
			if distFromCenter > windowMeters/2 || distFromCenter < maxDeltaMeter/2 {
				continue
			}

			elevDiff := points[j].Elevation - points[i].Elevation
			slope := elevDiff / distDiff

			weight := 1.0 / distFromCenter
			weightedSlopeSum += slope * weight
			totalWeight += weight
		}

		if totalWeight > 0 {
			points[i].SlopeGrade = weightedSlopeSum / totalWeight
		} else {
			points[i].SlopeGrade = 0
		}
	}
}

// detectSignificantSegments processes a slice of points to find climbs or
// descents.
func detectSignificantSegments(points []Point, kind SlopeKind, maxDeltaMeter float64) []Segment {
	detector := newDetector(kind)

	if len(points) < 2 {
		return nil
	}

	smoothSlopeGrades(points, 300.0, maxDeltaMeter)

	// Start with the first point.
	detector.currentSegmentPoints = append(detector.currentSegmentPoints, &points[0])

	for i := 1; i < len(points); i++ {
		prevPoint := &points[i-1]
		currentPoint := &points[i]

		distDiff := currentPoint.TotalDistance - prevPoint.TotalDistance
		elevDiff := (currentPoint.Elevation - prevPoint.Elevation)

		slope := currentPoint.SlopeGrade

		// Adjust slope and elevation diff based on "kind" (climb or descent).
		effectiveSlope := slope * detector.slopeSign
		effectiveElevDiff := elevDiff * detector.slopeSign

		// State machine logic
		switch detector.state {
		case stateSearching:
			if effectiveSlope >= startClimbThreshold {
				detector.state = stateInSegment
				detector.startIdx = i - 1
				// Add previous and current point to start the segment.
				detector.currentSegmentPoints = []*Point{prevPoint, currentPoint}
			}

		case stateInSegment:
			if effectiveSlope >= endClimbThreshold {
				detector.currentSegmentPoints = append(detector.currentSegmentPoints, currentPoint)
			} else {
				detector.state = stateEvaluatingPause
				detector.pauseStartIdx = i - 1
				detector.pauseLength = 0
				detector.pauseDescent = 0
				detector.currentSegmentPoints = append(detector.currentSegmentPoints, currentPoint)
			}

		case stateEvaluatingPause:
			detector.currentSegmentPoints = append(detector.currentSegmentPoints, currentPoint)
			detector.pauseLength += distDiff
			if effectiveElevDiff < 0 {
				detector.pauseDescent += math.Abs(effectiveElevDiff)
			}

			if effectiveSlope >= endClimbThreshold {
				detector.state = stateInSegment
			} else if detector.pauseLength > maxPauseLengthMeters || detector.pauseDescent > maxPauseDescentMeters {
				// The pause is too long or a significant descent occurred.
				// Finalize the segment before the pause.
				finalSegmentPoints := detector.currentSegmentPoints[:len(detector.currentSegmentPoints)-(i-detector.pauseStartIdx)]

				detector.validateAndAppendSegment(finalSegmentPoints)

				// Reset state to search for a new segment.
				detector.state = stateSearching
				detector.currentSegmentPoints = []*Point{}
			}
		}
	}

	// Final check for any segment in progress at the end of the data.
	if detector.state == stateInSegment || detector.state == stateEvaluatingPause {
		detector.validateAndAppendSegment(detector.currentSegmentPoints)
	}

	return detector.segments
}

// validateAndAppendSegment validates and appends a segment to the detector's
// slice.
func (d *detector) validateAndAppendSegment(segmentPoints []*Point) {
	if len(segmentPoints) < 2 {
		return
	}

	start := segmentPoints[0]
	end := segmentPoints[len(segmentPoints)-1]

	var length, gain float64
	var duration time.Duration

	for i := 1; i < len(segmentPoints); i++ {
		length += segmentPoints[i].Distance
		duration += segmentPoints[i].Duration

		elevDiff := segmentPoints[i].Elevation - segmentPoints[i-1].Elevation
		if (d.kind == SlopeKindClimb && elevDiff > 0) || (d.kind == SlopeKindDescent && elevDiff < 0) {
			gain += math.Abs(elevDiff)
		}
	}

	if length <= minLength || gain <= minGain {
		return
	}

	avgSlope := gain / length

	cat := CategoryUncategorized
	if d.kind == SlopeKindClimb {
		cat = ClassifyClimbCategory(length, avgSlope)
	}

	segment := Segment{
		Index:    len(d.segments) + 1,
		StartIdx: d.startIdx,
		EndIdx:   d.startIdx + len(segmentPoints) - 1,
		Category: cat,
		Type:     d.kind,
		Length:   length,
		AvgSlope: avgSlope,
		Gain:     gain,
		Start:    *start,
		End:      *end,
		Duration: duration,
	}

	d.segments = append(d.segments, segment)
}
