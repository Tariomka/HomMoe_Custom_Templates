package stateZoneContent_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
	"github.com/stretchr/testify/assert"
)

func TestWhenAQualityNamesATier_SetChangesOnlyThatTiersRows(t *testing.T) {
	t.Parallel()
	for _, target := range neutralTargets() {
		t.Run("WhenQualityIs"+target.name+"_OnlyItsOwnListChanges", func(t *testing.T) {
			t.Parallel()
			// Arrange
			state := newPopulatedState()
			rows := newRows()
			expected := contentListsOf(state)
			*target.rows(&expected) = rows

			// Act
			state.SetNeutralContentRows(target.quality, rows)

			// Assert
			assert.Equal(t, expected, contentListsOf(state))
		})
	}
}

func TestWhenAQualityNamesNoTier_SetChangesNothing(t *testing.T) {
	t.Parallel()
	for name, quality := range unknownQualities() {
		t.Run(name+"_EveryListStaysAsItWas", func(t *testing.T) {
			t.Parallel()
			// Arrange
			state := newPopulatedState()
			expected := contentListsOf(state)

			// Act
			state.SetNeutralContentRows(quality, newRows())

			// Assert
			assert.Equal(t, expected, contentListsOf(state))
		})
	}
}

func TestWhenAQualityNamesNoTier_SetLeavesTheDocumentSaved(t *testing.T) {
	t.Parallel()
	for name, quality := range unknownQualities() {
		t.Run(name+"_TheDocumentStaysSaved", func(t *testing.T) {
			t.Parallel()
			// Arrange
			state := newGeneratedState()

			// Act
			state.SetNeutralContentRows(quality, newRows())

			// Assert
			assert.False(t, state.IsUnsaved())
		})
	}
}

func TestWhenNeutralRowsAreCleared_TheListIsEmpty(t *testing.T) {
	t.Parallel()
	cleared := map[string][]editor_state_model.ZoneContentRow{
		"WhenNilIsSet_TheListIsEmpty":          nil,
		"WhenAnEmptySliceIsSet_TheListIsEmpty": {},
	}
	for name, rows := range cleared {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			state := newPopulatedState()

			// Act
			state.SetNeutralContentRows(neutral_zone.QualityLow, rows)

			// Assert
			assert.Empty(t, contentListsOf(state).Low)
		})
	}
}

func TestWhenTheSetNeutralRowsAreChangedAfterwards_TheStateKeepsWhatWasSet(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newPopulatedState()
	rows := newRows()
	expected := editor_state_model.CloneZoneContentRows(rows)
	state.SetNeutralContentRows(neutral_zone.QualityHigh, rows)

	// Act
	rows[0].Sid += "-changed"

	// Assert
	assert.Equal(t, expected, contentListsOf(state).High)
}

func TestWhenASetHubRuleFlagIsChangedAfterwards_TheStateKeepsWhatWasSet(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newPopulatedState()
	rows := newRows()
	state.SetNeutralContentRows(neutral_zone.QualityHighest, rows)

	// Act
	*rows[0].Rules[0].IsGuarded = false

	// Assert
	assert.True(t, *contentListsOf(state).Hub[0].Rules[0].IsGuarded)
}

func TestWhenTheSameNeutralRowsAreSetAfterGeneration_TheDocumentStaysSaved(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newGeneratedState()

	// Act
	state.SetNeutralContentRows(
		neutral_zone.QualityLowest,
		state.GetNeutralContentRows(neutral_zone.QualityLowest))

	// Assert
	assert.False(t, state.IsUnsaved())
}

func TestWhenOtherNeutralRowsAreSetAfterGeneration_TheDocumentBecomesUnsaved(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newGeneratedState()

	// Act
	state.SetNeutralContentRows(neutral_zone.QualityLowest, newRows())

	// Assert
	assert.True(t, state.IsUnsaved())
}
