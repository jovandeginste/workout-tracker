package database

import (
	"context"
	"testing"
	"time"

	"github.com/invopop/ctxi18n"
	"github.com/jovandeginste/workout-tracker/v2/pkg/converters"
	apptranslations "github.com/jovandeginste/workout-tracker/v2/translations"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func createStatsUser(t *testing.T, db *gorm.DB) *User {
	t.Helper()

	u := defaultUser()
	u.SetDB(db)

	require.NoError(t, u.Create(db))

	u.Profile.UserID = u.ID
	require.NoError(t, u.Profile.Save(db))

	return u
}

func createStatsWorkout(t *testing.T, db *gorm.DB, u *User, wt WorkoutType, date time.Time, distance, up float64) *Workout {
	t.Helper()

	w := &Workout{
		UserID: u.ID,
		Date:   date,
		Name:   "workout",
		Type:   wt,
	}
	require.NoError(t, db.Create(w).Error)

	md := &MapData{
		WorkoutID: w.ID,
		WorkoutData: converters.WorkoutData{
			TotalDistance: distance,
			TotalUp:       up,
			TotalDuration: time.Hour,
		},
	}
	require.NoError(t, db.Create(md).Error)

	return w
}

func createCustomStatsWorkout(t *testing.T, db *gorm.DB, u *User, custom WorkoutType, date time.Time, distance, up float64) {
	t.Helper()

	w := createStatsWorkout(t, db, u, WorkoutTypeOther, date, distance, up)
	require.NoError(t, db.Model(w).Update("custom_type", custom.CustomTypeName()).Error)
}

func TestUser_GetStatisticsForUsers(t *testing.T) {
	db := createMemoryDB(t)
	u1 := createStatsUser(t, db)

	u2 := defaultUser()
	u2.Username = "other-username"
	u2.SetDB(db)
	require.NoError(t, u2.Create(db))
	u2.Profile.UserID = u2.ID
	require.NoError(t, u2.Profile.Save(db))

	require.NoError(t, ctxi18n.LoadWithDefault(apptranslations.FS(), "en"))
	ctx, err := ctxi18n.WithLocale(context.Background(), "en")
	require.NoError(t, err)
	u1.SetContext(ctx)

	createStatsWorkout(t, db, u1, WorkoutTypeRunning, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 100)
	createStatsWorkout(t, db, u2, WorkoutTypeRunning, time.Date(2025, 1, 2, 10, 0, 0, 0, time.UTC), 2000, 200)

	assertStatistics := func(t *testing.T, stats *Statistics, wantWorkouts int, wantDistance float64) {
		t.Helper()

		require.Contains(t, stats.Buckets, WorkoutTypeRunning)
		require.Len(t, stats.Buckets[WorkoutTypeRunning].Buckets, 1)

		for _, bucket := range stats.Buckets[WorkoutTypeRunning].Buckets {
			assert.Equal(t, wantWorkouts, bucket.Workouts)
			assert.Equal(t, wantDistance, bucket.Distance)
		}
	}

	t.Run("without a user selection it only includes the user", func(t *testing.T) {
		stats, err := u1.GetStatistics(StatConfig{Since: "forever", Per: "month"}, u1)
		require.NoError(t, err)

		assertStatistics(t, stats, 1, 1000)
	})

	t.Run("with selected users it combines their statistics", func(t *testing.T) {
		config := StatConfig{Since: "forever", Per: "month"}
		config.SetUserIDs([]uint64{u1.ID, u2.ID})

		stats, err := u1.GetStatistics(config, u1)
		require.NoError(t, err)

		assertStatistics(t, stats, 2, 3000)
	})

	t.Run("with all users it includes all visible statistics", func(t *testing.T) {
		config := StatConfig{Since: "forever", Per: "month"}
		config.SetAllUsers()

		stats, err := u1.GetStatistics(config, u1)
		require.NoError(t, err)

		assertStatistics(t, stats, 2, 3000)
	})
}

func TestUser_GetStatisticsPerWeek(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	require.NoError(t, ctxi18n.LoadWithDefault(apptranslations.FS(), "en"))
	ctx, err := ctxi18n.WithLocale(context.Background(), "en")
	require.NoError(t, err)
	u.SetContext(ctx)

	// Monday 2025-12-29 to Sunday 2026-01-04 is one week across New Year
	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 12, 29, 10, 0, 0, 0, time.UTC), 5000, 0)
	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 12, 31, 10, 0, 0, 0, time.UTC), 5000, 0)
	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC), 10000, 0)
	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2026, 1, 3, 10, 0, 0, 0, time.UTC), 10000, 0)

	stats, err := u.GetStatistics(StatConfig{Since: "forever", Per: "week"}, u)
	require.NoError(t, err)
	require.Contains(t, stats.Buckets, WorkoutTypeRunning)

	buckets := stats.Buckets[WorkoutTypeRunning].Buckets
	require.Len(t, buckets, 1)

	for _, bucket := range buckets {
		assert.Equal(t, "2025-12-29", bucket.Bucket)
		assert.Equal(t, 4, bucket.Workouts)
		assert.Equal(t, 30000.0, bucket.Distance)
	}
}

func TestUser_GetDefaultTotals_MultipleTypes(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 100)
	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 2, 1, 10, 0, 0, 0, time.UTC), 2000, 200)
	createStatsWorkout(t, db, u, WorkoutTypeCycling, time.Date(2025, 3, 1, 10, 0, 0, 0, time.UTC), 30000, 300)

	u.Profile.TotalsShow = WorkoutTypeList{WorkoutTypeCycling, WorkoutTypeRunning}

	totals, err := u.GetDefaultTotals(u)
	require.NoError(t, err)
	require.Len(t, totals, 2)

	assert.Equal(t, WorkoutTypeCycling, totals[0].WorkoutType)
	assert.Equal(t, 1, totals[0].Workouts)
	assert.Equal(t, 30000.0, totals[0].Distance)
	assert.Equal(t, 300.0, totals[0].Up)
	assert.Equal(t, time.Hour, totals[0].Duration)

	assert.Equal(t, WorkoutTypeRunning, totals[1].WorkoutType)
	assert.Equal(t, 2, totals[1].Workouts)
	assert.Equal(t, 3000.0, totals[1].Distance)
	assert.Equal(t, 300.0, totals[1].Up)
	assert.Equal(t, 2*time.Hour, totals[1].Duration)
}

func TestUser_GetDefaultTotals_AutoDetect(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 100)
	createStatsWorkout(t, db, u, WorkoutTypeCycling, time.Date(2025, 2, 1, 10, 0, 0, 0, time.UTC), 30000, 300)
	createStatsWorkout(t, db, u, WorkoutTypeCycling, time.Date(2025, 3, 1, 10, 0, 0, 0, time.UTC), 30000, 300)

	u.Profile.TotalsShow = WorkoutTypeList{WorkoutTypeAutoDetect, WorkoutTypeCycling}

	totals, err := u.GetDefaultTotals(u)
	require.NoError(t, err)
	require.Len(t, totals, 1, "auto-detect should resolve to the most used type and dedupe")

	assert.Equal(t, WorkoutTypeCycling, totals[0].WorkoutType)
	assert.Equal(t, 2, totals[0].Workouts)
}

func TestUser_GetDefaultTotals_EmptyDefaultsToAutoDetect(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	createStatsWorkout(t, db, u, WorkoutTypeSwimming, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1500, 10)

	u.Profile.TotalsShow = nil

	totals, err := u.GetDefaultTotals(u)
	require.NoError(t, err)
	require.Len(t, totals, 1)

	assert.Equal(t, WorkoutTypeSwimming, totals[0].WorkoutType)
}

func TestUser_GetDefaultTotals_WithoutWorkouts(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	u.Profile.TotalsShow = WorkoutTypeList{WorkoutTypeSwimming}

	totals, err := u.GetDefaultTotals(u)
	require.NoError(t, err)
	require.Len(t, totals, 1)

	assert.Equal(t, WorkoutTypeSwimming, totals[0].WorkoutType)
	assert.Equal(t, 0, totals[0].Workouts)
	assert.Zero(t, totals[0].Distance)
	assert.Zero(t, totals[0].Up)
}

func TestUser_GetDefaultTotals_AutoDetectWithoutWorkouts(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	u.Profile.TotalsShow = WorkoutTypeList{WorkoutTypeAutoDetect}

	totals, err := u.GetDefaultTotals(u)
	require.NoError(t, err)
	require.Len(t, totals, 1)

	assert.Equal(t, WorkoutTypeAutoDetect, totals[0].WorkoutType)
	assert.Equal(t, 0, totals[0].Workouts)
}

func TestUser_GetDefaultTotals_Anonymous(t *testing.T) {
	totals, err := AnonymousUser().GetDefaultTotals(nil)

	require.ErrorIs(t, err, ErrAnonymousUser)
	assert.Nil(t, totals)
}

func TestUser_GetTotalsFor_Empty(t *testing.T) {
	totals, err := (&User{}).GetTotalsFor(nil, nil)

	require.NoError(t, err)
	assert.Nil(t, totals)
}

func TestUser_GetAllRecords_SortsByWorkoutCount(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	for i := range 3 {
		createStatsWorkout(t, db, u, WorkoutTypeCycling, time.Date(2025, 1, i+1, 10, 0, 0, 0, time.UTC), 30000, 100)
	}

	for i := range 2 {
		createStatsWorkout(t, db, u, WorkoutTypeSwimming, time.Date(2025, 2, i+1, 10, 0, 0, 0, time.UTC), 1500, 10)
	}

	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 3, 1, 10, 0, 0, 0, time.UTC), 5000, 50)

	records, err := u.GetAllRecords(u)
	require.NoError(t, err)

	var order []WorkoutType
	for _, r := range records {
		if r.Active {
			order = append(order, r.WorkoutType)
		}
	}

	assert.Equal(t, []WorkoutType{WorkoutTypeCycling, WorkoutTypeSwimming, WorkoutTypeRunning}, order)
	assert.Equal(t, 3, records[0].Workouts)
	assert.Equal(t, 2, records[1].Workouts)
	assert.Equal(t, 1, records[2].Workouts)
}

func TestUser_GetStatistics_CustomType(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	require.NoError(t, ctxi18n.LoadWithDefault(apptranslations.FS(), "en"))
	ctx, err := ctxi18n.WithLocale(context.Background(), "en")
	require.NoError(t, err)
	u.SetContext(ctx)

	custom := CustomWorkoutType("alpine climbing")
	createCustomStatsWorkout(t, db, u, custom, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 100)

	stats, err := u.GetStatistics(StatConfig{Since: "forever", Per: "month"}, u)
	require.NoError(t, err)
	require.Contains(t, stats.Buckets, custom)
	assert.Equal(t, "alpine climbing", stats.Buckets[custom].LocalWorkoutType)
	require.Len(t, stats.Buckets[custom].Buckets, 1)

	for _, bucket := range stats.Buckets[custom].Buckets {
		assert.Equal(t, 1, bucket.Workouts)
		assert.Equal(t, 1000.0, bucket.Distance)
	}
}

func TestUser_GetStatistics_CustomTypeKeepsStoredLabel(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	require.NoError(t, ctxi18n.LoadWithDefault(apptranslations.FS(), "en"))
	ctx, err := ctxi18n.WithLocale(context.Background(), "en")
	require.NoError(t, err)
	u.SetContext(ctx)

	custom := CustomWorkoutType(" alpine climbing ")
	w := createDistancePaceWorkout(t, db, u, WorkoutTypeOther, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 3)
	require.NoError(t, db.Model(w).Update("custom_type", custom.CustomTypeName()).Error)

	stats, err := u.GetStatistics(StatConfig{Since: "forever", Per: "month"}, u)
	require.NoError(t, err)
	require.Contains(t, stats.Buckets, custom)
	assert.Equal(t, " alpine climbing ", stats.Buckets[custom].LocalWorkoutType)

	points, err := u.GetDistancePacePoints(StatConfig{Since: "forever"}, []WorkoutType{custom}, true, u)
	require.NoError(t, err)
	require.Len(t, points, 1)
	assert.Equal(t, custom, points[0].WorkoutType)
}

func TestUser_GetAllRecords_CustomType(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	custom := CustomWorkoutType("alpine climbing")
	createCustomStatsWorkout(t, db, u, custom, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 100)
	createCustomStatsWorkout(t, db, u, custom, time.Date(2025, 2, 1, 10, 0, 0, 0, time.UTC), 2000, 200)
	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 3, 1, 10, 0, 0, 0, time.UTC), 5000, 50)

	records, err := u.GetAllRecords(u)
	require.NoError(t, err)
	require.Len(t, records, 2)

	assert.Equal(t, custom, records[0].WorkoutType)
	assert.Equal(t, 2, records[0].Workouts)
	assert.Equal(t, WorkoutTypeRunning, records[1].WorkoutType)
}

func TestUser_GetDefaultTotals_OtherExpandsToCustomTypes(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	custom := CustomWorkoutType("alpine climbing")
	createCustomStatsWorkout(t, db, u, custom, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 100)
	createCustomStatsWorkout(t, db, u, custom, time.Date(2025, 2, 1, 10, 0, 0, 0, time.UTC), 2000, 200)
	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 3, 1, 10, 0, 0, 0, time.UTC), 5000, 50)

	u.Profile.TotalsShow = WorkoutTypeList{WorkoutTypeOther}

	totals, err := u.GetDefaultTotals(u)
	require.NoError(t, err)
	require.Len(t, totals, 1)

	assert.Equal(t, custom, totals[0].WorkoutType)
	assert.Equal(t, 2, totals[0].Workouts)
	assert.Equal(t, 3000.0, totals[0].Distance)
}

func TestUser_GetDefaultTotals_AutoDetectOtherStaysSingleType(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	custom := CustomWorkoutType("alpine climbing")
	createCustomStatsWorkout(t, db, u, custom, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 100)
	createStatsWorkout(t, db, u, WorkoutTypeOther, time.Date(2025, 2, 1, 10, 0, 0, 0, time.UTC), 2000, 200)
	createStatsWorkout(t, db, u, WorkoutTypeOther, time.Date(2025, 3, 1, 10, 0, 0, 0, time.UTC), 3000, 300)

	// Auto-detect resolves to the most-used type; it must not expand to all
	// subtypes of "other".
	u.Profile.TotalsShow = nil

	totals, err := u.GetDefaultTotals(u)
	require.NoError(t, err)
	require.Len(t, totals, 1)

	assert.Equal(t, WorkoutTypeOther, totals[0].WorkoutType)
	assert.Equal(t, 2, totals[0].Workouts)
	assert.Equal(t, 5000.0, totals[0].Distance)
}

func TestUser_GetTotals_OtherIncludesCustomTypes(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	custom := CustomWorkoutType("alpine climbing")
	createCustomStatsWorkout(t, db, u, custom, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 100)
	createStatsWorkout(t, db, u, WorkoutTypeOther, time.Date(2025, 2, 1, 10, 0, 0, 0, time.UTC), 2000, 200)
	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 3, 1, 10, 0, 0, 0, time.UTC), 5000, 50)

	total, err := u.GetTotals(WorkoutTypeOther, u)
	require.NoError(t, err)

	assert.Equal(t, WorkoutTypeOther, total.WorkoutType)
	assert.Equal(t, 2, total.Workouts)
	assert.Equal(t, 3000.0, total.Distance)

	total, err = u.GetTotals(custom, u)
	require.NoError(t, err)

	assert.Equal(t, custom, total.WorkoutType)
	assert.Equal(t, 1, total.Workouts)
	assert.Equal(t, 1000.0, total.Distance)
}

func TestUser_GetTotals_OtherWithoutWorkouts(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 100)

	total, err := u.GetTotals(WorkoutTypeOther, u)
	require.NoError(t, err)

	assert.Equal(t, 0, total.Workouts)
	assert.Equal(t, "all", total.Bucket)

	total, err = u.GetTotals(WorkoutTypeSwimming, u)
	require.NoError(t, err)

	assert.Equal(t, 0, total.Workouts)
	assert.Equal(t, "all", total.Bucket)
}

func TestUser_GetAllRecords_MissingMetric(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	w := createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 5000, 50)
	require.NoError(t, db.Exec("UPDATE map_data SET average_speed_no_pause = NULL WHERE workout_id = ?", w.ID).Error)

	records, err := u.GetAllRecords(u)
	require.NoError(t, err)
	require.Len(t, records, 1)

	assert.Equal(t, 1, records[0].Workouts)
	assert.Equal(t, 5000.0, records[0].Distance.Value)
	assert.Zero(t, records[0].AverageSpeedNoPause.Value)
}

func TestUser_GetRecords_DefaultOtherUsesContainer(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	customA := CustomWorkoutType("alpine climbing")
	customB := CustomWorkoutType("packrafting")
	createCustomStatsWorkout(t, db, u, customA, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 100)
	createCustomStatsWorkout(t, db, u, customB, time.Date(2025, 2, 1, 10, 0, 0, 0, time.UTC), 2000, 200)

	u.Profile.TotalsShow = WorkoutTypeList{WorkoutTypeOther}

	r, err := u.GetRecords("", u)
	require.NoError(t, err)

	assert.Equal(t, WorkoutTypeOther, r.WorkoutType)
	assert.Equal(t, 2, r.Workouts)
	assert.Equal(t, 2000.0, r.Distance.Value)
}

func TestUser_GetAllRecords_CustomTypeDoesNotCollideWithBuiltIn(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	custom := CustomWorkoutType("running")
	createCustomStatsWorkout(t, db, u, custom, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 100)
	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 2, 1, 10, 0, 0, 0, time.UTC), 5000, 50)
	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 3, 1, 10, 0, 0, 0, time.UTC), 6000, 60)

	records, err := u.GetAllRecords(u)
	require.NoError(t, err)
	require.Len(t, records, 2)

	assert.Equal(t, WorkoutTypeRunning, records[0].WorkoutType)
	assert.Equal(t, 2, records[0].Workouts)
	assert.Equal(t, custom, records[1].WorkoutType)
	assert.Equal(t, 1, records[1].Workouts)
	assert.Equal(t, 1000.0, records[1].Distance.Value)
}

func createDistancePaceWorkout(t *testing.T, db *gorm.DB, u *User, wt WorkoutType, date time.Time, distance, speed float64, speedNoPause ...float64) *Workout {
	t.Helper()

	noPause := speed
	if len(speedNoPause) > 0 {
		noPause = speedNoPause[0]
	}

	w := &Workout{
		UserID: u.ID,
		Date:   date,
		Name:   "distance pace workout",
		Type:   wt,
	}
	require.NoError(t, db.Create(w).Error)

	md := &MapData{
		WorkoutID: w.ID,
		WorkoutData: converters.WorkoutData{
			TotalDistance:       distance,
			TotalDuration:       time.Hour,
			AverageSpeed:        speed,
			AverageSpeedNoPause: noPause,
		},
	}
	require.NoError(t, db.Create(md).Error)

	return w
}

func TestUser_GetDistancePacePoints(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	require.NoError(t, ctxi18n.LoadWithDefault(apptranslations.FS(), "en"))
	ctx, err := ctxi18n.WithLocale(context.Background(), "en")
	require.NoError(t, err)
	u.SetContext(ctx)

	recent := time.Now().AddDate(0, -1, 0)
	old := time.Now().AddDate(-2, 0, 0)

	createDistancePaceWorkout(t, db, u, WorkoutTypeRunning, recent, 5000, 3)
	createDistancePaceWorkout(t, db, u, WorkoutTypeCycling, recent.Add(time.Hour), 30000, 8)
	createDistancePaceWorkout(t, db, u, WorkoutTypeRunning, old, 4000, 2.5)

	// Workouts without distance or speed are not part of the chart.
	createStatsWorkout(t, db, u, WorkoutTypeWeightLifting, recent.Add(2*time.Hour), 0, 0)

	points, err := u.GetDistancePacePoints(StatConfig{Since: "1 year"}, nil, true, u)
	require.NoError(t, err)
	require.Len(t, points, 2)

	assert.Equal(t, WorkoutTypeRunning, points[0].WorkoutType)
	assert.Equal(t, 5000.0, points[0].Distance)
	assert.Equal(t, 3.0, points[0].AverageSpeed)
	assert.NotEmpty(t, points[0].LocalWorkoutType)

	assert.Equal(t, WorkoutTypeCycling, points[1].WorkoutType)
	assert.Equal(t, 30000.0, points[1].Distance)
	assert.Equal(t, 8.0, points[1].AverageSpeed)

	points, err = u.GetDistancePacePoints(StatConfig{Since: "1 year"}, []WorkoutType{WorkoutTypeCycling}, true, u)
	require.NoError(t, err)
	require.Len(t, points, 1)
	assert.Equal(t, WorkoutTypeCycling, points[0].WorkoutType)

	points, err = u.GetDistancePacePoints(StatConfig{Since: "forever"}, nil, true, u)
	require.NoError(t, err)
	require.Len(t, points, 3)
	assert.Equal(t, WorkoutTypeRunning, points[0].WorkoutType)
	assert.Equal(t, old.Year(), points[0].Date.Year())
}

func TestUser_GetDistancePacePointsFilterByEquipment(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	require.NoError(t, ctxi18n.LoadWithDefault(apptranslations.FS(), "en"))
	ctx, err := ctxi18n.WithLocale(context.Background(), "en")
	require.NoError(t, err)
	u.SetContext(ctx)

	date := time.Now().AddDate(0, -1, 0)

	withEquipment := createDistancePaceWorkout(t, db, u, WorkoutTypeRunning, date, 5000, 3)
	createDistancePaceWorkout(t, db, u, WorkoutTypeRunning, date.Add(time.Hour), 6000, 3)

	e := &Equipment{Name: "distance pace filter shoes", UserID: u.ID}
	require.NoError(t, db.Create(e).Error)
	require.NoError(t, db.Model(withEquipment).Association("Equipment").Append(e))

	points, err := u.GetDistancePacePoints(StatConfig{Since: "forever", Equipment: []uint64{e.ID}}, nil, true, u)
	require.NoError(t, err)
	require.Len(t, points, 1)
	assert.Equal(t, 5000.0, points[0].Distance)
}

func TestUser_GetDistancePacePointsWithoutPause(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	require.NoError(t, ctxi18n.LoadWithDefault(apptranslations.FS(), "en"))
	ctx, err := ctxi18n.WithLocale(context.Background(), "en")
	require.NoError(t, err)
	u.SetContext(ctx)

	date := time.Now().AddDate(0, -1, 0)
	createDistancePaceWorkout(t, db, u, WorkoutTypeRunning, date, 5000, 3, 4)

	withPause, err := u.GetDistancePacePoints(StatConfig{Since: "forever"}, nil, true, u)
	require.NoError(t, err)
	require.Len(t, withPause, 1)
	assert.Equal(t, 3.0, withPause[0].AverageSpeed)

	withoutPause, err := u.GetDistancePacePoints(StatConfig{Since: "forever"}, nil, false, u)
	require.NoError(t, err)
	require.Len(t, withoutPause, 1)
	assert.Equal(t, 4.0, withoutPause[0].AverageSpeed)
}
