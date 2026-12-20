package layoutPanel_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWhenTheStateChangesAfterCreation_LoadTakesTheNewValues(t *testing.T) {
	t.Parallel()
	for _, section := range sectionCases() {
		t.Run(section.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			state := newState()
			panel := newPanel(state)
			expected := settledDefaults()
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
