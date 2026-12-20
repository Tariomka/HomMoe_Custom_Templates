package generalPanel_test

import (
	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers"
	"github.com/brianvoe/gofakeit/v7"
)

// sectionCase names one group of General tab controls and moves every state
// value behind it away from its default.
type sectionCase struct {
	name   string
	change func(state *editor_state_model.EditorState)
}

func sectionCases() []sectionCase {
	victories := constants.GetVictoryConditionValues()
	return []sectionCase{
		{name: "WhenTemplateSettingsDiffer_TheyAreKept", change: func(state *editor_state_model.EditorState) {
			state.TemplateName = gofakeit.LetterN(12)
			state.PlayerCount = gofakeit.Number(3, 8)
			state.MapSize = gofakeit.RandomInt([]int{64, 80, 96, 112, 128, 144})
		}},
		{name: "WhenAnExperimentalMapSizeIsChosen_ItIsKept", change: func(state *editor_state_model.EditorState) {
			state.ExperimentalMapSizes = true
			state.MapSize = gofakeit.RandomInt([]int{256, 320, 400, 512})
		}},
		{name: "WhenHeroRestrictionsDiffer_TheyAreKept", change: func(state *editor_state_model.EditorState) {
			state.GameMode = constants.GetGameModes()[1]
			state.HeroCountMin = gofakeit.Number(5, 7)
			state.HeroCountMax = gofakeit.Number(9, 12)
			state.HeroCountIncrement = gofakeit.Number(2, 10)
		}},
		{name: "WhenExperienceRulesDiffer_TheyAreKept", change: func(state *editor_state_model.EditorState) {
			state.FactionLawXpPercent = gofakeit.Number(101, 200)
			state.AstrologyXpPercent = gofakeit.Number(25, 99)
		}},
		{name: "WhenVictoryConditionsDiffer_TheyAreKept", change: func(state *editor_state_model.EditorState) {
			state.VictoryCondition = victories.LostStartingCity.ID
			state.LostStartCity = true
			state.LostStartCityDay = gofakeit.Number(4, 30)
			state.LostStartHero = true
			state.CityHold = true
			state.CityHoldDays = gofakeit.Number(7, 30)
			state.GladiatorArena = true
			state.GladiatorArenaDaysDelayStart = gofakeit.Number(31, 60)
			state.GladiatorArenaCountDay = gofakeit.Number(4, 30)
		}},
		{name: "WhenTournamentOptionsDiffer_TheyAreKept", change: func(state *editor_state_model.EditorState) {
			state.VictoryCondition = victories.Tournament.ID
			state.Tournament = true
			state.TournamentFirstTournamentDay = gofakeit.Number(15, 30)
			state.TournamentInterval = gofakeit.Number(8, 30)
			state.TournamentPointsToWin = gofakeit.Number(3, 10)
			state.TournamentSaveArmy = false
		}},
	}
}

func newState() *drivers.State {
	return drivers.NewUIState(
		&test_helpers.TemplateHandlerMock{},
		test_helpers.NewFileSystemHandler(),
		test_helpers.NewRegenerationHandler(),
		false)
}

// overwriteState replaces the whole editor state the driver holds.
func overwriteState(state *drivers.State, replacement editor_state_model.EditorState) {
	state.UpdateState(func(current *editor_state_model.EditorState) { *current = replacement.Clone() })
}

// stateWith returns a driver whose state is the default one after change.
func stateWith(change func(state *editor_state_model.EditorState)) *drivers.State {
	state := newState()
	state.UpdateState(change)
	return state
}
