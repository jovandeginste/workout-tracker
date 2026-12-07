package database

import (
	"cmp"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"gorm.io/gorm"
)

const postgresDialect = "postgres"

var ErrAnonymousUser = errors.New("no statistics available for anonymous user")

type StatConfig struct {
	Since     string   `query:"since"`
	Per       string   `query:"per"`
	Equipment []uint64 `query:"equipment"`
	userIDs   []uint64
	allUsers  bool
}

// SetUserIDs limits the statistics to the given users.
func (sc *StatConfig) SetUserIDs(ids []uint64) {
	sc.userIDs = ids
	sc.allUsers = false
}

// SetAllUsers includes all workouts visible to the viewer.
func (sc *StatConfig) SetAllUsers() {
	sc.userIDs = nil
	sc.allUsers = true
}

var bucketStrings = map[string]map[string]string{
	postgresDialect: {
		"year":  "YYYY",
		"week":  "YYYY-WW",
		"day":   "YYYY-MM-DD",
		"month": "YYYY-MM",
	},
	"sqlite": {
		"year":  "%Y",
		"week":  "%Y-%W",
		"day":   "%Y-%m-%d",
		"month": "%Y-%m",
	},
}

var dayBucketExpressions = map[string]map[string]string{
	postgresDialect: {
		"year":  "min(to_char(date_trunc('year', workouts.date), 'YYYY-MM-DD')) as bucket",
		"week":  "min(to_char(date_trunc('week', workouts.date), 'YYYY-MM-DD')) as bucket",
		"day":   "min(to_char(workouts.date, 'YYYY-MM-DD')) as bucket",
		"month": "min(to_char(date_trunc('month', workouts.date), 'YYYY-MM-DD')) as bucket",
	},
	"sqlite": {
		"year":  "min(strftime('%Y-01-01', workouts.date)) as bucket",
		"week":  "min(date(workouts.date, '-6 days', 'weekday 1')) as bucket",
		"day":   "min(strftime('%Y-%m-%d', workouts.date)) as bucket",
		"month": "min(strftime('%Y-%m-01', workouts.date)) as bucket",
	},
}

func bucketValue(table map[string]string, per string) string {
	if value, ok := table[per]; ok {
		return value
	}

	return table["month"]
}

func (sc *StatConfig) GetBucketString(sqlDialect string) string {
	table, ok := bucketStrings[sqlDialect]
	if !ok {
		table = bucketStrings["sqlite"]
	}

	return bucketValue(table, sc.Per)
}

func (sc *StatConfig) GetDayBucketFormatExpression(sqlDialect string) string {
	table, ok := dayBucketExpressions[sqlDialect]
	if !ok {
		table = dayBucketExpressions["sqlite"]
	}

	return bucketValue(table, sc.Per)
}

func (sc *StatConfig) GetBucketFormatExpression(sqlDialect string) string {
	// Group a week by its Monday, the same day the bucket is labelled with.
	// Week-of-year numbers split a week at New Year (SQLite %W) or don't start
	// on Monday at all (PostgreSQL WW), which puts two groups under one label.
	if sc.Per == "week" {
		if sqlDialect == postgresDialect {
			return "to_char(date_trunc('week', workouts.date), 'YYYY-MM-DD') as raw_bucket"
		}

		return "date(workouts.date, '-6 days', 'weekday 1') as raw_bucket"
	}

	switch sqlDialect {
	case postgresDialect:
		return fmt.Sprintf("to_char(workouts.date, '%s') as raw_bucket", sc.GetBucketString(sqlDialect))
	default:
		return fmt.Sprintf("strftime('%s', workouts.date) as raw_bucket", sc.GetBucketString(sqlDialect))
	}
}

func GetDateLimitExpression(sqlDialect string) string {
	switch sqlDialect {
	case postgresDialect:
		return "workouts.date > CURRENT_DATE + cast(? as interval)"
	default:
		return "workouts.date > DATE(CURRENT_DATE, ?)"
	}
}

func (sc *StatConfig) GetSince() string {
	s := sc.Since
	if s == "" {
		s = "1 year"
	}

	return s
}

func (u *User) GetStatisticsFor(since, per string, equipment []uint64, viewer *User) (*Statistics, error) {
	return u.GetStatistics(StatConfig{
		Since:     since,
		Per:       per,
		Equipment: equipment,
	}, viewer)
}

// GetStatistics returns the statistics of the user, limited to the workouts the
// viewer may see.
func (u *User) statsBaseQuery(viewer *User) *gorm.DB {
	return u.statsBaseQueryFor(viewer, []uint64{u.ID}, false)
}

func (u *User) statsBaseQueryFor(viewer *User, userIDs []uint64, allUsers bool) *gorm.DB {
	query := VisibleWorkouts(u.db, viewer).
		Table("workouts").
		Joins("join map_data on workouts.id = map_data.workout_id")

	switch {
	case allUsers:
		// No user restriction.
	case len(userIDs) > 0:
		query = query.Where("workouts.user_id IN ?", userIDs)
	default:
		query = query.Where("workouts.user_id = ?", u.ID)
	}

	return query
}

func (u *User) GetStatistics(statConfig StatConfig, viewer *User) (*Statistics, error) {
	sqlDialect := u.db.Dialector.Name()

	r := &Statistics{
		UserID:       u.ID,
		BucketFormat: statConfig.GetBucketString(sqlDialect),
		Buckets:      map[WorkoutType]Buckets{},
	}

	q := u.statsBaseQueryFor(viewer, statConfig.userIDs, statConfig.allUsers).
		Select(
			"count(*) as workouts",
			workoutTypeExpressionFor(u.db.Dialector.Name())+" as workout_type",
			"sum(total_duration) as duration",
			"sum(total_distance) as distance",
			"sum(total_up) as up",
			"max(max_speed) as max_speed",
			"sum(total_duration * average_speed) / sum(total_duration) as average_speed",
			"sum((total_duration - pause_duration) * average_speed_no_pause) / NULLIF(sum(total_duration - pause_duration), 0) as average_speed_no_pause",
			statConfig.GetBucketFormatExpression(sqlDialect),
			statConfig.GetDayBucketFormatExpression(sqlDialect),
		)

	if statConfig.Since != "" && statConfig.Since != "forever" {
		q = q.Where(GetDateLimitExpression(sqlDialect), "-"+statConfig.GetSince())
	}

	equipment := make([]uint64, 0, len(statConfig.Equipment))
	for _, id := range statConfig.Equipment {
		if id != 0 {
			equipment = append(equipment, id)
		}
	}

	if len(equipment) > 0 {
		q = q.Where(
			"workouts.id IN (SELECT workout_id FROM workout_equipment WHERE equipment_id IN ?)",
			equipment,
		)
	}

	// Grouping by `raw_bucket` instead of `bucket` ensures that the data is grouped
	// based on the raw, unprocessed bucket values as defined in the database schema.
	// This is necessary to maintain consistency with the bucket format expressions
	// used in the SELECT clause and to avoid potential mismatches caused by
	// transformations or processing applied to `bucket`.
	// The `bucket` field is provided for frontend rendering purposes only.
	rows, err := q.Group("raw_bucket, " + workoutTypeExpressionFor(u.db.Dialector.Name())).Rows()
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var result Bucket

	units := u.PreferredUnits()

	for rows.Next() {
		if err := u.db.ScanRows(rows, &result); err != nil {
			return nil, err
		}

		if _, ok := r.Buckets[result.WorkoutType]; !ok {
			r.Buckets[result.WorkoutType] = Buckets{
				WorkoutType:      result.WorkoutType,
				LocalWorkoutType: u.WorkoutTypeName(result.WorkoutType),
				Buckets:          map[string]Bucket{},
			}
		}

		result.Localize(units, &result.WorkoutType)

		r.Buckets[result.WorkoutType].Buckets[result.Bucket] = result
	}

	return r, nil
}

// GetDistancePacePoints returns one point per visible workout that has both a
// distance and an average speed, for the distance-versus-pace chart.
func (u *User) GetDistancePacePoints(statConfig StatConfig, types []WorkoutType, includePause bool, viewer *User) ([]*DistancePacePoint, error) {
	sqlDialect := u.db.Dialector.Name()

	speedColumn := "map_data.average_speed"
	if !includePause {
		speedColumn = "map_data.average_speed_no_pause"
	}

	points := []*DistancePacePoint{}

	q := u.statsBaseQueryFor(viewer, statConfig.userIDs, statConfig.allUsers).
		Select(
			"workouts.date as date",
			workoutTypeExpressionFor(u.db.Dialector.Name())+" as workout_type",
			"map_data.total_distance as distance",
			speedColumn+" as average_speed",
		).
		Where("map_data.total_distance > 0").
		Where(speedColumn + " > 0")

	if statConfig.Since != "" && statConfig.Since != "forever" {
		q = q.Where(GetDateLimitExpression(sqlDialect), "-"+statConfig.GetSince())
	}

	types = slices.DeleteFunc(slices.Clone(types), func(t WorkoutType) bool {
		return t == ""
	})

	if len(types) > 0 {
		q = FilterWorkoutTypes(q, types)
	}

	equipment := make([]uint64, 0, len(statConfig.Equipment))
	for _, id := range statConfig.Equipment {
		if id != 0 {
			equipment = append(equipment, id)
		}
	}

	if len(equipment) > 0 {
		q = q.Where(
			"workouts.id IN (SELECT workout_id FROM workout_equipment WHERE equipment_id IN ?)",
			equipment,
		)
	}

	if err := q.Order("workouts.date").Scan(&points).Error; err != nil {
		return nil, err
	}

	for _, p := range points {
		p.LocalWorkoutType = u.WorkoutTypeName(p.WorkoutType)
	}

	return points, nil
}

func GetWorkoutTypeCounts(db *gorm.DB, userID uint64, viewer *User) (map[WorkoutType]int, error) {
	return GetWorkoutTypeCountsForUsers(db, []uint64{userID}, viewer)
}

// GetWorkoutTypeCountsForUsers returns the workout type counts of the given
// users, limited to the workouts visible to the viewer. An empty list counts
// all visible workouts.
func GetWorkoutTypeCountsForUsers(db *gorm.DB, userIDs []uint64, viewer *User) (map[WorkoutType]int, error) {
	var rows []struct {
		WorkoutType WorkoutType `gorm:"column:workout_type"`
		Count       int         `gorm:"column:workout_count"`
	}

	query := VisibleWorkouts(db, viewer).
		Table("workouts").
		Select(workoutTypeExpressionFor(db.Dialector.Name())+" as workout_type", "count(*) as workout_count").
		Group(workoutTypeExpressionFor(db.Dialector.Name()))

	if len(userIDs) > 0 {
		query = query.Where("workouts.user_id IN ?", userIDs)
	}

	if err := query.Scan(&rows).Error; err != nil {
		return nil, err
	}

	counts := make(map[WorkoutType]int, len(rows))
	for _, r := range rows {
		counts[r.WorkoutType] = r.Count
	}

	return counts, nil
}

func (u *User) GetHighestWorkoutType(viewer *User) (*WorkoutType, error) {
	r := ""

	err := VisibleWorkouts(u.db, viewer).
		Table("workouts").
		Select(workoutTypeExpressionFor(u.db.Dialector.Name())).
		Where("user_id = ?", u.ID).
		Group(workoutTypeExpressionFor(u.db.Dialector.Name())).
		Order("count(*) DESC").
		Limit(1).
		Pluck(workoutTypeExpressionFor(u.db.Dialector.Name()), &r).Error
	if err != nil {
		return nil, err
	}

	wt := AsWorkoutType(r)

	return &wt, nil
}

func (u *User) GetDefaultTotals(viewer *User) ([]*Bucket, error) {
	if u.IsAnonymous() {
		return nil, ErrAnonymousUser
	}

	types, err := u.defaultTotalsTypes(viewer)
	if err != nil {
		return nil, err
	}

	return u.GetTotalsFor(types, viewer)
}

func (u *User) defaultTotalsTypes(viewer *User) (WorkoutTypeList, error) {
	types := slices.Clone(u.Profile.TotalsShow)
	types.Sanitize()

	if len(types) == 0 {
		types = WorkoutTypeList{WorkoutTypeAutoDetect}
	}

	result := make(WorkoutTypeList, 0, len(types))

	for _, t := range types {
		autoDetected := false

		if t == WorkoutTypeAutoDetect {
			var err error

			t, err = u.highestTotalsType(viewer)
			if err != nil {
				return nil, err
			}

			autoDetected = true
		}

		if t == WorkoutTypeOther && !autoDetected {
			// Use the custom types instead of the container "other" type when
			// the user explicitly selected it.
			expanded, err := u.otherTotalsTypes(viewer)
			if err != nil {
				return nil, err
			}

			for _, ut := range expanded {
				if !result.Has(ut) {
					result = append(result, ut)
				}
			}

			continue
		}

		if !result.Has(t) {
			result = append(result, t)
		}
	}

	return result, nil
}

// defaultRecordType returns the type used by the records endpoint when no type
// is given. It resolves the profile selection without expanding the Other
// container into its subtypes.
func (u *User) defaultRecordType(viewer *User) (WorkoutType, error) {
	types := slices.Clone(u.Profile.TotalsShow)
	types.Sanitize()

	if len(types) == 0 {
		types = WorkoutTypeList{WorkoutTypeAutoDetect}
	}

	if types[0] == WorkoutTypeAutoDetect {
		return u.highestTotalsType(viewer)
	}

	return types[0], nil
}

// highestTotalsType returns the type used by the auto-detect totals option.
func (u *User) highestTotalsType(viewer *User) (WorkoutType, error) {
	ht, err := u.GetHighestWorkoutType(viewer)
	if err != nil {
		return "", err
	}

	// Keep the auto-detect label when there is no workout to detect.
	if *ht == "" || *ht == WorkoutTypeUnknown {
		return WorkoutTypeAutoDetect, nil
	}

	return *ht, nil
}

// otherTotalsTypes expands the "other" totals option to the custom subtypes in
// use, falling back to the container type when there are none.
func (u *User) otherTotalsTypes(viewer *User) (WorkoutTypeList, error) {
	used, err := u.UsedWorkoutTypes(viewer)
	if err != nil {
		return nil, err
	}

	expanded := make(WorkoutTypeList, 0, len(used))

	for _, ut := range used {
		if ut == WorkoutTypeOther || ut.IsCustom() {
			expanded = append(expanded, ut)
		}
	}

	if len(expanded) == 0 {
		expanded = WorkoutTypeList{WorkoutTypeOther}
	}

	return expanded, nil
}

func (u *User) GetTotalsFor(types WorkoutTypeList, viewer *User) ([]*Bucket, error) {
	if len(types) == 0 {
		return nil, nil
	}

	rows := []*Bucket{}

	q := u.statsBaseQuery(viewer).
		Select(
			"count(*) as workouts",
			workoutTypeExpressionFor(u.db.Dialector.Name())+" as workout_type",
			"sum(total_duration) as duration",
			"sum(total_distance) as distance",
			"sum(total_up) as up",
			"'all' as bucket",
		)
	q = FilterWorkoutTypes(q, types)

	if err := q.Group(workoutTypeExpressionFor(u.db.Dialector.Name())).Scan(&rows).Error; err != nil {
		return nil, err
	}

	byType := map[WorkoutType]*Bucket{}
	for _, r := range rows {
		byType[r.WorkoutType] = r
	}

	result := make([]*Bucket, 0, len(types))

	for _, t := range types {
		r, ok := byType[t]
		if !ok {
			r = &Bucket{WorkoutType: t}
		}

		result = append(result, r)
	}

	return result, nil
}

func (u *User) GetTotals(t WorkoutType, viewer *User) (*Bucket, error) {
	if t == "" {
		t = WorkoutTypeRunning
	}

	r := &Bucket{}

	// Aggregate the display type so the query also returns the all-time bucket
	// when there are no matching workouts. The Other umbrella keeps its stored
	// type, so the aggregate cannot be mistaken for the last subtype.
	typeProjection := "max(" + workoutTypeExpressionFor(u.db.Dialector.Name()) + ")"
	if t == WorkoutTypeOther {
		typeProjection = "max(workouts.type)"
	}

	err := FilterWorkoutType(u.statsBaseQuery(viewer).
		Select(
			"count(*) as workouts",
			typeProjection+" as workout_type",
			"sum(total_duration) as duration",
			"sum(total_distance) as distance",
			"sum(total_up) as up",
			"'all' as bucket",
		), t).
		Scan(r).Error
	if err != nil {
		return nil, err
	}

	return r, nil
}

// UsedWorkoutTypes returns the distinct workout types of the user's workouts,
// limited to the workouts the viewer may see.
func (u *User) UsedWorkoutTypes(viewer *User) ([]WorkoutType, error) {
	types := []WorkoutType{}

	err := VisibleWorkouts(u.db, viewer).
		Table("workouts").
		Where("workouts.user_id = ?", u.ID).
		Distinct(workoutTypeExpressionFor(u.db.Dialector.Name())).
		Order(workoutTypeExpressionFor(u.db.Dialector.Name())).
		Pluck(workoutTypeExpressionFor(u.db.Dialector.Name()), &types).Error
	if err != nil {
		return nil, err
	}

	return types, nil
}

type recordRow struct {
	ID                  uint64
	WorkoutType         WorkoutType
	Date                time.Time
	Distance            sql.NullFloat64
	MaxSpeed            sql.NullFloat64
	TotalUp             sql.NullFloat64
	AverageSpeed        sql.NullFloat64
	AverageSpeedNoPause sql.NullFloat64
	TotalDuration       sql.NullInt64
}

func (r *WorkoutRecord) addRow(row recordRow) {
	r.Workouts++

	if row.Distance.Valid {
		r.Distance.SetIfHigher(row.ID, row.Date, row.Distance.Float64)
	}

	if row.MaxSpeed.Valid {
		r.MaxSpeed.SetIfHigher(row.ID, row.Date, row.MaxSpeed.Float64)
	}

	if row.TotalUp.Valid {
		r.TotalUp.SetIfHigher(row.ID, row.Date, row.TotalUp.Float64)
	}

	if row.AverageSpeed.Valid {
		r.AverageSpeed.SetIfHigher(row.ID, row.Date, row.AverageSpeed.Float64)
	}

	if row.AverageSpeedNoPause.Valid {
		r.AverageSpeedNoPause.SetIfHigher(row.ID, row.Date, row.AverageSpeedNoPause.Float64)
	}

	if row.TotalDuration.Valid {
		r.Duration.SetIfHigher(row.ID, row.Date, time.Duration(row.TotalDuration.Int64))
	}
}

func (u *User) GetAllRecords(viewer *User) ([]*WorkoutRecord, error) {
	if u.IsAnonymous() {
		return nil, ErrAnonymousUser
	}

	query := FilterWorkoutTypes(u.statsBaseQuery(viewer).Select(
		"workouts.id as id",
		workoutTypeExpressionFor(u.db.Dialector.Name())+" as workout_type",
		"workouts.date as date",
		"map_data.total_distance as distance",
		"map_data.max_speed as max_speed",
		"map_data.total_up as total_up",
		"map_data.average_speed as average_speed",
		"map_data.average_speed_no_pause as average_speed_no_pause",
		"map_data.total_duration as total_duration",
	), DistanceWorkoutTypes())

	rows, err := query.Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byType := map[WorkoutType]*WorkoutRecord{}

	for rows.Next() {
		var row recordRow
		if err := rows.Scan(
			&row.ID,
			&row.WorkoutType,
			&row.Date,
			&row.Distance,
			&row.MaxSpeed,
			&row.TotalUp,
			&row.AverageSpeed,
			&row.AverageSpeedNoPause,
			&row.TotalDuration,
		); err != nil {
			return nil, err
		}

		r, ok := byType[row.WorkoutType]
		if !ok {
			r = &WorkoutRecord{WorkoutType: row.WorkoutType}
			byType[row.WorkoutType] = r
		}

		r.addRow(row)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	rs := make([]*WorkoutRecord, 0, len(byType))

	for _, r := range byType {
		r.Active = r.Distance.Value > 0
		rs = append(rs, r)
	}

	// Most-used types first, then alphabetically to keep the order stable.
	slices.SortFunc(rs, func(a, b *WorkoutRecord) int {
		if c := cmp.Compare(b.Workouts, a.Workouts); c != 0 {
			return c
		}

		return cmp.Compare(a.WorkoutType, b.WorkoutType)
	})

	return rs, nil
}

func (u *User) GetRecords(t WorkoutType, viewer *User) (*WorkoutRecord, error) {
	if t == "" {
		var err error

		t, err = u.defaultRecordType(viewer)
		if err != nil {
			return nil, err
		}
	}

	if t == "" {
		t = WorkoutTypeRunning
	}

	r := &WorkoutRecord{WorkoutType: t}

	var workouts int64

	if err := FilterWorkoutType(u.statsBaseQuery(viewer), t).
		Count(&workouts).Error; err != nil {
		return nil, err
	}

	r.Workouts = int(workouts)

	mapping := map[*Float64Record]string{
		&r.Distance:            "max(total_distance)",
		&r.MaxSpeed:            "max(max_speed)",
		&r.TotalUp:             "max(total_up)",
		&r.AverageSpeed:        "max(average_speed)",
		&r.AverageSpeedNoPause: "max(average_speed_no_pause)",
	}

	for k, v := range mapping {
		err := FilterWorkoutType(u.statsBaseQuery(viewer), t).
			Select("workouts.id as id", v+" as value", "workouts.date as date").
			Order(v + " DESC").
			Group("workouts.id").
			Limit(1).
			Scan(k).Error
		if err != nil {
			return nil, err
		}
	}

	err := FilterWorkoutType(VisibleWorkouts(u.db, viewer).
		Table("workouts").
		Joins("join map_data on workouts.id = map_data.workout_id").
		Where("user_id = ?", u.ID), t).
		Select("workouts.id as id", "max(total_duration) as value", "workouts.date as date").
		Order("max(total_duration) DESC").
		Group("workouts.id").
		Limit(1).
		Scan(&r.Duration).Error
	if err != nil {
		return nil, err
	}

	r.Active = r.Distance.Value > 0

	return r, nil
}
