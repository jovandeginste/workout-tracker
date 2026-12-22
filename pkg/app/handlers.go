package app

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"path"
	"slices"
	"time"

	"github.com/a-h/templ"
	"github.com/invopop/ctxi18n/i18n"
	"github.com/jovandeginste/workout-tracker/v3/pkg/database"
	"github.com/jovandeginste/workout-tracker/v3/pkg/geocoder"
	"github.com/jovandeginste/workout-tracker/v3/views/helpers"
	"github.com/jovandeginste/workout-tracker/v3/views/partials"
	"github.com/jovandeginste/workout-tracker/v3/views/user"
	"github.com/labstack/echo/v5"
	"github.com/spf13/cast"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrMeasurementNotFound = errors.New("measurement not found")
)

func (a *App) redirectWithError(c *echo.Context, target string, err error) error {
	if err != nil {
		a.addErrorT(c, "alerts.something-wrong", i18n.M{"message": err.Error()})
	}

	return c.Redirect(http.StatusFound, target)
}

// redirectHTMXOrFound lets HTMX perform a full page navigation, while normal
// requests get a regular redirect.
func processUploads(c *echo.Context, handle func(filename string, content []byte) (string, error)) ([]string, []string, error) {
	form, err := c.MultipartForm()
	if err != nil {
		return nil, nil, err
	}

	msg := []string{}
	errMsg := []string{}

	for _, file := range form.File["file"] {
		content, err := uploadedFile(file)
		if err != nil {
			errMsg = append(errMsg, err.Error())
			continue
		}

		result, err := handle(file.Filename, content)
		if err != nil {
			errMsg = append(errMsg, err.Error())
			continue
		}

		msg = append(msg, result)
	}

	return msg, errMsg, nil
}

func renderCompact(ctx context.Context, t templ.Component) (string, error) {
	buf := templ.GetBuffer()
	defer templ.ReleaseBuffer(buf)

	if err := t.Render(ctx, buf); err != nil {
		return "", err
	}

	return htmlConcatenizer.ReplaceAllString(buf.String(), ""), nil
}

func streamAttachment(c *echo.Context, filename string, content []byte) error {
	c.Response().Header().Set(echo.HeaderContentDisposition, "attachment; filename=\""+path.Base(filename)+"\"")

	return c.Stream(http.StatusOK, "application/binary", bytes.NewReader(content))
}

func (a *App) redirectHTMXOrFound(c *echo.Context, target string) error {
	if isHtmx(c) {
		c.Response().Header().Set("Hx-Redirect", target)
		return c.String(http.StatusFound, "ok")
	}

	return c.Redirect(http.StatusFound, target)
}

func (a *App) statisticsHandler(c *echo.Context) error {
	u := a.getCurrentUser(c)

	statisticsParams := struct {
		Since     string   `query:"since"`
		Per       string   `query:"per"`
		Type      []string `query:"type"`
		Equipment []uint64 `query:"equipment"`
		Username  []string `query:"username"`
		Chart     string   `query:"chart"`
		Pause     string   `query:"pause"`
		Segment   uint64   `query:"segment"`
	}{
		Since: "1 year",
		Per:   "month",
		Chart: "line",
		Pause: "1",
	}

	if err := c.Bind(&statisticsParams); err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	if statisticsParams.Since == "" {
		statisticsParams.Since = "1 year"
	}

	if statisticsParams.Chart != "bar" {
		statisticsParams.Chart = "line"
	}

	// The "all" checkbox submits an empty value. Ignore it when specific
	// types are selected as well, so the selection always wins.
	statisticsParams.Type = slices.DeleteFunc(statisticsParams.Type, func(t string) bool {
		return t == ""
	})

	statisticsParams.Equipment = slices.DeleteFunc(statisticsParams.Equipment, func(id uint64) bool {
		return id == 0
	})

	statisticsParams.Username = usernamesFromQueryOrDefault(c, u)

	routeSegments, err := database.GetRouteSegments(a.db)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	users, err := database.GetUsers(a.db)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	selectedUsers, missing := usersByUsernames(users, statisticsParams.Username)
	if len(missing) > 0 {
		for _, username := range missing {
			a.addErrorT(c, "user.not-found", username)
		}

		return a.redirectHTMXOrFound(c, a.Reverse("statistics"))
	}

	allUsers := len(selectedUsers) == 0
	userIDs := make([]uint64, len(selectedUsers))
	for i, selectedUser := range selectedUsers {
		userIDs[i] = selectedUser.ID
	}

	trendUsers := selectedUsers
	if allUsers {
		trendUsers = users
	}

	typeCounts, err := database.GetWorkoutTypeCountsForUsers(a.db, userIDs, u)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	allEquipment, err := database.GetEquipmentForFilterByUserIDs(a.db, userIDs)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	workoutTypes := make([]database.WorkoutType, 0, len(statisticsParams.Type))
	for _, t := range statisticsParams.Type {
		workoutTypes = append(workoutTypes, database.AsWorkoutType(t))
	}

	includePause := statisticsParams.Pause != "0"

	statConfig := database.StatConfig{
		Since:     statisticsParams.Since,
		Per:       statisticsParams.Per,
		Equipment: statisticsParams.Equipment,
	}

	if allUsers {
		statConfig.SetAllUsers()
	} else {
		statConfig.SetUserIDs(userIDs)
	}

	stats, err := u.GetStatistics(statConfig, u)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	distancePacePoints, err := u.GetDistancePacePoints(statConfig, workoutTypes, includePause, u)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	return Render(c, http.StatusOK, user.Statistics(user.StatisticsData{
		Since:              statisticsParams.Since,
		Per:                statisticsParams.Per,
		WorkoutTypes:       workoutTypes,
		SelectedEquipment:  statisticsParams.Equipment,
		ChartType:          statisticsParams.Chart,
		RouteSegments:      routeSegments,
		TypeCounts:         typeCounts,
		Equipment:          allEquipment,
		Users:              users,
		SelectedUsernames:  statisticsParams.Username,
		SelectedUsers:      trendUsers,
		SelectedSegment:    statisticsParams.Segment,
		IncludePause:       includePause,
		DistancePacePoints: distancePacePoints,
		Statistics:         stats,
	}))
}

func (a *App) dailyError(c *echo.Context, err error) error {
	if err != nil {
		a.addErrorT(c, "alerts.something-wrong", i18n.M{"message": err.Error()})
	}

	return a.redirectHTMXOrFound(c, a.Reverse("daily"))
}

func (a *App) dailyMeasurement(c *echo.Context) (*database.Measurement, error) {
	u := a.getCurrentUser(c)
	d := c.Param("date")

	t, err := time.Parse("2006-01-02", d)
	if err != nil {
		return nil, err
	}

	m, err := u.GetMeasurementForDate(t)
	if err != nil {
		return nil, err
	}

	if m.ID == 0 {
		return nil, ErrMeasurementNotFound
	}

	return m, nil
}

func dailyBodyData(u *database.User, since string) (user.BodyData, error) {
	stats, err := u.GetBodyStats(since)
	if err != nil {
		return user.BodyData{}, err
	}

	comparison, err := u.GetBodyComparison(since)
	if err != nil {
		return user.BodyData{}, err
	}

	return user.NewBodyData(since, stats, comparison, *u.PreferredUnits()), nil
}

func dailyCount(raw string) (int, error) {
	if raw == "" {
		return 20, nil
	}

	return cast.ToIntE(raw)
}

func dailySince(raw string) string {
	if raw == "" {
		return database.DefaultBodySince
	}

	return raw
}

func (a *App) dailyDeleteConfirmHandler(c *echo.Context) error {
	m, err := a.dailyMeasurement(c)
	if err != nil {
		return a.dailyError(c, err)
	}

	count, err := dailyCount(c.QueryParam("count"))
	if err != nil {
		return a.dailyError(c, err)
	}

	return Render(c, http.StatusOK, user.DeleteModal(m, count, dailySince(c.QueryParam("since"))))
}

func (a *App) dailyDeleteHandler(c *echo.Context) error {
	u := a.getCurrentUser(c)
	m, err := a.dailyMeasurement(c)
	if err != nil {
		return a.dailyError(c, err)
	}

	if err := m.Delete(a.db); err != nil {
		return a.dailyError(c, err)
	}

	if isHtmx(c) {
		count, err := dailyCount(c.QueryParam("count"))
		if err != nil {
			return a.dailyError(c, err)
		}

		body, err := dailyBodyData(u, dailySince(c.QueryParam("since")))
		if err != nil {
			return a.dailyError(c, err)
		}

		return Render(c, http.StatusOK, user.DailyContent(u, count, body))
	}

	return a.redirectHTMXOrFound(c, a.Reverse("daily"))
}

func (a *App) dailyUpdateHandler(c *echo.Context) error {
	u := a.getCurrentUser(c)
	d := &Measurement{units: u.PreferredUnits()}
	if err := c.Bind(d); err != nil {
		return a.dailyError(c, err)
	}

	m, err := u.GetMeasurementForDate(d.Time())
	if err != nil {
		return a.dailyError(c, err)
	}

	d.Update(m)

	if err := m.Save(a.db); err != nil {
		return a.dailyError(c, err)
	}

	if isHtmx(c) {
		count, err := dailyCount(c.FormValue("count"))
		if err != nil {
			return a.dailyError(c, err)
		}

		body, err := dailyBodyData(u, dailySince(c.FormValue("since")))
		if err != nil {
			return a.dailyError(c, err)
		}

		return Render(c, http.StatusOK, user.DailyContent(u, count, body))
	}

	return c.Redirect(http.StatusFound, a.Reverse("daily"))
}

func (a *App) dailyHandler(c *echo.Context) error {
	u := a.getCurrentUser(c)

	count, err := dailyCount(c.QueryParam("count"))
	if err != nil {
		return a.dailyError(c, err)
	}

	body, err := dailyBodyData(u, dailySince(c.QueryParam("since")))
	if err != nil {
		return a.dailyError(c, err)
	}

	return Render(c, http.StatusOK, user.Daily(u, count, body))
}

func (a *App) dashboardHandler(c *echo.Context) error {
	u := a.getCurrentUser(c)

	users, err := database.GetUsers(a.db)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("user-signout"), ErrUserNotFound)
	}

	recent, err := database.GetRecentWorkouts(a.db, u, 20)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("user-signout"), ErrUserNotFound)
	}

	return Render(c, http.StatusOK, user.Show(u, users, recent, u))
}

func (a *App) userLoginHandler(c *echo.Context) error {
	if a.authProxy != nil {
		u, err := a.loginWithProxy(c)
		if err == nil {
			return a.finishLogin(c, u)
		}

		if !errors.Is(err, errNoProxyIdentity) {
			a.logger.Warn("proxy authentication failed", "error", err)
			a.addErrorT(c, "alerts.something-wrong", i18n.M{"message": err.Error()})
		}
	}

	if a.shouldAutoRedirectToOIDC(c) {
		return c.Redirect(http.StatusFound, a.Reverse("user-oauth-login"))
	}

	return Render(c, http.StatusOK, user.Login())
}

func (a *App) lookupAddressHandler(c *echo.Context) error {
	q := c.FormValue("location")

	results, err := geocoder.Search(q)
	if err != nil {
		a.addErrorT(c, "alerts.something-wrong", i18n.M{"message": err.Error()})
	}

	return Render(c, http.StatusOK, partials.AddressResults(results))
}

func workoutTypesFromQuery(c *echo.Context) []database.WorkoutType {
	raw := c.QueryParams()["type"]
	types := make([]database.WorkoutType, 0, len(raw))

	for _, t := range raw {
		if t != "" {
			types = append(types, database.AsWorkoutType(t))
		}
	}

	return types
}

func equipmentIDsFromQuery(c *echo.Context) []uint64 {
	raw := c.QueryParams()["equipment"]
	ids := make([]uint64, 0, len(raw))

	for _, value := range raw {
		if id := cast.ToUint64(value); id != 0 {
			ids = append(ids, id)
		}
	}

	return ids
}

func usernamesFromQuery(c *echo.Context) []string {
	return slices.DeleteFunc(c.QueryParams()["username"], func(username string) bool {
		return username == ""
	})
}

// usernamesFromQueryOrDefault returns the usernames from the query. When the
// filter is not present at all, it defaults to the current user. An explicit
// empty value means all users.
func usernamesFromQueryOrDefault(c *echo.Context, current *database.User) []string {
	if !c.QueryParams().Has("username") {
		return []string{current.Username}
	}

	return usernamesFromQuery(c)
}

func sinceFromQuery(c *echo.Context, fallback string) string {
	if since := c.QueryParam("since"); since != "" {
		return since
	}

	return fallback
}

func (a *App) heatmapUserIDs(c *echo.Context) ([]uint64, error) {
	usernames := usernamesFromQuery(c)
	if len(usernames) == 0 {
		return nil, nil
	}

	users, err := database.GetUsers(a.db)
	if err != nil {
		return nil, err
	}

	selectedUsers, missing := usersByUsernames(users, usernames)
	if len(missing) > 0 {
		return nil, ErrUserNotFound
	}

	userIDs := make([]uint64, len(selectedUsers))
	for i, selectedUser := range selectedUsers {
		userIDs[i] = selectedUser.ID
	}

	return userIDs, nil
}

func (a *App) heatmapHandler(c *echo.Context) error {
	u := a.getCurrentUser(c)
	selected := workoutTypesFromQuery(c)
	selectedEquipment := equipmentIDsFromQuery(c)
	usernames := usernamesFromQueryOrDefault(c, u)
	since := sinceFromQuery(c, "forever")

	users, err := database.GetUsers(a.db)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	selectedUsers, missing := usersByUsernames(users, usernames)
	if len(missing) > 0 {
		for _, username := range missing {
			a.addErrorT(c, "user.not-found", username)
		}

		return a.redirectHTMXOrFound(c, a.Reverse("heatmap"))
	}

	userIDs := make([]uint64, len(selectedUsers))
	for i, selectedUser := range selectedUsers {
		userIDs[i] = selectedUser.ID
	}

	counts, err := database.GetWorkoutTypeCountsForUsers(a.db, userIDs, u)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	equipment, err := database.GetEquipmentForFilterByUserIDs(a.db, userIDs)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	return Render(c, http.StatusOK, user.Heatmap(helpers.WorkoutTypesByCount(counts), selected, equipment, selectedEquipment, users, usernames, since))
}

func Render(ctx *echo.Context, statusCode int, t templ.Component) error {
	buf := templ.GetBuffer()
	defer templ.ReleaseBuffer(buf)

	if err := t.Render(ctx.Request().Context(), buf); err != nil {
		return err
	}

	return ctx.HTML(statusCode, buf.String())
}
