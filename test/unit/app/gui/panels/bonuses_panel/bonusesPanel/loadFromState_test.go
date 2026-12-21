package bonusesPanel_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWhenTheStateChangesAfterCreation_LoadTakesTheNewLists(t *testing.T) {
	t.Parallel()
	for _, section := range sectionCases() {
		t.Run(section.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			state := newState()
			panel := newPanel(state)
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

func TestWhenTheListsWereCleared_LoadDropsThePreviousEntries(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newState()
	populated := state.GetStateData()
	for _, section := range sectionCases() {
		section.change(&populated)
	}
	overwriteState(state, populated)
	panel := newPanel(state)
	state.Reset()
	expected := state.GetStateData()

	// Act
	panel.LoadFromState()

	// Assert
	panel.SaveToState()
	assert.Equal(t, expected, state.GetStateData())
}
