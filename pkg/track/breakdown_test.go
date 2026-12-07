package track

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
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
