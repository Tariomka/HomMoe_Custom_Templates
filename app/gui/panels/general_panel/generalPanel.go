package general_panel

import (
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
)

type GeneralPanel struct {
	template         *templateSection
	heroRestrictions *heroRestrictionsSection
	rules            *rulesSection

	scroll widget.List

	state *drivers.State
}

func NewGeneralPanel(state *drivers.State) *GeneralPanel {
	panel := &GeneralPanel{
		template:         newTemplateSection(state),
		heroRestrictions: newHeroRestrictionsSection(),
		rules:            newRulesSection(state),
		state:            state,
	}
	panel.scroll.Axis = layout.Vertical
	panel.LoadFromState()
	return panel
}

func (this *GeneralPanel) GetPanelWidget(theme *material.Theme) layout.Widget {
	widgetsList := []layout.Widget{
		widgets.NewHorizontallySplitWidget(theme, this.getTemplateWidget, this.heroRestrictions.getWidget),
		this.rules.getWidget(theme),
	}

	return func(gtx layout.Context) layout.Dimensions {
		return material.List(theme, &this.scroll).Layout(
			gtx, len(widgetsList),
			func(gtx layout.Context, index int) layout.Dimensions { return widgetsList[index](gtx) })
	}
}

func (this *GeneralPanel) LoadFromState() {
	settings := this.state.GetStateData()

	this.template.load(&settings)
	this.heroRestrictions.load(&settings)
	this.rules.load(&settings)
}

func (this *GeneralPanel) SaveToState() {
	this.state.UpdateState(func(settings *editor_state_model.EditorState) {
		this.template.save(settings)
		this.heroRestrictions.save(settings)
		this.rules.save(settings)

		// Runs last: it reads the tournament settings the rules just wrote.
		this.template.saveAllowedPlayerCount(settings)
	})
}

// getTemplateWidget builds the Template section with the player count row
// locked or not as the victory conditions stand when the column is built.
func (this *GeneralPanel) getTemplateWidget(theme *material.Theme) layout.Widget {
	return this.template.getWidget(theme, this.rules.isPlayerCountLocked())
}
