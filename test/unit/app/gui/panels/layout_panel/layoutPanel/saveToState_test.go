package layoutPanel_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWhenTheStateWasResetAfterLoading_SaveWritesTheLoadedValuesBack(t *testing.T) {
	t.Parallel()
	for _, section := range sectionCases() {
		t.Run(section.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			state := newState()
			expected := settledDefaults()
			section.change(&expected)
			overwriteState(state, expected)
			panel := newPanel(state)
			state.Reset()

			// Act
			panel.SaveToState()

			// Assert
			assert.Equal(t, expected, state.GetStateData())
		})
	}
}

func TestWhenTheDefaultStateIsSavedTwice_TheSecondSaveChangesNothing(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newState()
	panel := newPanel(state)
	panel.SaveToState()
	expected := state.GetStateData()

	// Act
	panel.SaveToState()

	// Assert
	assert.Equal(t, expected, state.GetStateData())
}
