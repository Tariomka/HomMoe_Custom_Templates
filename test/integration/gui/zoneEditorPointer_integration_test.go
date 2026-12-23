//go:build integration_test && gui

package gui_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/internal/models"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers/integration_common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The two player spawns of the Geometric Hub layout, plus the zone the editor
// appends when one is placed by hand.
const (
	spawnAZoneName = "Spawn-A"
	spawnBZoneName = "Spawn-B"
	placedZoneName = "Neutral-C"
)

// The Geometric Hub layout stacks its three zones on one vertical line at
// x = 290, so a spot well to the left of that line is empty canvas whatever the
// row, and a target three pixels off the line is inside the zone-alignment snap
// threshold. Both facts are what the pointer tests below are built on.
var (
	emptyCanvasSpot  = data.NewVec2(120.0, 120.0)
	draggedZoneSpot  = data.NewVec2(200.0, 200.0)
	nearZoneLineSpot = data.NewVec2(296.0, 250.0)
	// canvasCornerSpot is closer to the canvas corner than a zone is allowed to sit.
	canvasCornerSpot = data.NewVec2(5.0, 6.0)
)

// manualZoneSave finds the committed manual record of a zone, which is what
// Apply writes and what a reload would restore the layout from.
func manualZoneSave(
	t *testing.T,
	runner *integration_common.AppRunner,
	name string) editor_state_model.ManualZoneEdit {
	t.Helper()
	for _, zone := range runner.CurrentState().ManualZones {
		if zone.Name == name {
			return zone
		}
	}
	t.Fatalf("the editor state committed no manual zone called %q", name)

	return editor_state_model.ManualZoneEdit{}
}

// A drag has to survive the round trip through the canvas' normalized manual
// position, so the assertion is on what Apply committed rather than on where
// the canvas drew the zone mid-drag.
//
//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenAZoneIsDraggedToANewPosition_TheAppliedLayoutRecordsIt(t *testing.T) {
	// Arrange
	runner, zoneEditor := openZoneEditor(t, geometricHubLayout, true)
	zoneEditor.DragZone(hubZoneName, draggedZoneSpot)
	require.Equal(t, draggedZoneSpot, zoneEditor.ZonePosition(hubZoneName),
		"the drag must have moved the zone for Apply to have something to commit")

	// Act
	zoneEditor.ClickApply()

	// Assert
	assert.Equal(t,
		new(data.NewVec2(0.3448275862068966, 0.3448275862068966)),
		manualZoneSave(t, runner, hubZoneName).ManualPosition)
}

// With snapping on, the drop point is pulled onto the other zones' centre line
// horizontally and onto the nearest grid intersection vertically. Neither
// correction is rounded to a whole pixel, which is what the fractional y pins.
//
//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenAZoneIsDraggedNearAGuide_ItSnapsToTheGuide(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, true)
	zoneEditor.ToggleSnap()
	require.True(t, zoneEditor.Dialog().SnapEnabled(), "the drag below only snaps while snapping is on")

	// Act
	zoneEditor.DragZone(hubZoneName, nearZoneLineSpot)

	// Assert
	assert.Equal(t, data.NewVec2(290.0, 251.88571428571436), zoneEditor.ZonePosition(hubZoneName))
}

//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenADragStartsOnAZoneInAddConnectionMode_AConnectionIsCreated(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, true)
	zoneEditor.ClickAddConnection()

	// Act
	zoneEditor.DragFromZoneTo(spawnAZoneName, spawnBZoneName)

	// Assert
	assert.Equal(t,
		[][2]string{{hubZoneName, spawnAZoneName}, {hubZoneName, spawnBZoneName}, {spawnAZoneName, spawnBZoneName}},
		edgePairs(zoneEditor.Dialog().EdgeGeometries()))
}

// The same gesture released over empty canvas has no target zone, so the
// rubber band is simply abandoned.
//
//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenADragEndsOnEmptyCanvas_NoConnectionIsCreated(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, true)
	zoneEditor.ClickAddConnection()

	// Act
	zoneEditor.DragZone(spawnAZoneName, emptyCanvasSpot)

	// Assert
	assert.Equal(t,
		[][2]string{{hubZoneName, spawnAZoneName}, {hubZoneName, spawnBZoneName}},
		edgePairs(zoneEditor.Dialog().EdgeGeometries()))
}

//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenACurveIsRightClicked_ThatConnectionIsDeleted(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, true)

	// Act
	zoneEditor.RightClickEdge(hubToSpawnAName)

	// Assert
	assert.Equal(t, []string{hubToSpawnBName}, zoneEditor.Dialog().EditedConnectionNames())
}

//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenAddZoneModeIsArmedAndEmptyCanvasIsClicked_AZoneIsPlaced(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, true)
	zoneEditor.ClickAddZone()

	// Act
	zoneEditor.ClickCanvasAt(emptyCanvasSpot)

	// Assert
	assert.Equal(t,
		[]string{hubZoneName, spawnAZoneName, spawnBZoneName, placedZoneName},
		editedZoneNames(zoneEditor))
}

// The placed zone lands where it was clicked rather than at some free slot the
// editor picked, so a second click places a second zone somewhere else.
//
//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenAZoneIsPlacedOnEmptyCanvas_ItSitsWhereItWasClicked(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, true)
	zoneEditor.ClickAddZone()

	// Act
	zoneEditor.ClickCanvasAt(emptyCanvasSpot)

	// Assert
	assert.Equal(t, emptyCanvasSpot, zoneEditor.ZonePosition(placedZoneName))
}

// A press that never leaves the dead zone is a selection, not a move, so the
// zone stays exactly where the generator put it.
//
//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenAZoneIsDraggedInsideTheDeadZone_ItDoesNotMove(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, true)
	start := zoneEditor.ZonePosition(hubZoneName)

	// Act
	zoneEditor.DragZone(hubZoneName, shiftedBy(start, 4.0))

	// Assert
	assert.Equal(t, start, zoneEditor.ZonePosition(hubZoneName))
}

// A zone may not be parked on the canvas border: both stored coordinates are held
// inside the 0.04 to 0.96 band, here at its lower bound.
//
//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenAZoneIsDraggedIntoTheTopLeftCorner_ItsStoredPositionStopsAtTheLowerBound(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, false)

	// Act
	zoneEditor.DragZone(hubZoneName, canvasCornerSpot)

	// Assert
	assert.Equal(t, new(data.NewVec2(0.04, 0.04)), editedManualPosition(zoneEditor, hubZoneName))
}

//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenAZoneIsPlacedInTheBottomRightCorner_ItsStoredPositionStopsAtTheUpperBound(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, false)
	zoneEditor.ClickAddZone()
	side := float64(zoneEditor.Dialog().CanvasSquareSide())

	// Act
	zoneEditor.ClickCanvasAt(data.NewVec2(side-canvasCornerSpot.X, side-canvasCornerSpot.Y))

	// Assert
	assert.Equal(t, new(data.NewVec2(0.96, 0.96)), editedManualPosition(zoneEditor, placedZoneName))
}

// The first hand edit freezes the generated layout: every zone that is not being
// moved keeps its canvas position, stored as that position divided by the canvas side.
//
//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenAZoneIsDragged_TheOtherZonesStoreTheirCanvasPositionDividedByTheSide(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, false)
	side := float64(zoneEditor.Dialog().CanvasSquareSide())
	spawnA, spawnB := zoneEditor.ZonePosition(spawnAZoneName), zoneEditor.ZonePosition(spawnBZoneName)
	expected := [][2]uint64{
		test_helpers.PositionBits(data.NewVec2(spawnA.X/side, spawnA.Y/side)),
		test_helpers.PositionBits(data.NewVec2(spawnB.X/side, spawnB.Y/side)),
	}

	// Act
	zoneEditor.DragZone(hubZoneName, draggedZoneSpot)

	// Assert
	assert.Equal(t, expected, [][2]uint64{
		test_helpers.PositionBits(*editedManualPosition(zoneEditor, spawnAZoneName)),
		test_helpers.PositionBits(*editedManualPosition(zoneEditor, spawnBZoneName)),
	})
}

// Each zone owns its stored position: two zones sharing one would move together.
//
//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenAZoneIsDragged_EveryZoneStoresItsOwnPosition(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, false)

	// Act
	zoneEditor.DragZone(hubZoneName, draggedZoneSpot)

	// Assert
	stored := map[*models.Position]bool{}
	for _, zone := range zoneEditor.Dialog().EditedZones() {
		if zone.ManualPosition != nil {
			stored[zone.ManualPosition] = true
		}
	}
	assert.Len(t, stored, len(zoneEditor.Dialog().EditedZones()))
}

// shiftedBy offsets a canvas position diagonally, for the drags that are about
// how far the pointer travelled rather than where it ended up.
func shiftedBy(position models.Position, distance float64) models.Position {
	return data.NewVec2(position.X+distance, position.Y+distance)
}

// editedManualPosition reports the normalized position the editor stores for a
// zone, or nil when the zone is missing or was never positioned by hand.
func editedManualPosition(zoneEditor *integration_common.ZoneEditorHandler, name string) *models.Position {
	for _, zone := range zoneEditor.Dialog().EditedZones() {
		if zone.Name == name {
			return zone.ManualPosition
		}
	}

	return nil
}

// The canvas drains every queued pointer event before it draws, so the tests
// below deliver several presses in one frame. Each gesture is aimed at the curve
// on screen when it was queued, and every press has to resolve to the
// connection it was aimed at, whatever an earlier press in the same frame did.
// The Geometric Hub layout lays its two portals out in list order, so deleting
// the first one is what shifted the second one's stale index.

// Both presses land: this is also the proof the harness delivers several
// presses to the canvas within one frame.
//
//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenTwoCurvesAreRightClickedInOneFrame_BothConnectionsAreDeleted(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, false)
	first := zoneEditor.EdgeRightClick(hubToSpawnAName)
	second := zoneEditor.EdgeRightClick(hubToSpawnBName)

	// Act
	zoneEditor.PressInOneFrame(first, second)

	// Assert
	assert.Empty(t, zoneEditor.Dialog().EditedConnectionNames())
}

//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenOneCurveIsRightClickedTwiceInOneFrame_OnlyThatConnectionIsDeleted(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, false)
	press := zoneEditor.EdgeRightClick(hubToSpawnAName)

	// Act
	zoneEditor.PressInOneFrame(press, press)

	// Assert
	assert.Equal(t, []string{hubToSpawnBName}, zoneEditor.Dialog().EditedConnectionNames())
}

//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenACurveIsClickedRightAfterAnotherIsDeletedInOneFrame_TheClickedOneIsSelected(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, false)
	deletion := zoneEditor.EdgeRightClick(hubToSpawnAName)
	selection := zoneEditor.EdgeClick(hubToSpawnBName)

	// Act
	zoneEditor.PressInOneFrame(deletion, selection)

	// Assert
	assert.Equal(t, hubToSpawnBName, zoneEditor.Dialog().SelectedConnection())
}

// The toolbar's buttons are handled before the canvas in the same frame, so the
// deletion they make lands before the queued canvas press is resolved.
//
//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenACurveIsClickedRightAfterDeleteSelectedInOneFrame_TheClickedOneIsSelected(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, false)
	zoneEditor.ClickConnection(hubToSpawnAName)
	deletion := zoneEditor.DeleteSelectedButtonClick()
	selection := zoneEditor.EdgeClick(hubToSpawnBName)

	// Act
	zoneEditor.PressInOneFrame(deletion, selection)

	// Assert
	assert.Equal(t, hubToSpawnBName, zoneEditor.Dialog().SelectedConnection())
}

// Undo swaps in fresh copies of every connection, so a press aimed at the only
// curve left on screen has to resolve to that connection's restored copy rather
// than to whichever copy now sits at the old index.
//
//nolint:paralleltest // Driving the window needs exclusive access to the single headless GPU window.
func TestWhenACurveIsClickedRightAfterUndoInOneFrame_TheClickedOneIsSelected(t *testing.T) {
	// Arrange
	_, zoneEditor := openZoneEditor(t, geometricHubLayout, false)
	zoneEditor.RightClickEdge(hubToSpawnAName)
	require.Equal(t, []string{hubToSpawnBName}, zoneEditor.Dialog().EditedConnectionNames(),
		"the first portal must be gone for the undo below to restore it")
	undo := zoneEditor.UndoButtonClick()
	selection := zoneEditor.EdgeClick(hubToSpawnBName)

	// Act
	zoneEditor.PressInOneFrame(undo, selection)

	// Assert
	assert.Equal(t, hubToSpawnBName, zoneEditor.Dialog().SelectedConnection())
}
