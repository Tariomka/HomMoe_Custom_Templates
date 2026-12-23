package zoneEditorGeometryService_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestWhenTheZoneRadiusIsUnknown_TheDraggedPositionIsUntouched(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(nil)

	// Act
	result := service.SnapPosition(data.NewVec2(200.0, 355.0), singleGuideZone(), 0, "B")

	// Assert
	assert.Equal(t, data.NewVec2(200.0, 355.0), result.Position)
}

func TestWhenTheZoneRadiusIsUnknown_NoGuideIsReported(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(nil)

	// Act
	result := service.SnapPosition(data.NewVec2(200.0, 355.0), singleGuideZone(), 0, "B")

	// Assert
	assert.Equal(t, []bool{false, false}, []bool{result.HasGuideX, result.HasGuideY})
}

func TestWhenADraggedZoneIsNearAnotherZonesGuide_ItHoldsOntoIt(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(nil)

	// Act
	result := service.SnapPosition(data.NewVec2(200.0, 355.0), singleGuideZone(), fixtureZoneRadius, "B")

	// Assert
	assert.InDelta(t, 350.0, result.Position.Y, 1e-9)
}

// The grid step is 2*38/7 px, so the leading edge at x=162 holds onto the 15th
// grid line and carries the centre 6/7 px to the right - a fraction the editor
// now keeps instead of rounding away.
func TestWhenOnlyTheGridIsInReach_TheDraggedPositionKeepsTheFractionalCorrection(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(nil)

	// Act
	result := service.SnapPosition(data.NewVec2(200.0, 355.0), singleGuideZone(), fixtureZoneRadius, "B")

	// Assert
	assert.InDelta(t, 200.0+6.0/7.0, result.Position.X, 1e-9)
}

func TestWhenAZoneGuideIsHeld_ItsCoordinateIsReported(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(nil)

	// Act
	result := service.SnapPosition(data.NewVec2(200.0, 355.0), singleGuideZone(), fixtureZoneRadius, "B")

	// Assert
	assert.InDelta(t, 312.0, result.Guide.Y, 1e-9)
}

func TestWhenOnlyTheGridIsInReach_NoZoneGuideIsReported(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(nil)

	// Act
	result := service.SnapPosition(data.NewVec2(200.0, 355.0), singleGuideZone(), fixtureZoneRadius, "B")

	// Assert
	assert.False(t, result.HasGuideX)
}

func TestWhenTheDraggedZoneIsTheOnlyZone_ItDoesNotHoldOntoItself(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(nil)

	// Act
	result := service.SnapPosition(data.NewVec2(350.0, 355.0), singleGuideZone(), fixtureZoneRadius, "A")

	// Assert
	assert.False(t, result.HasGuideY)
}

// The vertical guides run through the same 312 / 350 / 388 offsets as the
// horizontal ones, and here the dragged zone's leading edge holds onto the
// leftmost of them.
func TestWhenADraggedZoneIsNearAnotherZonesVerticalGuide_ItsCoordinateIsReported(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(nil)

	// Act
	result := service.SnapPosition(data.NewVec2(351.0, 200.0), singleGuideZone(), fixtureZoneRadius, "B")

	// Assert
	assert.InDelta(t, 312.0, result.Guide.X, 1e-9)
}

func TestWhenADraggedZoneIsNearAnotherZonesVerticalGuide_ItHoldsOntoIt(t *testing.T) {
	t.Parallel()
	// Arrange
	service, _ := newGeometryFixture(nil)

	// Act
	result := service.SnapPosition(data.NewVec2(351.0, 200.0), singleGuideZone(), fixtureZoneRadius, "B")

	// Assert
	assert.InDelta(t, 350.0, result.Position.X, 1e-9)
}

// A zone has three snap points per axis (leading edge, centre, trailing edge),
// and so has the zone it is dragged past, which gives five ways to line the two
// up. Where several guides are equally near, the lowest one is reported.
func TestWhenASnapPointIsNearAnotherZonesGuide_TheZoneHoldsOntoIt(t *testing.T) {
	t.Parallel()
	axes := []struct {
		name     string
		vertical bool
	}{
		{name: "Horizontally"},
		{name: "Vertically", vertical: true},
	}
	alignments := []struct {
		scenario string
		behavior string
		dragged  float64
		snapped  float64
		guide    float64
	}{
		{scenario: "WhenTheLeadingEdgeNearsTheOtherTrailingEdge", behavior: "HoldsOntoThatEdge",
			dragged: 429, snapped: 426, guide: 388},
		{scenario: "WhenTheLeadingEdgeNearsTheOtherCentre", behavior: "ReportsTheCentreLine",
			dragged: 391, snapped: 388, guide: 350},
		{scenario: "WhenTheCentresAreNear", behavior: "ReportsTheLeadingEdgeLine",
			dragged: 353, snapped: 350, guide: 312},
		{scenario: "WhenTheCentreNearsTheOtherLeadingEdge", behavior: "ReportsTheLeadingEdgeLine",
			dragged: 315, snapped: 312, guide: 312},
		{scenario: "WhenTheTrailingEdgeNearsTheOtherLeadingEdge", behavior: "HoldsOntoThatEdge",
			dragged: 277, snapped: 274, guide: 312},
	}

	for _, axis := range axes {
		for _, alignment := range alignments {
			t.Run(alignment.scenario+axis.name+"_"+alignment.behavior, func(t *testing.T) {
				t.Parallel()
				// Arrange
				service, _ := newGeometryFixture(nil)
				positions := map[string]models.Position{"A": alongAxis(axis.vertical, 350, 600)}

				// Act
				result := service.SnapPosition(
					alongAxis(axis.vertical, alignment.dragged, 0), positions, fixtureZoneRadius, "B")

				// Assert
				assert.Equal(t, heldAlongAxis(axis.vertical, alignment.snapped, alignment.guide), result)
			})
		}
	}
}

// These fixtures use radii whose grid step is a whole number of pixels (35 gives
// 10, 70 gives 20) and park the dragged zone at 0 on the axis that is not under
// test, which lies on a grid line and far from every guide. Every expectation
// is therefore a literal.
func TestWhenAZoneIsDragged_EachAxisFollowsTheHoldRules(t *testing.T) {
	t.Parallel()
	snapCases := []struct {
		name      string
		radius    float64
		positions map[string]models.Position
		dragged   models.Position
		expected  models.ZoneEditorSnapResult
	}{
		{
			name:      "WhenAGuideIsExactlyAtTheHoldDistance_TheZoneHoldsOntoIt",
			radius:    wholeStepRadius,
			positions: map[string]models.Position{"A": data.NewVec2(350.0, 600.0)},
			dragged:   data.NewVec2(359.0, 0.0),
			expected: models.ZoneEditorSnapResult{
				Position: data.NewVec2(350.0, 0.0), Guide: data.NewVec2(315.0, 0.0), HasGuideX: true},
		},
		{
			name:      "WhenAGuideIsJustBeyondTheHoldDistance_TheGridTakesTheAxis",
			radius:    wholeStepRadius,
			positions: map[string]models.Position{"A": data.NewVec2(350.0, 600.0)},
			dragged:   data.NewVec2(359.5, 0.0),
			expected:  models.ZoneEditorSnapResult{Position: data.NewVec2(360.0, 0.0)},
		},
		{
			name:     "WhenAGridLineIsExactlyAtTheHoldDistance_TheZoneSnapsToIt",
			radius:   wideStepRadius,
			dragged:  data.NewVec2(204.0, 0.0),
			expected: models.ZoneEditorSnapResult{Position: data.NewVec2(200.0, 0.0)},
		},
		{
			name:     "WhenNoGridLineIsWithinTheHoldDistance_TheAxisIsUntouched",
			radius:   wideStepRadius,
			dragged:  data.NewVec2(204.5, 0.0),
			expected: models.ZoneEditorSnapResult{Position: data.NewVec2(204.5, 0.0)},
		},
		{
			name:      "WhenAnotherZoneIsOutOfReach_ItsGuidesAreNotReported",
			radius:    wideStepRadius,
			positions: map[string]models.Position{"A": data.NewVec2(500.0, 500.0)},
			dragged:   data.NewVec2(204.5, 204.0),
			expected:  models.ZoneEditorSnapResult{Position: data.NewVec2(204.5, 200.0)},
		},
		{
			name:     "WhenTheEdgesAndTheCentreAreEquallyFarFromGridLines_TheEdgesWin",
			radius:   wholeStepRadius,
			dragged:  data.NewVec2(202.5, 0.0),
			expected: models.ZoneEditorSnapResult{Position: data.NewVec2(205.0, 0.0)},
		},
		{
			name:      "WhenAGuideIsInReachAndAGridLineIsNearer_TheGuideWins",
			radius:    wholeStepRadius,
			positions: map[string]models.Position{"A": data.NewVec2(350.0, 600.0)},
			dragged:   data.NewVec2(356.0, 0.0),
			expected: models.ZoneEditorSnapResult{
				Position: data.NewVec2(350.0, 0.0), Guide: data.NewVec2(315.0, 0.0), HasGuideX: true},
		},
		{
			name:      "WhenBothAxesAreNearGuides_EachAxisHoldsItsOwn",
			radius:    fixtureZoneRadius,
			positions: map[string]models.Position{"A": data.NewVec2(350.0, 100.0)},
			dragged:   data.NewVec2(353.0, 103.0),
			expected: models.ZoneEditorSnapResult{
				Position:  data.NewVec2(350.0, 100.0),
				Guide:     data.NewVec2(312.0, 62.0),
				HasGuideX: true,
				HasGuideY: true},
		},
		{
			name:   "WhenTheDraggedZoneIsListedAmongThePositions_ItDoesNotAttractItself",
			radius: wholeStepRadius,
			positions: map[string]models.Position{
				"A": data.NewVec2(350.0, 600.0),
				"B": data.NewVec2(500.0, 500.0),
			},
			dragged:  data.NewVec2(503.0, 0.0),
			expected: models.ZoneEditorSnapResult{Position: data.NewVec2(505.0, 0.0)},
		},
		{
			name:     "WhenThereAreNoOtherZones_OnlyTheGridHolds",
			radius:   wholeStepRadius,
			dragged:  data.NewVec2(503.0, 0.0),
			expected: models.ZoneEditorSnapResult{Position: data.NewVec2(505.0, 0.0)},
		},
		{
			name:      "WhenOneGuideIsEquallyNearTwoSnapPoints_TheLeadingEdgeTakesIt",
			radius:    smallZoneRadius,
			positions: map[string]models.Position{"A": data.NewVec2(308.0, 500.0)},
			dragged:   data.NewVec2(300.0, 0.0),
			expected: models.ZoneEditorSnapResult{
				Position: data.NewVec2(308.0, 0.0), Guide: data.NewVec2(292.0, 0.0), HasGuideX: true},
		},
		{
			name:      "WhenOneGuideIsEquallyNearTheCentreAndTheTrailingEdge_TheCentreTakesIt",
			radius:    smallZoneRadius,
			positions: map[string]models.Position{"A": data.NewVec2(324.0, 500.0)},
			dragged:   data.NewVec2(300.0, 0.0),
			expected: models.ZoneEditorSnapResult{
				Position: data.NewVec2(308.0, 0.0), Guide: data.NewVec2(308.0, 0.0), HasGuideX: true},
		},
	}

	for _, snapCase := range snapCases {
		t.Run(snapCase.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			service, _ := newGeometryFixture(nil)

			// Act
			result := service.SnapPosition(snapCase.dragged, snapCase.positions, snapCase.radius, "B")

			// Assert
			assert.Equal(t, snapCase.expected, result)
		})
	}
}

// Go hands the zones of a map out in a different order from call to call, and
// the snap must not care. Each case is run 500 times over two maps filled in
// opposite orders and has to give one result throughout.
//
// In the tie cases two zones 8 px apart offer guides 4 px on either side of
// every snap point of the dragged zone, and the zone with the lower guide sits
// higher on the other axis, so a tie settled by the wrong coordinate picks the
// wrong one. In the last case the lower guide is the farther one and must lose.
func TestWhenTheZonesAreVisitedInEitherOrder_TheSameGuideIsHeldOnEveryCall(t *testing.T) {
	t.Parallel()
	orderCases := []struct {
		name       string
		firstZone  models.Position
		secondZone models.Position
		dragged    models.Position
		expected   models.ZoneEditorSnapResult
	}{
		{
			name:       "WhenTwoGuidesTieHorizontally_TheLowerOneIsHeldOnEveryCall",
			firstZone:  alongAxis(false, 300, 500),
			secondZone: alongAxis(false, 308, 100),
			dragged:    alongAxis(false, 304, 0),
			expected:   heldAlongAxis(false, 300, 265),
		},
		{
			name:       "WhenTwoGuidesTieVertically_TheLowerOneIsHeldOnEveryCall",
			firstZone:  alongAxis(true, 300, 500),
			secondZone: alongAxis(true, 308, 100),
			dragged:    alongAxis(true, 304, 0),
			expected:   heldAlongAxis(true, 300, 265),
		},
		{
			name:       "WhenAHigherGuideIsNearerThanALowerOne_TheNearerOneIsHeldOnEveryCall",
			firstZone:  alongAxis(false, 300, 600),
			secondZone: alongAxis(false, 305, 600),
			dragged:    alongAxis(false, 304, 0),
			expected:   heldAlongAxis(false, 305, 270),
		},
	}

	for _, orderCase := range orderCases {
		t.Run(orderCase.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			service, _ := newGeometryFixture(nil)
			firstFilled := map[string]models.Position{}
			firstFilled["A"] = orderCase.firstZone
			firstFilled["C"] = orderCase.secondZone
			secondFilled := map[string]models.Position{}
			secondFilled["C"] = orderCase.secondZone
			secondFilled["A"] = orderCase.firstZone
			distinct := map[models.ZoneEditorSnapResult]struct{}{}

			// Act
			for range 250 {
				distinct[service.SnapPosition(orderCase.dragged, firstFilled, wholeStepRadius, "B")] = struct{}{}
				distinct[service.SnapPosition(orderCase.dragged, secondFilled, wholeStepRadius, "B")] = struct{}{}
			}

			// Assert
			assert.Equal(t, map[models.ZoneEditorSnapResult]struct{}{orderCase.expected: {}}, distinct)
		})
	}
}

// singleGuideZone parks one zone whose horizontal guides (312 / 350 / 388) are
// the only alignment lines a dragged zone can hold onto.
func singleGuideZone() map[string]models.Position {
	return map[string]models.Position{"A": data.NewVec2(350.0, 350.0)}
}

// alongAxis places a point by its coordinate on the axis under test and its
// coordinate on the other one.
func alongAxis(vertical bool, along, across float64) models.Position {
	if vertical {
		return data.NewVec2(across, along)
	}

	return data.NewVec2(along, across)
}

// heldAlongAxis is the snap of a zone that holds a guide on the axis under test
// and rests at 0, on a grid line, on the other one.
func heldAlongAxis(vertical bool, snapped, guide float64) models.ZoneEditorSnapResult {
	if vertical {
		return models.ZoneEditorSnapResult{
			Position: data.NewVec2(0.0, snapped), Guide: data.NewVec2(0.0, guide), HasGuideY: true}
	}

	return models.ZoneEditorSnapResult{
		Position: data.NewVec2(snapped, 0.0), Guide: data.NewVec2(guide, 0.0), HasGuideX: true}
}
