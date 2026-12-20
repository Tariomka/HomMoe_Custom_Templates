package general_panel

import (
	"slices"

	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/components"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/utils"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/registry"
)

// heroRestrictionsSection is the "Hero Restrictions" section: the game mode
// and the hero counts it allows.
type heroRestrictionsSection struct {
	gameMode               *components.SegmentButtonGroup
	heroMinimumCount       widget.Float
	heroMaximumCount       widget.Float
	heroIncrementPerCastle widget.Float
}

func newHeroRestrictionsSection() *heroRestrictionsSection {
	return &heroRestrictionsSection{gameMode: components.NewSegmentButtonGroup(registry.GetGameModeList())}
}

func (this *heroRestrictionsSection) load(settings *editor_state_model.EditorState) {
	gameModeIndex := max(slices.Index(constants.GetGameModes(), settings.GameMode), 0)
	this.gameMode.SetSelectedIndex(gameModeIndex)
	this.heroMinimumCount.Value = utils.Normalize(float32(settings.HeroCountMin), 1, 12)
	this.heroMaximumCount.Value = utils.Normalize(float32(settings.HeroCountMax), 1, 12)
	this.heroIncrementPerCastle.Value = utils.Normalize(float32(settings.HeroCountIncrement), 1, 10)
}

func (this *heroRestrictionsSection) save(settings *editor_state_model.EditorState) {
	settings.GameMode = constants.GetGameModes()[this.gameMode.GetSelectedIndex()]
	settings.HeroCountMin = utils.RoundedRange(this.heroMinimumCount.Value, 1, 12)
	settings.HeroCountMax = max(utils.RoundedRange(this.heroMaximumCount.Value, 1, 12), settings.HeroCountMin)
	settings.HeroCountIncrement = utils.RoundedRange(this.heroIncrementPerCastle.Value, 1, 10)
}

func (this *heroRestrictionsSection) getWidget(theme *material.Theme) layout.Widget {
	widgetList := []layout.Widget{
		widgets.NewLabeledRowWidget(theme, "Game mode", constants.DefaultLabelWidth, this.gameMode.GetWidget(theme)),
	}

	if !this.isSingleHero() {
		widgetList = append(widgetList,
			widgets.NewSliderRowWidget(theme, "Hero count min", constants.DefaultLabelWidth,
				&this.heroMinimumCount, utils.RoundedRangeFormatter(1, 12)),
			widgets.NewSliderRowWidget(theme, "Hero count max", constants.DefaultLabelWidth,
				&this.heroMaximumCount, utils.RoundedRangeFormatter(1, 12)),
			widgets.NewSliderRowWidget(theme, "Increment", constants.DefaultLabelWidth,
				&this.heroIncrementPerCastle, utils.RoundedRangeFormatter(1, 10)))
	}

	return widgets.NewSectionWidget(theme, "Hero Restrictions", widgetList)
}

func (this *heroRestrictionsSection) isSingleHero() bool {
	return this.gameMode.GetSelectedIndex() == 1
}
