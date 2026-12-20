//go:build integration_test

package integration_common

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
	return (&ZoneContentHandler{BaseHandler: this.BaseHandler}).settle()
}

// Cancel presses "Cancel" and lays out the same frames Apply does, so a rule
// that leaked out of a cancelled dialog would have reached the editor state.
func (this *ContentRulesHandler) Cancel() *ZoneContentHandler {
	this.runner.tb.Helper()
	this.runner.ClickButtonIn(contentRulesDialogRect(), cancelRulesButtonLabel)
	return (&ZoneContentHandler{BaseHandler: this.BaseHandler}).settle()
}
