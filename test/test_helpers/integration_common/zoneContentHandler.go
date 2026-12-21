//go:build integration_test

package integration_common

import "gioui.org/f32"

// The labels the zone content dialog's buttons are addressed by.
const (
	addContentButtonLabel     = "+ Add"
	removeContentButtonLabel  = "Remove"
	manageRulesButtonLabel    = "Manage Rules"
	resetToDefaultButtonLabel = "Reset to default"
)

// framesAfterContentDialogUp is how many frames follow a dialog closing on top
// of the zone content dialog: one redraws the content dialog, which applies its
// rows at the end of it, and one lets the panels save over the result.
const framesAfterContentDialogUp = 2

// ZoneContentHandler drives the zone content dialog of one tier. The dialog
// applies its rows to the editor state at the end of every frame it draws, so
// each action here is followed by the frame that lets it do so.
type ZoneContentHandler struct {
	*BaseHandler
}

// AddContent presses "+ Add" of the section-th content section on show, counted
// top to bottom, which adds that section's preselected item as a new row.
func (this *ZoneContentHandler) AddContent(section int) *ZoneContentHandler {
	this.runner.tb.Helper()
	this.runner.ClickNthButtonIn(zoneContentDialogRect(), addContentButtonLabel, section)
	this.commit()
	return this
}

// RemoveRow presses "Remove" on the row-th content row on show, counted top to
// bottom.
func (this *ZoneContentHandler) RemoveRow(row int) *ZoneContentHandler {
	this.runner.tb.Helper()
	this.runner.ClickNthButtonIn(zoneContentDialogRect(), removeContentButtonLabel, row)
	this.commit()
	return this
}

// ResetToDefault presses "Reset to default".
func (this *ZoneContentHandler) ResetToDefault() *ZoneContentHandler {
	this.runner.tb.Helper()
	this.runner.ClickButtonIn(zoneContentDialogRect(), resetToDefaultButtonLabel)
	this.commit()
	return this
}

// OpenRules presses "Manage Rules" on the row-th content row on show and
// returns the handler of the dialog that opens on top.
func (this *ZoneContentHandler) OpenRules(row int) *ContentRulesHandler {
	this.runner.tb.Helper()
	this.runner.ClickNthButtonIn(zoneContentDialogRect(), manageRulesButtonLabel, row)
	this.runner.NextFrame()
	return &ContentRulesHandler{BaseHandler: this.BaseHandler}
}

// Close presses the dialog's "X" and fails the test when a dialog is still
// open afterwards.
func (this *ZoneContentHandler) Close() *LayoutAndZonesTabHandler {
	this.runner.tb.Helper()
	this.runner.NextFrame()
	point := dialogCloseButtonPoint(zoneContentDialogRect())
	this.runner.ClickAt(f32.Pt(float32(point.X), float32(point.Y)))
	this.commit()
	if this.runner.DialogsOpen() {
		this.runner.tb.Fatalf("the zone content dialog is still open after pressing X at %v", point)
	}

	return &LayoutAndZonesTabHandler{BaseHandler: this.BaseHandler}
}

// settle lays out the frames in which the dialog underneath a closed one is
// drawn again and applies its rows.
func (this *ZoneContentHandler) settle() *ZoneContentHandler {
	this.runner.tb.Helper()
	for range framesAfterContentDialogUp {
		this.runner.NextFrame()
	}

	return this
}
