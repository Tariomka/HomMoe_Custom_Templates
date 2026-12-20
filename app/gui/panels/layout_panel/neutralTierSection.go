package layout_panel

import (
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/utils"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
)

// neutralTierSection is one advanced neutral-tier sub-section: the zone-count
// sliders, the per-tier castles-per-zone slider, and the button that opens the
// tier's zone-content editor. The enclosing section decides which editor state
// fields its three values belong to.
type neutralTierSection struct {
	title   string
	quality neutral_zone.Quality

	sldNoCastle       widget.Float
	sldWithCastle     widget.Float
	sldCastlesPerZone widget.Float
	btnContent        widget.Clickable
}

func newNeutralTierSection(title string, quality neutral_zone.Quality) *neutralTierSection {
	return &neutralTierSection{title: title, quality: quality}
}

func (this *neutralTierSection) load(noCastleCount, withCastleCount, castlesPerZone int) {
	this.sldNoCastle.Value = utils.Normalize(float32(noCastleCount), 0, 8)
	this.sldWithCastle.Value = utils.Normalize(float32(withCastleCount), 0, 8)
	this.sldCastlesPerZone.Value = utils.Normalize(float32(castlesPerZone), 1, 4)
}

func (this *neutralTierSection) getValues() (noCastleCount, withCastleCount, castlesPerZone int) {
	return utils.RoundedRange(this.sldNoCastle.Value, 0, 8),
		utils.RoundedRange(this.sldWithCastle.Value, 0, 8),
		utils.RoundedRange(this.sldCastlesPerZone.Value, 1, 4)
}

func (this *neutralTierSection) getWidget(theme *material.Theme) layout.Widget {
	return widgets.NewSectionWidget(theme, this.title, []layout.Widget{
		widgets.NewSliderRowWidget(theme, "No castle", constants.DefaultLabelWidthShort,
			&this.sldNoCastle, utils.RoundedRangeFormatter(0, 8)),
		widgets.NewSliderRowWidget(theme, "With castle", constants.DefaultLabelWidthShort,
			&this.sldWithCastle, utils.RoundedRangeFormatter(0, 8)),
		widgets.NewSliderRowWidget(theme, "Neutral castles per zone", constants.DefaultLabelWidth,
			&this.sldCastlesPerZone, utils.RoundedRangeFormatter(1, 4)),
		widgets.NewBrightButtonLargeWidget(theme, "Edit zone content...", &this.btnContent, false),
	})
}

func (this *neutralTierSection) isContentClicked(gtx layout.Context) bool {
	return this.btnContent.Clicked(gtx)
}
