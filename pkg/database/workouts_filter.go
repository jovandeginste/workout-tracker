package database

import (
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

type WorkoutFilters struct {
	db        *gorm.DB
	Types     []WorkoutType `query:"type"`
	Equipment []uint64      `query:"equipment"`
	Usernames []string      `query:"username"`
	Active    bool          `query:"active"`
	Since     string        `query:"since"`
	OrderBy   string        `query:"order_by"`
	OrderDir  string        `query:"order_dir"`
	userIDs   []uint64
}

func GetWorkoutsFilters(c *echo.Context) (*WorkoutFilters, error) {
	filters := WorkoutFilters{}

	if err := c.Bind(&filters); err != nil {
		return nil, err
	}

	filters.setDefaults()

	return &filters, nil
}

func (wf *WorkoutFilters) setDefaults() {
	types := make([]WorkoutType, 0, len(wf.Types))
	for _, t := range wf.Types {
		if t != "" {
			types = append(types, t)
		}
	}
	wf.Types = types

	equipment := make([]uint64, 0, len(wf.Equipment))
	for _, id := range wf.Equipment {
		if id != 0 {
			equipment = append(equipment, id)
		}
	}
	wf.Equipment = equipment

	usernames := make([]string, 0, len(wf.Usernames))
	for _, username := range wf.Usernames {
		if username != "" {
			usernames = append(usernames, username)
		}
	}
	wf.Usernames = usernames

	if wf.Since == "" {
		wf.Since = "10 years"
	}

	if wf.OrderBy == "" {
		wf.OrderBy = "date"
	}

	if wf.OrderDir != "asc" && wf.OrderDir != "desc" {
		wf.OrderDir = "desc"
	}
}

func (wf *WorkoutFilters) ToQuery(db *gorm.DB) *gorm.DB {
	wf.db = db

	wf.setUserFilter()
	wf.setTypeFilter()
	wf.setEquipmentFilter()
	wf.setSinceFilter()
	wf.setOrderFilter()

	return wf.db
}

// SetUserIDs limits the workouts to the given users. An empty list does not
// filter by user.
func (wf *WorkoutFilters) SetUserIDs(ids []uint64) {
	wf.userIDs = ids
}

func (wf *WorkoutFilters) setUserFilter() {
	if len(wf.userIDs) == 0 {
		return
	}

	wf.db = wf.db.Where("workouts.user_id IN ?", wf.userIDs)
}

func (wf *WorkoutFilters) setTypeFilter() {
	if len(wf.Types) == 0 {
		return
	}

	wf.db = FilterWorkoutTypes(wf.db, wf.Types)
}

func (wf *WorkoutFilters) setEquipmentFilter() {
	if len(wf.Equipment) == 0 {
		return
	}

	wf.db = wf.db.Where(
		"workouts.id IN (SELECT workout_id FROM workout_equipment WHERE equipment_id IN ?)",
		wf.Equipment,
	)
}

func (wf *WorkoutFilters) setSinceFilter() {
	if wf.Since == "" || wf.Since == "forever" {
		return
	}

	sqlDialect := wf.db.Name()
	wf.db = wf.db.Where(GetDateLimitExpression(sqlDialect), "-"+wf.Since)
}

func (wf *WorkoutFilters) setOrderFilter() {
	if wf.OrderBy == "" {
		return
	}

	wf.db = wf.db.Select("workouts.*").Joins("left join map_data on workouts.id = map_data.workout_id")

	dir := wf.OrderDir
	if dir != "asc" && dir != "desc" {
		dir = "asc"
	}

	switch wf.OrderBy {
	case "date":
		wf.db = wf.db.Order("workouts." + wf.OrderBy + " " + dir)
	case "total_distance", "total_duration", "total_weight", "total_repetitions", "total_up", "total_down",
		"average_speed_no_pause", "max_speed":
		wf.db = wf.db.Order("map_data." + wf.OrderBy + " " + dir)
	}
}
