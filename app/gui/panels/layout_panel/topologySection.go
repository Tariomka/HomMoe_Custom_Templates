package layout_panel

import (
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/components"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/themes"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/common/common_topologies"
	"github.com/Tariomka/hommoe_custom_templates/internal/models"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
)

// topologySection is the "Topology" section: the topology dropdown and the
// description of the topology it shows.
type topologySection struct {
	topology *components.DropdownSelector
}

func newTopologySection() *topologySection {
	return &topologySection{
		topology: components.NewDropdownSelector(func() []string {
			labels := make([]string, 0)
			for topology := range common_topologies.GetTopologyDescriptorSeq() {
				labels = append(labels, topology.Label)
			}
			return labels
		}()),
	}
}

func (this *topologySection) load(settings *editor_state_model.EditorState) {
	this.topology.SelectByName(common_topologies.GetTopologyDescriptorFromType(settings.Topology).Label)
}

func (this *topologySection) save(settings *editor_state_model.EditorState) {
	settings.Topology = this.getCurrentTopology().Type
}

func (this *topologySection) getWidget(theme *material.Theme) layout.Widget {
	return widgets.NewSectionWidget(theme, "Topology", []layout.Widget{
		widgets.NewLabeledRowWidget(theme, "Topology", constants.DefaultLabelWidth, this.topology.GetWidget(theme)),
		func(gtx layout.Context) layout.Dimensions {
			label := material.Caption(theme, this.getCurrentTopology().Description)
			label.Color = themes.ColorsBase.TextDim
			return layout.Inset{Top: unit.Dp(2), Left: unit.Dp(constants.DefaultLabelWidth + 8)}.
				Layout(gtx, label.Layout)
		},
	})
}

func (this *topologySection) getCurrentTopology() models.TopologyDescriptor {
	return common_topologies.GetTopologyDescriptorFromIndex(this.topology.GetSelectedIndex())
}
