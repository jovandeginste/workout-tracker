package database

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func bodyMeasurement(date string, weight, waist float64) *Measurement {
	d, _ := time.Parse("2006-01-02", date)

	return &Measurement{
		Date:   datatypes.Date(d),
		Weight: weight,
		Waist:  waist,
	}
}

func TestComputeBodyStats_Empty(t *testing.T) {
	stats := ComputeBodyStats(nil)

	assert.False(t, stats.Measured())
	assert.False(t, stats.HasWaist())
	assert.Empty(t, stats.Trend)
}

func TestComputeBodyStats_SortsAndSkipsEmptyWeights(t *testing.T) {
	stats := ComputeBodyStats([]*Measurement{
		bodyMeasurement("2026-01-03", 80, 0),
		bodyMeasurement("2026-01-01", 82, 0),
		bodyMeasurement("2026-01-02", 0, 0), // only steps, no weight
	})

	require.Len(t, stats.Weight, 2)
	assert.Equal(t, 82.0, stats.Weight[0].Value)
	assert.Equal(t, 80.0, stats.Weight[1].Value)
	assert.Equal(t, 80.0, stats.Latest)
}

func TestComputeBodyStats_TrendSmoothsSingleSpike(t *testing.T) {
	// A single bad reading must not move the trend much.
	stats := ComputeBodyStats([]*Measurement{
		bodyMeasurement("2026-01-01", 80, 0),
		bodyMeasurement("2026-01-02", 80, 0),
		bodyMeasurement("2026-01-03", 84, 0), // ate too much salt
		bodyMeasurement("2026-01-04", 80, 0),
	})

	require.Len(t, stats.Trend, 4)
	assert.InDelta(t, 80.0, stats.Trend[0].Value, 0.01)
	assert.InDelta(t, 80.88, stats.Trend[2].Value, 0.01)
	// After the next normal reading the trend is nearly back at 80.
	assert.InDelta(t, 80.69, stats.Trend[3].Value, 0.01)
	assert.Equal(t, 80.0, stats.Latest)
	assert.InDelta(t, 80.69, stats.TrendNow, 0.01)
	assert.Less(t, math.Abs(stats.TrendNow-80), 1.0)
}

func TestComputeBodyStats_TrendFollowsLongGap(t *testing.T) {
	// After a long gap the new reading dominates the trend.
	stats := ComputeBodyStats([]*Measurement{
		bodyMeasurement("2026-01-01", 90, 0),
		bodyMeasurement("2026-03-01", 80, 0),
	})

	require.Len(t, stats.Trend, 2)
	assert.InDelta(t, 90.0, stats.Trend[0].Value, 0.01)
	assert.InDelta(t, 80.0, stats.Trend[1].Value, 0.1)
}

func TestComputeBodyStats_Deltas(t *testing.T) {
	stats := ComputeBodyStats([]*Measurement{
		bodyMeasurement("2026-01-01", 80, 0),
		bodyMeasurement("2026-01-08", 79, 0),
		bodyMeasurement("2026-01-15", 78, 0),
		bodyMeasurement("2026-01-22", 77, 0),
	})

	require.Len(t, stats.Trend, 4)
	assert.True(t, stats.HasWeekDelta)
	assert.InDelta(t, -0.99, stats.DeltaWeek, 0.01)
	assert.InDelta(t, -2.79, stats.DeltaSince, 0.01)
	assert.True(t, stats.HasPerWeek)
	assert.InDelta(t, -0.93, stats.PerWeek, 0.01)
}

func TestComputeBodyStats_NoWeekDeltaForShortHistory(t *testing.T) {
	stats := ComputeBodyStats([]*Measurement{
		bodyMeasurement("2026-01-01", 80, 0),
		bodyMeasurement("2026-01-03", 79, 0),
	})

	assert.False(t, stats.HasWeekDelta)
	assert.False(t, stats.HasPerWeek)
	assert.Zero(t, stats.DeltaWeek)
	assert.InDelta(t, -0.39, stats.DeltaSince, 0.01)
}

func TestComputeBodyStats_Waist(t *testing.T) {
	stats := ComputeBodyStats([]*Measurement{
		bodyMeasurement("2026-01-01", 80, 84),
		bodyMeasurement("2026-01-05", 79, 0), // no waist that day
	})

	assert.True(t, stats.HasWaist())
	assert.Equal(t, 84.0, stats.WaistNow)
	assert.Equal(t, "2026-01-01", stats.WaistDate.Format("2006-01-02"))
	require.Len(t, stats.Waist, 1)
	// The ratio is not computed without a recorded height.
	assert.Zero(t, stats.WaistRatio)
	assert.Empty(t, stats.WaistBand)
}

func TestWaistBandFor(t *testing.T) {
	assert.Empty(t, WaistBandFor(0))
	assert.Equal(t, WaistBandLow, WaistBandFor(0.35))
	assert.Equal(t, WaistBandHealthy, WaistBandFor(0.45))
	assert.Equal(t, WaistBandIncreased, WaistBandFor(0.55))
	assert.Equal(t, WaistBandHigh, WaistBandFor(0.65))
}

func TestSinceDate(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

	tests := map[string]string{
		"":          "2025-06-15",
		"7 day":     "2026-06-08",
		"3 months":  "2026-03-15",
		"5 years":   "2021-06-15",
		"nonsense":  "2025-06-15",
		"1 quarter": "2025-06-15",
	}

	for since, want := range tests {
		start, ok := SinceDate(since, now)
		require.True(t, ok, since)
		assert.Equal(t, want, start.Format("2006-01-02"), since)
	}

	_, ok := SinceDate("forever", now)
	assert.False(t, ok)
}

func TestGetBodyStats(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	for _, m := range []*Measurement{
		{Date: datatypes.Date(mustDate("2026-01-01")), Weight: 80, Height: 180},
		{Date: datatypes.Date(mustDate("2026-01-08")), Weight: 78, Waist: 90},
	} {
		m.UserID = u.ID
		require.NoError(t, m.Save(db))
	}

	stats, err := u.GetBodyStats("forever")
	require.NoError(t, err)
	require.True(t, stats.Measured())

	assert.Equal(t, 78.0, stats.Latest)
	assert.True(t, stats.HasWaist())
	// The height from 1 January applies to the waist reading of 8 January.
	assert.Equal(t, 180.0, stats.Height)
	assert.InDelta(t, 0.5, stats.WaistRatio, 0.001)
	assert.Equal(t, WaistBandIncreased, stats.WaistBand)
}

func TestGetBodyStats_UsesPeriod(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	old := &Measurement{UserID: u.ID, Date: datatypes.Date(mustDate("2020-01-01")), Weight: 90}
	recent := &Measurement{UserID: u.ID, Date: datatypes.Date(time.Now().AddDate(0, 0, -1)), Weight: 80}
	require.NoError(t, old.Save(db))
	require.NoError(t, recent.Save(db))

	stats, err := u.GetBodyStats("1 month")
	require.NoError(t, err)
	require.Len(t, stats.Weight, 1)
	assert.Equal(t, 80.0, stats.Weight[0].Value)
}

func TestGetBodyComparison(t *testing.T) {
	db := createMemoryDB(t)
	me := createStatsUser(t, db)

	other := createBodyUser(t, db, "other", false)
	private := createBodyUser(t, db, "private", false)

	for _, user := range []*User{me, other, private} {
		for i, weight := range []float64{80, 78} {
			m := &Measurement{
				UserID: user.ID,
				Date:   datatypes.Date(mustDate(fmt.Sprintf("2026-01-0%d", i+1))),
				Weight: weight,
			}
			require.NoError(t, m.Save(db))
		}
	}

	series, err := me.GetBodyComparison("forever")
	require.NoError(t, err)
	require.Len(t, series, 1, "only opted-in users are included")
	assert.Equal(t, me.Username, series[0].User.Username)
	require.Len(t, series[0].Points, 2)
	assert.InDelta(t, -2.5, series[0].Change(), 0.01)

	// Once another user opts in, they show up too.
	other.Profile.ShareMeasurements = true
	require.NoError(t, other.Profile.Save(db))

	series, err = me.GetBodyComparison("forever")
	require.NoError(t, err)
	require.Len(t, series, 2)
}

func TestMeasurementAt_SkipsEmptyValues(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	// A later measurement with only steps must not hide the last known weight.
	require.NoError(t, (&Measurement{UserID: u.ID, Date: datatypes.Date(mustDate("2026-01-01")), Weight: 80}).Save(db))
	require.NoError(t, (&Measurement{UserID: u.ID, Date: datatypes.Date(mustDate("2026-01-05")), Steps: 1000}).Save(db))

	assert.Equal(t, 80.0, u.WeightAt(mustDate("2026-01-05")))
	assert.Equal(t, 165.0, u.HeightAt(mustDate("2026-01-05")))
}

func createBodyUser(t *testing.T, db *gorm.DB, username string, share bool) *User {
	t.Helper()

	u := defaultUser()
	u.Username = username
	u.Name = username
	u.SetDB(db)
	require.NoError(t, u.Create(db))

	u.Profile.UserID = u.ID
	u.Profile.ShareMeasurements = share
	require.NoError(t, u.Profile.Save(db))

	return u
}

func mustDate(s string) time.Time {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}

	return d
}
