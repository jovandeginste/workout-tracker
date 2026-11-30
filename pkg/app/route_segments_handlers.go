package app

import (
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/invopop/ctxi18n/i18n"
	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
	"github.com/jovandeginste/workout-tracker/v2/views/route_segments"
	"github.com/labstack/echo/v5"
)

func (a *App) addRoutesSegments(g *echo.Group) {
	routeSegmentsGroup := g.Group("/route_segments")
	a.GET(routeSegmentsGroup, "", a.routeSegmentsHandler, "route-segments")
	a.POST(routeSegmentsGroup, "", a.addRouteSegment, "route-segments-create")
	a.GET(routeSegmentsGroup, "/suggestions", a.routeSegmentSuggestionsHandler, "route-segment-suggestions")
	a.GET(routeSegmentsGroup, "/:id", a.routeSegmentsShowHandler, "route-segment-show")
	a.POST(routeSegmentsGroup, "/:id", a.routeSegmentsUpdateHandler, "route-segment-update")
	a.GET(routeSegmentsGroup, "/:id/download", a.routeSegmentsDownloadHandler, "route-segment-download")
	a.GET(routeSegmentsGroup, "/:id/edit", a.routeSegmentsEditHandler, "route-segment-edit")
	a.GET(routeSegmentsGroup, "/:id/delete", a.routeSegmentsDeleteConfirmHandler, "route-segment-delete-confirm")
	a.POST(routeSegmentsGroup, "/:id/delete", a.routeSegmentsDeleteHandler, "route-segment-delete")
	a.POST(routeSegmentsGroup, "/:id/refresh", a.routeSegmentsRefreshHandler, "route-segment-refresh")
	a.POST(routeSegmentsGroup, "/:id/matches", a.routeSegmentFindMatches, "route-segment-matches")
	a.GET(routeSegmentsGroup, "/add", a.routeSegmentsAddHandler, "route-segment-add")
}

func (a *App) routeSegmentsHandler(c *echo.Context) error {
	s, err := database.GetRouteSegments(a.db)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("dashboard"), err)
	}

	for _, rs := range s {
		rs.FilterVisibleMatches(a.getCurrentUser(c))
	}

	return Render(c, http.StatusOK, route_segments.List(s))
}

func (a *App) routeSegmentsAddHandler(c *echo.Context) error {
	return Render(c, http.StatusOK, route_segments.Add())
}

func (a *App) routeSegmentSuggestionsHandler(c *echo.Context) error {
	suggestions, err := a.getCurrentUser(c).DetectRouteSegments(a.db)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("route-segments"), err)
	}

	steps := suggestionDistanceSteps(maxSuggestionDistance(suggestions))
	minIndex := snapDistanceDown(steps, queryDistance(c.QueryParam("min_distance"), 0))
	maxIndex := snapDistanceUp(steps, queryDistance(c.QueryParam("max_distance"), steps[len(steps)-1]))

	if minIndex > maxIndex {
		maxIndex = minIndex
	}

	circular := c.QueryParam("circular")
	if circular != "circular" && circular != "not-circular" {
		circular = "all"
	}

	minDistance, maxDistance := steps[minIndex], steps[maxIndex]
	filtered := make([]*database.RouteSegmentSuggestion, 0, len(suggestions))

	for _, suggestion := range suggestions {
		if suggestion.Distance < minDistance || suggestion.Distance > maxDistance {
			continue
		}

		if circular == "circular" && !suggestion.Circular {
			continue
		}

		if circular == "not-circular" && suggestion.Circular {
			continue
		}

		filtered = append(filtered, suggestion)
	}

	return Render(c, http.StatusOK, route_segments.Suggestions(filtered, steps, minIndex, maxIndex, minDistance, maxDistance, circular))
}

func maxSuggestionDistance(suggestions []*database.RouteSegmentSuggestion) float64 {
	maxDistance := 0.0

	for _, suggestion := range suggestions {
		maxDistance = max(maxDistance, suggestion.Distance)
	}

	return maxDistance
}

// suggestionDistanceSteps returns 0, 500m, 1km, 2km, 4km, ... up to the
// longest suggestion rounded up. The last step is the actual rounded maximum,
// not an extra doubling.
func suggestionDistanceSteps(maxDistance float64) []float64 {
	steps := []float64{0, 500}
	last := roundUpDistance(maxDistance)

	for steps[len(steps)-1] < last {
		next := steps[len(steps)-1] * 2
		if next >= last {
			break
		}

		steps = append(steps, next)
	}

	if last > steps[len(steps)-1] {
		steps = append(steps, last)
	}

	return steps
}

func roundUpDistance(distance float64) float64 {
	if distance <= 500 {
		return 500
	}

	return math.Ceil(distance/1000) * 1000
}

func queryDistance(raw string, fallback float64) float64 {
	distance, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(distance) || math.IsInf(distance, 0) || distance < 0 {
		return fallback
	}

	return distance
}

func snapDistanceDown(steps []float64, distance float64) int {
	index := 0

	for i, step := range steps {
		if step > distance {
			break
		}

		index = i
	}

	return index
}

func snapDistanceUp(steps []float64, distance float64) int {
	for i, step := range steps {
		if step >= distance {
			return i
		}
	}

	return len(steps) - 1
}

func (a *App) addRouteSegment(c *echo.Context) error {
	notes := c.FormValue("notes")

	msg, errMsg, err := processUploads(c, func(filename string, content []byte) (string, error) {
		rs, err := database.AddRouteSegment(a.db, notes, filename, content, false, false)
		if err != nil {
			return "", err
		}

		return rs.Name, nil
	})
	if err != nil {
		return err
	}

	if len(errMsg) > 0 {
		a.addErrorN(c, "alerts.route-segments-added", len(errMsg), i18n.M{"count": len(errMsg), "list": strings.Join(errMsg, "; ")})
	}

	if len(msg) > 0 {
		a.addNoticeN(c, "notices.route-segments-added", len(msg), i18n.M{"count": len(msg), "list": strings.Join(msg, "; ")})
	}

	return c.Redirect(http.StatusFound, a.Reverse("route-segments"))
}

func (a *App) routeSegmentsShowHandler(c *echo.Context) error {
	rs, err := a.getRouteSegment(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("route-segments"), err)
	}

	rs.FilterVisibleMatches(a.getCurrentUser(c))

	return Render(c, http.StatusOK, route_segments.Show(rs))
}

func (a *App) routeSegmentsDownloadHandler(c *echo.Context) error {
	rs, err := a.getRouteSegment(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("route-segments"), err)
	}

	return streamAttachment(c, rs.Filename, rs.Content)
}

func (a *App) routeSegmentsEditHandler(c *echo.Context) error {
	rs, err := a.getRouteSegment(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("route-segments"), err)
	}

	return Render(c, http.StatusOK, route_segments.Edit(rs))
}

func (a *App) routeSegmentsRefreshHandler(c *echo.Context) error {
	rs, err := a.getRouteSegment(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("route-segments"), err)
	}

	if err := rs.UpdateFromContent(); err != nil {
		return a.redirectWithError(c, a.Reverse("route-segment-show", c.Param("id")), err)
	}

	if err := rs.Save(a.db); err != nil {
		return a.redirectWithError(c, a.Reverse("route-segment-show", c.Param("id")), err)
	}

	a.addNoticeT(c, "route-segment.notice.refreshed", rs.Name)

	return c.Redirect(http.StatusFound, a.Reverse("route-segment-show", c.Param("id")))
}

func (a *App) routeSegmentsDeleteHandler(c *echo.Context) error { //nolint:dupl
	rs, err := a.getRouteSegment(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("route-segments"), err)
	}

	if err := rs.Delete(a.db); err != nil {
		return a.redirectWithError(c, a.Reverse("route-segment-show", c.Param("id")), err)
	}

	a.addNoticeT(c, "route-segment.notice.deleted", rs.Name)

	return a.redirectHTMXOrFound(c, a.Reverse("route-segments"))
}

func (a *App) routeSegmentsUpdateHandler(c *echo.Context) error {
	rs, err := a.getRouteSegment(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("route-segments"), err)
	}

	rs.Name = c.FormValue("name")
	rs.Notes = c.FormValue("notes")
	rs.Bidirectional = isChecked(c.FormValue("bidirectional"))
	rs.Circular = isChecked(c.FormValue("circular"))
	rs.Dirty = true

	if err := rs.Save(a.db); err != nil {
		return a.redirectWithError(c, a.Reverse("route-segment-edit", c.Param("id")), err)
	}

	a.addNoticeT(c, "route-segment.notice.updated", rs.Name)

	return c.Redirect(http.StatusFound, a.Reverse("route-segment-show", c.Param("id")))
}

func (a *App) routeSegmentFindMatches(c *echo.Context) error {
	rs, err := a.getRouteSegment(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("route-segment-show", c.Param("id")), err)
	}

	rs.Dirty = true
	if err := rs.Save(a.db); err != nil {
		return a.redirectWithError(c, a.Reverse("route-segment-show", c.Param("id")), err)
	}

	a.addNoticeT(c, "route-segment.notice.searching", rs.Name)

	return c.Redirect(http.StatusFound, a.Reverse("route-segment-show", c.Param("id")))
}

func (a *App) routeSegmentsDeleteConfirmHandler(c *echo.Context) error {
	rs, err := a.getRouteSegment(c)
	if err != nil {
		return a.redirectWithError(c, a.Reverse("route-segments"), err)
	}

	return Render(c, http.StatusOK, route_segments.DeleteModal(rs))
}
