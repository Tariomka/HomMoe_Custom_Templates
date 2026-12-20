package bonuses_panel

import (
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/linq"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
)

// banListSection is a section listing banned SIDs: the banned items or the
// banned spells, as its options say. The enclosing panel decides which editor
// state list its entries belong to. onChanged is called after every change to
// the list, so the owner can save it at once.
type banListSection struct {
	sids       []string
	removeBtns []widget.Clickable
	addBtn     widget.Clickable

	options   banListOptions
	state     *drivers.State
	onChanged func()
}

func newBanListSection(options banListOptions, state *drivers.State, onChanged func()) *banListSection {
	return &banListSection{options: options, state: state, onChanged: onChanged}
}

func (this *banListSection) load(entries []config.BanEntry) {
	this.sids = getBanSids(entries)
	this.syncRemoveButtons()
}

func (this *banListSection) getEntries() []config.BanEntry {
	return createBanEntries(this.sids)
}

func (this *banListSection) getWidget(theme *material.Theme) layout.Widget {
	return widgets.NewSectionWidget(theme, this.options.title, this.getRowWidgets(theme))
}

func (this *banListSection) handleAddClick(gtx layout.Context) {
	if !this.addBtn.Clicked(gtx) {
		return
	}

	this.state.GetDialogHost().Open(this.options.openPicker(this.sids, func(ids []string) {
		this.sids = appendUnique(this.sids, ids)
		this.syncRemoveButtons()
		this.onChanged()
	}))
}

func (this *banListSection) handleRemoveClick(gtx layout.Context) {
	if index := clickedIndex(gtx, this.removeBtns); index >= 0 {
		this.sids = append(this.sids[:index:index], this.sids[index+1:]...)
		this.syncRemoveButtons()
		this.onChanged()
	}
}

func (this *banListSection) getRowWidgets(theme *material.Theme) []layout.Widget {
	rows := []layout.Widget{
		widgets.NewBrightButtonLargeWidget(theme, this.options.addLabel, &this.addBtn, false),
	}
	if len(this.sids) == 0 {
		return append(rows, widgets.NewDimmedLabelWidget(theme, this.options.emptyLabel))
	}

	for i, sid := range this.sids {
		name, trailing, dotColor := this.options.describe(sid)
		rows = append(rows, getEntryRowWidget(theme, dotColor, name, trailing, &this.removeBtns[i]))
	}
	return rows
}

// syncRemoveButtons resizes the per-row clickable pool to the list length.
func (this *banListSection) syncRemoveButtons() {
	this.removeBtns = resizeClickables(this.removeBtns, len(this.sids))
}

// appendUnique appends the ids not already present in values.
func appendUnique(values, ids []string) []string {
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		seen[value] = true
	}
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}

		seen[id] = true
		values = append(values, id)
	}
	return values
}

func getBanSids(entries []config.BanEntry) []string {
	return linq.SelectSlice(entries, func(entry config.BanEntry) string { return entry.Sid })
}

func createBanEntries(sids []string) []config.BanEntry {
	return linq.SelectSlice(sids, func(sid string) config.BanEntry { return config.BanEntry{Sid: sid} })
}
