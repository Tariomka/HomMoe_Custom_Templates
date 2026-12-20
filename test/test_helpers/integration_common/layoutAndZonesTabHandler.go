//go:build integration_test

package integration_common

import (
	"image"

	"gioui.org/f32"
	"github.com/Tariomka/hommoe_custom_templates/internal/common/common_topologies"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
)

// randomTopologyOptionLabel is the one topology whose preview is regenerated
// with fresh randomness on every run, so it is the one SelectTopology must not
// lift the preview canvas mask for.
const randomTopologyOptionLabel = "Random"

// The labels the Layout & Zones tab's zone content buttons are addressed by.
const (
	playerZoneContentButtonLabel  = "Edit player zone content..."
	neutralZoneContentButtonLabel = "Edit zone content..."
)

const (
	// neutralTierCount is how many neutral tiers carry a zone content button.
	neutralTierCount = 4

	// contentButtonScrollAttempts bounds how often a content button is scrolled
	// towards the panel before the lookup gives up: one wheel event centres it,
	// a second covers a first one the list clamped.
	contentButtonScrollAttempts = 3

	// scrollToEndFactor turns the window height into a wheel delta no panel is
	// long enough to absorb, so the list clamps at its end.
	scrollToEndFactor = 10
)

// LayoutAndZonesTabHandler drives the Layout & Zones tab. It embeds the pointer,
// not a copy, so the layout-shift state it records stays visible to every other
// handler.
type LayoutAndZonesTabHandler struct {
	*BaseHandler
}

// SelectTopology opens the topology dropdown and picks the row labelled name.
// Every row is a labelled button, so the option is addressed by its label rather
// than by a row index that a change to the option list would invalidate.
//
// Picking anything but Random makes the generated layout deterministic, so this
// also lifts the preview canvas mask NewHandler registered: from here on the
// preview is compared against its golden like the rest of the window.
func (this *LayoutAndZonesTabHandler) SelectTopology(name string) *LayoutAndZonesTabHandler {
	this.runner.tb.Helper()
	// The tab click that got here is applied during the layout it is polled on,
	// so this panel has not been drawn yet and its trigger has no input area.
	this.runner.NextFrame()
	this.runner.ClickAt(f32.Pt(topologySelectorTriggerX, topologySelectorTriggerY))
	this.runner.ClickButtonIn(topologyOptionsRect(), name)
	this.commit()
	if this.isRandomTopology && name != randomTopologyOptionLabel {
		this.isRandomTopology = false
		this.runner.UnmaskRect(previewCanvasMask())
	}

	this.runner.VerifySnapshot()
	return this
}

// TopologyOptionLabels opens the topology dropdown and reports its rows in the
// order they are drawn. The dropdown is left open.
func (this *LayoutAndZonesTabHandler) TopologyOptionLabels() []string {
	this.runner.tb.Helper()
	this.runner.NextFrame()
	this.runner.ClickAt(f32.Pt(topologySelectorTriggerX, topologySelectorTriggerY))
	return this.runner.ButtonLabelsIn(topologyOptionsRect())
}

func (this *LayoutAndZonesTabHandler) OpenZoneEditor() *ZoneEditorHandler {
	this.runner.tb.Helper()
	this.runner.ClickAt(f32.Pt(zoneEditorButtonX, zoneEditorButtonY))
	// The dialog is pushed during the layout the button is polled on, so it is
	// only drawn - and its canvas only measured - on the frame after that.
	this.runner.NextFrame()
	return newZoneEditorHandler(this.BaseHandler)
}

// DragBorderGuardStrengthToMaximum drags the Border guard strength slider from
// its default to its right end. The change is debounced, so the template follows
// it only once BaseHandler.WaitForRegeneration has let the debounce window pass.
func (this *LayoutAndZonesTabHandler) DragBorderGuardStrengthToMaximum() *LayoutAndZonesTabHandler {
	this.runner.tb.Helper()
	this.runner.NextFrame()
	this.runner.DragTo(
		image.Pt(borderGuardSliderStartX, borderGuardSliderCenterY),
		image.Pt(borderGuardSliderEndX, borderGuardSliderCenterY))
	this.commit()
	return this
}

// DragPlayerZoneSizeToMaximum drags the Zone sizes section's "Player zone size"
// slider from its default to past its right end, which the slider clamps to its
// maximum. The row was measured on a topology without a hub and with the panel
// unscrolled.
func (this *LayoutAndZonesTabHandler) DragPlayerZoneSizeToMaximum() *LayoutAndZonesTabHandler {
	this.runner.tb.Helper()
	this.runner.NextFrame()
	this.runner.DragTo(
		image.Pt(playerZoneSizeSliderStartX, playerZoneSizeSliderCenterY),
		image.Pt(playerZoneSizeSliderEndX, playerZoneSizeSliderCenterY))
	this.commit()
	return this
}

// ToggleAdvancedZoneControl splits the neutral zone counts into four tier rows.
// It is what gives this panel a scroll range worth testing: it overflows by only
// about 18px otherwise, against roughly 386px with the tiers shown.
func (this *LayoutAndZonesTabHandler) ToggleAdvancedZoneControl() *LayoutAndZonesTabHandler {
	this.runner.tb.Helper()
	this.runner.ClickAt(f32.Pt(advancedZoneControlCheckboxX, advancedZoneControlCheckboxY))
	this.commit()
	this.runner.VerifySnapshot()
	return this
}

// ToggleGenerateRoads flips "Generate roads between zones", the setting that
// decides whether the generator - and the zone editor's pending edits - put a
// road along every non-portal connection. It is the first checkbox of the
// tab's left column (the Topology section above it carries none), which is how
// it is addressed: Gio publishes no label for a checkbox, and the topology
// description above it is as tall as the chosen topology's text. Callers
// confirm the tap by asserting the setting flipped.
func (this *LayoutAndZonesTabHandler) ToggleGenerateRoads() *LayoutAndZonesTabHandler {
	this.runner.tb.Helper()
	this.runner.NextFrame()
	this.runner.ClickTopmostCheckboxIn(layoutPanelLeftColumnRect())
	this.commit()
	this.runner.VerifySnapshot()
	return this
}

// OpenPlayerZoneContent presses "Edit player zone content..." and returns the
// handler of the dialog it opens.
func (this *LayoutAndZonesTabHandler) OpenPlayerZoneContent() *ZoneContentHandler {
	this.runner.tb.Helper()
	this.runner.NextFrame()
	this.clickContentButton(playerZoneContentButtonLabel, 0, 1)
	return &ZoneContentHandler{BaseHandler: this.BaseHandler}
}

// OpenNeutralZoneContent presses the "Edit zone content..." button of a
// neutral tier, or of the Hub for neutral_zone.QualityHighest, and returns the
// handler of the dialog it opens. The buttons only exist under advanced zone
// control, so that is switched on first when it is off; the Hub's only exists
// on a topology with a hub, which the caller has to have selected.
//
// Every one of these buttons carries the same label, so a tier is addressed by
// its rank among them, top to bottom: Lowest, Low, Medium, High, then the Hub.
func (this *LayoutAndZonesTabHandler) OpenNeutralZoneContent(quality neutral_zone.Quality) *ZoneContentHandler {
	this.runner.tb.Helper()
	this.runner.NextFrame()
	state := this.runner.CurrentState()
	if !state.AdvancedMode {
		this.scrollPanelToTop()
		this.ToggleAdvancedZoneControl()
	}

	buttonCount := neutralTierCount
	if common_topologies.GetTopologyCapabilities(state.Topology).UsesHub {
		buttonCount++
	}
	this.clickContentButton(neutralZoneContentButtonLabel, quality.GetIndex(), buttonCount)
	return &ZoneContentHandler{BaseHandler: this.BaseHandler}
}

// clickContentButton presses the rank-th button labelled label in the tab's
// right column, scrolling the panel first when the button is not on show, and
// lays out the frame that draws the dialog the press opens. It fails the test
// unless the column holds exactly expectedCount such buttons.
func (this *LayoutAndZonesTabHandler) clickContentButton(label string, rank int, expectedCount int) {
	this.runner.tb.Helper()
	for range contentButtonScrollAttempts {
		buttons := this.runner.ButtonRectangles(label, layoutPanelColumnSplit, previewPanelContentLeft)
		if len(buttons) != expectedCount || rank < 0 || rank >= len(buttons) {
			this.runner.tb.Fatalf("button %d of %d labelled %q wanted, the panel has %d",
				rank, expectedCount, label, len(buttons))
			return
		}

		button := buttons[rank]
		if button.Min.Y >= layoutPanelViewportTop && button.Max.Y <= layoutPanelViewportBottom {
			this.runner.clickBounds(button)
			this.runner.NextFrame()
			if !this.runner.DialogsOpen() {
				this.runner.tb.Fatalf("pressing button %d labelled %q opened no dialog", rank, label)
			}
			return
		}

		_, offsetBefore, _ := this.runner.SelectedPanelScrollPosition()
		center := (button.Min.Y + button.Max.Y) / 2
		this.runner.Scroll(
			f32.Pt(panelScrollX, panelScrollY),
			f32.Pt(0, float32(center-(layoutPanelViewportTop+layoutPanelViewportBottom)/2)))
		if _, offsetAfter, _ := this.runner.SelectedPanelScrollPosition(); offsetAfter == offsetBefore {
			break
		}
	}

	this.runner.tb.Fatalf("button %d labelled %q cannot be scrolled into the panel", rank, label)
}

// scrollPanelToTop puts the panel back at its first row, which is where the
// coordinates of its checkboxes and dropdown triggers were measured.
func (this *LayoutAndZonesTabHandler) scrollPanelToTop() {
	this.runner.tb.Helper()
	this.runner.Scroll(f32.Pt(panelScrollX, panelScrollY), f32.Pt(0, -WindowHeight*scrollToEndFactor))
}
