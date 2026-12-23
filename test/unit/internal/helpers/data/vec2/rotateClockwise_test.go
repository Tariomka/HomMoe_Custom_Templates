package vec2_test

import (
	"math"
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
)

func TestWhenVectorIsDiagonal_SwapsComponentsAndNegatesTheFormerX(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(2.5, -7.25)

	// Act
	actual := vector.RotateClockwise()

	// Assert
	assert.Equal(t, test_helpers.PositionBits(data.NewVec2(-7.25, -2.5)), test_helpers.PositionBits(actual))
}

func TestWhenVectorPointsAlongPositiveX_ReturnsVectorAlongNegativeY(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(3.0, 0.0)

	// Act
	actual := vector.RotateClockwise()

	// Assert
	assert.Equal(t, test_helpers.PositionBits(data.NewVec2(0.0, -3.0)), test_helpers.PositionBits(actual))
}

// Negating the zero X component yields a negative zero, which the bit patterns expose.
func TestWhenVectorIsZero_ReturnsZeroWithNegatedYComponent(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(0.0, 0.0)
	expected := data.NewVec2(0.0, math.Copysign(0, -1))

	// Act
	actual := vector.RotateClockwise()

	// Assert
	assert.Equal(t, test_helpers.PositionBits(expected), test_helpers.PositionBits(actual))
}

func TestWhenIntegerVectorIsRotatedFourTimes_ReturnsTheOriginalVector(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(gofakeit.IntRange(-50, 50), gofakeit.IntRange(-50, 50))

	// Act
	actual := vector.RotateClockwise().RotateClockwise().RotateClockwise().RotateClockwise()

	// Assert
	assert.Equal(t, vector, actual)
}
