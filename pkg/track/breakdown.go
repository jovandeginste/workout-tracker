package track

import (
	"errors"
	"fmt"
	"time"
)

const (
	metersPerKM   = 1000
	metersPerMile = 1609.344
)

// BreakdownItem is a single distance or duration bucket of a workout.
type BreakdownItem struct {
	FirstPoint      *Point        `json:"firstPoint"`      // First GPS point in this item
	LastPoint       *Point        `json:"lastPoint"`       // Last GPS point in this item
	UnitName        string        `json:"unitName"`        // Unit name
	UnitCount       float64       `json:"unitCount"`       // Count of the unit per item
	Counter         int           `json:"counter"`         // Counter of this item in the list of items
	Distance        float64       `json:"distance"`        // Distance in this item
	Distance2D      float64       `json:"distance2D"`      // 2D distance in this item
	TotalDistance   float64       `json:"totalDistance"`   // Total distance in all items up to and including this item
	TotalDistance2D float64       `json:"totalDistance2D"` // Total 2D distance in all items up to and including this item
	Duration        time.Duration `json:"duration"`        // Duration in this item
	TotalDuration   time.Duration `json:"totalDuration"`   // Total duration in all items up to and including this item
	Speed           float64       `json:"speed"`           // Speed in this item
	IsBest          bool          `json:"isBest"`          // Whether this item is the best of the list
	IsWorst         bool          `json:"isWorst"`         // Whether this item is the worst of the list
}

func (bi *BreakdownItem) createNext(fp *Point) BreakdownItem {
	return BreakdownItem{
		UnitCount:     bi.UnitCount,
		UnitName:      bi.UnitName,
		Counter:       bi.Counter + 1,
		TotalDistance: bi.TotalDistance,
		TotalDuration: bi.TotalDuration,
		FirstPoint:    fp,
	}
}

func (bi *BreakdownItem) canHave(count float64, unit string, fp *Point) bool {
	switch unit {
	case "distance":
		return bi.canHaveDistance(fp.Distance, float64(bi.Counter)*count)
	case "duration":
		return bi.canHaveDuration(fp.Duration, time.Duration(float64(bi.Counter)*count))
	}

	return true
}

func (bi *BreakdownItem) canHaveDistance(distance, next float64) bool {
	return bi.TotalDistance+distance < next
}

func (bi *BreakdownItem) canHaveDuration(duration, next time.Duration) bool {
	return bi.TotalDuration+duration < next
}

func (bi *BreakdownItem) CalculateSpeed() {
	if bi.Duration.Seconds() == 0 {
		bi.Speed = 0
		return
	}

	bi.Speed = bi.Distance / bi.Duration.Seconds()
}

func calculateBestAndWorst(items []BreakdownItem) {
	if len(items) == 0 {
		return
	}

	worst := 0
	best := 0

	for i := range items {
		if items[i].Speed < items[worst].Speed {
			worst = i
		}

		if items[i].Speed > items[best].Speed {
			best = i
		}
	}

	items[worst].IsWorst = true
	items[best].IsBest = true
}

func breakdownWithUnit(points []Point, count float64, unit string) []BreakdownItem {
	if len(points) == 0 {
		return nil
	}

	var items []BreakdownItem

	nextItem := BreakdownItem{
		UnitCount:  count,
		UnitName:   unit,
		Counter:    1,
		FirstPoint: &points[0],
	}

	for i, p := range points {
		if !nextItem.canHave(count, unit, &points[i]) {
			nextItem.LastPoint = &points[i]
			nextItem.CalculateSpeed()
			items = append(items, nextItem)
			nextItem = nextItem.createNext(&points[i])
		}

		nextItem.Distance += p.Distance
		nextItem.TotalDistance += p.Distance
		nextItem.Distance2D += p.Distance2D
		nextItem.TotalDistance2D += p.Distance2D

		speed := p.AverageSpeed()
		if reported := p.ExtraMetrics.Get("speed"); reported > 0 {
			speed = reported
		}

		// m/s -> km/h, cut-off is speed less than 1 km/h
		if !p.Paused && speed*3.6 >= StoppedSpeedThreshold {
			nextItem.Duration += p.Duration
			nextItem.TotalDuration += p.Duration
		}
	}

	nextItem.LastPoint = &points[len(points)-1]

	nextItem.CalculateSpeed()
	items = append(items, nextItem)

	calculateBestAndWorst(items)

	return items
}

// WorkoutBreakdown is the breakdown of a workout per unit.
type WorkoutBreakdown struct {
	Unit  string          `json:"unit"`
	Items []BreakdownItem `json:"items"`
}

// Breakdown splits the workout into items of count units, given in meters,
// miles, seconds, minutes or hours.
func Breakdown(points []Point, count float64, unit string) (WorkoutBreakdown, error) {
	wb := WorkoutBreakdown{Unit: unit}

	switch unit {
	case "m":
		wb.Items = breakdownWithUnit(points, count, "distance")
	case "km":
		wb.Items = breakdownWithUnit(points, count*metersPerKM, "distance")
	case "mi":
		wb.Items = breakdownWithUnit(points, count*metersPerMile, "distance")
	case "sec":
		wb.Items = breakdownWithUnit(points, count*float64(time.Second), "duration")
	case "min":
		wb.Items = breakdownWithUnit(points, count*float64(time.Minute), "duration")
	case "hour":
		wb.Items = breakdownWithUnit(points, count*float64(time.Hour), "duration")
	default:
		return wb, fmt.Errorf("unknown unit: %s", unit)
	}

	if len(wb.Items) == 0 {
		return wb, errors.New("no data")
	}

	return wb, nil
}
