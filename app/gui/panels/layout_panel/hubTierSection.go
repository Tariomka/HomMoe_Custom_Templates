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

// hubTierSection is the advanced Hub sub-section. It only appears for the
// topologies that create a Hub zone and, being nested inside the advanced
// options, only while advanced zone control is enabled.
type hubTierSection struct {
	sldHubCastles widget.Float
	btnContent    widget.Clickable

	state *drivers.State
}

func newHubTierSection(state *drivers.State) *hubTierSection {
	return &hubTierSection{state: state}
}

func (this *hubTierSection) load(settings *editor_state_model.EditorState) {
	this.sldHubCastles.Value = utils.Normalize(float32(settings.HubZoneCastles), 0, 4)
}

func (this *hubTierSection) save(settings *editor_state_model.EditorState) {
	settings.HubZoneCastles = utils.RoundedRange(this.sldHubCastles.Value, 0, 4)
}

func (this *hubTierSection) getWidget(theme *material.Theme) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if !common_topologies.GetTopologyCapabilities(this.state.GetTopology()).UsesHub {
			return layout.Dimensions{}
		}

		return widgets.NewSectionWidget(theme, "Hub", []layout.Widget{
			widgets.NewSliderRowWidget(theme, "Hub zone castles", constants.DefaultLabelWidth,
				&this.sldHubCastles, utils.RoundedRangeFormatter(0, 4)),
			widgets.NewBrightButtonLargeWidget(theme, "Edit zone content...", &this.btnContent, false),
		})(gtx)
	}
}

func (this *hubTierSection) isContentClicked(gtx layout.Context) bool {
	return this.btnContent.Clicked(gtx)
}
