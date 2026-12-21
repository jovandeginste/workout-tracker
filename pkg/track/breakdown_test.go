package track

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBreakdownItemCalculateSpeed(t *testing.T) {
	si := &BreakdownItem{
		Distance: 1000,
		Duration: 60 * time.Second,
	}

	assert.Zero(t, si.Speed)
	si.CalculateSpeed()

	assert.InDelta(t, 16.67, si.Speed, 0.01)
}

func TestBreakdownItemCanHave(t *testing.T) {
	si := &BreakdownItem{
		TotalDistance: 1800,
		Counter:       2,
	}

	assert.True(t, si.canHaveDistance(100, 2000))
	assert.True(t, si.canHaveDistance(199, 2000))
	assert.False(t, si.canHaveDistance(200, 2000))
	assert.False(t, si.canHaveDistance(203, 2000))
}

func TestBreakdownUsesReportedSpeedForMovingTime(t *testing.T) {
	points := []Point{
		{Distance: 400, Duration: 10 * time.Second, ExtraMetrics: ExtraMetrics{"speed": 4}},
		{Distance: 0, Duration: 10 * time.Second, ExtraMetrics: ExtraMetrics{"speed": 4}},
		{Distance: 300, Duration: 10 * time.Second, ExtraMetrics: ExtraMetrics{"speed": 4}},
		{Distance: 300, Duration: 10 * time.Second, ExtraMetrics: ExtraMetrics{"speed": 4}},
	}

	items := breakdownWithUnit(points, 1000, "distance")
	require.Len(t, items, 2)

	assert.InDelta(t, 700, items[0].Distance, 0.001)
	assert.Equal(t, 30*time.Second, items[0].Duration)
	assert.InDelta(t, 700.0/30.0, items[0].Speed, 0.001)

	assert.InDelta(t, 300, items[1].Distance, 0.001)
	assert.Equal(t, 10*time.Second, items[1].Duration)
}
