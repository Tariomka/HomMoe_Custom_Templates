package general_panel

import (
	"fmt"

	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/components"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/utils"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
)

// victoryConditionsSection is the "Conditions" section: the victory condition
// and the rule options it offers.
type victoryConditionsSection struct {
	victorySelector *components.DropdownSelector

	checkLostStartCity widget.Bool
	lostCityDayCount   widget.Float

	checkLostStartHero widget.Bool

	checkCityHold     widget.Bool
	cityHoldDaysCount widget.Float

	checkGladiatorArena widget.Bool
	gladiatorDelayCount widget.Float
	gladiatorDayCount   widget.Float

	checkTournament         widget.Bool
	tournamentDayCount      widget.Float
	tournamentIntervalCount widget.Float
	tournamentPointsCount   widget.Float
	checkTournamentSaveArmy widget.Bool

	state *drivers.State
}

func newVictoryConditionsSection(state *drivers.State) *victoryConditionsSection {
	return &victoryConditionsSection{
		victorySelector: components.NewDropdownSelector(func() []string {
			labels := make([]string, 0)
			for _, victory := range constants.GetVictoryConditionList() {
				labels = append(labels, victory.Label)
			}
			return labels
		}()),
		state: state,
	}
}

func (this *victoryConditionsSection) load(settings *editor_state_model.EditorState) {
	victory, victoryKnown := constants.GetVictoryCondition(settings.VictoryCondition)
	if !victoryKnown {
		victory = constants.GetVictoryConditionValues().Standard
		this.state.SetStatus(
			fmt.Sprintf("Unknown victory condition %q in file - reset to Standard.", settings.VictoryCondition),
			false)
	}
	this.victorySelector.SelectByName(victory.Label)

	this.checkLostStartCity.Value = settings.LostStartCity
	this.lostCityDayCount.Value = utils.Normalize(float32(settings.LostStartCityDay), 1, 30)

	this.checkLostStartHero.Value = settings.LostStartHero

	this.checkCityHold.Value = settings.CityHold
	this.cityHoldDaysCount.Value = utils.Normalize(float32(settings.CityHoldDays), 1, 30)

	this.checkGladiatorArena.Value = settings.GladiatorArena
	this.gladiatorDelayCount.Value = utils.Normalize(float32(settings.GladiatorArenaDaysDelayStart), 1, 60)
	this.gladiatorDayCount.Value = utils.Normalize(float32(settings.GladiatorArenaCountDay), 1, 30)

	this.checkTournament.Value = settings.Tournament
	this.tournamentDayCount.Value = utils.Normalize(float32(settings.TournamentFirstTournamentDay), 3, 30)
	this.tournamentIntervalCount.Value = utils.Normalize(float32(settings.TournamentInterval), 3, 30)
	this.tournamentPointsCount.Value = utils.Normalize(float32(settings.TournamentPointsToWin), 1, 10)
	this.checkTournamentSaveArmy.Value = settings.TournamentSaveArmy
}

func (this *victoryConditionsSection) save(settings *editor_state_model.EditorState) {
	settings.VictoryCondition = this.getCurrentVictoryCondition().ID

	settings.LostStartCity = this.checkLostStartCity.Value
	settings.LostStartCityDay = utils.RoundedRange(this.lostCityDayCount.Value, 1, 30)

	settings.LostStartHero = this.checkLostStartHero.Value

	settings.CityHold = this.checkCityHold.Value || this.isHoldCity()
	settings.CityHoldDays = utils.RoundedRange(this.cityHoldDaysCount.Value, 1, 30)

	settings.GladiatorArena = this.checkGladiatorArena.Value
	settings.GladiatorArenaDaysDelayStart = utils.RoundedRange(this.gladiatorDelayCount.Value, 1, 60)
	settings.GladiatorArenaCountDay = utils.RoundedRange(this.gladiatorDayCount.Value, 1, 30)

	settings.Tournament = this.checkTournament.Value || this.isTournament()
	settings.TournamentFirstTournamentDay = utils.RoundedRange(this.tournamentDayCount.Value, 3, 30)
	settings.TournamentInterval = utils.RoundedRange(this.tournamentIntervalCount.Value, 3, 30)
	settings.TournamentPointsToWin = utils.RoundedRange(this.tournamentPointsCount.Value, 1, 10)
	settings.TournamentSaveArmy = this.checkTournamentSaveArmy.Value
}

func (this *victoryConditionsSection) getWidget(theme *material.Theme) layout.Widget {
	return widgets.NewSectionWidget(theme, "Conditions", []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(0.5, widgets.NewLabeledRowWidget(
					theme, "Victory", constants.DefaultLabelWidth,
					this.victorySelector.GetWidget(theme))),
				widgets.NewDefaultWidgetSpacer(),
				layout.Flexed(0.5, this.getConditionOptionsWidget(theme)))
		},
	})
}

func (this *victoryConditionsSection) getConditionOptionsWidget(theme *material.Theme) layout.Widget {
	children := []layout.FlexChild{}
	if this.isTournament() {
		children = this.getTournamentOptionsRigidWidgets(theme)
	} else {
		children = this.getNonTournamentOptionsRigidWidgets(theme)
	}

	return func(gtx layout.Context) layout.Dimensions {
		this.updateConditionOptions()
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	}
}

func (this *victoryConditionsSection) getTournamentOptionsRigidWidgets(theme *material.Theme) []layout.FlexChild {
	return []layout.FlexChild{
		layout.Rigid(widgets.NewLabeledCheckboxRowWidget(theme, &this.checkTournament, "Enable tournament")),
		layout.Rigid(widgets.NewSliderRowWidget(theme, "First tournament day", constants.DefaultLabelWidth,
			&this.tournamentDayCount, utils.RoundedRangeFormatter(3, 30))),
		layout.Rigid(widgets.NewSliderRowWidget(theme, "Interval (days)", constants.DefaultLabelWidth,
			&this.tournamentIntervalCount, utils.RoundedRangeFormatter(3, 30))),
		layout.Rigid(widgets.NewSliderRowWidget(theme, "Points to win", constants.DefaultLabelWidth,
			&this.tournamentPointsCount, utils.RoundedRangeFormatter(1, 10))),
		layout.Rigid(widgets.NewLabeledCheckboxRowWidget(theme,
			&this.checkTournamentSaveArmy, "Save army between rounds")),
	}
}

func (this *victoryConditionsSection) getNonTournamentOptionsRigidWidgets(theme *material.Theme) []layout.FlexChild {
	return []layout.FlexChild{
		layout.Rigid(widgets.NewLabeledCheckboxRowWidget(theme,
			&this.checkLostStartCity, "Lose if start city is captured")),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !this.checkLostStartCity.Value {
				return layout.Dimensions{}
			}

			return widgets.NewSliderRowWidget(theme, "Grace period (days)", constants.DefaultLabelWidth,
				&this.lostCityDayCount, utils.RoundedRangeFormatter(1, 30))(gtx)
		}),
		layout.Rigid(widgets.NewLabeledCheckboxRowWidget(theme,
			&this.checkLostStartHero, "Lose if start hero is killed")),
		layout.Rigid(widgets.NewLabeledCheckboxRowWidget(theme, &this.checkCityHold, "Win if you hold a target city")),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !this.checkCityHold.Value && !this.isHoldCity() {
				return layout.Dimensions{}
			}

			return widgets.NewSliderRowWidget(theme, "Days to hold", constants.DefaultLabelWidth,
				&this.cityHoldDaysCount, utils.RoundedRangeFormatter(1, 30))(gtx)
		}),
		layout.Rigid(widgets.NewLabeledCheckboxRowWidget(theme, &this.checkGladiatorArena, "Enable gladiator arena")),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !this.checkGladiatorArena.Value {
				return layout.Dimensions{}
			}

			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(widgets.NewSliderRowWidget(theme, "Days delay start", constants.DefaultLabelWidth,
					&this.gladiatorDelayCount, utils.RoundedRangeFormatter(1, 60))),
				layout.Rigid(widgets.NewSliderRowWidget(theme, "Count days", constants.DefaultLabelWidth,
					&this.gladiatorDayCount, utils.RoundedRangeFormatter(1, 30))))
		}),
	}
}

func (this *victoryConditionsSection) updateConditionOptions() {
	if this.victorySelector.WasUpdated {
		this.checkTournament.Value = false
		this.checkCityHold.Value = false
		this.checkGladiatorArena.Value = false
		this.checkLostStartCity.Value = false
		this.checkLostStartHero.Value = false
	}

	victoryConditions := constants.GetVictoryConditionValues()
	switch this.getCurrentVictoryCondition() {
	case victoryConditions.Standard:
		break
	case victoryConditions.LostStartingCity:
		this.checkLostStartCity.Value = true
	case victoryConditions.GuardianArena:
		this.checkGladiatorArena.Value = true
		this.checkLostStartHero.Value = true
	case victoryConditions.HoldCity:
		this.checkCityHold.Value = true
	case victoryConditions.Tournament:
		this.checkTournament.Value = true
	}
}

func (this *victoryConditionsSection) getCurrentVictoryCondition() constants.Victory {
	return constants.GetVictoryConditionList()[this.victorySelector.GetSelectedIndex()]
}

func (this *victoryConditionsSection) isHoldCity() bool {
	return this.getCurrentVictoryCondition() == constants.GetVictoryConditionValues().HoldCity
}

func (this *victoryConditionsSection) isTournament() bool {
	return this.getCurrentVictoryCondition() == constants.GetVictoryConditionValues().Tournament
}

func (this *victoryConditionsSection) isPlayerCountLocked() bool {
	return this.checkTournament.Value || this.isTournament()
}
