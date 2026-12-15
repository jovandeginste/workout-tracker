package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/labstack/gommon/log"
	slogGorm "github.com/orandin/slog-gorm"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// Threshold at which point queries are logged as slow
const thresholdSlowQueries = 100 * time.Millisecond

var ErrUnsuportedDriver = errors.New("unsupported driver")

// parameterizedLogger strips bound query parameters before GORM logs them, so
// secrets such as API keys never appear in SQL logs.
type parameterizedLogger struct {
	gormlogger.Interface
}

func (l parameterizedLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	return parameterizedLogger{l.Interface.LogMode(level)}
}

func (parameterizedLogger) ParamsFilter(_ context.Context, sql string, _ ...any) (string, []any) {
	return sql, nil
}

type Model struct {
	CreatedAt time.Time
	UpdatedAt time.Time
	ID        uint64 `gorm:"primaryKey"`
}

func Connect(driver, dsn string, debug bool, logger *slog.Logger) (*gorm.DB, error) {
	loggerOptions := []slogGorm.Option{
		slogGorm.WithHandler(logger.With("module", "database").Handler()),
		slogGorm.WithSlowThreshold(thresholdSlowQueries),
	}

	if debug {
		loggerOptions = append(loggerOptions, slogGorm.WithTraceAll())
	}

	gormLogger := parameterizedLogger{slogGorm.New(
		loggerOptions...,
	)}

	d, err := dialectorFor(driver, dsn)
	if err != nil {
		return nil, err
	}

	db, err := gorm.Open(d, &gorm.Config{
		Logger:         gormLogger,
		TranslateError: true,
	})
	if err != nil {
		return nil, err
	}

	if err := db.Use(NewMemoryCache()); err != nil {
		return nil, err
	}

	if err := preMigrationActions(db); err != nil {
		return nil, err
	}

	if err := migrateTotalsShow(db); err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(
		&User{}, &Profile{}, &Config{}, &Equipment{}, &WorkoutEquipment{}, &Measurement{},
		&Workout{}, &GPXData{}, &MapData{}, &MapDataDetails{}, &RouteSegment{}, &RouteSegmentMatch{},
	); err != nil {
		return nil, err
	}

	if err := postMigrationActions(db); err != nil {
		return nil, err
	}

	if err := setUserAPIKeys(db); err != nil {
		return nil, err
	}

	return db, nil
}

func preMigrationActions(db *gorm.DB) error {
	if !db.Migrator().HasTable(&MapData{}) {
		return nil
	}

	for _, k := range []string{"average_speed", "average_speed_no_pause"} {
		if !db.Migrator().HasColumn(&MapData{}, k) {
			continue
		}

		q := db.
			Model(&MapData{}).Where(k+" in ?", []float64{math.Inf(1), math.Inf(-1), math.NaN()}).
			Update(k, 0)
		if q.Error != nil {
			return q.Error
		}
	}

	q := db.
		Where("id < (select max(id) from map_data as m where m.workout_id = map_data.workout_id)").
		Delete(&MapData{})
	if q.Error != nil {
		return q.Error
	}

	q = db.
		Where("id < (select max(id) from workouts as w where w.date = workouts.date and w.user_id = workouts.user_id)").
		Delete(&Workout{})
	if q.Error != nil {
		return q.Error
	}

	// Older databases can contain several map_data_details rows for the same
	// map_data_id, from before the unique index on map_data_id was ensured.
	// Keep only the newest row (the highest id) per map_data_id, in a single
	// grouped pass instead of scanning the table once per row.
	q = db.
		Where("id NOT IN (SELECT MAX(id) FROM map_data_details GROUP BY map_data_id)").
		Delete(&MapDataDetails{})
	if q.Error != nil {
		return q.Error
	}

	q = db.
		Model(&Workout{}).
		Where(&Workout{Type: "weight lifting"}).
		Update("type", WorkoutTypeWeightLifting)

	return q.Error
}

// migrateTotalsShow converts the stored single workout type of the profile
// totals setting to the JSON list format used by gorm's json serializer.
func migrateTotalsShow(db *gorm.DB) error {
	if !db.Migrator().HasTable(&Profile{}) || !db.Migrator().HasColumn(&Profile{}, "totals_show") {
		return nil
	}

	type profileTotals struct {
		ID         uint64
		TotalsShow string
	}

	var rows []profileTotals

	err := db.
		Table("profiles").
		Select("id", "totals_show").
		Where("totals_show IS NOT NULL").
		Where("totals_show <> ''").
		Find(&rows).Error
	if err != nil {
		return err
	}

	for _, row := range rows {
		if strings.HasPrefix(strings.TrimSpace(row.TotalsShow), "[") {
			continue
		}

		value, err := json.Marshal(WorkoutTypeList{AsWorkoutType(row.TotalsShow)})
		if err != nil {
			return err
		}

		err = db.
			Table("profiles").
			Where("id = ?", row.ID).
			Update("totals_show", string(value)).Error
		if err != nil {
			return err
		}
	}

	return nil
}

func postMigrationActions(db *gorm.DB) error {
	if err := db.Model(&User{}).
		Where("auth_source = '' OR auth_source IS NULL").
		UpdateColumn("auth_source", AuthSourceLocal).Error; err != nil {
		return err
	}

	// Only select the workouts that still need their extra metrics; loading
	// all workouts with their track points would read every GPS point into
	// memory on every start.
	var ids []uint64

	if err := db.Model(&MapData{}).
		Where("extra_metrics IS NULL").
		Pluck("workout_id", &ids).Error; err != nil {
		return err
	}

	for _, id := range ids {
		w, err := GetWorkoutDetails(db, id)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			continue
		}

		if err != nil {
			return err
		}

		if !w.HasTracks() || w.Data.ExtraMetrics != nil {
			continue
		}

		w.Data.UpdateExtraMetrics()

		if err := w.Save(db); err != nil {
			log.Error("Failed to update extra metrics", "err", err)
		}
	}

	return nil
}

func setUserAPIKeys(db *gorm.DB) error {
	users, err := GetUsers(db)
	if err != nil {
		return err
	}

	for _, u := range users {
		if u.APIKey != "" {
			continue
		}

		if err := u.Save(db); err != nil {
			return err
		}
	}

	return nil
}

// withSQLitePragmas enables WAL and a longer busy timeout on every SQLite
// connection. WAL lets readers and writers work concurrently, so a long read no
// longer blocks every write; the busy timeout makes a competing writer wait for
// the lock instead of failing with SQLITE_BUSY after the 5 s default.
func withSQLitePragmas(dsn string) string {
	if dsn == "" || dsn == ":memory:" || strings.HasPrefix(dsn, "file::memory:") {
		return dsn
	}

	// An explicitly configured pragma wins.
	if strings.Contains(dsn, "_pragma=") {
		return dsn
	}

	separator := "?"
	if strings.Contains(dsn, "?") {
		separator = "&"
	}

	return dsn + separator + "_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)"
}

func dialectorFor(driver, dsn string) (gorm.Dialector, error) {
	switch driver {
	case "sqlite":
		return sqlite.Open(withSQLitePragmas(dsn)), nil
	case "memory":
		return sqlite.Open(":memory:"), nil
	case "mysql":
		return mysql.Open(dsn), nil
	case "postgres":
		return postgres.Open(dsn), nil
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsuportedDriver, driver)
	}
}
