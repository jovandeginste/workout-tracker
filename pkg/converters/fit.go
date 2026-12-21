package converters

import (
	"bytes"
	"encoding/xml"
	"errors"
	"math"
	"slices"
	"sort"
	"time"

	"github.com/muktihari/fit/decoder"
	"github.com/muktihari/fit/kit/semicircles"
	"github.com/muktihari/fit/profile/filedef"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/spf13/cast"
	"github.com/tkrajina/gpxgo/gpx"
)

type gpxMap map[string]string

type fitConverter struct {
	isSwimming   bool
	poolLength   float64
	lastLengthID int
	lengths      []*mesgdef.Length
}

func ParseFit(content []byte) (*gpx.GPX, error) {
	// Decode the FIT file data
	dec := decoder.New(bytes.NewReader(content))

	f, err := dec.Decode()
	if err != nil {
		return nil, err
	}

	act := filedef.NewActivity(f.Messages...)
	if len(act.Sessions) == 0 {
		return nil, errors.New("no sessions found")
	}

	activityTime := act.Activity.LocalTimestamp
	if activityTime.IsZero() {
		activityTime = act.Sessions[0].StartTime.Local()
	}

	name := act.Sessions[0].Sport.String() + " - " + activityTime.Format(time.DateTime)
	gpxFile := &gpx.GPX{
		Name:    name,
		Time:    &act.FileId.TimeCreated,
		Creator: act.FileId.Manufacturer.String(),
	}

	if act.Sessions[0].TotalCalories != math.MaxUint16 {
		AddGPXExtension(gpxFile, "total-calories", float64(act.Sessions[0].TotalCalories))
	}

	// A multisport file has one session per leg; the first one's totals would
	// stand for the whole workout, so let the track decide instead.
	if len(act.Sessions) == 1 {
		addSessionExtensions(gpxFile, act.Sessions[0])
	}

	gpxFile.AppendTrack(&gpx.GPXTrack{
		Name: act.Sessions[0].SportProfileName,
		Type: act.Sessions[0].Sport.String(),
	})

	fc := newFitConverter(act)
	pauseIntervals := fitPauseIntervals(act)

	var (
		prev   time.Time
		points []*gpx.GPXPoint
	)

	for _, r := range act.Records {
		p := fc.fitRecToGPXPt(r)

		var paused bool
		if prev.IsZero() {
			paused = pauseIntervalContains(pauseIntervals, r.Timestamp)
		} else {
			paused = pauseIntervalOverlaps(pauseIntervals, prev, r.Timestamp)
		}

		if paused {
			p.Extensions.Nodes = append(p.Extensions.Nodes, gpx.ExtensionNode{
				XMLName: xml.Name{Local: "paused"},
				Data:    "1",
			})
		}

		prev = r.Timestamp

		// Strava's FIT export writes two records for the same timestamp: one
		// with the position and speed, and one with the cumulative distance.
		// Merge them into a single point so distance, duration and speed stay
		// together.
		if len(points) > 0 && p.Timestamp.Equal(points[len(points)-1].Timestamp) {
			mergeFitPoint(points[len(points)-1], p)
			continue
		}

		points = append(points, p)
	}

	// Strava-recorded FIT files can contain noisy GPS altitude. Smooth it over
	// a short window so elevation statistics and map coloring stay usable.
	if act.FileId.Manufacturer == typedef.ManufacturerStrava {
		smoothElevations(points, time.Minute)
	}

	for _, p := range points {
		gpxFile.AppendPoint(p)
	}

	return gpxFile, nil
}

// smoothElevations replaces every elevation with the average of the valid
// elevations around its timestamp.
func smoothElevations(points []*gpx.GPXPoint, window time.Duration) {
	if len(points) < 3 || window <= 0 {
		return
	}

	n := len(points)
	sums := make([]float64, n+1)
	counts := make([]int, n+1)

	for i, p := range points {
		sums[i+1] = sums[i]
		counts[i+1] = counts[i]

		if p.Elevation.NotNull() {
			sums[i+1] += p.Elevation.Value()
			counts[i+1]++
		}
	}

	half := window / 2
	smoothed := make([]float64, n)
	valid := make([]bool, n)

	for i, p := range points {
		if p.Elevation.Null() {
			continue
		}

		lo := p.Timestamp.Add(-half)
		hi := p.Timestamp.Add(half)

		first := sort.Search(n, func(j int) bool {
			return !points[j].Timestamp.Before(lo)
		})
		last := sort.Search(n, func(j int) bool {
			return points[j].Timestamp.After(hi)
		})

		count := counts[last] - counts[first]
		if count == 0 {
			continue
		}

		smoothed[i] = (sums[last] - sums[first]) / float64(count)
		valid[i] = true
	}

	for i, p := range points {
		if valid[i] {
			p.Elevation.SetValue(smoothed[i])
		}
	}
}

func mergeFitPoint(dst, src *gpx.GPXPoint) {
	if dst.Latitude == 0 && dst.Longitude == 0 && (src.Latitude != 0 || src.Longitude != 0) {
		dst.Latitude, dst.Longitude = src.Latitude, src.Longitude
	}

	if dst.Elevation.Null() && src.Elevation.NotNull() {
		dst.Elevation = src.Elevation
	}

	seen := make(map[string]struct{}, len(dst.Extensions.Nodes))
	for _, node := range dst.Extensions.Nodes {
		seen[node.XMLName.Local] = struct{}{}
	}

	for _, node := range src.Extensions.Nodes {
		if _, ok := seen[node.XMLName.Local]; ok {
			continue
		}

		dst.Extensions.Nodes = append(dst.Extensions.Nodes, node)
		seen[node.XMLName.Local] = struct{}{}
	}
}

// pauseInterval is a period during which the recording device had its timer
// stopped.
type pauseInterval struct {
	start, end time.Time
}

// fitPauseIntervals extracts the timer stop/start periods from the FIT events
// and clamps them to the recorded track. Events outside the records (some
// devices keep logging them for the rest of the day) are ignored.
func fitPauseIntervals(act *filedef.Activity) []pauseInterval {
	if len(act.Records) == 0 || len(act.Events) == 0 {
		return nil
	}

	first := act.Records[0].Timestamp
	last := act.Records[len(act.Records)-1].Timestamp

	events := slices.Clone(act.Events)
	slices.SortStableFunc(events, func(a, b *mesgdef.Event) int {
		return a.Timestamp.Compare(b.Timestamp)
	})

	var (
		intervals []pauseInterval
		open      *time.Time
	)

	for _, event := range events {
		if event.Event != typedef.EventTimer {
			continue
		}

		switch event.EventType {
		case typedef.EventTypeStop, typedef.EventTypeStopAll:
			// A device can emit several stop events for one pause; keep the
			// first one so the pause starts at the earliest timestamp.
			if open == nil {
				start := event.Timestamp
				open = &start
			}
		case typedef.EventTypeStart:
			if open != nil {
				intervals = append(intervals, pauseInterval{start: *open, end: event.Timestamp})
				open = nil
			}
		}
	}

	if open != nil {
		intervals = append(intervals, pauseInterval{start: *open, end: last})
	}

	result := intervals[:0]

	for _, interval := range intervals {
		if !interval.end.After(first) || !interval.start.Before(last) {
			continue
		}

		if interval.start.Before(first) {
			interval.start = first
		}

		if interval.end.After(last) {
			interval.end = last
		}

		if interval.end.After(interval.start) {
			result = append(result, interval)
		}
	}

	return result
}

// pauseIntervalContains reports whether the timestamp is inside a paused
// period.
func pauseIntervalContains(intervals []pauseInterval, timestamp time.Time) bool {
	for _, interval := range intervals {
		if !timestamp.Before(interval.start) && timestamp.Before(interval.end) {
			return true
		}
	}

	return false
}

// pauseIntervalOverlaps reports whether the period between two records
// overlaps a paused period. This deliberately also marks the first record
// after a pause, so its duration carries the paused time.
func pauseIntervalOverlaps(intervals []pauseInterval, prev, current time.Time) bool {
	for _, interval := range intervals {
		if interval.start.Before(current) && interval.end.After(prev) {
			return true
		}
	}

	return false
}

func newFitConverter(act *filedef.Activity) *fitConverter {
	fc := &fitConverter{
		lastLengthID: -1,
		poolLength:   act.Sessions[0].PoolLengthScaled(),
	}

	if fc.poolLength == 0 {
		return fc
	}

	if act.Sessions[0].Sport != typedef.SportSwimming {
		return fc
	}

	for _, l := range act.Lengths {
		if l.Event != typedef.EventLength {
			continue
		}

		if l.LengthType != typedef.LengthTypeActive {
			continue
		}

		fc.lengths = append(fc.lengths, l)
	}

	fc.isSwimming = len(fc.lengths) > 0

	return fc
}

func (fc *fitConverter) fitRecToGPXPt(r *mesgdef.Record) *gpx.GPXPoint {
	p := &gpx.GPXPoint{
		Timestamp: r.Timestamp,
	}

	lat := semicircles.ToDegrees(r.PositionLat)
	lon := semicircles.ToDegrees(r.PositionLong)

	if !math.IsNaN(lat) && !math.IsNaN(lon) {
		p.Point = gpx.Point{
			Latitude:  lat,
			Longitude: lon,
		}
	}

	if r.EnhancedAltitude != math.MaxUint32 {
		p.Elevation = *gpx.NewNullableFloat64(r.EnhancedAltitudeScaled())
	}

	gpxExtensionData := getGPXExtensionData(r)
	if fc.isSwimming {
		fc.addLengthInfo(gpxExtensionData, r.Timestamp)
	}

	for key, value := range gpxExtensionData {
		p.Extensions.Nodes = append(p.Extensions.Nodes, gpx.ExtensionNode{
			XMLName: xml.Name{Local: key}, Data: value,
		})
	}

	return p
}

func (fc *fitConverter) addLengthInfo(gpxExtensionData gpxMap, timestamp time.Time) {
	d := 0.0
	id := 0

	for i, lp := range fc.lengths {
		endTime := lp.StartTime.Add(time.Duration(lp.TotalTimerTimeScaled() * float64(time.Second)))
		if endTime.After(timestamp) {
			break
		}

		d += fc.poolLength
		id = i + 1
	}

	if id >= len(fc.lengths) {
		gpxExtensionData["distance"] = cast.ToString(d)
		return
	}

	l := fc.lengths[id]
	gpxExtensionData["strokes"] = cast.ToString(l.TotalStrokes)

	if _, ok := gpxExtensionData["distance"]; ok {
		return
	}

	fraction := timestamp.Sub(l.StartTime).Seconds() / l.TotalTimerTimeScaled()
	gpxExtensionData["distance"] = cast.ToString(d + (fraction * fc.poolLength))
}

func getGPXExtensionData(r *mesgdef.Record) gpxMap {
	gpxExtensionData := gpxMap{}

	if r.Cadence != math.MaxUint8 {
		gpxExtensionData["cadence"] = cast.ToString(r.Cadence)
	}

	if r.HeartRate != math.MaxUint8 {
		gpxExtensionData["heart-rate"] = cast.ToString(r.HeartRate)
	}

	if r.EnhancedSpeed != math.MaxUint32 {
		gpxExtensionData["speed"] = cast.ToString(r.EnhancedSpeedScaled())
	} else if r.Speed != math.MaxUint16 {
		gpxExtensionData["speed"] = cast.ToString(r.SpeedScaled())
	}

	if r.Temperature != math.MaxInt8 {
		gpxExtensionData["temperature"] = cast.ToString(r.Temperature)
	}

	if r.Distance != math.MaxUint32 {
		gpxExtensionData["distance"] = cast.ToString(r.DistanceScaled())
	}

	if r.Calories != math.MaxUint16 {
		gpxExtensionData["calories"] = cast.ToString(r.Calories)
	}

	if r.Power != math.MaxUint16 {
		gpxExtensionData["power"] = cast.ToString(r.Power)
	}

	return gpxExtensionData
}
