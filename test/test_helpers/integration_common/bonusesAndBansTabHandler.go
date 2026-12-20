//go:build integration_test

package integration_common

// The labels the Bonuses & Bans tab's buttons are addressed by.
const (
	addBonusButtonLabel       = "+ Add bonus..."
	confirmBonusButtonLabel   = "Add"
	addBannedItemButtonLabel  = "+ Add banned item..."
	addBannedSpellButtonLabel = "+ Add banned spell..."
	addOverrideButtonLabel    = "+ Add override..."
	removeEntryButtonLabel    = "X"
)

// BonusesAndBansTabHandler drives the Bonuses & Bans tab. It embeds the pointer,
// not a copy, so the layout-shift state it records stays visible to every other
// handler.
type BonusesAndBansTabHandler struct {
	*BaseHandler

	// isUnsettled makes every action stop on the frame that consumes its last
	// click, see Unsettled.
	isUnsettled bool
}

// Unsettled returns a handler whose actions end on the very frame that consumes
// their last click, without the frame that normally follows. Every frame starts
// by saving all panels, so that following frame would put a change into the
// editor state whether or not the tab saved it itself; a test that has to tell
// the two apart reads the state straight after an unsettled action.
func (this *BonusesAndBansTabHandler) Unsettled() *BonusesAndBansTabHandler {
	this.runner.tb.Helper()
	return &BonusesAndBansTabHandler{BaseHandler: this.BaseHandler, isUnsettled: true}
}

// AddDefaultBonus opens the bonus picker and confirms the bonus it offers when
// nothing is changed. A click is consumed on the frame after it is queued, so a
// frame follows each step.
func (this *BonusesAndBansTabHandler) AddDefaultBonus() *BonusesAndBansTabHandler {
	this.runner.tb.Helper()
	this.runner.NextFrame()
	this.runner.ClickButtonIn(bonusesPanelRect(), addBonusButtonLabel)
	this.runner.NextFrame()
	this.runner.ClickButton(confirmBonusButtonLabel)
	this.settle()
	return this
}

// BanItem opens the banned item picker, picks the item with the given sid and
// confirms it.
func (this *BonusesAndBansTabHandler) BanItem(sid string) *BonusesAndBansTabHandler {
	this.runner.tb.Helper()
	return this.pickThrough(addBannedItemButtonLabel, sid)
}

// BanSpell opens the banned spell picker, picks the spell with the given sid and
// confirms it.
func (this *BonusesAndBansTabHandler) BanSpell(sid string) *BonusesAndBansTabHandler {
	this.runner.tb.Helper()
	return this.pickThrough(addBannedSpellButtonLabel, sid)
}

// OverrideGuardValue opens the guard value override picker, picks the sid and
// confirms it; the picker gives the entry its default guard value.
func (this *BonusesAndBansTabHandler) OverrideGuardValue(sid string) *BonusesAndBansTabHandler {
	this.runner.tb.Helper()
	return this.pickThrough(addOverrideButtonLabel, sid)
}

// RemoveEntry presses the remove button of the index-th row on the tab, counted
// top to bottom and then left to right over both columns.
func (this *BonusesAndBansTabHandler) RemoveEntry(index int) *BonusesAndBansTabHandler {
	this.runner.tb.Helper()
	this.runner.ClickNthButtonIn(bonusesPanelRect(), removeEntryButtonLabel, index)
	this.settle()
	return this
}

// pickThrough presses the button that opens a picker, picks one entry in it and
// presses Add. A click is consumed on the frame after it is queued, so a frame
// follows each step.
func (this *BonusesAndBansTabHandler) pickThrough(openLabel string, id string) *BonusesAndBansTabHandler {
	this.runner.tb.Helper()
	this.runner.NextFrame()
	this.runner.ClickButtonIn(bonusesPanelRect(), openLabel)
	this.runner.NextFrame()
	this.runner.SelectInTopPicker(id)
	this.runner.NextFrame()
	this.runner.ConfirmTopPicker()
	this.runner.NextFrame()
	this.settle()
	return this
}

// settle lays out the frame that follows an action, unless the handler is
// unsettled.
func (this *BonusesAndBansTabHandler) settle() {
	this.runner.tb.Helper()
	if this.isUnsettled {
		return
	}

	this.commit()
}
