package stateZoneContent_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
	"github.com/stretchr/testify/assert"
)

func TestWhenAQualityNamesATier_GetReturnsThatTiersRows(t *testing.T) {
	t.Parallel()
	for _, target := range neutralTargets() {
		t.Run("WhenQualityIs"+target.name+"_ItsOwnRowsAreReturned", func(t *testing.T) {
			t.Parallel()
			// Arrange
			state := newPopulatedState()
			lists := contentListsOf(state)
			expected := *target.rows(&lists)

			// Act
			actual := state.GetNeutralContentRows(target.quality)

			// Assert
			assert.Equal(t, expected, actual)
		})
	}
}

func TestWhenAQualityNamesNoTier_GetReturnsNil(t *testing.T) {
	t.Parallel()
	for name, quality := range unknownQualities() {
		t.Run(name+"_NilIsReturned", func(t *testing.T) {
			t.Parallel()
			// Arrange
			state := newPopulatedState()

			// Act
			actual := state.GetNeutralContentRows(quality)

			// Assert
			assert.Nil(t, actual)
		})
	}
}

func TestWhenAReturnedNeutralRowIsChanged_TheStateKeepsItsOwn(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newPopulatedState()
	expected := contentListsOf(state)
	returned := state.GetNeutralContentRows(neutral_zone.QualityMedium)

	// Act
	returned[0].Sid += "-changed"

	// Assert
	assert.Equal(t, expected, contentListsOf(state))
}

func TestWhenAReturnedHubRuleFlagIsChanged_TheStateKeepsItsOwn(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newPopulatedState()
	returned := state.GetNeutralContentRows(neutral_zone.QualityHighest)

	// Act
	*returned[0].Rules[0].IsGuarded = false

	// Assert
	assert.True(t, *contentListsOf(state).Hub[0].Rules[0].IsGuarded)
}
