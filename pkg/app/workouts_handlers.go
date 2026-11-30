package app

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
	"github.com/jovandeginste/workout-tracker/v2/views/helpers"
	"github.com/jovandeginste/workout-tracker/v2/views/workouts"
	"github.com/labstack/echo/v5"
	"github.com/spf13/cast"
)

func (a *App) addRoutesWorkouts(g *echo.Group) {
	workoutsGroup := g.Group("/workouts")
	a.GET(workoutsGroup, "", a.workoutsHandler, "workouts")
	a.POST(workoutsGroup, "", a.addWorkout, "workouts-create")
	a.GET(workoutsGroup, "/:id", a.workoutsShowHandler, "workout-show")
	a.POST(workoutsGroup, "/:id", a.workoutsUpdateHandler, "workout-update")
	a.GET(workoutsGroup, "/:id/download", a.workoutsDownloadHandler, "workout-download")
	a.GET(workoutsGroup, "/:id/edit", a.workoutsEditHandler, "workout-edit")
	a.GET(workoutsGroup, "/:id/delete", a.workoutsDeleteConfirmHandler, "workout-delete-confirm")
	a.POST(workoutsGroup, "/:id/delete", a.workoutsDeleteHandler, "workout-delete")
	a.POST(workoutsGroup, "/:id/refresh", a.workoutsRefreshHandler, "workout-refresh")
	a.POST(workoutsGroup, "/:id/share", a.workoutsShareHandler, "workout-share")
	a.DELETE(workoutsGroup, "/:id/share", a.workoutsShareDeleteHandler, "workout-share-delete")
	a.GET(workoutsGroup, "/:id/route-segment", a.workoutsCreateRouteSegmentHandler, "workout-route-segment")
	a.POST(workoutsGroup, "/:id/route-segment", a.workoutsCreateRouteSegmentFromWorkoutHandler, "workout-route-segment-create")
	a.POST(workoutsGroup, "/:id/toggle-lock", a.workoutsToggleLockHandler, "workout-toggle-lock")
	a.GET(workoutsGroup, "/add", a.workoutsAddHandler, "workout-add")
	a.GET(workoutsGroup, "/form", a.workoutsFormHandler, "workout-form")
}

func (a *App) workoutsHandler(c *echo.Context) error {
	u := a.getCurrentUser(c)

	filters, err := database.GetWorkoutsFilters(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	filters.Usernames = usernamesFromQueryOrDefault(c, u)

	users, err := database.GetUsers(a.db)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	selectedUsers, missing := usersByUsernames(users, filters.Usernames)
	if len(missing) > 0 {
		for _, username := range missing {
			a.addErrorT(c, "user.not-found", username)
		}

		return Render(c, http.StatusOK, workouts.List(nil, filters, nil, nil, users))
	}

	userIDs := make([]uint64, len(selectedUsers))
	for i, user := range selectedUsers {
		userIDs[i] = user.ID
	}

	filters.SetUserIDs(userIDs)

	w, err := database.GetWorkouts(database.VisibleWorkouts(filters.ToQuery(a.db), u).Preload("User"))
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	typeCounts, err := database.GetWorkoutTypeCountsForUsers(a.db, userIDs, u)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	equipment, err := database.GetEquipmentForFilterByUserIDs(a.db, userIDs)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	return Render(c, http.StatusOK, workouts.List(w, filters, helpers.WorkoutTypesByCount(typeCounts), equipment, users))
}

func usersByUsernames(users []*database.User, usernames []string) ([]*database.User, []string) {
	if len(usernames) == 0 {
		return nil, nil
	}

	byUsername := make(map[string]*database.User, len(users))
	for _, user := range users {
		byUsername[user.Username] = user
	}

	selected := make([]*database.User, 0, len(usernames))
	missing := make([]string, 0)

	for _, username := range usernames {
		user, ok := byUsername[username]
		if !ok {
			missing = append(missing, username)

			continue
		}

		selected = append(selected, user)
	}

	return selected, missing
}

func (a *App) workoutsShowHandler(c *echo.Context) error {
	id, err := cast.ToUint64E(c.Param("id"))
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workouts"), err)
	}

	w, err := database.GetWorkoutDetails(a.db, id)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workouts"), err)
	}

	if !w.IsVisibleTo(a.getCurrentUser(c)) {
		a.addErrorT(c, "workout.not-found")

		return c.Redirect(http.StatusFound, a.Reverse("workouts"))
	}

	return Render(c, http.StatusOK, workouts.Show(w))
}

func (a *App) workoutsAddHandler(c *echo.Context) error {
	return Render(c, http.StatusOK, workouts.Add())
}

func (a *App) workoutsFormHandler(c *echo.Context) error {
	w := &database.Workout{}

	if c.FormValue("id") != "" {
		id, err := cast.ToUint64E(c.FormValue("id"))
		if err != nil {
			return Render(c, http.StatusOK, workouts.Form(w))
		}

		w, err = a.getCurrentUser(c).GetWorkout(a.db, id)
		if err != nil {
			return Render(c, http.StatusOK, workouts.Form(w))
		}
	}

	if w.Type == "" || c.FormValue("type") != "" {
		w.Type = database.WorkoutType(c.FormValue("type"))
	}

	if w.Date.IsZero() {
		w.Date = time.Now()
	}

	if w.Name == "" {
		w.Name = a.i18nT(c, w.Type.StringT()) + " - " + w.Date.Format(time.RFC3339)
	}

	return Render(c, http.StatusOK, workouts.Form(w))
}

func (a *App) workoutsDeleteHandler(c *echo.Context) error { //nolint:dupl
	workout, err := a.getWorkout(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workout-show", c.Param("id")), err)
	}

	if err := workout.Delete(a.db); err != nil {
		return a.redirectWithError(c, a.Reverse("workout-show", c.Param("id")), err)
	}

	a.addNoticeT(c, "workout.notice.deleted", workout.Name)

	return a.redirectHTMXOrFound(c, a.Reverse("workouts"))
}

func (a *App) workoutShowShared(c *echo.Context) error {
	u, err := uuid.Parse(c.Param("uuid"))
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workouts"), err)
	}

	w, err := database.GetWorkoutDetailsByUUID(a.db, u)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workouts"), err)
	}

	if !w.IsVisibleTo(a.getCurrentUser(c)) {
		a.addErrorT(c, "workout.not-found")

		return c.Redirect(http.StatusFound, a.Reverse("dashboard"))
	}

	return Render(c, http.StatusOK, workouts.Show(w))
}

func (a *App) saveWorkoutAndRedirect(c *echo.Context, workout *database.Workout, noticeKey string) error {
	target := a.Reverse("workout-show", workout.ID)
	if err := workout.Save(a.db); err != nil {
		return a.redirectWithError(c, target, err)
	}

	a.addNoticeT(c, noticeKey, workout.Name)

	return c.Redirect(http.StatusFound, target)
}

func (a *App) workoutsShareHandler(c *echo.Context) error {
	workout, err := a.getWorkout(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workout-show", c.Param("id")), err)
	}

	u := uuid.New()
	workout.PublicUUID = &u

	return a.saveWorkoutAndRedirect(c, workout, "workout.notice.share-link-created")
}

func (a *App) workoutsShareDeleteHandler(c *echo.Context) error {
	workout, err := a.getWorkout(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workout-show", c.Param("id")), err)
	}

	workout.PublicUUID = nil

	return a.saveWorkoutAndRedirect(c, workout, "workout.notice.share-link-deleted")
}

func (a *App) workoutsRefreshHandler(c *echo.Context) error {
	workout, err := a.getWorkout(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workout-show", c.Param("id")), err)
	}

	workout.Dirty = true

	return a.saveWorkoutAndRedirect(c, workout, "workout.notice.refresh-soon")
}

func (a *App) workoutsDownloadHandler(c *echo.Context) error {
	workout, err := a.getWorkout(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workouts"), err)
	}

	if !workout.HasFile() {
		return a.redirectWithError(c, a.Reverse("workouts"), errors.New("workout has no content"))
	}

	return streamAttachment(c, workout.GPX.Filename, workout.GPX.Content)
}

func (a *App) workoutsEditHandler(c *echo.Context) error {
	w, err := a.getWorkout(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workouts"), err)
	}

	return Render(c, http.StatusOK, workouts.Edit(w))
}

func (a *App) workoutsToggleLockHandler(c *echo.Context) error {
	workout, err := a.getWorkout(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workouts"), err)
	}

	workout.Locked = !workout.Locked

	if err := workout.Save(a.db); err != nil {
		return a.redirectWithError(c, a.Reverse("workout-show", c.Param("id")), err)
	}

	if workout.Locked {
		a.addNoticeT(c, "workout.locked", workout.Name)
	} else {
		a.addNoticeT(c, "workout.unlocked", workout.Name)
	}

	return c.Redirect(http.StatusFound, a.Reverse("workout-show", c.Param("id")))
}

func (a *App) workoutsCreateRouteSegmentFromWorkoutHandler(c *echo.Context) error {
	workout, err := a.getWorkout(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workouts"), err)
	}

	var params database.RoutSegmentCreationParams

	if err := c.Bind(&params); err != nil {
		return a.redirectWithError(c, a.Reverse("workouts"), err)
	}

	content, err := database.RouteSegmentFromPoints(workout, &params)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workouts"), err)
	}

	rs, err := database.AddRouteSegment(a.db, "", params.Filename(), content, params.Bidirectional, params.Circular)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workouts"), err)
	}

	a.addNoticeT(c, "route-segment.notice.created", rs.Name)

	return c.Redirect(http.StatusFound, a.Reverse("route-segment-show", rs.ID))
}

func (a *App) workoutsCreateRouteSegmentHandler(c *echo.Context) error {
	w, err := a.getWorkout(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workouts"), err)
	}

	circular := cast.ToBool(c.QueryParam("circular"))
	bidirectional := cast.ToBool(c.QueryParam("bidirectional"))

	return Render(c, http.StatusOK, workouts.CreateRouteSegment(w, circular, bidirectional))
}

func (a *App) workoutsDeleteConfirmHandler(c *echo.Context) error {
	w, err := a.getWorkout(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("workouts"), err)
	}

	return Render(c, http.StatusOK, workouts.DeleteModal(w))
}
