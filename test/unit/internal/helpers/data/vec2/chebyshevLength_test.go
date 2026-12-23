package vec2_test

import (
	"math"
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
)

func TestWhenComponentsAreFuzzed_ReturnsTheLargerAbsoluteComponent(t *testing.T) {
	t.Parallel()
	// Arrange
	xComponent := gofakeit.Float64Range(-100, 100)
	yComponent := gofakeit.Float64Range(-100, 100)
	vector := data.NewVec2(xComponent, yComponent)
	expected := max(math.Abs(xComponent), math.Abs(yComponent))

	// Act
	actual := vector.ChebyshevLength()

	// Assert
	assert.Equal(t, math.Float64bits(expected), math.Float64bits(actual))
}

func TestWhenTheDominantComponentIsNegative_ReturnsItsAbsoluteValue(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(2.5, -9.75)

	// Act
	actual := vector.ChebyshevLength()

	// Assert
	assert.Equal(t, math.Float64bits(9.75), math.Float64bits(actual))
}

func TestWhenVectorLiesOnTheXAxis_ReturnsTheAbsoluteXComponent(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(-4.125, 0.0)

	// Act
	actual := vector.ChebyshevLength()

	// Assert
	assert.Equal(t, math.Float64bits(4.125), math.Float64bits(actual))
}

func TestWhenVectorIsZero_ReturnsZeroChebyshevLength(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(0.0, 0.0)

	// Act
	actual := vector.ChebyshevLength()

	// Assert
	assert.Equal(t, math.Float64bits(0), math.Float64bits(actual))
}

func TestWhenVectorIsIntegerDiagonal_ReturnsTheSharedMagnitude(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(-6, 6)

	// Act
	actual := vector.ChebyshevLength()

	// Assert
	assert.Equal(t, math.Float64bits(6), math.Float64bits(actual))
}
