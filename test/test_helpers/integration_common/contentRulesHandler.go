//go:build integration_test

package integration_common

import "strings"

// zoneContentDialogTitlePrefix starts the title of every zone content dialog.
const zoneContentDialogTitlePrefix = "Zone Content: "

// The labels the Manage Rules dialog's buttons are addressed by.
const (
	addOrUpdateRuleButtonLabel = "+ Add / update"
	applyRulesButtonLabel      = "Apply"
	cancelRulesButtonLabel     = "Cancel"
)

// ContentRulesHandler drives the Manage Rules dialog a zone content row opens.
// The dialog edits its own copy of the row's rules; only Apply hands them back.
type ContentRulesHandler struct {
	*BaseHandler
}

// AddOrUpdateRule presses "+ Add / update", which adds the rule the editor
// below the list currently describes, or replaces the row's rule of that type.
func (this *ContentRulesHandler) AddOrUpdateRule() *ContentRulesHandler {
	this.runner.tb.Helper()
	this.runner.ClickButtonIn(contentRulesDialogRect(), addOrUpdateRuleButtonLabel)
	this.commit()
	return this
}

// Apply presses "Apply" and lays out the frames in which the zone content
// dialog underneath is drawn again and writes the rules to the editor state.
func (this *ContentRulesHandler) Apply() *ZoneContentHandler {
	this.runner.tb.Helper()
	this.runner.ClickButtonIn(contentRulesDialogRect(), applyRulesButtonLabel)
	return this.returnToContentDialog()
}

// Cancel presses "Cancel" and lays out the same frames Apply does, so a rule
// that leaked out of a cancelled dialog would have reached the editor state.
func (this *ContentRulesHandler) Cancel() *ZoneContentHandler {
	this.runner.tb.Helper()
	this.runner.ClickButtonIn(contentRulesDialogRect(), cancelRulesButtonLabel)
	return this.returnToContentDialog()
}

// returnToContentDialog settles the frames after this dialog closed and fails
// the test unless the zone content dialog underneath is the one on top again: a
// button that stopped closing the dialog would otherwise leave the editor state
// untouched, which is exactly what a cancelled edit looks like.
func (this *ContentRulesHandler) returnToContentDialog() *ZoneContentHandler {
	this.runner.tb.Helper()
	content := (&ZoneContentHandler{BaseHandler: this.BaseHandler}).settle()
	if title := this.runner.TopDialogTitle(); !strings.HasPrefix(title, zoneContentDialogTitlePrefix) {
		this.runner.tb.Fatalf("the zone content dialog is not on top after Manage Rules closed, got %q", title)
	}

	return content
}
