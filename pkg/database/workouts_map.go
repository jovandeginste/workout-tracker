package database

import (
	"math"
	"slices"
	"strings"
	"time"

	"github.com/biter777/countries"
	"github.com/codingsince1985/geo-golang"
	"github.com/jovandeginste/workout-tracker/v3/pkg/converters"
	"github.com/jovandeginste/workout-tracker/v3/pkg/geocoder"
	"github.com/jovandeginste/workout-tracker/v3/pkg/track"
	"github.com/labstack/gommon/log"
	"github.com/paulmach/orb"
	"github.com/spf13/cast"
	"github.com/tkrajina/gpxgo/gpx"
	"github.com/westphae/geomag/pkg/egm96"
	"gorm.io/gorm"
)

const UnknownLocation = "(unknown location)"

// Most file formats record elevation above mean sea level. Only a few
// exporters record raw GPS (ellipsoidal) height instead.
var ellipsoidalAltitudeCreators = []string{
	"gaiagps", "opentracks", "strava",
}

func creatorNeedsCorrection(g *gpx.GPX) bool {
	creator := strings.ToLower(strings.TrimSpace(g.Creator))
	if slices.Contains(ellipsoidalAltitudeCreators, creator) {
		return true
	}

	if creator == "fitotrack" {
		return fitotrackUsesEllipsoidalAltitude(g)
	}

	return false
}

// FitoTrack v16.0 switched GPX exports from ellipsoidal to MSL elevation. New
// exports use either "Workout(id=...)" as metadata name (v16.0-v16.2) or the
// sanitized comment/empty string (v16.3+), while older exports used the
// workout name/comment for both metadata and track name.
func fitotrackUsesEllipsoidalAltitude(g *gpx.GPX) bool {
	name := strings.TrimSpace(g.Name)
	if name == "" || strings.HasPrefix(name, "Workout(id=") {
		return false
	}

	if len(g.Tracks) > 0 && name != strings.TrimSpace(g.Tracks[0].Name) {
		return false
	}

	return true
}

func correctAltitude(g *gpx.GPX, lat, long, alt float64) float64 {
	if math.IsNaN(lat) || math.IsNaN(long) {
		return 0
	}

	if alt == 0 {
		return 0
	}

	if !creatorNeedsCorrection(g) {
		return alt
	}

	loc := egm96.NewLocationGeodetic(lat, long, alt)

	h, err := loc.HeightAboveMSL()
	if err != nil {
		return alt
	}

	return h
}

type MapData struct {
	Model
	Address *geo.Address    `gorm:"serializer:json" json:"address"`                       // The address of the workout
	Details *MapDataDetails `gorm:"constraint:OnDelete:CASCADE" json:"details,omitempty"` // The details of the workout

	Workout       *Workout  `gorm:"foreignKey:WorkoutID" json:"-"`         // The user who owns this profile
	Creator       string    `json:"creator"`                               // The tool that created this workout
	AddressString string    `json:"addressString"`                         // The generic location of the workout
	Center        MapCenter `gorm:"serializer:json" json:"center"`         // The center of the workout (in coordinates)
	WorkoutID     uint64    `gorm:"not null;uniqueIndex" json:"workoutID"` // The workout this data belongs to
	Climbs        []Segment `gorm:"serializer:json" json:"climbs"`         // Auto-detected climbs
	Lifts         []Segment `gorm:"serializer:json" json:"lifts"`          // Auto-detected lift/uplift segments
	Pauses        []Segment `gorm:"serializer:json" json:"pauses"`         // Detected pauses in the track
	converters.WorkoutData
}

type MapDataDetails struct {
	Model

	MapData *MapData   `gorm:"foreignKey:MapDataID" json:"-"`
	Points  []MapPoint `gorm:"serializer:json" json:"points"` // The GPS points of the workout

	HeatmapPoints   []HeatmapPoint `gorm:"serializer:json" json:"-"` // Thinned-out points for the heatmap; NULL until calculated
	DetectionPoints []float64      `gorm:"serializer:json" json:"-"` // Flat [lat,lng,distance,index] samples for route detection; NULL until calculated

	MapDataID uint64 `gorm:"not null;uniqueIndex" json:"mapDataID"` // The ID of the map data these details belong to
}

// MapCenter is the center of the workout
type MapCenter struct {
	TZ  string  `json:"tz"`  // Timezone
	Lat float64 `json:"lat"` // Latitude
	Lng float64 `json:"lng"` // Longitude
}

func (m *MapCenter) ToOrbPoint() *orb.Point {
	return &orb.Point{m.Lng, m.Lat}
}

func (m *MapData) UpdateExtraMetrics() {
	if m.Details == nil ||
		len(m.Details.Points) == 0 {
		return
	}

	m.ExtraMetrics = track.ExtraMetricNames(m.Details.Points)
}

func addressIsUnset(a *geo.Address) bool {
	if a == nil {
		return true
	}

	if a.Country == "" {
		return true
	}

	return false
}

func (m *MapData) UpdateAddress() {
	if addressIsUnset(m.Address) && !m.Center.IsZero() {
		m.Address = m.Center.Address()
	}

	if addressIsUnset(m.Address) && m.hasAddressString() {
		return
	}

	m.AddressString = m.addressString()
}

func (m *MapData) hasAddressString() bool {
	switch m.AddressString {
	case "", UnknownLocation:
		return false
	default:
		return true
	}
}

func (m *MapData) addressString() string {
	if addressIsUnset(m.Address) {
		return UnknownLocation
	}

	r := ""
	if m.Address.CountryCode != "" {
		e := countries.ByName(m.Address.CountryCode).Emoji()
		r += e + " "
	}

	switch {
	case m.Address.City != "":
		r += m.Address.City
	case m.Address.Street != "":
		r += m.Address.Street
	default:
		return r + m.Address.FormattedAddress
	}

	if shouldAddState(m.Address) {
		r += ", " + m.Address.State
	}

	return r
}

func shouldAddState(address *geo.Address) bool {
	return address.CountryCode == "US"
}

func (m *MapData) Save(db *gorm.DB) error {
	if m.Details != nil {
		if err := db.Save(m.Details).Error; err != nil {
			return err
		}
	}

	return db.Save(m).Error
}

// center returns the center point (lat, lng) of gpx points
func center(gpxContent *gpx.GPX) MapCenter {
	points := allGPXPoints(gpxContent)

	if len(points) == 0 {
		return MapCenter{}
	}

	var lat, lng, tot float64

	for _, pt := range points {
		if !pointHasLocation(&pt) {
			continue
		}

		lat += pt.Point.Latitude
		lng += pt.Point.Longitude
		tot++
	}

	if tot == 0 {
		return MapCenter{}
	}

	mc := MapCenter{
		Lat: lat / tot,
		Lng: lng / tot,
	}

	mc.updateTimezone()

	return mc
}

func (m *MapCenter) updateTimezone() {
	m.TZ = ""

	if tzFinder != nil {
		m.TZ = tzFinder.GetTimezoneName(m.Lng, m.Lat)
	}

	if m.TZ == "" {
		m.TZ = time.UTC.String()
	}
}

func (m *MapCenter) IsZero() bool {
	return m.Lat == 0 && m.Lng == 0
}

func (m *MapCenter) Address() *geo.Address {
	if m.IsZero() {
		return nil
	}

	r, err := geocoder.Reverse(geocoder.Query{
		Lat:    m.Lat,
		Lon:    m.Lng,
		Format: "json",
	})
	if err != nil {
		log.Warn("Error performing reverse geocode: ", err)
		return nil
	}

	return r
}

// allGPXPoints returns the first track segment's points
func allGPXPoints(gpxContent *gpx.GPX) []gpx.GPXPoint {
	if gpxContent == nil {
		return nil
	}

	var points []gpx.GPXPoint

	for _, trk := range gpxContent.Tracks {
		for _, segment := range trk.Segments {
			for _, p := range segment.Points {
				points = append(points, p)
			}
		}
	}

	return points
}

func totalDistanceFromExtraMetrics(p *gpx.GPXPoint) float64 {
	extraMetrics := ExtraMetrics{}
	extraMetrics.ParseGPXExtensions(p.Extensions)

	d, ok := extraMetrics["distance"]
	if !ok || d <= 0 {
		return 0
	}

	return d
}

// Determines the date to use for the workout
func gpxDate(gpxContent *gpx.GPX) *time.Time {
	// Use the first track's first segment's timestamp if it exists
	// This is the best time to use as a start time, since converters shouldn't
	// touch this timestamp
	if len(gpxContent.Tracks) > 0 {
		if t := gpxContent.Tracks[0]; len(t.Segments) > 0 {
			if s := t.Segments[0]; len(s.Points) > 0 {
				if !s.Points[0].Timestamp.IsZero() {
					return &s.Points[0].Timestamp
				}
			}
		}
	}

	// Otherwise, return the timestamp from the metadata, use that (not all apps have
	// this, notably Workoutdoors doesn't)
	// If this is nil, this should result in an error and the user will be alerted.
	return gpxContent.Time
}

func distance2DBetween(p1 gpx.GPXPoint, p2 gpx.GPXPoint) float64 {
	return p2.Distance2D(&p1)
}

func distance3DBetween(p1 gpx.GPXPoint, p2 gpx.GPXPoint) float64 {
	return p2.Distance3D(&p1)
}

func maxSpeedForSegment(segment gpx.GPXTrackSegment, includeMovingData bool) float64 {
	ms := 0.0

	if includeMovingData {
		ms = segment.MovingData().MaxSpeed
	}

	for _, p := range segment.Points {
		extraMetrics := ExtraMetrics{}
		extraMetrics.ParseGPXExtensions(p.Extensions)
		if newMS, ok := extraMetrics["speed"]; ok {
			if newMS > ms {
				ms = newMS
			}
		}
	}

	return ms
}

func stoppedDuration2D(segment gpx.GPXTrackSegment) float64 {
	if len(segment.Points) < 2 {
		return 0
	}

	var stopped float64

	for i, pt := range segment.Points[1:] {
		prev := &segment.Points[i]

		if speed := pt.SpeedBetween(prev, false) * 3.6; speed <= track.StoppedSpeedThreshold {
			stopped += pt.TimeDiff(prev)
		}
	}

	return stopped
}

func createMapData(gpxContent *gpx.GPX, ignoreElevation bool) *MapData {
	if len(gpxContent.Tracks) == 0 {
		return nil
	}

	var (
		maxElevation, uphill, downhill, maxSpeed float64
		pauseDuration                            time.Duration
	)

	minElevation := 100000.0 // This should be high enough for Earthly workouts

	for _, trk := range gpxContent.Tracks {
		for _, segment := range trk.Segments {
			if len(segment.Points) == 0 {
				continue
			}

			if ignoreElevation {
				pauseDuration += time.Duration(stoppedDuration2D(segment) * float64(time.Second))
				maxSpeed = max(maxSpeed, maxSpeedForSegment(segment, false))
				continue
			}

			pauseDuration += time.Duration(segment.MovingData().StoppedTime) * time.Second
			minElevation = min(minElevation, segment.ElevationBounds().MinElevation)
			maxElevation = max(maxElevation, segment.ElevationBounds().MaxElevation)
			up, down := gpx.CalcUphillDownhill(knownElevations(segment))
			uphill += up
			downhill += down
			maxSpeed = max(maxSpeed, maxSpeedForSegment(segment, true))
		}
	}

	// Make sure minElevation is never higher than maxElevation
	minElevation = min(minElevation, maxElevation)

	// Now reduce the whole GPX to a single track to calculate the center
	gpxContent.ReduceGpxToSingleTrack()
	mapCenter := center(gpxContent)

	data := &MapData{
		Creator: gpxContent.Creator,
		Center:  mapCenter,
	}

	if !mapCenter.IsZero() {
		data.WorkoutData = converters.WorkoutData{
			MaxSpeed:      maxSpeed,
			PauseDuration: pauseDuration,
			MinElevation:  correctAltitude(gpxContent, mapCenter.Lat, mapCenter.Lng, minElevation),
			MaxElevation:  correctAltitude(gpxContent, mapCenter.Lat, mapCenter.Lng, maxElevation),
			TotalUp:       uphill,
			TotalDown:     downhill,
		}
	}

	addExtraMetrics(gpxContent, &data.WorkoutData)

	data.correctNaN()

	return data
}

func addExtraMetrics(gpxContent *gpx.GPX, data *converters.WorkoutData) {
	if tc, ok := gpxContent.Extensions.GetNode(gpx.AnyNamespace, "total-calories"); ok {
		data.TotalCalories = cast.ToFloat64(tc.Data)
	}
}

func (m *MapData) correctNaN() {
	for _, value := range []*float64{
		&m.MinElevation,
		&m.MaxElevation,
		&m.TotalDistance,
		&m.TotalDistance2D,
		&m.TotalDown,
		&m.TotalUp,
	} {
		if math.IsNaN(*value) {
			*value = 0
		}
	}
}

func maxSpeedForPoints(points []MapPoint, maxDeltaMeter float64) float64 {
	return maxSpeedForPointsMask(points, maxDeltaMeter, nil)
}

func maxSpeedForPointsMask(points []MapPoint, maxDeltaMeter float64, excluded []bool) float64 {
	if len(points) < 2 {
		return 0
	}

	if maxDeltaMeter <= 0 {
		maxDeltaMeter = DefaultMaxDeltaMeter
	}

	maxSpeed := 0.0

	for center := range points {
		if excluded != nil && excluded[center] {
			continue
		}

		left, ok := maxSpeedWindow(points, center, maxDeltaMeter, -1, excluded)
		if !ok {
			continue
		}

		right, ok := maxSpeedWindow(points, center, maxDeltaMeter, 1, excluded)
		if !ok {
			continue
		}

		leftPoint := points[left]
		rightPoint := points[right]

		dist := rightPoint.TotalDistance2D - leftPoint.TotalDistance2D
		dur := rightPoint.TotalDuration - leftPoint.TotalDuration
		if dur <= 0 {
			continue
		}

		speed := dist / dur.Seconds()
		if speed > maxSpeed {
			maxSpeed = speed
		}
	}

	return maxSpeed
}

func maxSpeedWindow(points []MapPoint, center int, maxDeltaMeter float64, step int, excluded []bool) (int, bool) {
	centerPoint := points[center]
	index := center

	for index+step >= 0 && index+step < len(points) {
		next := index + step
		if excluded != nil && excluded[next] {
			break
		}

		if math.Abs(points[next].TotalDistance2D-centerPoint.TotalDistance2D) >= maxDeltaMeter {
			index = next
			break
		}

		index = next
	}

	if math.Abs(points[index].TotalDistance2D-centerPoint.TotalDistance2D) < maxDeltaMeter {
		return 0, false
	}

	return index, true
}

// distanceTracker accumulates the distance between consecutive track points.
// It uses the cumulative distance that the device recorded when available and
// falls back to the track geometry otherwise.
type distanceTracker struct {
	ignoreElevation    bool
	ignoreDeviceValues bool
	totalDistance      float64
	totalDistance2D    float64
	prevDeviceDistance float64
	hasPrevDevice      bool
}

func (t *distanceTracker) add(distance, distance2D float64) {
	t.totalDistance += distance
	t.totalDistance2D += distance2D
}

func (t *distanceTracker) observe(pt *gpx.GPXPoint) {
	if t.ignoreDeviceValues {
		return
	}

	t.prevDeviceDistance, t.hasPrevDevice = deviceDistance(pt)
}

func (t *distanceTracker) step(prev, pt *gpx.GPXPoint) (float64, float64) {
	if !t.ignoreDeviceValues {
		deviceDist, hasDeviceDist := deviceDistance(pt)

		if hasDeviceDist && t.hasPrevDevice && deviceDist >= t.prevDeviceDistance {
			distance := deviceDist - t.prevDeviceDistance

			t.prevDeviceDistance = deviceDist
			t.hasPrevDevice = true

			return distance, distance
		}

		t.prevDeviceDistance = deviceDist
		t.hasPrevDevice = hasDeviceDist
	}

	if pointHasLocation(prev) && pointHasLocation(pt) {
		distance2D := distance2DBetween(*prev, *pt)
		if t.ignoreElevation {
			return distance2D, distance2D
		}

		return distance3DBetween(*prev, *pt), distance2D
	}

	distance := totalDistanceFromExtraMetrics(pt) - t.totalDistance
	if distance < 0 {
		distance = 0
	}

	return distance, distance
}

func gpxAsMapData(gpxContent *gpx.GPX, workoutType WorkoutType, ignoreElevation, ignoreDeviceValues bool) *MapData {
	data := createMapData(gpxContent, ignoreElevation)

	points := gpxPointsBySegment(gpxContent)
	if len(points) < 2 {
		return data
	}

	tracker := &distanceTracker{
		ignoreElevation:    ignoreElevation,
		ignoreDeviceValues: ignoreDeviceValues,
	}

	built := buildGPXMapPoints(gpxContent, tracker, points)

	data.Details = &MapDataDetails{Points: built.points}
	data.Pauses = track.DetectPauses(built.points)

	if paused := track.TotalPauseDuration(data.Pauses); paused > 0 {
		if built.hasEventPauses {
			data.PauseDuration = paused
		} else {
			data.PauseDuration += paused
		}
	}

	data.TotalDistance = built.totalDistance
	data.TotalDistance2D = built.totalDistance2D
	data.TotalDuration = built.totalTime

	applyDeviceValues(gpxContent, data, ignoreElevation, ignoreDeviceValues)

	if workoutType.AutoDetectLifts() {
		data.Lifts = track.DetectLifts(data.Details.Points)
	}

	if len(data.Lifts) > 0 {
		applyLiftExclusions(data, workoutType)
	} else {
		data.updateMaxSpeed(gpxContent, workoutType, ignoreDeviceValues)
	}

	if data.TotalDuration > 0 {
		data.AverageSpeed = data.TotalDistance / data.TotalDuration.Seconds()

		pdDiff := data.TotalDuration - data.PauseDuration
		if pdDiff > 0 {
			data.AverageSpeedNoPause = data.TotalDistance / pdDiff.Seconds()
		}
	}

	data.correctNaN()
	data.UpdateExtraMetrics()
	data.Details.UpdateHeatmapPoints()

	return data
}

type gpxMapPointData struct {
	points          []MapPoint
	totalTime       time.Duration
	totalDistance   float64
	totalDistance2D float64
	hasEventPauses  bool
}

// buildGPXMapPoints turns the GPX track points into workout points. Segment
// boundaries and device pause flags break the distance chain without breaking
// the elapsed time.
func buildGPXMapPoints(gpxContent *gpx.GPX, tracker *distanceTracker, refs []gpxPointWithSegment) gpxMapPointData {
	result := gpxMapPointData{}

	tracker.observe(&refs[0].Point)

	var prevPt *gpx.GPXPoint

	for _, ref := range refs {
		pt := ref.Point
		newPoint := MapPoint{
			Elevation: pt.Elevation.Value(),
			Time:      pt.Timestamp,
		}

		validGPS := pointHasLocation(&pt)

		if validGPS {
			newPoint.Lat = pt.Point.Latitude
			newPoint.Lng = pt.Point.Longitude
		}

		pausedByDevice := pointPauseFlag(&pt)
		if pausedByDevice {
			result.hasEventPauses = true
		}

		boundary := prevPt != nil && ref.NewSegment
		paused := pausedByDevice
		if boundary && pt.Timestamp.Sub(prevPt.Timestamp) >= track.MinPauseDuration {
			paused = true
		}

		if prevPt != nil {
			newPoint.Distance, newPoint.Distance2D = tracker.step(prevPt, &pt)
			newPoint.Duration = pt.Timestamp.Sub(prevPt.Timestamp)

			// The distance between two GPX segments was not recorded, and a
			// paused point should not add distance to the workout either.
			if paused || boundary {
				newPoint.Distance = 0
				newPoint.Distance2D = 0
			} else {
				tracker.add(newPoint.Distance, newPoint.Distance2D)
			}

			result.totalTime += newPoint.Duration
		}

		newPoint.Paused = paused
		newPoint.TotalDistance = tracker.totalDistance
		newPoint.TotalDistance2D = tracker.totalDistance2D
		newPoint.TotalDuration = result.totalTime

		extraMetrics := ExtraMetrics{}

		if validGPS && pt.Elevation.NotNull() {
			extraMetrics.Set("elevation", correctAltitude(gpxContent, pt.Point.Latitude, pt.Point.Longitude, pt.Elevation.Value()))
		}

		extraMetrics.ParseGPXExtensions(pt.Extensions)
		delete(extraMetrics, "paused")

		newPoint.ExtraMetrics = extraMetrics
		prevPt = &pt

		result.points = append(result.points, newPoint)
	}

	result.totalDistance = tracker.totalDistance
	result.totalDistance2D = tracker.totalDistance2D

	return result
}

func applyLiftExclusions(data *MapData, workoutType WorkoutType) {
	liftMask := track.LiftMask(data.Details.Points, data.Lifts)

	for i := 1; i < len(data.Details.Points); i++ {
		if !liftMask[i] && !liftMask[i-1] {
			continue
		}

		data.TotalDistance -= data.Details.Points[i].Distance
		data.TotalDistance2D -= data.Details.Points[i].Distance2D
		data.TotalDuration -= data.Details.Points[i].Duration
	}

	data.TotalDistance = max(0, data.TotalDistance)
	data.TotalDistance2D = max(0, data.TotalDistance2D)
	data.TotalDuration = max(0, data.TotalDuration)

	for _, lift := range data.Lifts {
		if lift.End.Elevation >= lift.Start.Elevation {
			data.TotalUp = max(0, data.TotalUp-lift.Gain)
		} else {
			data.TotalDown = max(0, data.TotalDown-lift.Gain)
		}
	}

	// A device-recorded max speed can include the ride itself, so derive it
	// from the track points outside the lifts instead.
	data.MaxSpeed = maxSpeedForPointsMask(data.Details.Points, workoutType.MaxDeltaMeter(), liftMask)
}

func pointHasLocation(pt *gpx.GPXPoint) bool {
	if pt == nil {
		return false
	}

	if math.IsNaN(pt.Latitude) || math.IsNaN(pt.Longitude) {
		return false
	}

	if pt.Latitude == 0 && pt.Longitude == 0 {
		return false
	}

	return true
}

// knownElevations returns the segment's elevations without the points that
// have none, so a climb is counted across points without altitude.
func knownElevations(segment gpx.GPXTrackSegment) []gpx.NullableFloat64 {
	elevations := make([]gpx.NullableFloat64, 0, len(segment.Points))

	for _, e := range segment.Elevations() {
		if e.NotNull() {
			elevations = append(elevations, e)
		}
	}

	return elevations
}
