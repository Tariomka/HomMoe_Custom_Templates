package bonusesPanel_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWhenTheStateWasResetAfterLoading_SaveWritesTheLoadedListsBack(t *testing.T) {
	t.Parallel()
	for _, section := range sectionCases() {
		t.Run(section.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			state := newState()
			expected := state.GetStateData()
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
