package generalPanel_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/panels/general_panel"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
)

func TestWhenTheStateChangesAfterCreation_LoadTakesTheNewValues(t *testing.T) {
	t.Parallel()
	for _, section := range sectionCases() {
		t.Run(section.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			state := newState()
			panel := general_panel.NewGeneralPanel(state)
			expected := state.GetStateData()
			section.change(&expected)
			overwriteState(state, expected)

			// Act
			panel.LoadFromState()

			// Assert
			state.Reset()
			panel.SaveToState()
			assert.Equal(t, expected, state.GetStateData())
		})
	}
}

func TestWhenTheVictoryConditionIsUnknown_TheStatusReportsTheReset(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newState()
	panel := general_panel.NewGeneralPanel(state)
	unknownVictory := gofakeit.LetterN(10)
	state.UpdateState(func(current *editor_state_model.EditorState) { current.VictoryCondition = unknownVictory })

	// Act
	panel.LoadFromState()

	// Assert
	message, _ := state.GetStatus()
	assert.Contains(t, message, "Unknown victory condition")
}

func TestWhenTheVictoryConditionIsUnknown_StandardIsSelected(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newState()
	panel := general_panel.NewGeneralPanel(state)
	state.UpdateState(func(current *editor_state_model.EditorState) {
		current.VictoryCondition = gofakeit.LetterN(10)
	})

	// Act
	panel.LoadFromState()

	// Assert
	panel.SaveToState()
	assert.Equal(t, constants.GetVictoryConditionValues().Standard.ID, state.GetStateData().VictoryCondition)
}

func TestWhenATournamentIsLoaded_ThePlayerCountShowsTwo(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newState()
	panel := general_panel.NewGeneralPanel(state)
	state.UpdateState(func(current *editor_state_model.EditorState) {
		current.Tournament = true
		current.PlayerCount = gofakeit.Number(3, 8)
	})

	// Act
	panel.LoadFromState()

	// Assert
	panel.SaveToState()
	assert.Equal(t, editor_state_model.TournamentPlayerCount, state.GetStateData().PlayerCount)
}
