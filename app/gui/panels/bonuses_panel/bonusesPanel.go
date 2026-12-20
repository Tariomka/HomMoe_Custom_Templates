package bonuses_panel

import (
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/handlers/handler_interfaces"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
)

type BonusesPanel struct {
	startBonuses   *startBonusesSection
	valueOverrides *valueOverridesSection
	bannedItems    *banListSection
	bannedSpells   *banListSection

	scroll widget.List

	state *drivers.State
}

func NewBonusesPanel(state *drivers.State, handler handler_interfaces.IGuiHandler) *BonusesPanel {
	panel := &BonusesPanel{state: state}
	panel.startBonuses = newStartBonusesSection(state, handler, panel.SaveToState)
	panel.valueOverrides = newValueOverridesSection(state, panel.SaveToState)
	panel.bannedItems = newBanListSection(newBannedItemsOptions(), state, panel.SaveToState)
	panel.bannedSpells = newBanListSection(newBannedSpellsOptions(), state, panel.SaveToState)
	panel.scroll.Axis = layout.Vertical
	panel.LoadFromState()
	return panel
}

func (this *BonusesPanel) GetPanelWidget(theme *material.Theme) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		this.handleClicks(gtx)
		widgetsList := this.buildWidgets(theme)
		return material.List(theme, &this.scroll).Layout(gtx, len(widgetsList),
			func(gtx layout.Context, index int) layout.Dimensions { return widgetsList[index](gtx) })
	}
}

func (this *BonusesPanel) LoadFromState() {
	settings := this.state.GetStateData()
	this.startBonuses.load(&settings)
	this.bannedItems.load(settings.BannedItems)
	this.bannedSpells.load(settings.BannedMagics)
	this.valueOverrides.load(&settings)
}

func (this *BonusesPanel) SaveToState() {
	this.state.UpdateState(func(settings *editor_state_model.EditorState) {
		this.startBonuses.save(settings)
		settings.BannedItems = this.bannedItems.getEntries()
		settings.BannedMagics = this.bannedSpells.getEntries()
		this.valueOverrides.save(settings)
	})
}

// buildWidgets assembles the section list for the current frame; rebuilt every
// frame so the rows stay in sync with the underlying entry slices.
func (this *BonusesPanel) buildWidgets(theme *material.Theme) []layout.Widget {
	return []layout.Widget{
		widgets.NewHorizontallySplitWidget(theme,
			func(theme *material.Theme) layout.Widget {
				return func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(this.startBonuses.getWidget(theme)),
						layout.Rigid(this.valueOverrides.getWidget(theme)))
				}
			},
			func(theme *material.Theme) layout.Widget {
				return func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(this.bannedItems.getWidget(theme)),
						layout.Rigid(this.bannedSpells.getWidget(theme)))
				}
			}),
	}
}

// handleClicks polls every add button and then every remove button, before
// this frame's rows are built: a click is consumed by the layout of its button.
func (this *BonusesPanel) handleClicks(gtx layout.Context) {
	this.startBonuses.handleAddClick(gtx)
	this.bannedItems.handleAddClick(gtx)
	this.bannedSpells.handleAddClick(gtx)
	this.valueOverrides.handleAddClick(gtx)

	this.startBonuses.handleRemoveClick(gtx)
	this.bannedItems.handleRemoveClick(gtx)
	this.bannedSpells.handleRemoveClick(gtx)
	this.valueOverrides.handleRemoveClick(gtx)
}
