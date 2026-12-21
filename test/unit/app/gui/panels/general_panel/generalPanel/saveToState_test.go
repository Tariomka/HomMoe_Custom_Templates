package generalPanel_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/panels/general_panel"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
)

func TestWhenTheStateWasResetAfterLoading_SaveWritesTheLoadedValuesBack(t *testing.T) {
	t.Parallel()
	for _, section := range sectionCases() {
		t.Run(section.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			state := newState()
			expected := state.GetStateData()
			section.change(&expected)
			overwriteState(state, expected)
			panel := general_panel.NewGeneralPanel(state)
			state.Reset()

			// Act
			panel.SaveToState()

			// Assert
			assert.Equal(t, expected, state.GetStateData())
		})
	}
}

func TestWhenTheTemplateNameHasSurroundingSpaces_ItIsSavedTrimmed(t *testing.T) {
	t.Parallel()
	// Arrange
	name := gofakeit.LetterN(10)
	state := stateWith(func(current *editor_state_model.EditorState) { current.TemplateName = "  " + name + "  " })
	panel := general_panel.NewGeneralPanel(state)

	// Act
	panel.SaveToState()

	// Assert
	assert.Equal(t, name, state.GetStateData().TemplateName)
}

func TestWhenTheHeroMaximumIsBelowTheMinimum_TheMaximumIsRaisedToIt(t *testing.T) {
	t.Parallel()
	// Arrange
	minimum := gofakeit.Number(7, 12)
	state := stateWith(func(current *editor_state_model.EditorState) {
		current.HeroCountMin = minimum
		current.HeroCountMax = gofakeit.Number(1, 6)
	})
	panel := general_panel.NewGeneralPanel(state)

	// Act
	panel.SaveToState()

	// Assert
	assert.Equal(t, minimum, state.GetStateData().HeroCountMax)
}

func TestWhenTheVictoryIsHoldCity_CityHoldIsSavedEnabled(t *testing.T) {
	t.Parallel()
	// Arrange
	state := stateWith(func(current *editor_state_model.EditorState) {
		current.VictoryCondition = constants.GetVictoryConditionValues().HoldCity.ID
	})
	panel := general_panel.NewGeneralPanel(state)

	// Act
	panel.SaveToState()

	// Assert
	assert.True(t, state.GetStateData().CityHold)
}

func TestWhenTheVictoryIsTournament_TournamentIsSavedEnabled(t *testing.T) {
	t.Parallel()
	// Arrange
	state := stateWith(func(current *editor_state_model.EditorState) {
		current.VictoryCondition = constants.GetVictoryConditionValues().Tournament.ID
	})
	panel := general_panel.NewGeneralPanel(state)

	// Act
	panel.SaveToState()

	// Assert
	assert.True(t, state.GetStateData().Tournament)
}

func TestWhenTheVictoryIsTournament_ThePlayerCountIsSavedAsTwo(t *testing.T) {
	t.Parallel()
	// Arrange
	state := stateWith(func(current *editor_state_model.EditorState) {
		current.VictoryCondition = constants.GetVictoryConditionValues().Tournament.ID
		current.PlayerCount = gofakeit.Number(3, 8)
	})
	panel := general_panel.NewGeneralPanel(state)

	// Act
	panel.SaveToState()

	// Assert
	assert.Equal(t, editor_state_model.TournamentPlayerCount, state.GetStateData().PlayerCount)
}
