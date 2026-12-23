package zoneEditorGeometryService_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/internal/models"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/preview"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestWhenTheGeometryIsBuilt_TheNodePositionsAreReportedVerbatim(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(chordPositions())

	// Act
	geometry := service.BuildGeometry(nil, nil, config.MapTopology(gofakeit.Word()), fixtureCanvasSide)

	// Assert
	assert.Equal(t, chordPositions(), geometry.Positions)
}

func TestWhenTheGeometryIsBuilt_TheZoneRadiusIsReportedVerbatim(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(chordPositions())

	// Act
	geometry := service.BuildGeometry(nil, nil, config.MapTopology(gofakeit.Word()), fixtureCanvasSide)

	// Assert
	assert.InDelta(t, fixtureZoneRadius, geometry.ZoneRadius, 1e-9)
}

func TestWhenTheGeometryIsBuilt_TheCanvasSideAndTopologyReachThePreviewLayout(t *testing.T) {
	t.Parallel()
	// Arrange
	service, previewLayout := newGeometryFixture(chordPositions())
	topology := config.MapTopology(gofakeit.Word())

	// Act
	service.BuildGeometry(nil, nil, topology, fixtureCanvasSide)

	// Assert
	previewLayout.AssertCalled(t, "BuildPreviewLayout", mock.Anything, topology, float64(fixtureCanvasSide))
}

func TestWhenTheGeometryIsBuilt_TheZonesReachThePreviewLayout(t *testing.T) {
	t.Parallel()
	// Arrange
	service, previewLayout := newGeometryFixture(chordPositions())
	zones := []template_model.Zone{{Name: "A"}, {Name: "B"}}

	// Act
	service.BuildGeometry(zones, nil, config.MapTopology(gofakeit.Word()), fixtureCanvasSide)

	// Assert
	template, _ := previewLayout.Calls[0].Arguments.Get(0).(*template_model.Template)
	require.NotNil(t, template)
	require.NotEmpty(t, template.Variants)
	assert.Equal(t, zones, template.Variants[0].Zones)
}

func TestWhenASingleConnectionSpansAClearChord_ItsCurveStaysOnTheChord(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(chordPositions())
	connections := []template_model.Connection{newConnection("ab", "A", "B")}

	// Act
	geometry := service.BuildGeometry(nil, connections, "", fixtureCanvasSide)

	// Assert
	require.Len(t, geometry.Edges, 1)
	assert.Equal(t, data.NewVec2(350.0, 350.0), geometry.Edges[0].ControlPoint)
}

func TestWhenAnEdgeIsLaidOut_ItsLabelSitsOnTheCurveMidpoint(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(chordPositions())
	connections := []template_model.Connection{
		newConnection("ab", "A", "B"),
		newConnection("ba", "B", "A"),
	}

	// Act
	geometry := service.BuildGeometry(nil, connections, "", fixtureCanvasSide)

	// Assert
	require.Len(t, geometry.Edges, 2)
	assert.Equal(t, data.NewVec2(350.0, 360.5), geometry.Edges[0].MidPoint)
}

func TestWhenTwoConnectionsSharePair_TheirCurvesSpreadSymmetrically(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(chordPositions())
	connections := []template_model.Connection{
		newConnection("ab", "A", "B"),
		newConnection("ba", "B", "A"),
	}

	// Act
	geometry := service.BuildGeometry(nil, connections, "", fixtureCanvasSide)

	// Assert
	require.Len(t, geometry.Edges, 2)
	assert.Equal(t,
		[]data.Vec2[float64]{data.NewVec2(350.0, 371.0), data.NewVec2(350.0, 329.0)},
		[]data.Vec2[float64]{geometry.Edges[0].ControlPoint, geometry.Edges[1].ControlPoint})
}

// The editor must draw exactly the curves the Preview tab and the PNG export
// draw, so its control points are the shared layout's, obstacle bends included.
func TestWhenObstructedParallelConnectionsAreLaidOut_TheEdgesFollowTheSharedCurveLayout(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(obstaclePositions())
	connections := []template_model.Connection{
		newConnection("ab", "A", "B"),
		newConnection("ba", "B", "A"),
	}
	layout := preview.ConnectionCurveLayout{Positions: obstaclePositions(), ZoneRadius: fixtureZoneRadius}
	expected := make([]data.Vec2[float64], 0, len(connections))
	for _, curve := range layout.Build(connections) {
		expected = append(expected, curve.Control)
	}

	// Act
	geometry := service.BuildGeometry(nil, connections, "", fixtureCanvasSide)

	// Assert
	assert.Equal(t, expected, controlPoints(geometry.Edges))
}

func TestWhenConnectionsSharePairs_TheyAreGroupedInFirstSeenOrder(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(trianglePositions())
	connections := []template_model.Connection{
		newConnection("ab", "A", "B"),
		newConnection("ac", "A", "C"),
		newConnection("ba", "B", "A"),
	}

	// Act
	geometry := service.BuildGeometry(nil, connections, "", fixtureCanvasSide)

	// Assert
	assert.Equal(t, []int{0, 2, 1}, connectionIndices(geometry.Edges))
}

func TestWhenAZoneSitsNearTheChord_TheCurveBulgesClearOfIt(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(obstaclePositions())
	connections := []template_model.Connection{newConnection("ab", "A", "B")}

	// Act
	geometry := service.BuildGeometry(nil, connections, "", fixtureCanvasSide)

	// Assert
	require.Len(t, geometry.Edges, 1)
	assert.Equal(t, data.NewVec2(350.0, 274.0), geometry.Edges[0].ControlPoint)
}

func TestWhenAnEndpointHasNoPosition_TheConnectionIsSkipped(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(chordPositions())
	connections := []template_model.Connection{
		newConnection("ab", "A", "B"),
		newConnection("az", "A", "Z"),
	}

	// Act
	geometry := service.BuildGeometry(nil, connections, "", fixtureCanvasSide)

	// Assert
	assert.Equal(t, []int{0}, connectionIndices(geometry.Edges))
}

func TestWhenBothEndpointsShareAPosition_TheCurveCollapsesOntoThatPoint(t *testing.T) {
	t.Parallel()
	// Arrange
	stacked := map[string]models.Position{
		"A": data.NewVec2(140.0, 350.0),
		"B": data.NewVec2(140.0, 350.0),
	}
	service, _ := newGeometryFixture(stacked)
	connections := []template_model.Connection{newConnection("ab", "A", "B")}

	// Act
	geometry := service.BuildGeometry(nil, connections, "", fixtureCanvasSide)

	// Assert
	require.Len(t, geometry.Edges, 1)
	assert.Equal(t, data.NewVec2(140.0, 350.0), geometry.Edges[0].ControlPoint)
}

// The label point is the curve at its middle parameter: a quarter of each end plus
// half of the control point, added in that order.
func TestWhenAnObstructedEdgeIsLaidOut_ItsLabelIsTheExactBlendOfItsThreePoints(t *testing.T) {
	t.Parallel()
	// Arrange
	positions := map[string]models.Position{
		"A": data.NewVec2(131.3, 402.7),
		"B": data.NewVec2(566.9, 287.1),
		"D": data.NewVec2(352.4, 351.6),
	}
	service, _ := newGeometryFixture(positions)
	connections := []template_model.Connection{newConnection("ab", "A", "B")}

	// Act
	geometry := service.BuildGeometry(nil, connections, "", fixtureCanvasSide)

	// Assert
	require.Len(t, geometry.Edges, 1)
	edge := geometry.Edges[0]
	expected := data.NewVec2(
		edge.StartPoint.X*0.25+edge.ControlPoint.X*0.5+edge.EndPoint.X*0.25,
		edge.StartPoint.Y*0.25+edge.ControlPoint.Y*0.5+edge.EndPoint.Y*0.25)
	assert.Equal(t, test_helpers.PositionBits(expected), test_helpers.PositionBits(edge.MidPoint))
}

func TestWhenALoneEdgeIsStraight_ItsLabelSitsOnTheChordMidpoint(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(chordPositions())
	connections := []template_model.Connection{newConnection("ab", "A", "B")}

	// Act
	geometry := service.BuildGeometry(nil, connections, "", fixtureCanvasSide)

	// Assert
	require.Len(t, geometry.Edges, 1)
	assert.Equal(t,
		test_helpers.PositionBits(data.NewVec2(350.0, 350.0)), test_helpers.PositionBits(geometry.Edges[0].MidPoint))
}
