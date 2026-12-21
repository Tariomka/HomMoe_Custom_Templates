package general_panel

import (
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/utils"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
)

// rulesSection is the "Rules" section: the experience multipliers, with the
// victory conditions nested inside it.
type rulesSection struct {
	factionLawXpMultiplier widget.Float
	astrologyXpMultiplier  widget.Float

	conditions *victoryConditionsSection
}

func newRulesSection(state *drivers.State) *rulesSection {
	return &rulesSection{conditions: newVictoryConditionsSection(state)}
}

func (this *rulesSection) load(settings *editor_state_model.EditorState) {
	this.factionLawXpMultiplier.Value = utils.Normalize(float32(settings.FactionLawXpPercent), 25, 200)
	this.astrologyXpMultiplier.Value = utils.Normalize(float32(settings.AstrologyXpPercent), 25, 200)

	this.conditions.load(settings)
}

func (this *rulesSection) save(settings *editor_state_model.EditorState) {
	settings.FactionLawXpPercent = utils.RoundedRange(this.factionLawXpMultiplier.Value, 25, 200)
	settings.AstrologyXpPercent = utils.RoundedRange(this.astrologyXpMultiplier.Value, 25, 200)

	this.conditions.save(settings)
}

func (this *rulesSection) getWidget(theme *material.Theme) layout.Widget {
	return widgets.NewSectionWidget(theme, "Rules", []layout.Widget{
		widgets.NewSliderRowWidget(
			theme, "Faction law experience", constants.DefaultLabelWidth,
			&this.factionLawXpMultiplier, utils.RoundedRangePercentFormatter(25, 200)),
		widgets.NewSliderRowWidget(
			theme, "Astrology experience", constants.DefaultLabelWidth,
			&this.astrologyXpMultiplier, utils.RoundedRangePercentFormatter(25, 200)),
		this.conditions.getWidget(theme),
	})
}

func (this *rulesSection) isPlayerCountLocked() bool {
	return this.conditions.isPlayerCountLocked()
}
