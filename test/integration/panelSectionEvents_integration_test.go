//go:build integration_test

package integration_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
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

// The Bonuses & Bans lists save themselves on the frame a change happens. The
// next frame would save them anyway, so these tests read the state before it.

func TestWhenTheDefaultBonusIsConfirmed_TheStateHoldsItAtOnce(t *testing.T) {
	t.Parallel()
	// Arrange
	runner := integration_common.NewAppRunner(t)
	tab := integration_common.NewHandler(runner).ClickBonusesAndBansTab().Unsettled()

	// Act
	tab.AddDefaultBonus()

	// Assert
	assert.Equal(t,
		[]config.BonusPresetType{config.BonusTownPortalFree},
		bonusTypes(runner))
}

func TestWhenAnAddedBonusIsRemoved_TheStateDropsItAtOnce(t *testing.T) {
	t.Parallel()
	// Arrange
	runner := integration_common.NewAppRunner(t)
	tab := integration_common.NewHandler(runner).ClickBonusesAndBansTab().AddDefaultBonus()
	require.Len(t, runner.CurrentState().Bonuses, 1)

	// Act
	tab.Unsettled().RemoveEntry(0)

	// Assert
	assert.Empty(t, runner.CurrentState().Bonuses)
}

func TestWhenAnItemIsBanned_TheStateHoldsItAtOnce(t *testing.T) {
	t.Parallel()
	// Arrange
	item := constants.GetBannableItemsWithExclusions(nil)[0].Sid
	runner := integration_common.NewAppRunner(t)
	tab := integration_common.NewHandler(runner).ClickBonusesAndBansTab().Unsettled()

	// Act
	tab.BanItem(item)

	// Assert
	assert.Equal(t, []config.BanEntry{{Sid: item}}, runner.CurrentState().BannedItems)
}

func TestWhenABannedItemIsRemoved_TheStateDropsItAtOnce(t *testing.T) {
	t.Parallel()
	// Arrange
	runner := integration_common.NewAppRunner(t)
	tab := integration_common.NewHandler(runner).ClickBonusesAndBansTab().
		BanItem(constants.GetBannableItemsWithExclusions(nil)[0].Sid)
	require.Len(t, runner.CurrentState().BannedItems, 1)

	// Act
	tab.Unsettled().RemoveEntry(0)

	// Assert
	assert.Empty(t, runner.CurrentState().BannedItems)
}

func TestWhenASpellIsBanned_TheStateHoldsItAtOnce(t *testing.T) {
	t.Parallel()
	// Arrange
	spell := constants.GetKnownSpellsWithExclusions(nil)[0].Sid
	runner := integration_common.NewAppRunner(t)
	tab := integration_common.NewHandler(runner).ClickBonusesAndBansTab().Unsettled()

	// Act
	tab.BanSpell(spell)

	// Assert
	assert.Equal(t, []config.BanEntry{{Sid: spell}}, runner.CurrentState().BannedMagics)
}

func TestWhenAGuardValueIsOverridden_TheStateHoldsItAtOnce(t *testing.T) {
	t.Parallel()
	// Arrange
	override := constants.GetValueOverrideSidsWithExclusions(nil)[0]
	runner := integration_common.NewAppRunner(t)
	tab := integration_common.NewHandler(runner).ClickBonusesAndBansTab().Unsettled()

	// Act
	tab.OverrideGuardValue(override)

	// Assert
	assert.Equal(t, []string{override}, overrideSids(runner))
}

func TestWhenAnOverrideIsRemoved_TheStateDropsItAtOnce(t *testing.T) {
	t.Parallel()
	// Arrange
	runner := integration_common.NewAppRunner(t)
	tab := integration_common.NewHandler(runner).ClickBonusesAndBansTab().
		OverrideGuardValue(constants.GetValueOverrideSidsWithExclusions(nil)[0])
	require.Len(t, runner.CurrentState().ValueOverrides, 1)

	// Act
	tab.Unsettled().RemoveEntry(0)

	// Assert
	assert.Empty(t, runner.CurrentState().ValueOverrides)
}

func overrideSids(runner *integration_common.AppRunner) []string {
	sids := make([]string, 0)
	for _, override := range runner.CurrentState().ValueOverrides {
		sids = append(sids, override.Sid)
	}

	return sids
}
func bonusTypes(runner *integration_common.AppRunner) []config.BonusPresetType {
	types := make([]config.BonusPresetType, 0)
	for _, bonus := range runner.CurrentState().Bonuses {
		types = append(types, bonus.PresetType)
	}

	return types
}
