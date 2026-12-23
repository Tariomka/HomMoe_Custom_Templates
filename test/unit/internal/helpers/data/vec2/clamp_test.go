package vec2_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers"
	"github.com/stretchr/testify/assert"
)

func TestWhenBothComponentsLieInsideTheBounds_ReturnsTheVectorUnchanged(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(0.31, 0.77)

	// Act
	actual := vector.Clamp(0.04, 0.96)

	// Assert
	assert.Equal(t, test_helpers.PositionBits(vector), test_helpers.PositionBits(actual))
}

func TestWhenBothComponentsLieBelowTheBounds_ReturnsTheLowerBoundTwice(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(-2.5, 0.039)

	// Act
	actual := vector.Clamp(0.04, 0.96)

	// Assert
	assert.Equal(t, test_helpers.PositionBits(data.NewVec2(0.04, 0.04)), test_helpers.PositionBits(actual))
}

func TestWhenBothComponentsLieAboveTheBounds_ReturnsTheUpperBoundTwice(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(0.961, 14.0)

	// Act
	actual := vector.Clamp(0.04, 0.96)

	// Assert
	assert.Equal(t, test_helpers.PositionBits(data.NewVec2(0.96, 0.96)), test_helpers.PositionBits(actual))
}

func TestWhenComponentsLieOnOppositeSidesOfTheBounds_ClampsEachIndependently(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(1.2, -0.3)

	// Act
	actual := vector.Clamp(0.05, 0.95)

	// Assert
	assert.Equal(t, test_helpers.PositionBits(data.NewVec2(0.95, 0.05)), test_helpers.PositionBits(actual))
}

func TestWhenComponentsSitExactlyOnTheBounds_ReturnsTheVectorUnchanged(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(0.04, 0.96)

	// Act
	actual := vector.Clamp(0.04, 0.96)

	// Assert
	assert.Equal(t, test_helpers.PositionBits(vector), test_helpers.PositionBits(actual))
}

func TestWhenVectorIsUnsigned_ClampsEachComponentIntoTheBounds(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2[uint](1, 9)

	// Act
	actual := vector.Clamp(3, 7)

	// Assert
	assert.Equal(t, data.NewVec2[uint](3, 7), actual)
}
