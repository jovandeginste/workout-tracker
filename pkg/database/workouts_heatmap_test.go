package database

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// straightTrack returns n points, each 10m apart.
func straightTrack(n int) []MapPoint {
	points := make([]MapPoint, n)
	for i := range n {
		points[i] = MapPoint{Lat: 50 + float64(i)*0.0001, Lng: 4, Distance2D: 10}
	}

	points[0].Distance2D = 0

	return points
}

func TestHeatmapPointsFor_Empty(t *testing.T) {
	result := heatmapPointsFor(nil)

	assert.NotNil(t, result, "empty result must not be nil, so it is not stored as NULL")
	assert.Empty(t, result)
}

func TestHeatmapPointsFor_KeepsOnePointPerSpacing(t *testing.T) {
	// 1001 points, 10m apart = 10km
	points := straightTrack(1001)

	result := heatmapPointsFor(points)

	// One point every 50m, including first and last
	assert.Len(t, result, 201)
	assert.Equal(t, newHeatmapPoint(&points[0]), result[0])
	assert.Equal(t, newHeatmapPoint(&points[1000]), result[len(result)-1])
}

func TestHeatmapPointsFor_KeepsLastPoint(t *testing.T) {
	points := straightTrack(8) // 70m: keeps 0m, 50m and 70m

	result := heatmapPointsFor(points)

	assert.Len(t, result, 3)
	assert.Equal(t, newHeatmapPoint(&points[7]), result[2])
}

func TestHeatmapPointsFor_SkipsPointsWithoutLocation(t *testing.T) {
	points := straightTrack(3)
	points[1].Lat, points[1].Lng = 0, 0
	points = append(points, MapPoint{Distance2D: 100})

	result := heatmapPointsFor(points)

	for _, p := range result {
		assert.NotEqual(t, HeatmapPoint{0, 0}, p)
	}

	assert.Len(t, result, 2)
}

func TestHeatmapPoint_ToOrbPoint(t *testing.T) {
	p := HeatmapPoint{50.1, 4.2}.ToOrbPoint()

	assert.InDelta(t, 4.2, p.Lon(), 0)
	assert.InDelta(t, 50.1, p.Lat(), 0)
}

func TestGetHeatmapPointsForUsers(t *testing.T) {
	db := createMemoryDB(t)

	u1 := createStatsUser(t, db)

	u2 := defaultUser()
	u2.Username = "other-heatmap-user"
	u2.SetDB(db)
	require.NoError(t, u2.Create(db))
	u2.Profile.UserID = u2.ID
	require.NoError(t, u2.Profile.Save(db))

	addPoints := func(u *User, name string, date time.Time, points []HeatmapPoint) *Workout {
		t.Helper()

		w := &Workout{UserID: u.ID, Date: date, Name: name, Type: WorkoutTypeRunning}
		require.NoError(t, db.Create(w).Error)

		md := &MapData{WorkoutID: w.ID}
		require.NoError(t, db.Create(md).Error)

		details := &MapDataDetails{MapDataID: md.ID, HeatmapPoints: points}
		require.NoError(t, db.Create(details).Error)

		return w
	}

	now := time.Now()
	addPoints(u1, "own", now.AddDate(0, -1, 0), []HeatmapPoint{{1, 2}})
	addPoints(u1, "old", now.AddDate(-2, 0, 0), []HeatmapPoint{{5, 6}})
	otherWorkout := addPoints(u2, "other", now.AddDate(0, -2, 0), []HeatmapPoint{{3, 4}})

	points, err := GetHeatmapPointsForUsers(db, []uint64{u1.ID}, nil, nil, "1 year", u1)
	require.NoError(t, err)
	assert.Equal(t, []HeatmapPoint{{1, 2}}, points)

	points, err = GetHeatmapPointsForUsers(db, nil, nil, nil, "forever", u1)
	require.NoError(t, err)
	assert.ElementsMatch(t, []HeatmapPoint{{1, 2}, {3, 4}, {5, 6}}, points)

	require.NoError(t, db.Model(otherWorkout).Update("private", true).Error)

	points, err = GetHeatmapPointsForUsers(db, nil, nil, nil, "forever", u1)
	require.NoError(t, err)
	assert.ElementsMatch(t, []HeatmapPoint{{1, 2}, {5, 6}}, points)
}

func TestUser_GetHeatmapPoints(t *testing.T) {
	db := createMemoryDB(t)
	u := defaultUser()
	require.NoError(t, u.Create(db))

	f1, err := gpxFS.ReadFile("sample1.gpx")
	require.NoError(t, err)

	ws, err := NewWorkout(u, WorkoutTypeAutoDetect, "", "file.gpx", f1)
	require.NoError(t, err)
	require.Len(t, ws, 1)
	require.NoError(t, ws[0].Save(db))

	expected := ws[0].Data.Details.HeatmapPoints
	require.NotEmpty(t, expected)
	assert.Less(t, len(expected), len(ws[0].Data.Details.Points))

	points, err := u.GetHeatmapPoints(db)
	require.NoError(t, err)
	assert.Equal(t, expected, points)

	other := &User{}
	other.ID = u.ID + 1
	points, err = other.GetHeatmapPoints(db)
	require.NoError(t, err)
	assert.Empty(t, points)

	// Simulate a workout processed before heatmap points existed
	detailsID := ws[0].Data.Details.ID
	require.NoError(t, db.Model(&MapDataDetails{}).Where("id = ?", detailsID).
		UpdateColumn("heatmap_points", nil).Error)
	require.NoError(t, db.Model(&Workout{}).Where("id = ?", ws[0].ID).UpdateColumn("dirty", false).Error)

	ids, err := GetMapDataDetailsWithoutHeatmap(db)
	require.NoError(t, err)
	assert.Equal(t, []uint64{detailsID}, ids)

	points, err = u.GetHeatmapPoints(db)
	require.NoError(t, err)
	assert.Empty(t, points)

	require.NoError(t, UpdateHeatmapPointsFor(db, detailsID))

	ids, err = GetMapDataDetailsWithoutHeatmap(db)
	require.NoError(t, err)
	assert.Empty(t, ids)

	points, err = u.GetHeatmapPoints(db)
	require.NoError(t, err)
	assert.Equal(t, expected, points)
}

func TestHeatmapBackfill_FillsDetectionPoints(t *testing.T) {
	populateGPXFS()

	db := createMemoryDB(t)
	u := defaultUser()
	require.NoError(t, u.Create(db))

	f, err := gpxFS.ReadFile("sample1.gpx")
	require.NoError(t, err)

	ws, err := NewWorkout(u, WorkoutTypeAutoDetect, "", "file.gpx", f)
	require.NoError(t, err)
	require.Len(t, ws, 1)

	w := ws[0]
	require.NoError(t, w.Save(db))

	detailsID := w.Data.Details.ID
	require.NoError(t, db.Model(&MapDataDetails{}).Where("id = ?", detailsID).
		UpdateColumn("detection_points", nil).Error)
	require.NoError(t, db.Model(&Workout{}).Where("id = ?", w.ID).UpdateColumn("dirty", false).Error)

	ids, err := GetMapDataDetailsWithoutHeatmap(db)
	require.NoError(t, err)
	assert.Contains(t, ids, detailsID)

	require.NoError(t, UpdateHeatmapPointsFor(db, detailsID))

	var details MapDataDetails
	require.NoError(t, db.First(&details, detailsID).Error)
	assert.NotEmpty(t, details.DetectionPoints)

	ids, err = GetMapDataDetailsWithoutHeatmap(db)
	require.NoError(t, err)
	assert.NotContains(t, ids, detailsID)
}

func TestHeatmapBackfill_SkipsDirtyWorkoutsAndKeepsFreshPoints(t *testing.T) {
	db := createMemoryDB(t)
	u := defaultUser()
	require.NoError(t, u.Create(db))

	f1, err := gpxFS.ReadFile("sample1.gpx")
	require.NoError(t, err)

	ws, err := NewWorkout(u, WorkoutTypeAutoDetect, "", "file.gpx", f1)
	require.NoError(t, err)
	require.Len(t, ws, 1)

	w := ws[0]
	require.NoError(t, w.Save(db))

	detailsID := w.Data.Details.ID
	require.NoError(t, db.Model(&MapDataDetails{}).Where("id = ?", detailsID).
		UpdateColumn("heatmap_points", nil).Error)

	// A dirty workout is left to the regular workout update
	require.NoError(t, db.Model(&Workout{}).Where("id = ?", w.ID).UpdateColumn("dirty", true).Error)

	ids, err := GetMapDataDetailsWithoutHeatmap(db)
	require.NoError(t, err)
	assert.Empty(t, ids)

	require.NoError(t, db.Model(&Workout{}).Where("id = ?", w.ID).UpdateColumn("dirty", false).Error)

	ids, err = GetMapDataDetailsWithoutHeatmap(db)
	require.NoError(t, err)
	assert.Equal(t, []uint64{detailsID}, ids)

	// Points stored by a workout update in the meantime are not overwritten
	fresh := []HeatmapPoint{{1, 2}}
	require.NoError(t, db.Model(&MapDataDetails{}).Where("id = ?", detailsID).Select("heatmap_points").
		Updates(&MapDataDetails{HeatmapPoints: fresh}).Error)

	require.NoError(t, UpdateHeatmapPointsFor(db, detailsID))

	points, err := u.GetHeatmapPoints(db)
	require.NoError(t, err)
	assert.Equal(t, fresh, points)
}
