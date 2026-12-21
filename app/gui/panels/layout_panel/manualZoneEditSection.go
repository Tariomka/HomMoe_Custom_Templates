package layout_panel

import (
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/dialogs"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/handlers/handler_interfaces"
)

// manualZoneEditSection is the "Manual zone editing" section: the button that
// opens the manual zone editor. It keeps no editor state of its own.
type manualZoneEditSection struct {
	editConnectionsBtn widget.Clickable

	state             *drivers.State
	zoneEditorHandler handler_interfaces.IZoneEditorHandler
}

func newManualZoneEditSection(
	state *drivers.State,
	zoneEditorHandler handler_interfaces.IZoneEditorHandler) *manualZoneEditSection {
	return &manualZoneEditSection{state: state, zoneEditorHandler: zoneEditorHandler}
}

func (this *manualZoneEditSection) getWidget(theme *material.Theme) layout.Widget {
	return widgets.NewSectionWidget(theme, "Manual zone editing", []layout.Widget{
		widgets.NewBrightButtonLargeWidget(theme, "Manual zone editor...", &this.editConnectionsBtn, false),
		widgets.NewDimmedLabelWidget(theme, "Visually add, move and edit zones and connections on the generated map."),
	})
}

// handleClicks opens the manual zone editor over the most recently generated
// template, or reports that one must be generated first.
func (this *manualZoneEditSection) handleClicks(gtx layout.Context) {
	if !this.editConnectionsBtn.Clicked(gtx) {
		return
	}

	lastTemplate := this.state.GetLastTemplate()
	if lastTemplate == nil || len(lastTemplate.Variants) == 0 {
		this.state.SetStatus("Generate a template first to edit its zones.", true)
		return
	}

	activeVariant := lastTemplate.Variants[0]
	options := this.zoneEditorHandler.GetZoneEditorOptions(this.state.GetStateDto(), len(activeVariant.Zones))
	this.state.GetDialogHost().Open(dialogs.NewZoneEditorDialog(
		activeVariant.Zones,
		activeVariant.Connections,
		options.Topology,
		options.Tuning,
		options.GenerateRoads,
		this.zoneEditorHandler,
		this.state.ApplyEditedZones,
		this.state.PreviewBaseZones))
}
