package vec2_test

import (
	"math"
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers"
	"github.com/stretchr/testify/assert"
)

func TestWhenEachVectorHoldsOneLargerComponent_ReturnsTheLargerOfEach(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(1.5, 8.25)
	other := data.NewVec2(4.0, -2.5)

	// Act
	actual := vector.Max(other)

	// Assert
	assert.Equal(t, test_helpers.PositionBits(data.NewVec2(4.0, 8.25)), test_helpers.PositionBits(actual))
}

func TestWhenBothVectorsAreNegativeAndEqual_ReturnsThatVector(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(-3.75, -0.125)

	// Act
	actual := vector.Max(vector)

	// Assert
	assert.Equal(t, test_helpers.PositionBits(vector), test_helpers.PositionBits(actual))
}

func TestWhenZerosOfBothSignsMeet_ReturnsPositiveZero(t *testing.T) {
	t.Parallel()
	// Arrange
	negativeZero := math.Copysign(0, -1)
	vector := data.NewVec2(0.0, negativeZero)
	other := data.NewVec2(negativeZero, 0.0)

	// Act
	actual := vector.Max(other)

	// Assert
	assert.Equal(t, test_helpers.PositionBits(data.NewVec2(0.0, 0.0)), test_helpers.PositionBits(actual))
}

func TestWhenVectorsAreIntegers_ReturnsTheLargerOfEachComponent(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(7, -4)
	other := data.NewVec2(-2, 9)

	// Act
	actual := vector.Max(other)

	// Assert
	assert.Equal(t, data.NewVec2(7, 9), actual)
}
