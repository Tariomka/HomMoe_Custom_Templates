package layout_panel

import (
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/utils"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
)

// connectivitySection is the "Connectivity" section: roads, portals, player
// isolation, castle factions, footholds and abandoned outposts.
type connectivitySection struct {
	chkRoads               widget.Bool
	chkPortals             widget.Bool
	sldMaxPortals          widget.Float
	chkFootholds           widget.Bool
	sldRemoteFootholds     widget.Float
	chkPlayerIsolation     widget.Bool
	chkMatchPlayerFactions widget.Bool
	chkAbandonedOutposts   widget.Bool
	sldAbandonedOutposts   widget.Float
}

func newConnectivitySection() *connectivitySection {
	return &connectivitySection{}
}

func (this *connectivitySection) load(settings *editor_state_model.EditorState) {
	this.chkRoads.Value = settings.GenerateRoads
	this.chkPortals.Value = settings.RandomPortals
	this.sldMaxPortals.Value = utils.Normalize(float32(settings.MaxPortalConnections), 1, 32)
	this.chkFootholds.Value = settings.SpawnRemoteFootholds
	this.sldRemoteFootholds.Value = utils.Normalize(float32(settings.RemoteFootholdCount), 0, 4)
	this.chkPlayerIsolation.Value = settings.NoDirectPlayerConn
	this.chkMatchPlayerFactions.Value = settings.MatchPlayerCastleFactions
	this.chkAbandonedOutposts.Value = settings.SpawnAbandonedOutposts
	this.sldAbandonedOutposts.Value = utils.Normalize(float32(settings.AbandonedOutpostCount), 0, 4)
}

func (this *connectivitySection) save(settings *editor_state_model.EditorState) {
	settings.GenerateRoads = this.chkRoads.Value
	settings.RandomPortals = this.chkPortals.Value
	settings.MaxPortalConnections = utils.RoundedRange(this.sldMaxPortals.Value, 1, 32)
	settings.SpawnRemoteFootholds = this.chkFootholds.Value
	settings.RemoteFootholdCount = utils.RoundedRange(this.sldRemoteFootholds.Value, 0, 4)
	settings.NoDirectPlayerConn = this.chkPlayerIsolation.Value
	settings.MatchPlayerCastleFactions = this.chkMatchPlayerFactions.Value
	settings.SpawnAbandonedOutposts = this.chkAbandonedOutposts.Value
	settings.AbandonedOutpostCount = utils.RoundedRange(this.sldAbandonedOutposts.Value, 0, 4)
}

func (this *connectivitySection) getWidget(theme *material.Theme) layout.Widget {
	return widgets.NewSectionWidget(theme, "Connectivity", []layout.Widget{
		widgets.NewLabeledCheckboxRowWidget(theme, &this.chkRoads, "Generate roads between zones"),
		widgets.NewLabeledCheckboxRowWidget(theme, &this.chkPortals, "Random portals (instead of fixed connections)"),
		func(gtx layout.Context) layout.Dimensions {
			if !this.chkPortals.Value {
				return layout.Dimensions{}
			}

			return widgets.NewSliderRowWidget(theme, "Max portal connections", constants.DefaultLabelWidth,
				&this.sldMaxPortals, utils.RoundedRangeFormatter(1, 32))(gtx)
		},
		widgets.NewLabeledCheckboxRowWidget(theme, &this.chkPlayerIsolation,
			"Disallow direct player-to-player connections"),
		widgets.NewLabeledCheckboxRowWidget(theme, &this.chkMatchPlayerFactions, "Match player castle factions"),
		widgets.NewLabeledCheckboxRowWidget(theme, &this.chkFootholds, "Spawn remote footholds"),
		func(gtx layout.Context) layout.Dimensions {
			if !this.chkFootholds.Value {
				return layout.Dimensions{}
			}

			return widgets.NewSliderRowWidget(theme, "Remote footholds", constants.DefaultLabelWidth,
				&this.sldRemoteFootholds, utils.RoundedRangeFormatter(0, 4))(gtx)
		},
		widgets.NewLabeledCheckboxRowWidget(theme, &this.chkAbandonedOutposts,
			"Spawn abandoned outposts alongside neutral castles"),
		func(gtx layout.Context) layout.Dimensions {
			if !this.chkAbandonedOutposts.Value {
				return layout.Dimensions{}
			}

			return widgets.NewSliderRowWidget(theme, "Abandoned outposts", constants.DefaultLabelWidth,
				&this.sldAbandonedOutposts, utils.RoundedRangeFormatter(0, 4))(gtx)
		},
	})
}
