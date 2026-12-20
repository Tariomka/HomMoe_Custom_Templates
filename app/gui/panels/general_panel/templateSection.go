package general_panel

import (
	"strings"

	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/components"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/utils"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/linq"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
)

// templateSection is the "Template" section: name, player count and map size.
type templateSection struct {
	templateName      widget.Editor
	playerCount       widget.Float
	mapSizeSelector   *components.DropdownSelector
	checkMoreMapSizes widget.Bool

	state *drivers.State
}

func newTemplateSection(state *drivers.State) *templateSection {
	return &templateSection{
		templateName: widget.Editor{SingleLine: true},
		mapSizeSelector: components.NewDropdownSelector(func() []string {
			return linq.FromSlice(constants.GetMapSizes(state.GetExperimentalMapSizes())).
				Select(func(ms constants.MapSize) string { return ms.Label }).
				ToSlice()
		}()),
		state: state,
	}
}

func (this *templateSection) load(settings *editor_state_model.EditorState) {
	this.templateName.SetText(settings.TemplateName)
	this.playerCount.Value = utils.Normalize(float32(getAllowedPlayerCount(settings)), 2, 8)
	this.checkMoreMapSizes.Value = settings.ExperimentalMapSizes
	this.updateMapSizeSelectorItems()
	this.mapSizeSelector.SelectByName(constants.GetMapSize(settings.MapSize).Label)
}

func (this *templateSection) save(settings *editor_state_model.EditorState) {
	settings.TemplateName = strings.TrimSpace(this.templateName.Text())
	settings.PlayerCount = int(utils.RoundHalfAway(float64(utils.Denormalize(this.playerCount.Value, 2, 8))))
	settings.MapSize = this.getCurrentMapSize().Size
	settings.ExperimentalMapSizes = this.checkMoreMapSizes.Value
}

// saveAllowedPlayerCount holds the player count, in the state and on the
// slider, to what the saved victory settings allow. It has to run after every
// section saved, because a tournament decides the count.
func (this *templateSection) saveAllowedPlayerCount(settings *editor_state_model.EditorState) {
	allowedPlayerCount := getAllowedPlayerCount(settings)
	settings.PlayerCount = allowedPlayerCount
	this.playerCount.Value = utils.Normalize(float32(allowedPlayerCount), 2, 8)
}

func (this *templateSection) getWidget(theme *material.Theme, isPlayerCountLocked bool) layout.Widget {
	return widgets.NewSectionWidget(theme, "Template", []layout.Widget{
		widgets.NewLabeledRowWidget(theme, "Template name", constants.DefaultLabelWidth,
			widgets.NewTextboxWidget(theme, &this.templateName, "Enter template name", false)),
		this.getPlayerCountRowWidget(theme, isPlayerCountLocked),
		widgets.NewLabeledRowWidget(theme, "Map size", constants.DefaultLabelWidth,
			func(gtx layout.Context) layout.Dimensions {
				return this.updateMapSizeSelector(gtx).GetWidget(theme)(gtx)
			}),
		widgets.NewLabeledCheckboxRowWidget(theme, &this.checkMoreMapSizes,
			"Allow non official larger map sizes (>240)"),
	})
}

func (this *templateSection) getPlayerCountRowWidget(theme *material.Theme, isLocked bool) layout.Widget {
	row := widgets.NewSliderRowWidget(theme, "Players", constants.DefaultLabelWidth,
		&this.playerCount, utils.RoundedRangeFormatter(2, 8))
	if !isLocked {
		return row
	}

	return func(gtx layout.Context) layout.Dimensions { return row(gtx.Disabled()) }
}

func (this *templateSection) updateMapSizeSelector(gtx layout.Context) *components.DropdownSelector {
	if !this.checkMoreMapSizes.Update(gtx) {
		return this.mapSizeSelector
	}

	this.updateMapSizeSelectorItems()
	return this.mapSizeSelector
}

func (this *templateSection) updateMapSizeSelectorItems() {
	labels := []string{}
	for _, mapSize := range constants.GetMapSizes(this.checkMoreMapSizes.Value) {
		labels = append(labels, mapSize.Label)
	}
	this.mapSizeSelector.SetItems(labels)
	this.mapSizeSelector.SelectByName(constants.GetMapSize(this.state.GetMapSize()).Label)
}

func (this *templateSection) getCurrentMapSize() constants.MapSize {
	return constants.GetMapSizes(true)[this.mapSizeSelector.GetSelectedIndex()]
}

func getAllowedPlayerCount(settings *editor_state_model.EditorState) int {
	if settings.IsEffectiveTournament() {
		return editor_state_model.TournamentPlayerCount
	}

	return settings.PlayerCount
}
