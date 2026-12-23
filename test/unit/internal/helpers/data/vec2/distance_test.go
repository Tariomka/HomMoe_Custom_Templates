package vec2_test

import (
	"math"
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
)

func TestWhenComponentsAreFuzzed_ReturnsTheHypotenuse(t *testing.T) {
	t.Parallel()
	// Arrange
	xComponent := gofakeit.Float64Range(-100, 100)
	yComponent := gofakeit.Float64Range(-100, 100)
	vector := data.NewVec2(xComponent, yComponent)

	// Act
	actual := vector.Distance()

	// Assert
	assert.Equal(t, math.Float64bits(math.Hypot(xComponent, yComponent)), math.Float64bits(actual))
}

func TestWhenComponentsAreNegativeThreeAndFour_ReturnsFive(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(-3.0, -4.0)

	// Act
	actual := vector.Distance()

	// Assert
	assert.Equal(t, math.Float64bits(5), math.Float64bits(actual))
}

func TestWhenVectorLiesOnTheYAxis_ReturnsTheAbsoluteYComponent(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(0.0, -12.5)

	// Act
	actual := vector.Distance()

	// Assert
	assert.Equal(t, math.Float64bits(12.5), math.Float64bits(actual))
}

func TestWhenVectorIsZero_ReturnsZeroDistance(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(0.0, 0.0)

	// Act
	actual := vector.Distance()

	// Assert
	assert.Equal(t, math.Float64bits(0), math.Float64bits(actual))
}

func TestWhenVectorIsIntegerSixAndEight_ReturnsTen(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(6, 8)

	// Act
	actual := vector.Distance()

	// Assert
	assert.Equal(t, math.Float64bits(10), math.Float64bits(actual))
}
