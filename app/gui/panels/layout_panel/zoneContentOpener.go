package layout_panel

import (
	"github.com/Tariomka/hommoe_custom_templates/app/gui/dialogs"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/internal/handlers/handler_interfaces"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
)

// zoneContentOpener opens the single-tier zone-content editor over the rows
// the state driver holds for one kind of zone. The dialog writes its rows back
// to the editor state as they change.
type zoneContentOpener struct {
	state              *drivers.State
	contentRuleHandler handler_interfaces.IZoneContentHandler
}

func newZoneContentOpener(
	state *drivers.State,
	contentRuleHandler handler_interfaces.IZoneContentHandler) *zoneContentOpener {
	return &zoneContentOpener{state: state, contentRuleHandler: contentRuleHandler}
}

func (this *zoneContentOpener) openPlayer() {
	this.state.GetDialogHost().Open(dialogs.NewZoneContentDialog(
		"Zone Content: Player", true, this.state.GetPlayerContentRows(), this.contentRuleHandler,
		this.state.GetDialogHost().Open, this.state.SetPlayerContentRows))
}

// openNeutral opens the editor for the neutral zones of one quality, the
// highest being the Hub.
func (this *zoneContentOpener) openNeutral(quality neutral_zone.Quality) {
	this.state.GetDialogHost().Open(dialogs.NewZoneContentDialog(
		getNeutralContentDialogTitle(quality), false, this.state.GetNeutralContentRows(quality),
		this.contentRuleHandler, this.state.GetDialogHost().Open,
		func(rows []editor_state_model.ZoneContentRow) { this.state.SetNeutralContentRows(quality, rows) }))
}

func getNeutralContentDialogTitle(quality neutral_zone.Quality) string {
	switch quality {
	case neutral_zone.QualityLowest:
		return "Zone Content: Lowest Neutral"
	case neutral_zone.QualityLow:
		return "Zone Content: Low Neutral"
	case neutral_zone.QualityMedium:
		return "Zone Content: Medium Neutral"
	case neutral_zone.QualityHigh:
		return "Zone Content: High Neutral"
	case neutral_zone.QualityHighest:
		return "Zone Content: Hub"
	case neutral_zone.QualityUnknown:
		fallthrough
	default:
		return ""
	}
}
