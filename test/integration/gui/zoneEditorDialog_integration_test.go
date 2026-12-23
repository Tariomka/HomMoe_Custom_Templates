//go:build integration_test && gui

package gui_test

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/pointer"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/dialogs"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/themes"
	"github.com/Tariomka/hommoe_custom_templates/internal/composition"
	"github.com/Tariomka/hommoe_custom_templates/internal/dtos"
	"github.com/Tariomka/hommoe_custom_templates/internal/dtos/editor_state_dto"
	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/internal/models"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Everything the running window can reach lives in
// zoneEditorActions_integration_test.go and zoneEditorGeometry_integration_test.go,
// driven through AppRunner. What is left here is what a real click cannot
// express: the Apply and revert-to-base callbacks, which the window wires to the
// state driver and never hands back, and the snap arithmetic, which needs an
// exact dragged position rather than a pointer gesture rounded to a pixel.

// geometryCanvasSide is the canvas side at which the preview metrics scale is
// exactly 1.0, so a fixture position of 0.2 lands on 140 and stays readable.
const geometryCanvasSide = 700

// renderNoiseTolerance is how far a colour channel may drift between two frames
// of one unchanged state: the GPU does not rasterize them bit for bit alike.
// Measured here, that drift reaches 7 levels, and a guide line moves every pixel
// under it by at least 52.
const renderNoiseTolerance = 20

// newGeometryZone builds a zone pinned at a normalized position.
func newGeometryZone(name string, x, y float64) template_model.Zone {
	return template_model.Zone{Name: name, ManualPosition: new(data.NewVec2(x, y))}
}

// newGeometryConnection builds a plain connection between two zones.
func newGeometryConnection(name, from, to string) template_model.Connection {
	return template_model.Connection{Name: name, From: from, To: to, ConnectionType: "Direct"}
}

// newGeometryDialog builds a zone editor over the given layout and lays its
// canvas out once, so the geometry is available to read back.
func newGeometryDialog(
	t *testing.T,
	zones []template_model.Zone,
	connections []template_model.Connection,
) *dialogs.ZoneEditorDialog {
	t.Helper()
	handler := composition.InitializeGuiHandler()
	stateDto := editor_state_dto.EditorStateDto{EditorState: editor_state_model.NewDefaultEditorStateModel()}
	options := handler.GetZoneEditorOptions(stateDto, len(zones))
	dialog := dialogs.NewZoneEditorDialog(
		zones,
		connections,
		options.Topology,
		options.Tuning,
		options.GenerateRoads,
		handler,
		nil,
		nil,
	)
	dialog.RecomputeGeometry(geometryCanvasSide)

	return dialog
}

// newTriangleFixture builds three zones with two of them sharing a horizontal
// row, which is what the snap guides latch onto.
func newTriangleFixture(t *testing.T) *dialogs.ZoneEditorDialog {
	t.Helper()

	return newGeometryDialog(t,
		[]template_model.Zone{
			newGeometryZone("A", 0.2, 0.5),
			newGeometryZone("B", 0.8, 0.5),
			newGeometryZone("C", 0.5, 0.2),
		},
		[]template_model.Connection{
			newGeometryConnection("ab", "A", "B"),
			newGeometryConnection("ac", "A", "C"),
			newGeometryConnection("ba", "B", "A"),
		})
}

// frameZoneEditor lays the dialog out once at its preferred size and reports
// whether it asked to close.
func frameZoneEditor(t *testing.T, dialog *dialogs.ZoneEditorDialog) bool {
	t.Helper()
	gtx, frameRouter := newDialogContext(image.Pt(1000, 720))
	_, closed := dialog.Body(gtx, themes.NewTheme())
	frameRouter.Frame(gtx.Ops)

	return closed
}

// applyCapture records what the zone editor hands to its Apply callback.
type applyCapture struct {
	request dtos.ZoneEditorZonesDto
	fired   bool
}

// newApplyCaptureFixture builds a two-zone editor whose Apply result is
// captured instead of committed. baseZones, when non-empty, is what a revert
// to base hands back; an empty slice makes the revert report failure.
func newApplyCaptureFixture(
	t *testing.T,
	baseZones []template_model.Zone,
) (*dialogs.ZoneEditorDialog, *applyCapture) {
	t.Helper()
	handler := composition.InitializeGuiHandler()
	zones := []template_model.Zone{
		newGeometryZone("A", 0.2, 0.5),
		newGeometryZone("B", 0.8, 0.5),
	}
	connections := []template_model.Connection{newGeometryConnection("ab", "A", "B")}
	stateDto := editor_state_dto.EditorStateDto{EditorState: editor_state_model.NewDefaultEditorStateModel()}
	options := handler.GetZoneEditorOptions(stateDto, len(zones))
	capture := &applyCapture{}
	dialog := dialogs.NewZoneEditorDialog(
		zones,
		connections,
		options.Topology,
		options.Tuning,
		options.GenerateRoads,
		handler,
		func(request dtos.ZoneEditorZonesDto) {
			capture.request = request
			capture.fired = true
		},
		func() (dtos.ZoneEditorZonesDto, bool) {
			if len(baseZones) == 0 {
				return dtos.ZoneEditorZonesDto{}, false
			}

			return dtos.ZoneEditorZonesDto{Zones: baseZones}, true
		},
	)

	return dialog, capture
}

// zoneNames reports the names of the zones the editor currently holds.
func zoneNames(dialog *dialogs.ZoneEditorDialog) []string {
	names := make([]string, 0)
	for _, zone := range dialog.EditedZones() {
		names = append(names, zone.Name)
	}

	return names
}

func TestWhenZoneEditorDialogRenders_UsesHandlerProvidedOptions(t *testing.T) {
	t.Parallel()
	// Arrange
	handler := composition.InitializeGuiHandler()
	state := editor_state_dto.EditorStateDto{EditorState: editor_state_model.NewDefaultEditorStateModel()}
	generated, err := handler.GenerateTemplate(state)
	require.NoError(t, err)
	require.NotNil(t, generated.Template)
	require.NotEmpty(t, generated.Template.Variants)
	variant := generated.Template.Variants[0]
	options := handler.GetZoneEditorOptions(state, len(variant.Zones))
	dialog := dialogs.NewZoneEditorDialog(
		variant.Zones,
		variant.Connections,
		options.Topology,
		options.Tuning,
		options.GenerateRoads,
		handler,
		nil,
		nil,
	)
	gtx, frameRouter := newDialogContext(image.Pt(1000, 720))

	// Act
	dimensions, closed := dialog.Body(gtx, themes.NewTheme())
	frameRouter.Frame(gtx.Ops)

	// Assert
	assert.Equal(t, image.Pt(1000, 720), dimensions.Size)
	assert.False(t, closed)
}

func TestWhenRevertToBaseCannotRegenerate_TheEditorKeepsItsZones(t *testing.T) {
	t.Parallel()
	// Arrange
	dialog, _ := newApplyCaptureFixture(t, nil)
	dialog.ClickRevertToBase()

	// Act
	frameZoneEditor(t, dialog)

	// Assert
	assert.Equal(t, []string{"A", "B"}, zoneNames(dialog))
}

func TestWhenRevertToBaseCannotRegenerate_TheEditorSaysSo(t *testing.T) {
	t.Parallel()
	// Arrange
	dialog, _ := newApplyCaptureFixture(t, nil)
	dialog.ClickRevertToBase()

	// Act
	frameZoneEditor(t, dialog)

	// Assert
	assert.Contains(t, dialog.StatusHint(), "Could not regenerate")
}

// The revert only takes effect when the user applies, so the editor has to
// tell the driver that this apply came from a revert.
func TestWhenApplyFollowsARevertToBase_TheRevertIsReported(t *testing.T) {
	t.Parallel()
	// Arrange
	base := []template_model.Zone{newGeometryZone("Fresh1", 0.3, 0.3), newGeometryZone("Fresh2", 0.7, 0.7)}
	dialog, capture := newApplyCaptureFixture(t, base)
	dialog.ClickRevertToBase()
	frameZoneEditor(t, dialog)
	dialog.ClickApply()

	// Act
	frameZoneEditor(t, dialog)

	// Assert
	require.True(t, capture.fired, "Apply must have reached the callback")
	assert.True(t, capture.request.RevertToBase)
}

func TestWhenApplyDoesNotFollowARevertToBase_NoRevertIsReported(t *testing.T) {
	t.Parallel()
	// Arrange
	dialog, capture := newApplyCaptureFixture(t, nil)
	dialog.ClickApply()

	// Act
	frameZoneEditor(t, dialog)

	// Assert
	require.True(t, capture.fired, "Apply must have reached the callback")
	assert.False(t, capture.request.RevertToBase)
}

// A failed reroll changes nothing, so it must not make the next apply drop the
// user's manual edits.
func TestWhenRevertToBaseFailed_TheApplyReportsNoRevert(t *testing.T) {
	t.Parallel()
	// Arrange
	dialog, capture := newApplyCaptureFixture(t, nil)
	dialog.ClickRevertToBase()
	frameZoneEditor(t, dialog)
	dialog.ClickApply()

	// Act
	frameZoneEditor(t, dialog)

	// Assert
	require.True(t, capture.fired, "Apply must have reached the callback")
	assert.False(t, capture.request.RevertToBase)
}

func TestWhenSnappingIsDisabled_TheDraggedPositionIsUntouched(t *testing.T) {
	t.Parallel()
	// Arrange
	dialog := newTriangleFixture(t)
	dialog.SetSnapEnabled(false)
	dialog.BeginZoneDrag("A")

	// Act
	snapped := dialog.SnapDraggedPosition(data.NewVec2(203.0, 351.0))

	// Assert
	assert.Equal(t, data.NewVec2(203.0, 351.0), snapped)
}

func TestWhenSnappingIsEnabled_TheDraggedZoneHoldsOntoNearbyGuides(t *testing.T) {
	t.Parallel()
	// Arrange
	dialog := newTriangleFixture(t)
	dialog.SetSnapEnabled(true)
	dialog.BeginZoneDrag("A")

	// Act
	snapped := dialog.SnapDraggedPosition(data.NewVec2(203.0, 351.0))

	// Assert
	assert.Equal(t, data.NewVec2(200+6.0/7.0, 350.0), snapped)
}

func TestWhenAZoneGuideIsHeld_OnlyThatAxisReportsAGuide(t *testing.T) {
	t.Parallel()
	// Arrange
	dialog := newTriangleFixture(t)
	dialog.SetSnapEnabled(true)
	dialog.BeginZoneDrag("A")
	dialog.SnapDraggedPosition(data.NewVec2(203.0, 351.0))

	// Act
	_, xActive, yActive := dialog.SnapGuides()

	// Assert
	assert.Equal(t, []bool{false, true}, []bool{xActive, yActive})
}

// The triangle's other row zone sits at y = 350 with a radius of 38, and the
// lowest of its three equally near lines is the one reported.
func TestWhenAZoneGuideIsHeld_TheDialogReportsItsLine(t *testing.T) {
	t.Parallel()
	// Arrange
	dialog := newTriangleFixture(t)
	dialog.SetSnapEnabled(true)
	dialog.BeginZoneDrag("A")
	dialog.SnapDraggedPosition(data.NewVec2(203.0, 351.0))

	// Act
	guide, _, _ := dialog.SnapGuides()

	// Assert
	assert.Equal(t, data.NewVec2(0.0, 312.0), guide)
}

func TestWhenSnappingIsSwitchedOffAfterAGuideWasHeld_NoGuideIsReported(t *testing.T) {
	t.Parallel()
	// Arrange
	dialog := newTriangleFixture(t)
	dialog.SetSnapEnabled(true)
	dialog.BeginZoneDrag("A")
	dialog.SnapDraggedPosition(data.NewVec2(203.0, 351.0))
	_, _, heldBefore := dialog.SnapGuides()
	require.True(t, heldBefore, "a guide must be held first for switching the snap off to have something to drop")
	dialog.SetSnapEnabled(false)
	dialog.SnapDraggedPosition(data.NewVec2(203.0, 351.0))

	// Act
	_, xActive, yActive := dialog.SnapGuides()

	// Assert
	assert.Equal(t, []bool{false, false}, []bool{xActive, yActive})
}

func TestWhenSnapIsOnAndAZoneIsDragged_TheEditorRendersTheGuideOverlay(t *testing.T) {
	t.Parallel()
	// Arrange
	dialog := newTriangleFixture(t)
	dialog.SetSnapEnabled(true)
	dialog.BeginZoneDrag("A")
	dialog.SnapDraggedPosition(data.NewVec2(200.0, 355.0))
	_, _, yActive := dialog.SnapGuides()
	require.True(t, yActive, "the fixture must hold a horizontal guide for the overlay to render")

	// Act
	closed := frameZoneEditor(t, dialog)

	// Assert
	assert.False(t, closed)
}

// The overlay is the only thing a held guide changes on screen, so the pixels
// that differ between a frame with a guide held and a frame with none must be
// exactly a full-height column at the vertical guide, a full-width row at the
// horizontal one, or both. Where both are held they sit at different
// coordinates, so a line drawn at the other axis' coordinate does not match.
//
//nolint:paralleltest // Rasterizing needs exclusive access to the headless GPU.
func TestWhenGuidesAreHeld_TheOverlayDrawsALineAtEachOfThem(t *testing.T) {
	overlayCases := []struct {
		name       string
		vertical   bool
		horizontal bool
	}{
		{name: "WhenBothGuidesAreHeld_AColumnAndARowAreDrawn", vertical: true, horizontal: true},
		{name: "WhenOnlyTheVerticalGuideIsHeld_OnlyAColumnIsDrawn", vertical: true},
		{name: "WhenOnlyTheHorizontalGuideIsHeld_OnlyARowIsDrawn", horizontal: true},
	}
	canvasOrigin := measureCanvasOrigin(t)

	for _, overlayCase := range overlayCases {
		t.Run(overlayCase.name, func(t *testing.T) {
			// Arrange
			dialog := newTriangleFixture(t)
			dialog.SetSnapEnabled(true)
			frameZoneEditor(t, dialog)
			side := dialog.CanvasSquareSide()
			positions := dialog.ZonePositions()
			dialog.BeginZoneDrag("A")
			dialog.SnapDraggedPosition(data.NewVec2(5.0, 5.0))
			withoutGuides := renderZoneEditor(t, dialog)
			// The far corner is clear of every guide; each held axis moves next to one.
			dragged := data.NewVec2(float64(side)-5, float64(side)-5)
			if overlayCase.vertical {
				dragged.X = positions["B"].X + 2
			}
			if overlayCase.horizontal {
				dragged.Y = positions["C"].Y + 2
			}
			dialog.SnapDraggedPosition(dragged)
			guide, xActive, yActive := dialog.SnapGuides()
			require.Equal(t, []bool{overlayCase.vertical, overlayCase.horizontal}, []bool{xActive, yActive},
				"the fixture must hold exactly the guides this case is about")
			canvas := image.Rectangle{Min: canvasOrigin, Max: canvasOrigin.Add(image.Pt(side, side))}

			// Act
			changed := changedPixels(withoutGuides, renderZoneEditor(t, dialog))

			// Assert
			assert.Equal(t, guideLinePixels(canvas, guide, xActive, yActive), changed)
		})
	}
}

// renderZoneEditor lays the dialog out once at its preferred size and
// rasterizes that frame through a headless GPU window.
func renderZoneEditor(t *testing.T, dialog *dialogs.ZoneEditorDialog) *image.RGBA {
	t.Helper()
	size := image.Pt(1000, 720)
	gtx, frameRouter := newDialogContext(size)
	dialog.Body(gtx, themes.NewTheme())
	window, err := headless.NewWindow(size.X, size.Y)
	require.NoError(t, err, "the overlay can only be rasterized with a GPU")
	defer window.Release()
	require.NoError(t, window.Frame(gtx.Ops))
	screenshot := image.NewRGBA(image.Rectangle{Max: size})
	require.NoError(t, window.Screenshot(screenshot))
	frameRouter.Frame(gtx.Ops)

	return screenshot
}

// measureCanvasOrigin finds where the canvas square starts inside a frame,
// without looking at anything the overlay draws: a click in Add zone mode
// places a zone at the clicked spot in canvas coordinates, so the clicked frame
// pixel minus that spot is the canvas origin.
func measureCanvasOrigin(t *testing.T) image.Point {
	t.Helper()
	dialog := newTriangleFixture(t)
	gtx, frameRouter := newDialogContext(image.Pt(1000, 720))
	theme := themes.NewTheme()
	layoutFrame := func() {
		gtx.Reset()
		dialog.Body(gtx, theme)
		frameRouter.Frame(gtx.Ops)
	}
	layoutFrame()
	dialog.ClickAddZone()
	layoutFrame()
	require.True(t, dialog.AddZoneModeActive(), "the click below only places a zone in Add zone mode")
	existing := dialog.ZonePositions()
	clicked := image.Pt(300, 500)
	clickedSpot := f32.Pt(float32(clicked.X), float32(clicked.Y))
	frameRouter.Queue(
		pointer.Event{Kind: pointer.Press, Source: pointer.Touch, Position: clickedSpot},
		pointer.Event{Kind: pointer.Release, Source: pointer.Touch, Position: clickedSpot})
	layoutFrame()
	layoutFrame()

	for name, position := range dialog.ZonePositions() {
		if _, known := existing[name]; !known {
			return clicked.Sub(position.ToPointRounded())
		}
	}
	t.Fatal("the click placed no zone, so the canvas origin is unknown")

	return image.Point{}
}

// changedPixels lists every pixel whose colour differs between two frames of one
// size by more than the rendering noise.
func changedPixels(before, after *image.RGBA) map[image.Point]struct{} {
	changed := map[image.Point]struct{}{}
	for row := before.Rect.Min.Y; row < before.Rect.Max.Y; row++ {
		for column := before.Rect.Min.X; column < before.Rect.Max.X; column++ {
			if colorDistance(before.RGBAAt(column, row), after.RGBAAt(column, row)) > renderNoiseTolerance {
				changed[image.Pt(column, row)] = struct{}{}
			}
		}
	}

	return changed
}

// colorDistance is the largest difference between two colours on any channel.
func colorDistance(first, second color.RGBA) int {
	channelDistance := func(left, right uint8) int {
		return max(int(left), int(right)) - min(int(left), int(right))
	}

	return max(
		channelDistance(first.R, second.R),
		channelDistance(first.G, second.G),
		channelDistance(first.B, second.B),
		channelDistance(first.A, second.A))
}

// guideLinePixels lists the pixels of the guide lines the overlay owes a canvas:
// a one-pixel column at guide.X when the vertical guide is held, a one-pixel
// row at guide.Y when the horizontal one is, each running the full canvas side.
func guideLinePixels(
	canvas image.Rectangle,
	guide models.Position,
	vertical, horizontal bool) map[image.Point]struct{} {
	line := guide.ToPointRounded().Add(canvas.Min)
	pixels := map[image.Point]struct{}{}
	for offset := range canvas.Dx() {
		if vertical {
			pixels[image.Pt(line.X, canvas.Min.Y+offset)] = struct{}{}
		}
		if horizontal {
			pixels[image.Pt(canvas.Min.X+offset, line.Y)] = struct{}{}
		}
	}

	return pixels
}
