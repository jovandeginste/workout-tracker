package track

import (
	"math"
	"time"

	"github.com/paulmach/orb"
	"github.com/tkrajina/gpxgo/gpx"
)

// StoppedSpeedThreshold is the speed (in km/h) at or below which the athlete is
// considered to be standing still. It matches the threshold gpxgo uses to
// calculate the stopped time.
const StoppedSpeedThreshold = 1.0

// Point is a single recorded track point.
type Point struct {
	Time time.Time `json:"time"` // The time the point was recorded

	ExtraMetrics    ExtraMetrics  `json:"extraMetrics"`     // Extra metrics at this point
	Lat             float64       `json:"lat"`              // The latitude of the point
	Lng             float64       `json:"lng"`              // The longitude of the point
	Elevation       float64       `json:"elevation"`        // The elevation of the point
	Distance        float64       `json:"distance"`         // The distance from the previous point
	Distance2D      float64       `json:"distance2D"`       // The 2D distance from the previous point
	TotalDistance   float64       `json:"totalDistance"`    // The total distance of the workout up to this point
	TotalDistance2D float64       `json:"totalDistance2D"`  // The total 2D distance of the workout up to this point
	Duration        time.Duration `json:"duration"`         // The duration from the previous point
	TotalDuration   time.Duration `json:"totalDuration"`    // The total duration of the workout up to this point
	SlopeGrade      float64       `json:"slopeGrade"`       // The grade of the slope at this point
	Paused          bool          `json:"paused,omitempty"` // Whether the timer was paused on this point
}

func (p *Point) ToOrbPoint() *orb.Point {
	return &orb.Point{p.Lng, p.Lat}
}

func (p *Point) IsZero() bool {
	return p.Lat == 0 && p.Lng == 0
}

func (p *Point) AverageSpeed() float64 {
	if p.Duration.Seconds() == 0 {
		return 0
	}

	return p.Distance / p.Duration.Seconds()
}

// IsMoving reports whether the athlete was moving between the previous point
// and this point.
func (p *Point) IsMoving() bool {
	if p.Paused {
		return false
	}

	return p.AverageSpeed()*3.6 > StoppedSpeedThreshold
}

func (p *Point) DistanceTo(other *Point) float64 {
	if p == nil || other == nil {
		return math.Inf(1)
	}

	return p.AsGPXPoint().Distance2D(other.AsGPXPoint())
}

func (p *Point) AsGPXPoint() *gpx.Point {
	ele := gpx.NewNullableFloat64(p.Elevation)

	return &gpx.Point{Latitude: p.Lat, Longitude: p.Lng, Elevation: *ele}
}
