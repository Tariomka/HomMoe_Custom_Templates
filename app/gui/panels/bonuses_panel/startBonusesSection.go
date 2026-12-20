package bonuses_panel

import (
	"image/color"

	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/dialogs"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/themes"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/handlers/handler_interfaces"
	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/config_helpers"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
)

// startBonusesSection is the "Game start bonuses" section. onChanged is called
// after every change to the list, so the owner can save it at once.
type startBonusesSection struct {
	bonuses    []config.BonusEntry
	removeBtns []widget.Clickable
	addBtn     widget.Clickable

	state     *drivers.State
	handler   handler_interfaces.IGuiHandler
	onChanged func()
}

func newStartBonusesSection(
	state *drivers.State,
	handler handler_interfaces.IGuiHandler,
	onChanged func()) *startBonusesSection {
	return &startBonusesSection{state: state, handler: handler, onChanged: onChanged}
}

func (this *startBonusesSection) load(settings *editor_state_model.EditorState) {
	this.bonuses = settings.Bonuses
	this.syncRemoveButtons()
}

func (this *startBonusesSection) save(settings *editor_state_model.EditorState) {
	settings.Bonuses = this.bonuses
}

func (this *startBonusesSection) getWidget(theme *material.Theme) layout.Widget {
	return widgets.NewSectionWidget(theme, "Game start bonuses", this.getRowWidgets(theme))
}

func (this *startBonusesSection) handleAddClick(gtx layout.Context) {
	if !this.addBtn.Clicked(gtx) {
		return
	}

	opener := this.state.GetDialogHost().Open
	opener(dialogs.NewBonusPickerDialog(this.bonuses, opener, this.handler, func(entries []config.BonusEntry) {
		this.bonuses = append(this.bonuses, entries...)
		this.syncRemoveButtons()
		this.onChanged()
	}))
}

func (this *startBonusesSection) handleRemoveClick(gtx layout.Context) {
	if index := clickedIndex(gtx, this.removeBtns); index >= 0 {
		this.bonuses = append(this.bonuses[:index:index], this.bonuses[index+1:]...)
		this.syncRemoveButtons()
		this.onChanged()
	}
}

func (this *startBonusesSection) getRowWidgets(theme *material.Theme) []layout.Widget {
	bonusRows := []layout.Widget{
		widgets.NewBrightButtonLargeWidget(theme, "+ Add bonus...", &this.addBtn, false),
	}
	if len(this.bonuses) == 0 {
		return append(bonusRows, widgets.NewDimmedLabelWidget(theme, "(no bonuses)"))
	}

	for i, entry := range this.bonuses {
		bonusRows = append(bonusRows, getEntryRowWidget(theme,
			bonusDotColor(entry.PresetType),
			bonusDisplayName(entry),
			bonusReceiverLabel(entry),
			&this.removeBtns[i]))
	}
	return bonusRows
}

// syncRemoveButtons resizes the per-row clickable pool to the list length.
func (this *startBonusesSection) syncRemoveButtons() {
	this.removeBtns = resizeClickables(this.removeBtns, len(this.bonuses))
}

// bonusDisplayName composes the human-readable label for a bonus entry.
func bonusDisplayName(entry config.BonusEntry) string {
	switch entry.PresetType {
	case config.BonusTownPortalFree:
		return "Town Portal (free)"
	case config.BonusSpell:
		var label string
		if spell, ok := constants.FindSpell(entry.Param); ok {
			label = spell.Name
		} else {
			label = constants.SidToDisplayName(entry.Param)
		}
		if entry.Param2 == "1" {
			return "Spell (free): " + label
		}

		return "Spell: " + label
	case config.BonusUnitMultiplier:
		return "Unit multiplier x" + entry.Param
	case config.BonusMovementBonus:
		return "Movement bonus +" + entry.Param
	case config.BonusStartingItem:
		var label string
		if item, ok := constants.FindBannableItem(entry.Param); ok {
			label = item.Name
		} else {
			label = constants.SidToDisplayName(entry.Param)
		}
		return "Starting item: " + label
	case config.BonusStartingGold:
		return "Starting gold: " + entry.Param
	case config.BonusStartingGems:
		return "Starting gems: " + entry.Param
	case config.BonusStartingCrystals:
		return "Starting crystals: " + entry.Param
	case config.BonusStartingMercury:
		return "Starting mercury: " + entry.Param
	case config.BonusStartingWood:
		return "Starting wood: " + entry.Param
	case config.BonusStartingOre:
		return "Starting ore: " + entry.Param
	default:
		return ""
	}
}

func bonusReceiverLabel(entry config.BonusEntry) string {
	if config_helpers.IsResource(entry.PresetType) {
		return ""
	}

	if entry.ReceiverFilter == "all_heroes" {
		return "all heroes"
	}

	return "start hero"
}

func bonusDotColor(typ config.BonusPresetType) color.NRGBA {
	switch typ {
	case config.BonusTownPortalFree, config.BonusSpell:
		return themes.ColorsDotCategories.Magic
	case config.BonusUnitMultiplier:
		return themes.ColorsDotCategories.Combat
	case config.BonusMovementBonus:
		return themes.ColorsDotCategories.Movement
	case config.BonusStartingItem:
		return themes.ColorsDotCategories.Set
	case config.BonusStartingGold, config.BonusStartingGems, config.BonusStartingCrystals,
		config.BonusStartingMercury, config.BonusStartingWood, config.BonusStartingOre:
		fallthrough
	default:
		return themes.ColorsDotCategories.Resource
	}
}
