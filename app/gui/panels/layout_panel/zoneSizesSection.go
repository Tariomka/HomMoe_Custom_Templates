package layout_panel

import (
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/utils"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/common/common_topologies"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
)

// zoneSizesSection is the "Zone sizes" section. The hub size is only shown
// while the state's topology has a hub.
type zoneSizesSection struct {
	sldPlayerZoneSize  widget.Float
	sldNeutralZoneSize widget.Float
	sldHubSize         widget.Float

	state *drivers.State
}

func newZoneSizesSection(state *drivers.State) *zoneSizesSection {
	return &zoneSizesSection{state: state}
}

func (this *zoneSizesSection) load(settings *editor_state_model.EditorState) {
	this.sldHubSize.Value = float32((settings.HubZoneSize - 0.5) / 1.5)
	this.sldPlayerZoneSize.Value = float32((settings.PlayerZoneSize - 0.5) / 1.5)
	this.sldNeutralZoneSize.Value = float32((settings.NeutralZoneSize - 0.5) / 1.5)
}

func (this *zoneSizesSection) save(settings *editor_state_model.EditorState) {
	settings.HubZoneSize = float64(0.5 + this.sldHubSize.Value*1.5)
	settings.PlayerZoneSize = float64(0.5 + this.sldPlayerZoneSize.Value*1.5)
	settings.NeutralZoneSize = float64(0.5 + this.sldNeutralZoneSize.Value*1.5)
}

func (this *zoneSizesSection) getWidget(theme *material.Theme) layout.Widget {
	return widgets.NewSectionWidget(theme, "Zone sizes", []layout.Widget{
		widgets.NewSliderRowWidget(theme, "Player zone size", constants.DefaultLabelWidth,
			&this.sldPlayerZoneSize, utils.MultiplierFormatter(0.5, 1.5)),
		widgets.NewSliderRowWidget(theme, "Neutral zone size", constants.DefaultLabelWidth,
			&this.sldNeutralZoneSize, utils.MultiplierFormatter(0.5, 1.5)),
		func(gtx layout.Context) layout.Dimensions {
			if !common_topologies.GetTopologyCapabilities(this.state.GetTopology()).UsesHub {
				return layout.Dimensions{}
			}

			return widgets.NewSliderRowWidget(theme, "Hub zone size", constants.DefaultLabelWidth,
				&this.sldHubSize, utils.MultiplierFormatter(0.5, 1.5))(gtx)
		},
	})
}
