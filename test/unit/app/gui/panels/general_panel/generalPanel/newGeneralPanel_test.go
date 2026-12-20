package generalPanel_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/app/gui/panels/general_panel"
	"github.com/stretchr/testify/assert"
)

func TestWhenPanelIsCreated_ItTakesEverySectionFromTheState(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newState()
	expected := state.GetStateData()
	for _, section := range sectionCases()[:5] {
		section.change(&expected)
	}
	overwriteState(state, expected)

	// Act
	panel := general_panel.NewGeneralPanel(state)

	// Assert
	state.Reset()
	panel.SaveToState()
	assert.Equal(t, expected, state.GetStateData())
}
