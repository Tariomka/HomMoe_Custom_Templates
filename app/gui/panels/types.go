package panels

import (
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/panels/bonuses_panel"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/panels/general_panel"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/panels/layout_panel"
	"github.com/Tariomka/hommoe_custom_templates/internal/handlers/handler_interfaces"
)

// The editor tabs live in their own packages. The aliases and constructors
// below keep them reachable as panels of this package.

type (
	GeneralPanel = general_panel.GeneralPanel
	LayoutPanel  = layout_panel.LayoutPanel
	BonusesPanel = bonuses_panel.BonusesPanel
)

func NewGeneralPanel(state *drivers.State) *GeneralPanel {
	return general_panel.NewGeneralPanel(state)
}

func NewLayoutPanel(
	state *drivers.State,
	previewHandler handler_interfaces.IPreviewHandler,
	contentRuleHandler handler_interfaces.IZoneContentHandler,
	zoneEditorHandler handler_interfaces.IZoneEditorHandler) *LayoutPanel {
	return layout_panel.NewLayoutPanel(state, previewHandler, contentRuleHandler, zoneEditorHandler)
}

func NewBonusesPanel(state *drivers.State, handler handler_interfaces.IGuiHandler) *BonusesPanel {
	return bonuses_panel.NewBonusesPanel(state, handler)
}
