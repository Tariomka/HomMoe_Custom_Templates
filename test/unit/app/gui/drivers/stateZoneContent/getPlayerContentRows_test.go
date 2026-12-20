package stateZoneContent_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/stretchr/testify/assert"
)

func TestWhenPlayerRowsExist_GetReturnsThem(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newPopulatedState()
	expected := contentListsOf(state).Player

	// Act
	actual := state.GetPlayerContentRows()

	// Assert
	assert.Equal(t, expected, actual)
}

func TestWhenThereAreNoPlayerRows_GetReturnsNone(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newState()
	state.UpdateState(func(settings *editor_state_model.EditorState) { settings.PlayerZoneContentRows = nil })

	// Act
	actual := state.GetPlayerContentRows()

	// Assert
	assert.Empty(t, actual)
}

func TestWhenAReturnedPlayerRowIsChanged_TheStateKeepsItsOwn(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newPopulatedState()
	expected := contentListsOf(state).Player
	returned := state.GetPlayerContentRows()

	// Act
	returned[0].Sid += "-changed"

	// Assert
	assert.Equal(t, expected, contentListsOf(state).Player)
}

func TestWhenAReturnedPlayerRuleFlagIsChanged_TheStateKeepsItsOwn(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newPopulatedState()
	returned := state.GetPlayerContentRows()

	// Act
	*returned[0].Rules[0].IsGuarded = false

	// Assert
	assert.True(t, *contentListsOf(state).Player[0].Rules[0].IsGuarded)
}
