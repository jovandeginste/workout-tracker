package database

import (
	"bytes"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGorm_Connect(t *testing.T) {
	db, err := Connect("memory", "", false, slog.Default())
	require.NoError(t, err)
	assert.NotNil(t, db)

	db, err = Connect("invalid-driver", "some-dsn", false, slog.Default())
	require.Error(t, err)
	assert.Nil(t, db)
}

func TestGorm_SQLLogsHideAPIKey(t *testing.T) {
	var logs bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	db, err := Connect("memory", "", false, logger)
	require.NoError(t, err)

	u := defaultUser()
	u.Active = true
	u.APIKey = "super-secret-api-key"
	require.NoError(t, u.Create(db))

	logs.Reset()

	_, err = GetUserByAPIKey(db.Debug(), u.APIKey)
	require.NoError(t, err)

	assert.NotContains(t, logs.String(), u.APIKey)
	assert.Contains(t, logs.String(), "api_key")
}

func TestGorm_PostMigrationActionsMapDataWithoutWorkout(t *testing.T) {
	db := createMemoryDB(t)

	require.NoError(t, db.Create(&MapData{Creator: "tester", WorkoutID: 42}).Error)
	require.NoError(t, postMigrationActions(db))
}

func TestGorm_PreMigrationActionsDeduplicatesMapDataDetails(t *testing.T) {
	db := createMemoryDB(t)

	require.NoError(t, db.Create(&MapData{
		Model:     Model{ID: 1},
		Creator:   "tester",
		WorkoutID: 101,
	}).Error)
	require.NoError(t, db.Create(&MapData{
		Model:     Model{ID: 2},
		Creator:   "tester",
		WorkoutID: 102,
	}).Error)

	// Historical databases could hold several details per map data, from
	// before the unique index existed. Drop it so we can recreate that state.
	const indexName = "idx_map_data_details_map_data_id"

	require.True(t, db.Migrator().HasIndex(&MapDataDetails{}, indexName))
	require.NoError(t, db.Migrator().DropIndex(&MapDataDetails{}, indexName))

	base := time.Date(2024, time.January, 1, 12, 0, 0, 0, time.UTC)

	details := []*MapDataDetails{
		{Model: Model{CreatedAt: base}, MapDataID: 1},
		{Model: Model{CreatedAt: base.Add(time.Hour)}, MapDataID: 1},
		{Model: Model{CreatedAt: base.Add(2 * time.Hour)}, MapDataID: 1},
		{Model: Model{CreatedAt: base}, MapDataID: 2},
	}

	for _, d := range details {
		require.NoError(t, db.Create(d).Error)
	}

	require.NoError(t, preMigrationActions(db))

	var remaining []MapDataDetails

	require.NoError(t, db.Order("id").Find(&remaining).Error)

	// Exactly one row per map_data_id survives: the newest one for the
	// duplicated map data, and the unrelated one untouched.
	require.Len(t, remaining, 2)
	assert.Equal(t, details[2].ID, remaining[0].ID)
	assert.Equal(t, uint64(1), remaining[0].MapDataID)
	assert.Equal(t, details[3].ID, remaining[1].ID)
	assert.Equal(t, uint64(2), remaining[1].MapDataID)
}
