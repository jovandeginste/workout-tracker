package database

import (
	"math"
	"sort"
	"time"

	"gorm.io/datatypes"
)

const (
	// BodyTrendTauDays is the time constant of the exponential smoothing of the
	// weight readings, in days. A single reading says little: it swings with
	// hydration, food and time of day. Smoothing with a time constant instead
	// of a fixed window also works for irregular entries: a weekly weigher
	// still gets a usable trend, a daily weigher loses the noise.
	BodyTrendTauDays = 4

	// BodyTrendWindowDays is how far back "compared to last week" looks.
	BodyTrendWindowDays = 7

	// DefaultBodySince is the period shown when the user did not pick one.
	DefaultBodySince = "1 year"

	// The waist-to-height ratio bands. These follow the usual public health
	// cut-offs: a ratio below 0.4 points at being underweight, 0.4 to 0.5 is
	// the healthy range, 0.5 to 0.6 is increased risk, above 0.6 is high.
	WaistBandLow       = "low"
	WaistBandHealthy   = "healthy"
	WaistBandIncreased = "increased"
	WaistBandHigh      = "high"
)

// BodyPoint is one dated value on a body metrics chart.
type BodyPoint struct {
	Date  time.Time
	Value float64
}

// BodyStats is the computed view of a user's measurements over a period. The
// raw readings are noisy, so everything the UI shows is derived from the
// smoothed trend, not from the last single reading.
type BodyStats struct {
	Weight []BodyPoint // The raw weight readings, in kilograms
	Trend  []BodyPoint // The smoothed weight, in kilograms
	Waist  []BodyPoint // The waist readings, in centimeter

	Latest       float64   // The last raw weight reading
	TrendNow     float64   // The smoothed weight at the last reading
	DeltaWeek    float64   // The change in trend over the last 7 days
	HasWeekDelta bool      // Whether there was a reading to compare with
	DeltaSince   float64   // The change in trend over the whole period
	PerWeek      float64   // The average change in trend per week
	HasPerWeek   bool      // Whether the period is long enough for a rate
	WaistNow     float64   // The last waist reading
	WaistDate    time.Time // The date of the last waist reading
	Height       float64   // The height recorded at the waist date
	WaistRatio   float64   // The waist-to-height ratio
	WaistBand    string    // The band the ratio falls in
}

// Measured reports whether there is anything to show at all.
func (b *BodyStats) Measured() bool {
	return b != nil && len(b.Weight) > 0
}

// HasWaist reports whether there is waist data to show.
func (b *BodyStats) HasWaist() bool {
	return b != nil && b.WaistNow > 0
}

// WaistBandFor returns the band a waist-to-height ratio falls in. An unknown
// ratio (zero) returns an empty band.
func WaistBandFor(ratio float64) string {
	switch {
	case ratio <= 0:
		return ""
	case ratio < 0.4:
		return WaistBandLow
	case ratio < 0.5:
		return WaistBandHealthy
	case ratio < 0.6:
		return WaistBandIncreased
	default:
		return WaistBandHigh
	}
}

// SinceDate returns the start of a statistics period. The second return value
// is false when the period has no start, as with "forever".
func SinceDate(since string, now time.Time) (time.Time, bool) {
	if since == "" {
		since = DefaultBodySince
	}

	switch since {
	case "forever":
		return time.Time{}, false
	case "7 day":
		return dateOnly(now.AddDate(0, 0, -7)), true
	case "1 month":
		return dateOnly(now.AddDate(0, -1, 0)), true
	case "3 months":
		return dateOnly(now.AddDate(0, -3, 0)), true
	case "6 months":
		return dateOnly(now.AddDate(0, -6, 0)), true
	case "2 years":
		return dateOnly(now.AddDate(-2, 0, 0)), true
	case "5 years":
		return dateOnly(now.AddDate(-5, 0, 0)), true
	case "10 years":
		return dateOnly(now.AddDate(-10, 0, 0)), true
	default:
		return dateOnly(now.AddDate(-1, 0, 0)), true
	}
}

// ComputeBodyStats turns a set of measurements into the numbers the body
// metrics view shows. It is pure, so the trend maths can be tested without a
// database. The measurements may come in any order.
func ComputeBodyStats(measurements []*Measurement) *BodyStats {
	stats := &BodyStats{}

	if len(measurements) == 0 {
		return stats
	}

	ms := make([]*Measurement, len(measurements))
	copy(ms, measurements)
	sort.SliceStable(ms, func(i, j int) bool {
		return time.Time(ms[i].Date).Before(time.Time(ms[j].Date))
	})

	for _, m := range ms {
		if m.Weight > 0 {
			stats.Weight = append(stats.Weight, BodyPoint{Date: time.Time(m.Date), Value: m.Weight})
		}

		if m.Waist > 0 {
			stats.Waist = append(stats.Waist, BodyPoint{Date: time.Time(m.Date), Value: m.Waist})
		}
	}

	if len(stats.Waist) > 0 {
		last := stats.Waist[len(stats.Waist)-1]
		stats.WaistNow = last.Value
		stats.WaistDate = last.Date
	}

	if len(stats.Weight) == 0 {
		return stats
	}

	stats.Trend = bodyTrend(stats.Weight)
	stats.Latest = stats.Weight[len(stats.Weight)-1].Value
	stats.TrendNow = stats.Trend[len(stats.Trend)-1].Value

	first, last := stats.Trend[0], stats.Trend[len(stats.Trend)-1]
	if len(stats.Trend) > 1 {
		stats.DeltaSince = last.Value - first.Value
	}

	weekAgo := last.Date.AddDate(0, 0, -BodyTrendWindowDays)
	if before, ok := trendAt(stats.Trend, weekAgo); ok {
		stats.DeltaWeek = last.Value - before
		stats.HasWeekDelta = true
	}

	days := daysBetween(first.Date, last.Date)
	if days >= BodyTrendWindowDays {
		stats.PerWeek = stats.DeltaSince / (float64(days) / 7)
		stats.HasPerWeek = true
	}

	return stats
}

// bodyTrend smooths the readings with an exponential moving average. The
// weight of a new reading grows with the time since the previous one, so a
// daily log is smoothed heavily and a monthly log is not dragged back by a
// reading from weeks ago. It only returns a point per reading, so the chart
// lines up with the measurements themselves.
func bodyTrend(points []BodyPoint) []BodyPoint {
	trend := make([]BodyPoint, 0, len(points))

	value := 0.0

	for i, p := range points {
		if i == 0 {
			value = p.Value
		} else {
			days := p.Date.Sub(points[i-1].Date).Hours() / 24
			alpha := 1 - math.Exp(-days/BodyTrendTauDays)
			value += alpha * (p.Value - value)
		}

		trend = append(trend, BodyPoint{Date: p.Date, Value: value})
	}

	return trend
}

// trendAt returns the trend value at or before the given date.
func trendAt(trend []BodyPoint, d time.Time) (float64, bool) {
	for i := len(trend) - 1; i >= 0; i-- {
		if !trend[i].Date.After(d) {
			return trend[i].Value, true
		}
	}

	return 0, false
}

func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func daysBetween(from, to time.Time) int {
	return int(dateOnly(to).Sub(dateOnly(from)).Hours() / 24)
}

// GetBodyStats returns the body metrics of the user for the given period.
func (u *User) GetBodyStats(since string) (*BodyStats, error) {
	now := time.Now().In(u.Timezone())

	measurements, err := u.measurementsSince(since, now)
	if err != nil {
		return nil, err
	}

	stats := ComputeBodyStats(measurements)

	if stats.HasWaist() {
		// Use a recorded height only. The generic fallback would turn the
		// ratio into a number that looks precise but means nothing.
		if height := u.measurementAt("height", stats.WaistDate); height > 0 {
			stats.Height = height
			stats.WaistRatio = stats.WaistNow / height
			stats.WaistBand = WaistBandFor(stats.WaistRatio)
		}
	}

	return stats, nil
}

// measurementsSince returns the measurements of the user from the start of the
// period, oldest first.
func (u *User) measurementsSince(since string, now time.Time) ([]*Measurement, error) {
	query := u.db.Where(&Measurement{UserID: u.ID})

	if start, ok := SinceDate(since, now); ok {
		query = query.Where("date >= ?", datatypes.Date(start))
	}

	var measurements []*Measurement
	if err := query.Order("date ASC").Find(&measurements).Error; err != nil {
		return nil, err
	}

	return measurements, nil
}

// BodySeries is one user's weight change over the period, relative to their
// first reading. Users start at different weights, so the comparison chart
// shows the change, not the kilos.
type BodySeries struct {
	User   *User
	Points []BodyPoint // The percentage change compared to the first reading
}

// Change returns the percentage change at the end of the series.
func (s *BodySeries) Change() float64 {
	if s == nil || len(s.Points) == 0 {
		return 0
	}

	return s.Points[len(s.Points)-1].Value
}

// GetBodyComparison returns the weight change of the current user and of the
// users who chose to share their measurements. Users with fewer than two
// readings have no trend to compare and are left out.
func (u *User) GetBodyComparison(since string) ([]*BodySeries, error) {
	users, err := u.comparisonUsers()
	if err != nil {
		return nil, err
	}

	userIDs := make([]uint64, len(users))
	for i, user := range users {
		userIDs[i] = user.ID
	}

	now := time.Now().In(u.Timezone())

	query := u.db.Where("user_id IN ?", userIDs)

	if start, ok := SinceDate(since, now); ok {
		query = query.Where("date >= ?", datatypes.Date(start))
	}

	var measurements []*Measurement
	if err := query.Order("date ASC").Find(&measurements).Error; err != nil {
		return nil, err
	}

	byUser := make(map[uint64][]*Measurement, len(users))
	for _, m := range measurements {
		byUser[m.UserID] = append(byUser[m.UserID], m)
	}

	series := make([]*BodySeries, 0, len(users))

	for _, user := range users {
		stats := ComputeBodyStats(byUser[user.ID])
		if len(stats.Weight) < 2 {
			continue
		}

		baseline := stats.Weight[0].Value
		if baseline <= 0 {
			continue
		}

		points := make([]BodyPoint, len(stats.Weight))
		for i, p := range stats.Weight {
			points[i] = BodyPoint{Date: p.Date, Value: (p.Value - baseline) / baseline * 100}
		}

		series = append(series, &BodySeries{User: user, Points: points})
	}

	return series, nil
}

// comparisonUsers returns the current user plus the users who share their
// measurements.
func (u *User) comparisonUsers() ([]*User, error) {
	var users []*User

	shared := u.db.Model(&Profile{}).Select("user_id").Where("share_measurements = ?", true)

	if err := u.db.
		Preload("Profile").
		Where(u.db.Where("id = ?", u.ID).Or("id IN (?)", shared)).
		Order("username ASC").
		Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}
