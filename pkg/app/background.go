package app

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/alitto/pond/v2"
	"github.com/jovandeginste/workout-tracker/v3/pkg/converters"
	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
	"gorm.io/gorm"
)

var (
	ErrWorker          = errors.New("worker error")
	ErrNothingImported = errors.New("nothing imported")
)

const (
	FileAddDelay            = -1 * time.Minute
	workerWorkoutsBatchSize = 10
)

func runIfIdle(l *slog.Logger, name string, pool pond.Pool, fn func()) {
	if pool.WaitingTasks() > 0 || pool.RunningWorkers() > 0 {
		l.With("size", pool.WaitingTasks()).Warn("Waiting for current " + name + " to finish")
		return
	}

	fn()
}

func forEachID(pool pond.Pool, ids []uint64, fn func(uint64)) {
	for _, id := range ids {
		pool.Go(func() {
			fn(id)
		})
	}
}

func (a *App) BackgroundWorker() {
	a.workerPool = pond.NewPool(10)
	a.workerPoolGeo = pond.NewPool(1)
	a.workerPoolHeatmap = pond.NewPool(1)

	a.Logger().Info("Background worker loop initialized", "delay_seconds", a.Config.WorkerDelaySeconds)
	for {
		a.bgLoop()
		time.Sleep(time.Duration(a.Config.WorkerDelaySeconds) * time.Second)
	}
}

func (a *App) bgLoop() {
	l := a.logger.With("module", "worker")

	defer func() {
		if r := recover(); r != nil {
			l.Error(fmt.Sprintf("Panic in bgLoop: %#v", r))
			fmt.Println("stacktrace from panic: \n" + string(debug.Stack()))
		}
	}()

	l.Info("Worker started...")

	runIfIdle(l, "updater", a.workerPool, func() {
		a.updateWorkouts(l.With("update", "workouts"))
		a.updateRouteSegments(l.With("update", "route_segments"))
		a.autoImports(l.With("update", "imports"))
	})

	// The backfill decodes a full track per job, so it runs on its own
	// single-worker pool and only gets new jobs once the previous batch is done.
	runIfIdle(l, "heatmap updater", a.workerPoolHeatmap, func() {
		a.updateHeatmapPoints(l.With("update", "heatmap_points"))
	})

	runIfIdle(l, "updater", a.workerPoolGeo, func() {
		a.updateAddresses(l.With("update", "addresses"))
	})

	l.Info("Worker finished...")
}

func (a *App) autoImports(l *slog.Logger) {
	var uID []uint64

	q := a.db.Model(&database.User{}).Pluck("ID", &uID)
	if err := q.Error; err != nil {
		l.Error(ErrWorker.Error() + ": " + err.Error())
	}

	forEachID(a.workerPool, uID, func(id uint64) {
		if err := a.autoImportForUser(l, id); err != nil {
			l.Error(ErrWorker.Error() + ": " + err.Error())
		}
	})
}

func (a *App) autoImportForUser(l *slog.Logger, userID uint64) error {
	if !a.Config.AutoImportEnabled {
		return nil
	}

	u, err := database.GetUserByID(a.db, userID)
	if err != nil {
		return err
	}

	ok, err := u.Profile.CanImportFromDirectory()
	if err != nil {
		return fmt.Errorf("could not use auto-import dir %v for user %v: %w", u.Profile.AutoImportDirectory, u.Username, err)
	}

	if !ok {
		return nil
	}

	userLogger := l.With("user_id", userID).With("user", u.Username)
	userLogger.Info("Importing from '" + u.Profile.AutoImportDirectory + "'")

	// parse all files in the directory, non-recusive
	files, err := filepath.Glob(filepath.Join(u.Profile.AutoImportDirectory, "*"))
	if err != nil {
		return err
	}

	for _, path := range files {
		pathLogger := userLogger.With("path", path)

		if err := a.importForUser(pathLogger, u, path); err != nil {
			pathLogger.Error("Could not import: " + err.Error())
		}
	}

	return nil
}

func (a *App) importForUser(logger *slog.Logger, u *database.User, path string) error {
	// Get file info for path
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	if !fileCanBeImported(path, info) {
		return nil
	}

	if importErr := a.importFile(logger, u, path); importErr != nil {
		logger.Error("Could not import: " + importErr.Error())
		return moveImportFile(logger, u.Profile.AutoImportDirectory, path, "failed")
	}

	return moveImportFile(logger, u.Profile.AutoImportDirectory, path, "done")
}

func moveImportFile(logger *slog.Logger, dir, path, statusDir string) error {
	destDir := filepath.Join(dir, statusDir)

	destPath := filepath.Join(destDir, filepath.Base(path))
	logger.Info("Moving file", "src", path, "dst", destPath)

	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}

	if err := os.Rename(path, destPath); err != nil {
		return err
	}

	logger.Info("Files moved", "destination", destDir)

	return nil
}

func (a *App) importFile(logger *slog.Logger, u *database.User, path string) error {
	logger.Info("Importing path")

	dat, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	w, addErr := u.AddWorkout(a.db, database.WorkoutTypeAutoDetect, "", path, dat)
	if len(addErr) > 0 {
		return addErr[0]
	}

	if w == nil {
		return ErrNothingImported
	}

	logger.Info("Finished import.")

	return nil
}

func fileCanBeImported(p string, i os.FileInfo) bool {
	if i.IsDir() {
		return false
	}

	// If file was changed within the last minute, don't import it
	if i.ModTime().After(time.Now().Add(FileAddDelay)) {
		return false
	}

	return slices.Contains(converters.SupportedFileTypes, strings.ToLower(filepath.Ext(p)))
}

// For the route segment, re-match against all workouts, marking the segments as clean after matching.
func (a *App) rematchRouteSegmentToWorkouts(rs *database.RouteSegment, l *slog.Logger) error {
	rs.RouteSegmentMatches = []*database.RouteSegmentMatch{}

	var workoutsBatch []*database.Workout
	qw := a.db.Preload("Data.Details").Preload("User").Model(&database.Workout{}).
		FindInBatches(&workoutsBatch, workerWorkoutsBatchSize, func(wtx *gorm.DB, batchNo int) error {
			l.With("batch_no", batchNo).
				With("workouts_batch_size", len(workoutsBatch)).
				Debug("rematchRouteSegmentsToWorkouts start")

				// Match this batch of workouts against the current route segment
			newMatches := rs.FindMatches(workoutsBatch)
			rs.RouteSegmentMatches = append(rs.RouteSegmentMatches, newMatches...)
			l.With("route_segment_id", rs.ID).
				With("new_matches", len(newMatches)).
				With("total_matches", len(rs.RouteSegmentMatches)).
				Debug("Updating route segments")

			l.With("batch_no", batchNo).
				With("workouts_batch_size", len(workoutsBatch)).
				Debug("rematchRouteSegmentsToWorkouts done")

			return nil
		})

	if qw.Error != nil {
		return qw.Error
	}

	// Mark route segment as non-dirty and save matches
	rs.Dirty = false

	return rs.Save(a.db)
}

func (a *App) updateRouteSegments(l *slog.Logger) {
	var rsIDs []uint64

	r := a.db.Model(&database.RouteSegment{}).
		Where(&database.RouteSegment{Dirty: true}).
		Pluck("ID", &rsIDs)
	if r.Error != nil {
		l.Error("Error during batch query", "error", r.Error)
	}

	forEachID(a.workerPool, rsIDs, func(id uint64) {
		rs, err := database.GetRouteSegment(a.db, id)
		if err != nil {
			l.Error("Error during batch query", "error", err)
			return
		}

		if !rs.Dirty {
			return
		}

		rl := l.With("route_segment_id", rs.ID)
		rl.Info("Updating route segment")

		if err := a.rematchRouteSegmentToWorkouts(rs, rl); err != nil {
			rl.Error("Error during matching", "error", err)
		}
	})
}

// updateHeatmapPoints calculates the heatmap points for workouts that were
// processed before heatmap points existed.
func (a *App) updateHeatmapPoints(l *slog.Logger) {
	ids, err := database.GetMapDataDetailsWithoutHeatmap(a.db)
	if err != nil {
		l.Error("Error during batch query", "error", err)
		return
	}

	forEachID(a.workerPoolHeatmap, ids, func(id uint64) {
		if err := database.UpdateHeatmapPointsFor(a.db, id); err != nil {
			l.Error("Error during heatmap update", "map_data_details_id", id, "error", err)
		}
	})
}

func (a *App) updateWorkouts(l *slog.Logger) {
	var wIDs []uint64

	r := a.db.Model(&database.Workout{}).
		Where(&database.Workout{Dirty: true}).
		Pluck("ID", &wIDs)
	if r.Error != nil {
		l.Error("Error during batch query", "error", r.Error)
	}

	forEachID(a.workerPool, wIDs, func(id uint64) {
		w, err := database.GetWorkoutDetails(a.db, id)
		if err != nil {
			l.Error("Error during batch query", "error", err)
			return
		}

		if !w.Dirty {
			return
		}

		wl := l.With("workout_id", w.ID)
		wl.Info("Updating workout")

		if err := w.UpdateData(a.db); err != nil {
			wl.Error("Error during data update", "error", err)
		}
	})
}

func (a *App) updateAddresses(l *slog.Logger) {
	var mdIDs []uint64

	r := a.db.Model(&database.MapData{}).
		Where("center IS NOT NULL").Where("address_string", "").
		Pluck("ID", &mdIDs)
	if r.Error != nil {
		l.Error("Error during batch query", "error", r.Error)
	}

	forEachID(a.workerPoolGeo, mdIDs, func(id uint64) {
		md, err := database.GetMapData(a.db, id)
		if err != nil {
			l.Error("Error during batch query", "error", err)
			return
		}

		wl := l.With("workout_id", md.WorkoutID).With("map_data_id", md.ID)
		wl.Info("Updating address")

		md.UpdateAddress()
		if err := md.Save(a.db); err != nil {
			wl.Error("Error during address update", "error", err)
		}
	})
}
