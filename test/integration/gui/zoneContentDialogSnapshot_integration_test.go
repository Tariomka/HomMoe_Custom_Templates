//go:build integration_test && gui

package gui_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers/integration_common"
	"github.com/stretchr/testify/assert"
)

// Both tests arm the snapshots only once the dialog is on show: the tab click
// that leads there takes a snapshot of its own otherwise, and the goldens are
// about the dialogs.

//nolint:paralleltest // Snapshots need exclusive access to the single headless GPU window.
func TestWhenThePlayerContentDialogIsOpen_ItMatchesItsGolden(t *testing.T) {
	// Arrange
	runner := integration_common.NewAppRunner(t)
	handler := integration_common.NewHandler(runner)
	handler.ClickLayoutAndZonesTab().OpenPlayerZoneContent()
	handler.WithSnapshots()

	// Act
	runner.VerifySnapshot()

	// Assert
	assert.Equal(t, "Zone Content: Player", runner.TopDialogTitle())
}

//nolint:paralleltest // Snapshots need exclusive access to the single headless GPU window.
func TestWhenManageRulesIsOpen_ItMatchesItsGolden(t *testing.T) {
	// Arrange
	runner := integration_common.NewAppRunner(t)
	handler := integration_common.NewHandler(runner)
	handler.ClickLayoutAndZonesTab().OpenPlayerZoneContent().OpenRules(0)
	handler.WithSnapshots()

	// Act
	runner.VerifySnapshot()

	// Assert
	assert.Equal(t, "Content Rules - Sawmill", runner.TopDialogTitle())
}
