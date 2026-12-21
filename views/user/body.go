package user

import (
	"math"
	"strconv"

	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
	"github.com/jovandeginste/workout-tracker/v3/pkg/templatehelpers"
)

// BodyData holds the body metrics shown on the measurements page.
type BodyData struct {
	Since      string
	Stats      *database.BodyStats
	Comparison []*database.BodySeries
	WeightUnit string
	HeightUnit string
}

// BodyChartSeries is one line on a body metrics chart. The data points are
// [unix milliseconds, value] pairs, the shape ApexCharts expects for a
// datetime axis.
type BodyChartSeries struct {
	Name string       `json:"name"`
	Data [][2]float64 `json:"data"`
}

// NewBodyData wraps the database results for the template.
func NewBodyData(since string, stats *database.BodyStats, comparison []*database.BodySeries, units database.UserPreferredUnits) BodyData {
	return BodyData{
		Since:      since,
		Stats:      stats,
		Comparison: comparison,
		WeightUnit: units.Weight(),
		HeightUnit: units.Height(),
	}
}

// WeightFactor converts kilograms to the user's preferred weight unit.
func (b BodyData) WeightFactor() float64 {
	if b.WeightUnit == "lbs" {
		return templatehelpers.PoundsPerKG
	}

	return 1
}

// LengthFactor converts centimeters to the user's preferred length unit.
func (b BodyData) LengthFactor() float64 {
	if b.HeightUnit == "in" {
		return 1 / templatehelpers.CmPerInch
	}

	return 1
}

// Weight formats a weight in the user's preferred unit.
func (b BodyData) Weight(kg float64) string {
	return fixed(b.WeightFactor()*kg, 1)
}

// WeightDelta formats a weight difference with its sign.
func (b BodyData) WeightDelta(kg float64) string {
	return signed(b.WeightFactor()*kg, 1)
}

// Length formats a length in the user's preferred unit.
func (b BodyData) Length(cm float64) string {
	return fixed(b.LengthFactor()*cm, 1)
}

// Ratio formats the waist-to-height ratio.
func (b BodyData) Ratio(v float64) string {
	return fixed(v, 2)
}

// LineTypes returns a line chart type for every series.
func LineTypes(n int) []string {
	types := make([]string, n)
	for i := range types {
		types[i] = "line"
	}

	return types
}

// BodyChartPoints converts body points to chart data in the requested unit.
func BodyChartPoints(points []database.BodyPoint, factor float64) [][2]float64 {
	data := make([][2]float64, 0, len(points))

	for _, p := range points {
		data = append(data, [2]float64{float64(p.Date.UnixMilli()), rounded(p.Value*factor, 2)})
	}

	return data
}

// BodyChangeSeries converts the comparison to one percentage series per user.
func BodyChangeSeries(comparison []*database.BodySeries) []BodyChartSeries {
	series := make([]BodyChartSeries, 0, len(comparison))

	for _, s := range comparison {
		if s.User == nil || len(s.Points) == 0 {
			continue
		}

		series = append(series, BodyChartSeries{
			Name: s.User.Username,
			Data: BodyChartPoints(s.Points, 1),
		})
	}

	return series
}

// HasComparison reports whether the comparison chart says anything.
func (b BodyData) HasComparison() bool {
	return len(b.Comparison) > 1
}

func rounded(v float64, decimals int) float64 {
	p := math.Pow10(decimals)

	return math.Round(v*p) / p
}

func fixed(v float64, decimals int) string {
	return strconv.FormatFloat(v, 'f', decimals, 64)
}

func signed(v float64, decimals int) string {
	s := fixed(v, decimals)
	if v >= 0 {
		return "+" + s
	}

	return s
}
