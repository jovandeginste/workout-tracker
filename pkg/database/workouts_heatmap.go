package database

import (
	"math"

	"github.com/paulmach/orb"
	"gorm.io/gorm"
)

// heatmapPointSpacing is the minimum distance (in meters) between two
// consecutive heatmap points of a workout. At heatmap resolution, denser
// tracks add nothing visually but cost memory and bandwidth.
const heatmapPointSpacing = 50.0

// heatmapPrecision rounds coordinates to 5 decimals (~1 meter).
const heatmapPrecision = 1e5

// HeatmapPoint is a [lat, lng] pair, stored compactly as a JSON array.
type HeatmapPoint [2]float64

func (h HeatmapPoint) ToOrbPoint() *orb.Point {
	return &orb.Point{h[1], h[0]}
}

func newHeatmapPoint(p *MapPoint) HeatmapPoint {
	return HeatmapPoint{
		math.Round(p.Lat*heatmapPrecision) / heatmapPrecision,
		math.Round(p.Lng*heatmapPrecision) / heatmapPrecision,
	}
}

// heatmapPointsFor thins out the points of a track, keeping one point every
// heatmapPointSpacing meters, plus the last point. The result is never nil,
// so it is stored as "[]" instead of NULL, which marks it as calculated.
func heatmapPointsFor(points []MapPoint) []HeatmapPoint {
	result := []HeatmapPoint{}

	var (
		sinceLast  float64
		last       *MapPoint
		lastIsKept bool
	)

	for i := range points {
		p := &points[i]
		sinceLast += p.Distance2D

		if p.IsZero() {
			continue
		}

		lastIsKept = last == nil || sinceLast >= heatmapPointSpacing
		if lastIsKept {
			result = append(result, newHeatmapPoint(p))
			sinceLast = 0
		}

		last = p
	}

	if last != nil && !lastIsKept {
		result = append(result, newHeatmapPoint(last))
	}

	return result
}

// UpdateHeatmapPoints recalculates the heatmap and route detection points from
// the track points.
func (d *MapDataDetails) UpdateHeatmapPoints() {
	d.HeatmapPoints = heatmapPointsFor(d.Points)
	d.DetectionPoints = detectionPointsFor(d.Points)
}

// GetHeatmapPoints returns the heatmap points of all workouts of the user.
// Only the (small) heatmap_points column is read; the full track points are
// never loaded, keeping memory usage independent of the history size.
func (u *User) GetHeatmapPoints(db *gorm.DB) ([]HeatmapPoint, error) {
	return u.GetHeatmapPointsForTypes(db, nil, nil)
}

func (u *User) GetHeatmapPointsForTypes(db *gorm.DB, types []WorkoutType, equipment []uint64) ([]HeatmapPoint, error) {
	return GetHeatmapPointsForUsers(db, []uint64{u.ID}, types, equipment, "forever", u)
}

// GetHeatmapPointsForUsers returns the heatmap points for the given users,
// limited to the workouts the viewer may see. An empty user list includes all
// visible users.
func GetHeatmapPointsForUsers(db *gorm.DB, userIDs []uint64, types []WorkoutType, equipment []uint64, since string, viewer *User) ([]HeatmapPoint, error) {
	var details []*MapDataDetails

	query := VisibleWorkouts(db, viewer).
		Model(&MapDataDetails{}).
		Select("map_data_details.id", "map_data_details.heatmap_points").
		Joins("JOIN map_data ON map_data.id = map_data_details.map_data_id").
		Joins("JOIN workouts ON workouts.id = map_data.workout_id").
		Where("map_data_details.heatmap_points IS NOT NULL")

	if len(userIDs) > 0 {
		query = query.Where("workouts.user_id IN ?", userIDs)
	}

	if since != "" && since != "forever" {
		query = query.Where(GetDateLimitExpression(db.Dialector.Name()), "-"+since)
	}

	if len(types) > 0 {
		query = query.Where(workoutTypeExpression+" IN ?", types)
	}

	if len(equipment) > 0 {
		query = query.Where(
			"workouts.id IN (SELECT workout_id FROM workout_equipment WHERE equipment_id IN ?)",
			equipment,
		)
	}

	err := query.Find(&details).Error
	if err != nil {
		return nil, err
	}

	var result []HeatmapPoint
	for _, d := range details {
		result = append(result, d.HeatmapPoints...)
	}

	return result, nil
}

// GetMapDataDetailsWithoutHeatmap returns the IDs of the map data details for
// which the heatmap or route detection points were not calculated yet. Dirty
// workouts are skipped: their update recalculates the cached points anyway.
func GetMapDataDetailsWithoutHeatmap(db *gorm.DB) ([]uint64, error) {
	var ids []uint64

	err := db.Model(&MapDataDetails{}).
		Joins("JOIN map_data ON map_data.id = map_data_details.map_data_id").
		Joins("JOIN workouts ON workouts.id = map_data.workout_id").
		Where("map_data_details.heatmap_points IS NULL OR map_data_details.detection_points IS NULL").
		Where("workouts.dirty = ?", false).
		Pluck("map_data_details.id", &ids).Error

	return ids, err
}

// UpdateHeatmapPointsFor calculates and stores the cached points of a single
// map data details record. The write only happens while at least one of the
// cache columns is still NULL, so it never overwrites points that a workout
// update stored in the meantime.
func UpdateHeatmapPointsFor(db *gorm.DB, id uint64) error {
	var d MapDataDetails

	if err := db.First(&d, id).Error; err != nil {
		return err
	}

	d.UpdateHeatmapPoints()

	return db.Model(&d).
		Where("heatmap_points IS NULL OR detection_points IS NULL").
		Select("heatmap_points", "detection_points").
		Updates(&d).Error
}
