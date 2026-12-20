package bonuses_panel

import (
	"fmt"
	"slices"

	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/dialogs"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/themes"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/linq"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
)

// valueOverridesSection is the "Guard value overrides" section. onChanged is
// called after every change to the list, so the owner can save it at once.
type valueOverridesSection struct {
	valueOverrides []config.ValueOverrideEntry
	removeBtns     []widget.Clickable
	addBtn         widget.Clickable

	state     *drivers.State
	onChanged func()
}

func newValueOverridesSection(state *drivers.State, onChanged func()) *valueOverridesSection {
	return &valueOverridesSection{state: state, onChanged: onChanged}
}

func (this *valueOverridesSection) load(settings *editor_state_model.EditorState) {
	this.valueOverrides = settings.ValueOverrides
	this.syncRemoveButtons()
}

func (this *valueOverridesSection) save(settings *editor_state_model.EditorState) {
	settings.ValueOverrides = this.valueOverrides
}

func (this *valueOverridesSection) getWidget(theme *material.Theme) layout.Widget {
	return widgets.NewSectionWidget(theme, "Guard value overrides", this.getRowWidgets(theme))
}

func (this *valueOverridesSection) handleAddClick(gtx layout.Context) {
	if !this.addBtn.Clicked(gtx) {
		return
	}

	excluded := linq.SelectSlice(this.valueOverrides, overrideSid)
	this.state.GetDialogHost().Open(
		dialogs.NewValueOverridePickerDialog(excluded, func(entries []config.ValueOverrideEntry) {
			this.valueOverrides = appendUniqueOverrides(this.valueOverrides, entries)
			this.syncRemoveButtons()
			this.onChanged()
		}))
}

func (this *valueOverridesSection) handleRemoveClick(gtx layout.Context) {
	if index := clickedIndex(gtx, this.removeBtns); index >= 0 {
		this.valueOverrides = append(this.valueOverrides[:index:index], this.valueOverrides[index+1:]...)
		this.syncRemoveButtons()
		this.onChanged()
	}
}

func (this *valueOverridesSection) getRowWidgets(theme *material.Theme) []layout.Widget {
	overrideRows := []layout.Widget{
		widgets.NewBrightButtonLargeWidget(theme, "+ Add override...", &this.addBtn, false),
	}
	if len(this.valueOverrides) == 0 {
		return append(overrideRows, widgets.NewDimmedLabelWidget(theme, "(no overrides)"))
	}

	for i, entry := range this.valueOverrides {
		overrideRows = append(overrideRows, getEntryRowWidget(
			theme, themes.ColorsDotCategories.Resource,
			constants.SidToDisplayName(entry.Sid), fmt.Sprintf("guard value: %d", entry.GuardValue),
			&this.removeBtns[i]))
	}
	return overrideRows
}

// syncRemoveButtons resizes the per-row clickable pool to the list length.
func (this *valueOverridesSection) syncRemoveButtons() {
	this.removeBtns = resizeClickables(this.removeBtns, len(this.valueOverrides))
}

func overrideSid(entry config.ValueOverrideEntry) string { return entry.Sid }

// appendUniqueOverrides appends the entries whose SID is not overridden yet.
func appendUniqueOverrides(values, entries []config.ValueOverrideEntry) []config.ValueOverrideEntry {
	for _, entry := range entries {
		if entry.Sid == "" || slices.ContainsFunc(values,
			func(value config.ValueOverrideEntry) bool { return value.Sid == entry.Sid }) {
			continue
		}

		values = append(values, entry)
	}
	return values
}
