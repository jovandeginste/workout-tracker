package track

import (
	"encoding/xml"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tkrajina/gpxgo/gpx"
)

func extensionNode(name, data string) gpx.ExtensionNode {
	return gpx.ExtensionNode{
		XMLName: xml.Name{Local: name},
		Data:    data,
	}
}

func TestExtraMetricsParseGPXExtensionsDropsMeaninglessZeroValues(t *testing.T) {
	extension := gpx.Extension{Nodes: []gpx.ExtensionNode{
		extensionNode("hr", "0"),
		extensionNode("heartrate", "0"),
		extensionNode("hr", "-1"),
		extensionNode("cad", "0"),
		extensionNode("temp", "0"),
		extensionNode("speed", "0"),
		extensionNode("TrackPointExtension", ""),
		extensionNode("hacc", "0"),
		extensionNode("accuracy", "0"),
		extensionNode("accuracy_horizontal", "-1"),
		extensionNode("hr", "142"),
	}}

	em := ExtraMetrics{}
	em.ParseGPXExtensions(extension)

	assert.Equal(t, 142.0, em.Get("heart-rate"))
	assert.Equal(t, 0.0, em.Get("cadence"))
	assert.Equal(t, 0.0, em.Get("temperature"))
	assert.Equal(t, 0.0, em.Get("speed"))
	assert.NotContains(t, em, "trackpointextension")
	assert.NotContains(t, em, "horizontal-accuracy")
	assert.NotContains(t, em, "accuracy")
	assert.NotContains(t, em, "accuracy_horizontal")
}

func TestExtraMetricNamesIgnoresAllZeroMetrics(t *testing.T) {
	points := []Point{
		{ExtraMetrics: ExtraMetrics{
			"heart-rate":          0,
			"cadence":             0,
			"elevation":           0,
			"trackpointextension": 0,
		}},
		{ExtraMetrics: ExtraMetrics{"speed": 4.2}},
	}

	metrics := ExtraMetricNames(points)

	assert.Equal(t, []string{"speed"}, metrics)
	assert.NotContains(t, points[0].ExtraMetrics, "heart-rate")
}
