package database

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkoutFilters_SetDefaultsEquipment(t *testing.T) {
	filters := WorkoutFilters{Equipment: []uint64{0, 3, 0, 5}}

	filters.setDefaults()

	assert.Equal(t, []uint64{3, 5}, filters.Equipment)
}

func TestWorkoutFilters_SetDefaultsUsernames(t *testing.T) {
	filters := WorkoutFilters{Usernames: []string{"", "jo", "", "other"}}

	filters.setDefaults()

	assert.Equal(t, []string{"jo", "other"}, filters.Usernames)
}

func TestWorkoutFilters_SetDefaultsOrderDir(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		want string
	}{
		{name: "empty", dir: "", want: "desc"},
		{name: "asc", dir: "asc", want: "asc"},
		{name: "desc", dir: "desc", want: "desc"},
		{name: "injected", dir: "desc, (SELECT * FROM injected_table)", want: "desc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filters := WorkoutFilters{OrderDir: tt.dir}

			filters.setDefaults()

			assert.Equal(t, tt.want, filters.OrderDir)
		})
	}
}

func TestWorkoutFilters_RejectsInjectedOrderDir(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)
	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 100)

	filters := WorkoutFilters{
		OrderBy:  "date",
		OrderDir: "desc, (SELECT * FROM injected_table)",
	}

	workouts, err := GetWorkouts(filters.ToQuery(db))
	require.NoError(t, err)
	require.Len(t, workouts, 1)
}

func TestWorkoutFilters_TypeSplitsCustomSubtype(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	custom := CustomWorkoutType("alpine climbing")
	customWorkout := createStatsWorkout(t, db, u, WorkoutTypeOther, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 100)
	require.NoError(t, db.Model(customWorkout).Update("custom_type", custom.CustomTypeName()).Error)
	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 1, 2, 10, 0, 0, 0, time.UTC), 2000, 200)

	filters := WorkoutFilters{Types: []WorkoutType{custom}}

	workouts, err := GetWorkouts(filters.ToQuery(db))
	require.NoError(t, err)
	require.Len(t, workouts, 1)
	assert.Equal(t, customWorkout.ID, workouts[0].ID)
}

func TestWorkoutFilters_TypeOtherIncludesCustomSubtypes(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	custom := CustomWorkoutType("alpine climbing")
	customWorkout := createStatsWorkout(t, db, u, WorkoutTypeOther, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 100)
	require.NoError(t, db.Model(customWorkout).Update("custom_type", custom.CustomTypeName()).Error)
	plainOther := createStatsWorkout(t, db, u, WorkoutTypeOther, time.Date(2025, 1, 2, 10, 0, 0, 0, time.UTC), 2000, 200)
	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 1, 3, 10, 0, 0, 0, time.UTC), 3000, 300)

	filters := WorkoutFilters{Types: []WorkoutType{WorkoutTypeOther}}

	workouts, err := GetWorkouts(filters.ToQuery(db))
	require.NoError(t, err)
	require.Len(t, workouts, 2)

	ids := []uint64{workouts[0].ID, workouts[1].ID}
	assert.ElementsMatch(t, []uint64{customWorkout.ID, plainOther.ID}, ids)
}

func TestWorkoutFilters_TypeCustomDoesNotCollideWithBuiltIn(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	custom := CustomWorkoutType("running")
	customWorkout := createStatsWorkout(t, db, u, WorkoutTypeOther, time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC), 1000, 100)
	require.NoError(t, db.Model(customWorkout).Update("custom_type", custom.CustomTypeName()).Error)
	createStatsWorkout(t, db, u, WorkoutTypeRunning, time.Date(2025, 1, 2, 10, 0, 0, 0, time.UTC), 2000, 200)

	filters := WorkoutFilters{Types: []WorkoutType{WorkoutTypeRunning}}

	workouts, err := GetWorkouts(filters.ToQuery(db))
	require.NoError(t, err)
	require.Len(t, workouts, 1)
	assert.Equal(t, WorkoutTypeRunning, workouts[0].Type)

	customFilters := WorkoutFilters{Types: []WorkoutType{custom}}

	workouts, err = GetWorkouts(customFilters.ToQuery(db))
	require.NoError(t, err)
	require.Len(t, workouts, 1)
	assert.Equal(t, customWorkout.ID, workouts[0].ID)
}

func TestWorkoutFilters_Equipment(t *testing.T) {
	db := createMemoryDB(t)
	u := createStatsUser(t, db)

	workout := func(name string, date time.Time) *Workout {
		w := &Workout{
			UserID: u.ID,
			Date:   date,
			Name:   name,
			Type:   WorkoutTypeRunning,
		}
		require.NoError(t, db.Create(w).Error)

		return w
	}

	w1 := workout("first", time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC))
	w2 := workout("second", time.Date(2025, 1, 2, 10, 0, 0, 0, time.UTC))

	e1 := &Equipment{Name: "filter test bike", UserID: u.ID}
	e2 := &Equipment{Name: "filter test shoes", UserID: u.ID}
	require.NoError(t, db.Create(e1).Error)
	require.NoError(t, db.Create(e2).Error)

	require.NoError(t, db.Model(w1).Association("Equipment").Append(e1))
	require.NoError(t, db.Model(w2).Association("Equipment").Append(e2))

	tests := []struct {
		name      string
		equipment []uint64
		want      []uint64
	}{
		{name: "no filter", want: []uint64{w2.ID, w1.ID}},
		{name: "one equipment", equipment: []uint64{e1.ID}, want: []uint64{w1.ID}},
		{name: "multiple equipment", equipment: []uint64{e1.ID, e2.ID}, want: []uint64{w2.ID, w1.ID}},
		{name: "unknown equipment", equipment: []uint64{e1.ID + e2.ID + 1000}, want: []uint64{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filters := WorkoutFilters{Equipment: tt.equipment}

			workouts, err := GetWorkouts(filters.ToQuery(db))
			require.NoError(t, err)

			ids := make([]uint64, len(workouts))
			for i, w := range workouts {
				ids[i] = w.ID
			}

			assert.Equal(t, tt.want, ids)
		})
	}
}
