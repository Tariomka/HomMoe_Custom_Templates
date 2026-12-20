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

// difficultySection is the "Difficulty & Density" section.
type difficultySection struct {
	sldGuardRandom      widget.Float
	sldResourceDensity  widget.Float
	sldStructureDensity widget.Float
	sldNeutralStack     widget.Float
	sldBorderGuard      widget.Float
}

func newDifficultySection() *difficultySection {
	return &difficultySection{}
}

func (this *difficultySection) load(settings *editor_state_model.EditorState) {
	this.sldGuardRandom.Value = utils.Normalize(float32(settings.GuardRandomization), 0, 0.5)
	this.sldResourceDensity.Value = utils.Normalize(float32(settings.ResourceDensityPercent), 25, 200)
	this.sldStructureDensity.Value = utils.Normalize(float32(settings.StructureDensityPercent), 25, 200)
	this.sldNeutralStack.Value = utils.Normalize(float32(settings.NeutralStackStrengthPercent), 25, 200)
	this.sldBorderGuard.Value = utils.Normalize(float32(settings.BorderGuardStrengthPercent), 25, 200)
}

func (this *difficultySection) save(settings *editor_state_model.EditorState) {
	settings.GuardRandomization = float64(utils.Denormalize(this.sldGuardRandom.Value, 0, 0.5))
	settings.ResourceDensityPercent = utils.RoundedRange(this.sldResourceDensity.Value, 25, 200)
	settings.StructureDensityPercent = utils.RoundedRange(this.sldStructureDensity.Value, 25, 200)
	settings.NeutralStackStrengthPercent = utils.RoundedRange(this.sldNeutralStack.Value, 25, 200)
	settings.BorderGuardStrengthPercent = utils.RoundedRange(this.sldBorderGuard.Value, 25, 200)
}

func (this *difficultySection) getWidget(theme *material.Theme) layout.Widget {
	return widgets.NewSectionWidget(theme, "Difficulty & Density", []layout.Widget{
		widgets.NewSliderRowWidget(theme, "Resource density", constants.DefaultLabelWidth,
			&this.sldResourceDensity, utils.RoundedRangePercentFormatter(25, 200)),
		widgets.NewSliderRowWidget(theme, "Structure density", constants.DefaultLabelWidth,
			&this.sldStructureDensity, utils.RoundedRangePercentFormatter(25, 200)),
		widgets.NewSliderRowWidget(theme, "Neutral stack strength", constants.DefaultLabelWidth,
			&this.sldNeutralStack, utils.RoundedRangePercentFormatter(25, 200)),
		widgets.NewSliderRowWidget(theme, "Border guard strength", constants.DefaultLabelWidth,
			&this.sldBorderGuard, utils.RoundedRangePercentFormatter(25, 200)),
		widgets.NewSliderRowWidget(theme, "Guard randomization", constants.DefaultLabelWidth,
			&this.sldGuardRandom, utils.DenormalizeFormatter(0, 0.5)),
	})
}
