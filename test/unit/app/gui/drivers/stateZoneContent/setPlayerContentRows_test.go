package stateZoneContent_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/stretchr/testify/assert"
)

func TestWhenPlayerRowsAreSet_OnlyThePlayerListChanges(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newPopulatedState()
	rows := newRows()
	expected := contentListsOf(state)
	expected.Player = rows

	// Act
	state.SetPlayerContentRows(rows)

	// Assert
	assert.Equal(t, expected, contentListsOf(state))
}

func TestWhenPlayerRowsAreCleared_TheListIsEmpty(t *testing.T) {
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
			state.SetPlayerContentRows(rows)

			// Assert
			assert.Empty(t, contentListsOf(state).Player)
		})
	}
}

func TestWhenTheSetPlayerRowsAreChangedAfterwards_TheStateKeepsWhatWasSet(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newPopulatedState()
	rows := newRows()
	expected := editor_state_model.CloneZoneContentRows(rows)
	state.SetPlayerContentRows(rows)

	// Act
	rows[0].Sid += "-changed"

	// Assert
	assert.Equal(t, expected, contentListsOf(state).Player)
}

func TestWhenASetPlayerRuleFlagIsChangedAfterwards_TheStateKeepsWhatWasSet(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newPopulatedState()
	rows := newRows()
	state.SetPlayerContentRows(rows)

	// Act
	*rows[0].Rules[0].IsGuarded = false

	// Assert
	assert.True(t, *contentListsOf(state).Player[0].Rules[0].IsGuarded)
}

func TestWhenTheSamePlayerRowsAreSetAfterGeneration_TheDocumentStaysSaved(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newGeneratedState()

	// Act
	state.SetPlayerContentRows(state.GetPlayerContentRows())

	// Assert
	assert.False(t, state.IsUnsaved())
}

func TestWhenOtherPlayerRowsAreSetAfterGeneration_TheDocumentBecomesUnsaved(t *testing.T) {
	t.Parallel()
	// Arrange
	state := newGeneratedState()

	// Act
	state.SetPlayerContentRows(newRows())

	// Assert
	assert.True(t, state.IsUnsaved())
}
