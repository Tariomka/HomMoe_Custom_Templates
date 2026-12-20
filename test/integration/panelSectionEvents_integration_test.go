//go:build integration_test

package integration_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers/integration_common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests cover the tab sections no other window flow drives: a pointer
// gesture on one of their controls has to reach the editor state.

func TestWhenTheFactionLawSliderIsDraggedToItsEnd_TheStateHoldsItsMaximum(t *testing.T) {
	t.Parallel()
	// Arrange
	runner := integration_common.NewAppRunner(t)
	tab := integration_common.NewHandler(runner).ClickGeneralTab()

	// Act
	tab.DragFactionLawExperienceToMaximum()

	// Assert
	assert.Equal(t, 200, runner.CurrentState().FactionLawXpPercent)
}

func TestWhenThePlayerZoneSizeSliderIsDraggedToItsEnd_TheStateHoldsItsMaximum(t *testing.T) {
	t.Parallel()
	// Arrange
	runner := integration_common.NewAppRunner(t)
	tab := integration_common.NewHandler(runner).ClickLayoutAndZonesTab()

	// Act
	tab.DragPlayerZoneSizeToMaximum()

	// Assert
	assert.InDelta(t, 2.0, runner.CurrentState().PlayerZoneSize, 1e-6)
}

func TestWhenTheDefaultBonusIsConfirmed_TheStateHoldsIt(t *testing.T) {
	t.Parallel()
	// Arrange
	runner := integration_common.NewAppRunner(t)
	tab := integration_common.NewHandler(runner).ClickBonusesAndBansTab()

	// Act
	tab.AddDefaultBonus()

	// Assert
	assert.Equal(t,
		[]config.BonusPresetType{config.BonusTownPortalFree},
		bonusTypes(runner))
}

func TestWhenAnAddedBonusIsRemoved_TheStateHoldsNone(t *testing.T) {
	t.Parallel()
	// Arrange
	runner := integration_common.NewAppRunner(t)
	tab := integration_common.NewHandler(runner).ClickBonusesAndBansTab().AddDefaultBonus()
	require.Len(t, runner.CurrentState().Bonuses, 1)

	// Act
	tab.RemoveEntry(0)

	// Assert
	assert.Empty(t, runner.CurrentState().Bonuses)
}

func bonusTypes(runner *integration_common.AppRunner) []config.BonusPresetType {
	types := make([]config.BonusPresetType, 0)
	for _, bonus := range runner.CurrentState().Bonuses {
		types = append(types, bonus.PresetType)
	}

	return types
}
