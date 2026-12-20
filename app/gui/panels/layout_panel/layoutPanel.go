package layout_panel

import (
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/handlers/handler_interfaces"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
)

type LayoutPanel struct {
	topology       *topologySection
	connectivity   *connectivitySection
	zoneSizes      *zoneSizesSection
	difficulty     *difficultySection
	manualZoneEdit *manualZoneEditSection
	zones          *zonesSection

	scroll widget.List

	state          *drivers.State
	previewHandler handler_interfaces.IPreviewHandler
}

func NewLayoutPanel(
	state *drivers.State,
	previewHandler handler_interfaces.IPreviewHandler,
	contentRuleHandler handler_interfaces.IZoneContentHandler,
	zoneEditorHandler handler_interfaces.IZoneEditorHandler,
) *LayoutPanel {
	panel := &LayoutPanel{
		topology:       newTopologySection(),
		connectivity:   newConnectivitySection(),
		zoneSizes:      newZoneSizesSection(state),
		difficulty:     newDifficultySection(),
		manualZoneEdit: newManualZoneEditSection(state, zoneEditorHandler),
		zones:          newZonesSection(state, newZoneContentOpener(state, contentRuleHandler)),
		state:          state,
		previewHandler: previewHandler,
	}
	panel.scroll.Axis = layout.Vertical
	panel.LoadFromState()
	return panel
}

func (this *LayoutPanel) GetPanelWidget(theme *material.Theme) layout.Widget {
	widgetsList := []layout.Widget{
		widgets.NewHorizontallySplitWidget(theme,
			func(theme *material.Theme) layout.Widget {
				return func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(this.topology.getWidget(theme)),
						layout.Rigid(this.connectivity.getWidget(theme)),
						layout.Rigid(this.zoneSizes.getWidget(theme)),
						layout.Rigid(this.difficulty.getWidget(theme)),
					)
				}
			},
			func(theme *material.Theme) layout.Widget {
				return func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(this.manualZoneEdit.getWidget(theme)),
						layout.Rigid(this.zones.getWidget(theme)),
					)
				}
			}),
	}

	return func(gtx layout.Context) layout.Dimensions {
		this.manualZoneEdit.handleClicks(gtx)
		this.zones.handleClicks(gtx)
		return material.List(theme, &this.scroll).Layout(gtx, len(widgetsList),
			func(gtx layout.Context, index int) layout.Dimensions { return widgetsList[index](gtx) })
	}
}

func (this *LayoutPanel) LoadFromState() {
	settings := this.state.GetStateData()

	this.topology.load(&settings)
	this.connectivity.load(&settings)
	this.zoneSizes.load(&settings)
	this.difficulty.load(&settings)
	this.zones.load(&settings)
}

func (this *LayoutPanel) SaveToState() {
	this.state.UpdateState(func(settings *editor_state_model.EditorState) {
		this.topology.save(settings)
		this.connectivity.save(settings)
		this.zoneSizes.save(settings)
		this.difficulty.save(settings)
		this.zones.save(settings)
	})
}
