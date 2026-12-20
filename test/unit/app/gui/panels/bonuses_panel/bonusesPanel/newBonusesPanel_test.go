package bonusesPanel_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWhenPanelIsCreated_ItTakesEveryListFromTheState(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newState()
	expected := state.GetStateData()
	for _, section := range sectionCases() {
		section.change(&expected)
	}
	overwriteState(state, expected)

	// Act
	panel := newPanel(state)

	// Assert
	state.Reset()
	panel.SaveToState()
	assert.Equal(t, expected, state.GetStateData())
}
