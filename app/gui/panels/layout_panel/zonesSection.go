package layout_panel

import (
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/utils"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
)

// zonesSection is the "Zones" section: the player castles, the player zone
// content, and the neutral zones either as one total or, under advanced zone
// control, split into the four tiers and the Hub.
type zonesSection struct {
	sldPlayerOwnedCastles widget.Float
	sldPlayerCastles      widget.Float
	btnPlayerContent      widget.Clickable

	chkAdvancedZones  widget.Bool
	sldNeutralCount   widget.Float
	sldNeutralCastles widget.Float

	lowest *neutralTierSection
	low    *neutralTierSection
	medium *neutralTierSection
	high   *neutralTierSection
	hub    *hubTierSection

	contentOpener *zoneContentOpener
}

func newZonesSection(state *drivers.State, contentOpener *zoneContentOpener) *zonesSection {
	return &zonesSection{
		lowest:        newNeutralTierSection("Lowest tier", neutral_zone.QualityLowest),
		low:           newNeutralTierSection("Low tier", neutral_zone.QualityLow),
		medium:        newNeutralTierSection("Medium tier", neutral_zone.QualityMedium),
		high:          newNeutralTierSection("High tier", neutral_zone.QualityHigh),
		hub:           newHubTierSection(state),
		contentOpener: contentOpener,
	}
}

func (this *zonesSection) load(settings *editor_state_model.EditorState) {
	this.chkAdvancedZones.Value = settings.AdvancedMode
	this.sldNeutralCount.Value = utils.Normalize(float32(settings.NeutralZoneCount), 0, 16)
	this.sldPlayerOwnedCastles.Value = utils.Normalize(float32(settings.PlayerOwnedCastles), 0, 4)
	this.sldPlayerCastles.Value = utils.Normalize(float32(settings.PlayerZoneCastles), 0, 4)
	this.sldNeutralCastles.Value = utils.Normalize(float32(settings.NeutralZoneCastles), 0, 4)

	this.lowest.load(settings.NeutralLowestNoCastleCount, settings.NeutralLowestCastleCount,
		settings.NeutralLowestCastlesPerZone)
	this.low.load(settings.NeutralLowNoCastleCount, settings.NeutralLowCastleCount,
		settings.NeutralLowCastlesPerZone)
	this.medium.load(settings.NeutralMediumNoCastleCount, settings.NeutralMediumCastleCount,
		settings.NeutralMediumCastlesPerZone)
	this.high.load(settings.NeutralHighNoCastleCount, settings.NeutralHighCastleCount,
		settings.NeutralHighCastlesPerZone)
	this.hub.load(settings)
}

func (this *zonesSection) save(settings *editor_state_model.EditorState) {
	settings.AdvancedMode = this.chkAdvancedZones.Value
	settings.NeutralZoneCount = utils.RoundedRange(this.sldNeutralCount.Value, 0, 16)
	settings.PlayerOwnedCastles = utils.RoundedRange(this.sldPlayerOwnedCastles.Value, 0, 4)
	settings.PlayerZoneCastles = utils.RoundedRange(this.sldPlayerCastles.Value, 0, 4)
	settings.NeutralZoneCastles = utils.RoundedRange(this.sldNeutralCastles.Value, 0, 4)

	settings.NeutralLowestNoCastleCount, settings.NeutralLowestCastleCount,
		settings.NeutralLowestCastlesPerZone = this.lowest.getValues()
	settings.NeutralLowNoCastleCount, settings.NeutralLowCastleCount,
		settings.NeutralLowCastlesPerZone = this.low.getValues()
	settings.NeutralMediumNoCastleCount, settings.NeutralMediumCastleCount,
		settings.NeutralMediumCastlesPerZone = this.medium.getValues()
	settings.NeutralHighNoCastleCount, settings.NeutralHighCastleCount,
		settings.NeutralHighCastlesPerZone = this.high.getValues()
	this.hub.save(settings)
}

func (this *zonesSection) getWidget(theme *material.Theme) layout.Widget {
	return widgets.NewSectionWidget(theme, "Zones", []layout.Widget{
		widgets.NewSliderRowWidget(theme, "Player Owned castles per zone", constants.DefaultLabelWidthLong,
			&this.sldPlayerOwnedCastles, utils.RoundedRangeFormatter(0, 4)),
		widgets.NewSliderRowWidget(theme, "Player Unclaimed castles per zone", constants.DefaultLabelWidthLong,
			&this.sldPlayerCastles, utils.RoundedRangeFormatter(0, 4)),
		widgets.NewBrightButtonLargeWidget(theme, "Edit player zone content...", &this.btnPlayerContent, false),
		widgets.NewLabeledCheckboxRowWidget(theme, &this.chkAdvancedZones,
			"Advanced zone control (split lowest / low / medium / high tiers)"),
		func(gtx layout.Context) layout.Dimensions {
			if !this.chkAdvancedZones.Value {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(
						widgets.NewSliderRowWidget(theme, "Total neutral zones", constants.DefaultLabelWidthLong,
							&this.sldNeutralCount, utils.RoundedRangeFormatter(0, 16))),
					layout.Rigid(
						widgets.NewSliderRowWidget(theme, "Neutral castles per zone", constants.DefaultLabelWidthLong,
							&this.sldNeutralCastles, utils.RoundedRangeFormatter(0, 4))))
			}

			return this.getAdvancedZonesWidget(theme)(gtx)
		},
	})
}

// handleClicks opens the single-tier zone-content editor for whichever
// "Edit zone content..." button was clicked this frame. The first button that
// fired wins; the ones after it are not polled.
func (this *zonesSection) handleClicks(gtx layout.Context) {
	switch {
	case this.btnPlayerContent.Clicked(gtx):
		this.contentOpener.openPlayer()
	case this.lowest.isContentClicked(gtx):
		this.contentOpener.openNeutral(this.lowest.quality)
	case this.low.isContentClicked(gtx):
		this.contentOpener.openNeutral(this.low.quality)
	case this.medium.isContentClicked(gtx):
		this.contentOpener.openNeutral(this.medium.quality)
	case this.high.isContentClicked(gtx):
		this.contentOpener.openNeutral(this.high.quality)
	case this.hub.isContentClicked(gtx):
		this.contentOpener.openNeutral(neutral_zone.QualityHighest)
	}
}

func (this *zonesSection) getAdvancedZonesWidget(theme *material.Theme) layout.Widget {
	return widgets.NewSectionWidget(theme, "Advanced options", []layout.Widget{
		this.lowest.getWidget(theme),
		this.low.getWidget(theme),
		this.medium.getWidget(theme),
		this.high.getWidget(theme),
		this.hub.getWidget(theme),
	})
}
