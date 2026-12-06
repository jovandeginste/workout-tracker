package database

import (
	"cmp"
	"encoding/json"
	"math"
	"slices"
	"time"

	"gorm.io/gorm"
)

const (
	// segmentDetectionCellMeters is the fine resolution used for candidate
	// boundaries, looping and duplicate detection.
	segmentDetectionCellMeters = DefaultMaxDeltaMeter
	// segmentDetectionSupportCellMeters is the more tolerant resolution used
	// to decide whether workouts share a place. It keeps longer shared
	// stretches together while the fine grid keeps the boundaries precise.
	segmentDetectionSupportCellMeters = 2 * segmentDetectionCellMeters
	// segmentDetectionSampleMeters is the spacing at which a track is sampled.
	// It must stay well below the cell size so every visited cell is seen.
	segmentDetectionSampleMeters = segmentDetectionCellMeters / 2
	// segmentDetectionMinMeters is the shortest shared stretch worth turning
	// into a route segment.
	segmentDetectionMinMeters = 300.0
	// segmentDetectionMinWorkouts is the number of workouts that must use a
	// place before it counts as shared.
	segmentDetectionMinWorkouts = 2
	// segmentDetectionMaxSuggestions caps the result so the page stays useful.
	segmentDetectionMaxSuggestions = 100
	// segmentDetectionMinLoopMeters is the shortest repetition that counts as
	// a loop instead of GPS noise.
	segmentDetectionMinLoopMeters = 4 * segmentDetectionCellMeters
	// segmentDetectionOverlapFraction is the share of a candidate that may
	// already be covered by a stronger suggestion before it is dropped.
	segmentDetectionOverlapFraction = 0.7
	// segmentDetectionFitFraction is the share of a suggestion a workout must
	// cover to be a candidate for extraction.
	segmentDetectionFitFraction = 0.9
	// segmentDetectionCacheBatchSize limits how many cached tracks are read at
	// once.
	segmentDetectionCacheBatchSize = 25
	// segmentDetectionClosureToleranceMeters treats points that are nearly the
	// same distance from the start as a tie, so the earlier point wins.
	segmentDetectionClosureToleranceMeters = 0.5
	// segmentDetectionFallbackBatchSize limits how many full tracks are loaded
	// at once when the compact detection points still have to be calculated.
	segmentDetectionFallbackBatchSize = 10
)

// RouteSegmentSuggestion is a shared stretch of track detected in the user's
// workouts. The start and end indices are 1-based, matching the fields on the
// "create route segment from workout" form.
type RouteSegmentSuggestion struct {
	WorkoutID   uint64      `json:"workoutID"`
	WorkoutName string      `json:"workoutName"`
	WorkoutType WorkoutType `json:"workoutType"`
	Date        time.Time   `json:"date"`
	Start       int         `json:"start"`
	End         int         `json:"end"`
	Distance    float64     `json:"distance"`
	SharedBy    int         `json:"sharedBy"`
	Circular    bool        `json:"circular"`
}

type detectionCell struct {
	lat, lng int64
}

type detectionGrid struct {
	latStep, lngStep float64
}

type detectionSample struct {
	lat, lng float64
	distance float64
	index    int
}

type detectionTrack struct {
	workout *Workout
	samples []detectionSample
}

type detectionCandidate struct {
	RouteSegmentSuggestion
	cells           map[detectionCell]struct{}
	workoutDistance float64
	closureDistance float64
}

// DetectRouteSegments finds stretches of track that are used by at least two
// workouts. It works fully offline: tracks are sampled onto a local grid,
// cells visited by multiple workouts are marked as shared, and contiguous runs
// of shared cells become suggestions.
func DetectRouteSegments(workouts []*Workout) []*RouteSegmentSuggestion {
	return detectRouteSegmentsFromTracks(prepareDetectionTracks(workouts), nil)
}

func detectRouteSegmentsFromTracks(tracks []*detectionTrack, existing []*RouteSegment) []*RouteSegmentSuggestion {
	if len(tracks) == 0 {
		return nil
	}

	refLat := referenceLatitude(tracks)
	grid := newDetectionGrid(refLat, segmentDetectionCellMeters)
	supportGrid := newDetectionGrid(refLat, segmentDetectionSupportCellMeters)
	support := detectionCellSupport(tracks, supportGrid)
	existingCells := routeSegmentCellSets(existing, grid)

	var candidates []*detectionCandidate

	for _, track := range tracks {
		candidates = append(candidates, detectionCandidates(track, grid, supportGrid, support)...)
	}

	slices.SortFunc(candidates, func(a, b *detectionCandidate) int {
		if c := cmp.Compare(b.SharedBy, a.SharedBy); c != 0 {
			return c
		}

		if c := cmp.Compare(b.Distance, a.Distance); c != 0 {
			return c
		}

		return cmp.Compare(a.WorkoutID, b.WorkoutID)
	})

	result := make([]*RouteSegmentSuggestion, 0, min(len(candidates), segmentDetectionMaxSuggestions))
	kept := make([]*detectionCandidate, 0, len(result))

	for _, candidate := range candidates {
		// A suggestion that is already covered by an existing route segment
		// does not need to be offered again.
		if detectionCoveredBy(candidate.cells, existingCells) {
			continue
		}

		// Compare against each suggestion separately. Using one merged set of
		// covered cells lets several unrelated overlaps jointly suppress a real
		// loop, even though no single suggestion contains most of it.
		duplicate := false

		for _, current := range kept {
			// A loop remains interesting even when a longer shared run
			// contains it; only dedupe it against another loop.
			if candidate.Circular && !current.Circular {
				continue
			}

			if detectionOverlap(candidate.cells, current.cells) >= segmentDetectionOverlapFraction {
				duplicate = true

				break
			}
		}

		if duplicate {
			continue
		}

		result = append(result, &candidate.RouteSegmentSuggestion)
		kept = append(kept, candidate)

		if len(result) == segmentDetectionMaxSuggestions {
			break
		}
	}

	chooseSmallestFittingWorkouts(kept, candidates)

	return result
}

// chooseSmallestFittingWorkouts points each suggestion at the workout that
// contains the same route. Circular suggestions prefer the workout whose loop
// closes closest to its start, so the creation form gets the most complete
// loop; the shortest workout breaks ties.
func chooseSmallestFittingWorkouts(kept, candidates []*detectionCandidate) {
	for _, suggestion := range kept {
		best := suggestion

		for _, candidate := range candidates {
			if detectionOverlap(suggestion.cells, candidate.cells) < segmentDetectionFitFraction {
				continue
			}

			// Keep the segment itself comparable: a much longer or shorter
			// shared run is not the same suggestion.
			if math.Abs(candidate.Distance-suggestion.Distance) > max(50, 0.2*suggestion.Distance) {
				continue
			}

			if suggestion.Circular {
				if !candidate.Circular {
					continue
				}

				if candidate.closureDistance < best.closureDistance-segmentDetectionClosureToleranceMeters {
					best = candidate

					continue
				}

				if candidate.closureDistance <= best.closureDistance+segmentDetectionClosureToleranceMeters &&
					candidate.workoutDistance < best.workoutDistance {
					best = candidate
				}

				continue
			}

			if candidate.workoutDistance < best.workoutDistance {
				best = candidate
			}
		}

		if best == suggestion {
			continue
		}

		suggestion.WorkoutID = best.WorkoutID
		suggestion.WorkoutName = best.WorkoutName
		suggestion.WorkoutType = best.WorkoutType
		suggestion.Date = best.Date
		suggestion.Start = best.Start
		suggestion.End = best.End
		suggestion.Distance = best.Distance
		suggestion.Circular = best.Circular
	}
}

type cachedDetectionRow struct {
	WorkoutID       uint64
	Name            string
	WorkoutType     WorkoutType
	CustomType      string
	Date            time.Time
	UserID          uint64
	DetailsID       uint64
	DetectionPoints []byte
}

// DetectRouteSegments detects shared tracks in the workouts of this user. It
// loads the compact detection points instead of the full track points. Tracks
// that were created before those points existed are converted once and cached.
func (u *User) DetectRouteSegments(db *gorm.DB) ([]*RouteSegmentSuggestion, error) {
	if u == nil {
		return nil, ErrNoUser
	}

	var rows []cachedDetectionRow
	lastID := uint64(0)

	for {
		var batch []cachedDetectionRow

		err := db.Table("workouts AS w").
			Select("w.id AS workout_id, w.name, w.type AS workout_type, w.custom_type, w.date, w.user_id, "+
				"d.id AS details_id, d.detection_points").
			Joins("JOIN map_data AS m ON m.workout_id = w.id").
			Joins("JOIN map_data_details AS d ON d.map_data_id = m.id").
			Where("w.user_id = ?", u.ID).
			Where("w.type IN ?", LocationWorkoutTypes()).
			Where("w.id > ?", lastID).
			Order("w.id").
			Limit(segmentDetectionCacheBatchSize).
			Scan(&batch).Error
		if err != nil {
			return nil, err
		}

		rows = append(rows, batch...)

		if len(batch) < segmentDetectionCacheBatchSize {
			break
		}

		lastID = batch[len(batch)-1].WorkoutID
	}

	tracks := make([]*detectionTrack, 0, len(rows))
	pending := map[uint64]*Workout{}
	var pendingIDs []uint64

	for _, row := range rows {
		workout := detectionWorkout(row.WorkoutID, row.Name, row.WorkoutType, row.CustomType, row.Date, row.UserID)

		if len(row.DetectionPoints) == 0 {
			pending[row.DetailsID] = workout
			pendingIDs = append(pendingIDs, row.DetailsID)

			continue
		}

		samples, err := detectionSamplesFromCache(row.DetectionPoints)
		if err != nil {
			// Treat an unreadable cache as missing and rebuild it from the
			// full track below.
			pending[row.DetailsID] = workout
			pendingIDs = append(pendingIDs, row.DetailsID)

			continue
		}

		if len(samples) >= 2 {
			tracks = append(tracks, &detectionTrack{workout: workout, samples: samples})
		}
	}

	if len(pendingIDs) > 0 {
		backfilled, err := detectionTracksFromDetails(db, pendingIDs, pending)
		if err != nil {
			return nil, err
		}

		tracks = append(tracks, backfilled...)
	}

	existing, err := routeSegmentsForDetection(db)
	if err != nil {
		return nil, err
	}

	return detectRouteSegmentsFromTracks(tracks, existing), nil
}

// routeSegmentsForDetection loads only the points of the existing route
// segments. That is all the detector needs to avoid offering duplicates.
func routeSegmentsForDetection(db *gorm.DB) ([]*RouteSegment, error) {
	var segments []*RouteSegment

	if err := db.Select("id", "points").Find(&segments).Error; err != nil {
		return nil, err
	}

	return segments, nil
}

func detectionWorkout(id uint64, name string, workoutType WorkoutType, customType string, date time.Time, userID uint64) *Workout {
	return &Workout{
		Model:      Model{ID: id},
		Name:       name,
		Type:       workoutType,
		CustomType: customType,
		Date:       date,
		UserID:     userID,
	}
}

// detectionTracksFromDetails converts the full point lists of old workouts to
// the compact detection representation and stores it for the next request.
func detectionTracksFromDetails(db *gorm.DB, ids []uint64, workouts map[uint64]*Workout) ([]*detectionTrack, error) {
	tracks := make([]*detectionTrack, 0, len(ids))

	for start := 0; start < len(ids); start += segmentDetectionFallbackBatchSize {
		end := min(start+segmentDetectionFallbackBatchSize, len(ids))
		chunk := ids[start:end]

		type detailRow struct {
			id  uint64
			raw []byte
		}

		rows, err := db.Raw("SELECT id, points FROM map_data_details WHERE id IN ?", chunk).Rows()
		if err != nil {
			return nil, err
		}

		var detailRows []detailRow

		for rows.Next() {
			var row detailRow

			if err := rows.Scan(&row.id, &row.raw); err != nil {
				rows.Close()

				return nil, err
			}

			detailRows = append(detailRows, row)
		}

		if err := rows.Err(); err != nil {
			rows.Close()

			return nil, err
		}

		// Close the read cursor before writing the cache: SQLite cannot write
		// while a read cursor on the same connection is still open.
		rows.Close()

		for _, row := range detailRows {
			var data []MapPoint

			if err := json.Unmarshal(row.raw, &data); err != nil {
				return nil, err
			}

			cache := detectionPointsFor(data)
			if err := db.Model(&MapDataDetails{}).
				Where("id = ?", row.id).
				Select("detection_points").
				Updates(&MapDataDetails{DetectionPoints: cache}).Error; err != nil {
				return nil, err
			}

			samples := detectionSamplesFromCachePoints(cache)
			if len(samples) >= 2 {
				tracks = append(tracks, &detectionTrack{workout: workouts[row.id], samples: samples})
			}
		}
	}

	return tracks, nil
}

func prepareDetectionTracks(workouts []*Workout) []*detectionTrack {
	tracks := make([]*detectionTrack, 0, len(workouts))

	for _, workout := range workouts {
		if workout == nil || !workout.Type.IsLocation() {
			continue
		}

		var samples []detectionSample

		if workout.Data != nil && workout.Data.Details != nil && len(workout.Data.Details.DetectionPoints) > 0 {
			samples = detectionSamplesFromCachePoints(workout.Data.Details.DetectionPoints)
		} else {
			if !workout.HasTracks() {
				continue
			}

			samples = detectionSamples(workout.Data.Details.Points)
		}

		if len(samples) < 2 {
			continue
		}

		// Keep only the metadata: the full point list can be very large and is
		// no longer needed once the track is sampled.
		tracks = append(tracks, &detectionTrack{
			workout: detectionWorkout(workout.ID, workout.Name, workout.Type, workout.CustomType, workout.Date, workout.UserID),
			samples: samples,
		})
	}

	return tracks
}

// Cached detection samples are stored flat as [lat, lng, distance, index].
const detectionPointStride = 4

func detectionPointsFor(points []MapPoint) []float64 {
	samples := detectionSamples(points)
	result := make([]float64, 0, len(samples)*detectionPointStride)

	for _, sample := range samples {
		result = append(result,
			sample.lat,
			sample.lng,
			sample.distance,
			float64(sample.index),
		)
	}

	return result
}

func detectionSamplesFromCache(raw []byte) ([]detectionSample, error) {
	var points []float64

	if err := json.Unmarshal(raw, &points); err != nil {
		return nil, err
	}

	return detectionSamplesFromCachePoints(points), nil
}

func detectionSamplesFromCachePoints(points []float64) []detectionSample {
	result := make([]detectionSample, 0, len(points)/detectionPointStride)

	for i := 0; i+detectionPointStride <= len(points); i += detectionPointStride {
		result = append(result, detectionSample{
			lat:      points[i],
			lng:      points[i+1],
			distance: points[i+2],
			index:    int(points[i+3]),
		})
	}

	return result
}

func referenceLatitude(tracks []*detectionTrack) float64 {
	var sum float64
	var count int

	for _, track := range tracks {
		if len(track.samples) == 0 {
			continue
		}

		sum += track.samples[0].lat
		count++
	}

	if count == 0 {
		return 0
	}

	return sum / float64(count)
}

func newDetectionGrid(refLat, cellMeters float64) detectionGrid {
	const metersPerDegree = 111320.0

	cosLat := math.Cos(refLat * math.Pi / 180)
	if math.Abs(cosLat) < 0.01 {
		cosLat = math.Copysign(0.01, cosLat)
	}

	return detectionGrid{
		latStep: cellMeters / metersPerDegree,
		lngStep: cellMeters / (metersPerDegree * math.Abs(cosLat)),
	}
}

func (g detectionGrid) cell(lat, lng float64) detectionCell {
	return detectionCell{
		lat: int64(math.Floor(lat / g.latStep)),
		lng: int64(math.Floor(lng / g.lngStep)),
	}
}

func detectionCellSupport(tracks []*detectionTrack, grid detectionGrid) map[detectionCell]int {
	support := map[detectionCell]int{}

	for _, track := range tracks {
		seen := map[detectionCell]struct{}{}

		for _, sample := range track.samples {
			cell := grid.cell(sample.lat, sample.lng)
			if _, ok := seen[cell]; ok {
				continue
			}

			seen[cell] = struct{}{}
			support[cell]++
		}
	}

	return support
}

func detectionCandidates(track *detectionTrack, grid, supportGrid detectionGrid, support map[detectionCell]int) []*detectionCandidate {
	var result []*detectionCandidate

	for start := 0; start < len(track.samples); {
		if support[supportGrid.cell(track.samples[start].lat, track.samples[start].lng)] < segmentDetectionMinWorkouts {
			start++
			continue
		}

		end := start

		for end < len(track.samples) {
			cell := supportGrid.cell(track.samples[end].lat, track.samples[end].lng)
			if support[cell] < segmentDetectionMinWorkouts {
				break
			}

			end++
		}

		loops := detectionLoops(track.samples, start, end, grid)
		loopCandidates := make([]*detectionCandidate, 0, len(loops))

		for _, loop := range loops {
			candidate := newDetectionCandidate(track, loop.start, loop.end, grid, supportGrid, support, true)
			if candidate == nil {
				continue
			}

			duplicate := false

			for _, existing := range loopCandidates {
				if detectionOverlap(candidate.cells, existing.cells) >= segmentDetectionOverlapFraction {
					duplicate = true

					break
				}
			}

			if !duplicate {
				loopCandidates = append(loopCandidates, candidate)
			}
		}

		// Keep the long shared run, except when it is just the same loop
		// repeated. The individual circular loops are added separately.
		repeatedLoop := len(loops) > len(loopCandidates)
		if !repeatedLoop {
			if candidate := newDetectionCandidate(track, start, end, grid, supportGrid, support, false); candidate != nil {
				result = append(result, candidate)
			}
		}

		result = append(result, loopCandidates...)

		start = end
	}

	return result
}

func newDetectionCandidate(track *detectionTrack, start, end int, grid, supportGrid detectionGrid, support map[detectionCell]int, circular bool) *detectionCandidate {
	isCircular := circular || detectionCircular(track.samples, start, end, grid)
	sharedEnd := end

	if isCircular {
		end = trimCircularEnd(track.samples, start, end)
		end = extendCircularEnd(track.samples, start, end)
	}

	first := track.samples[start].index
	last := track.samples[end-1]
	lastIndex := last.index + 1

	// A sampled end that sits between two points should not drag in the point
	// it is heading towards: the track is already at the handed-over position.
	if isCircular && end < len(track.samples) && track.samples[end].index == last.index {
		lastIndex = last.index
	}

	distance := track.samples[end-1].distance - track.samples[start].distance

	if distance < segmentDetectionMinMeters {
		return nil
	}

	sharedBy := math.MaxInt
	cells := map[detectionCell]struct{}{}

	for i := start; i < min(sharedEnd, end); i++ {
		supportCell := supportGrid.cell(track.samples[i].lat, track.samples[i].lng)
		sharedBy = min(sharedBy, support[supportCell])
	}

	for i := start; i < end; i++ {
		cells[grid.cell(track.samples[i].lat, track.samples[i].lng)] = struct{}{}
	}

	closureDistance := 0.0
	if isCircular {
		startVertex := vertexSample(track.samples, start)
		endVertex := vertexSample(track.samples, end-1)

		if track.samples[endVertex].index+1 > lastIndex {
			endVertex--

			for endVertex > startVertex && !isVertexSample(track.samples, endVertex) {
				endVertex--
			}
		}

		startPoint := MapPoint{Lat: track.samples[startVertex].lat, Lng: track.samples[startVertex].lng}
		endPoint := MapPoint{Lat: track.samples[endVertex].lat, Lng: track.samples[endVertex].lng}
		closureDistance = startPoint.DistanceTo(&endPoint)
	}

	return &detectionCandidate{
		RouteSegmentSuggestion: RouteSegmentSuggestion{
			WorkoutID:   track.workout.ID,
			WorkoutName: track.workout.Name,
			WorkoutType: track.workout.DisplayType(),
			Date:        track.workout.Date,
			Start:       first + 1,
			End:         lastIndex,
			Distance:    distance,
			SharedBy:    sharedBy,
			Circular:    isCircular,
		},
		cells:           cells,
		workoutDistance: track.samples[len(track.samples)-1].distance,
		closureDistance: closureDistance,
	}
}

// trimCircularEnd cuts the track after the actual GPX point closest to the
// start. Interpolated samples are ignored: they can lie closer to the start than
// the points around them, but cutting there would pull in the point they are
// heading towards. GPX loops rarely close exactly, so the closest point is a
// better end than the first sample within tolerance.
func trimCircularEnd(samples []detectionSample, start, end int) int {
	if end-start < 4 {
		return end
	}

	start = vertexSample(samples, start)
	startPoint := MapPoint{Lat: samples[start].lat, Lng: samples[start].lng}

	closest := -1
	closestDistance := math.Inf(1)

	for i := start + 1; i < end; i++ {
		// Trim to actual GPX points, not interpolated samples: the user sees
		// the points, and a nearby interpolation between two points is only
		// useful if the points themselves are not farther away.
		if !isVertexSample(samples, i) {
			continue
		}

		if samples[i].distance-samples[start].distance < segmentDetectionMinMeters {
			continue
		}

		point := MapPoint{Lat: samples[i].lat, Lng: samples[i].lng}
		if distance := startPoint.DistanceTo(&point); distance < closestDistance-segmentDetectionClosureToleranceMeters {
			closest = i
			closestDistance = distance
		}
	}

	// No point without an actual closure: leave the candidate as it is.
	if closest < 0 || closestDistance > 2*segmentDetectionCellMeters {
		return end
	}

	return closest + 1
}

// isVertexSample reports whether the sample is an actual GPX point rather than
// an interpolated point on the way to one.
func isVertexSample(samples []detectionSample, i int) bool {
	return i+1 >= len(samples) || samples[i+1].index != samples[i].index
}

// vertexSample returns the last sample with the same GPX point index as i.
func vertexSample(samples []detectionSample, i int) int {
	for i+1 < len(samples) && samples[i+1].index == samples[i].index {
		i++
	}

	return i
}

// extendCircularEnd adds points after the candidate while they get closer to
// the start. A shared run can end before the loop actually closes, and those
// closing points are still part of the same loop.
func extendCircularEnd(samples []detectionSample, start, end int) int {
	start = vertexSample(samples, start)
	last := vertexSample(samples, end-1)

	startPoint := MapPoint{Lat: samples[start].lat, Lng: samples[start].lng}
	lastPoint := MapPoint{Lat: samples[last].lat, Lng: samples[last].lng}
	lastDistance := startPoint.DistanceTo(&lastPoint)

	for i := last + 1; i < len(samples); i++ {
		if !isVertexSample(samples, i) {
			continue
		}

		point := MapPoint{Lat: samples[i].lat, Lng: samples[i].lng}
		distance := startPoint.DistanceTo(&point)
		if distance >= lastDistance-segmentDetectionClosureToleranceMeters {
			break
		}

		last = i
		lastDistance = distance
	}

	return last + 1
}

type detectionLoop struct {
	start int
	end   int
}

func detectionLoops(samples []detectionSample, start, end int, grid detectionGrid) []detectionLoop {
	seen := map[detectionCell]int{}
	var loops []detectionLoop

	for i := start; i < end; i++ {
		cell := grid.cell(samples[i].lat, samples[i].lng)

		if previous, ok := seen[cell]; ok {
			period := samples[i].distance - samples[previous].distance
			if period >= segmentDetectionMinLoopMeters && detectionSameDirection(samples, previous, i, end) {
				loops = append(loops, detectionLoop{start: previous, end: i + 1})
			}
		}

		seen[cell] = i
	}

	return loops
}

// detectionCircular reports whether a candidate starts and ends at the same
// place without simply retracing its own path. This distinguishes a loop from
// an out-and-back, which also starts and ends at the same place.
func detectionCircular(samples []detectionSample, start, end int, grid detectionGrid) bool {
	if end-start < 4 {
		return false
	}

	startPoint := MapPoint{Lat: samples[start].lat, Lng: samples[start].lng}
	endPoint := MapPoint{Lat: samples[end-1].lat, Lng: samples[end-1].lng}

	if startPoint.DistanceTo(&endPoint) > 2*segmentDetectionCellMeters {
		return false
	}

	mid := start + (end-start)/2
	firstCells := sampleCells(samples[start:mid], grid)
	secondCells := sampleCells(samples[mid:end], grid)

	return detectionOverlap(firstCells, secondCells) < segmentDetectionOverlapFraction
}

func sampleCells(samples []detectionSample, grid detectionGrid) map[detectionCell]struct{} {
	cells := map[detectionCell]struct{}{}

	for _, sample := range samples {
		cells[grid.cell(sample.lat, sample.lng)] = struct{}{}
	}

	return cells
}

// routeSegmentCellSets returns the grid cells covered by the existing route
// segments.
func routeSegmentCellSets(segments []*RouteSegment, grid detectionGrid) []map[detectionCell]struct{} {
	sets := make([]map[detectionCell]struct{}, 0, len(segments))

	for _, segment := range segments {
		if segment == nil {
			continue
		}

		samples := detectionSamples(segment.Points)
		if len(samples) < 2 {
			continue
		}

		sets = append(sets, sampleCells(samples, grid))
	}

	return sets
}

// detectionCoveredBy reports whether the candidate is mostly covered by any of
// the existing route segments.
func detectionCoveredBy(cells map[detectionCell]struct{}, existing []map[detectionCell]struct{}) bool {
	for _, covered := range existing {
		if detectionOverlap(cells, covered) >= segmentDetectionOverlapFraction {
			return true
		}
	}

	return false
}

// detectionLoopEnd returns the exclusive end of the first repeated loop in a
// shared run. A loop is a place the track visits twice in the same direction.
// This keeps a repeated loop from becoming one giant suggestion, even when the
// loop starts after a connector. An out-and-back does not match: its return
// leg runs through the same cells in the opposite direction.
// detectionSameDirection compares the heading at two visits to the same place.
// A loop runs in the same direction; an out-and-back returns in the opposite
// direction.
func detectionSameDirection(samples []detectionSample, previous, current, end int) bool {
	previousX, previousY := detectionDirection(samples, previous, end)
	currentX, currentY := detectionDirection(samples, current, end)

	return previousX*currentX+previousY*currentY > 0
}

func detectionDirection(samples []detectionSample, at, end int) (float64, float64) {
	const lookahead = 4

	next := min(at+lookahead, end-1)
	if next <= at {
		return 0, 0
	}

	cosLat := math.Cos(samples[at].lat * math.Pi / 180)

	return (samples[next].lng - samples[at].lng) * cosLat, samples[next].lat - samples[at].lat
}

func detectionOverlap(cells map[detectionCell]struct{}, covered map[detectionCell]struct{}) float64 {
	if len(cells) == 0 {
		return 0
	}

	var overlapping int

	for cell := range cells {
		if _, ok := covered[cell]; ok {
			overlapping++
		}
	}

	return float64(overlapping) / float64(len(cells))
}

// detectionSamples resamples a track at a fixed spacing. Gaps between sparse
// points are filled with interpolated samples so a straight line still covers
// the cells it crosses.
func detectionSamples(points []MapPoint) []detectionSample {
	samples := []detectionSample{}

	var (
		last                      *MapPoint
		lastIndex, lastValidIndex int
		totalDistance             float64
	)

	for i := range points {
		p := &points[i]
		if p.IsZero() || !validCoordinate(p.Lat, p.Lng) {
			continue
		}

		lastValidIndex = i

		if last == nil {
			samples = append(samples, detectionSample{lat: p.Lat, lng: p.Lng, index: i})
			last = p
			lastIndex = i

			continue
		}

		stepDistance := last.DistanceTo(p)
		if stepDistance < segmentDetectionSampleMeters {
			continue
		}

		steps := int(math.Ceil(stepDistance / segmentDetectionSampleMeters))
		for step := 1; step < steps; step++ {
			fraction := float64(step) / float64(steps)
			samples = append(samples, detectionSample{
				lat:      last.Lat + fraction*(p.Lat-last.Lat),
				lng:      last.Lng + fraction*(p.Lng-last.Lng),
				distance: totalDistance + fraction*stepDistance,
				index:    i,
			})
		}

		totalDistance += stepDistance
		samples = append(samples, detectionSample{
			lat: p.Lat, lng: p.Lng, distance: totalDistance, index: i,
		})
		last = p
		lastIndex = i
	}

	if last != nil && lastIndex != lastValidIndex {
		p := &points[lastValidIndex]
		if validCoordinate(p.Lat, p.Lng) && !p.IsZero() {
			totalDistance += last.DistanceTo(p)
			samples = append(samples, detectionSample{
				lat: p.Lat, lng: p.Lng, distance: totalDistance, index: lastValidIndex,
			})
		}
	}

	return samples
}

func validCoordinate(lat, lng float64) bool {
	return !math.IsNaN(lat) && !math.IsInf(lat, 0) &&
		!math.IsNaN(lng) && !math.IsInf(lng, 0)
}
