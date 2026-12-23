package vec2_test

import (
	"math"
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
)

func TestWhenAngleAndRadiusAreFuzzed_ReturnsCosineAndSineScaledByRadius(t *testing.T) {
	t.Parallel()
	// Arrange
	angle := gofakeit.Float64Range(-2*math.Pi, 2*math.Pi)
	radius := gofakeit.Float64Range(-500, 500)
	expected := data.NewVec2(math.Cos(angle)*radius, math.Sin(angle)*radius)

	// Act
	actual := data.Vec2FromPolar(angle, radius)

	// Assert
	assert.Equal(t, test_helpers.PositionBits(expected), test_helpers.PositionBits(actual))
}

func TestWhenAngleIsZero_ReturnsPointOnPositiveXAxis(t *testing.T) {
	t.Parallel()
	// Arrange
	radius := 294.0

	// Act
	actual := data.Vec2FromPolar(0, radius)

	// Assert
	assert.Equal(t, test_helpers.PositionBits(data.NewVec2(294.0, 0.0)), test_helpers.PositionBits(actual))
}

// The cosine of a quarter turn is a tiny positive number, not zero, and the result must carry it.
func TestWhenAngleIsQuarterTurn_KeepsTheResidualCosine(t *testing.T) {
	t.Parallel()
	// Arrange
	angle, radius := math.Pi/2, 126.5
	expected := data.NewVec2(math.Cos(angle)*radius, radius)

	// Act
	actual := data.Vec2FromPolar(angle, radius)

	// Assert
	assert.Equal(t, test_helpers.PositionBits(expected), test_helpers.PositionBits(actual))
}

func TestWhenRadiusIsZero_ReturnsTheOrigin(t *testing.T) {
	t.Parallel()
	// Arrange
	angle := 1.0

	// Act
	actual := data.Vec2FromPolar(angle, 0)

	// Assert
	assert.Equal(t, test_helpers.PositionBits(data.NewVec2(0.0, 0.0)), test_helpers.PositionBits(actual))
}

// A negative radius mirrors the point through the origin; at angle zero the sine term
// becomes a negative zero.
func TestWhenRadiusIsNegativeAtAngleZero_ReturnsMirroredPointWithNegativeZero(t *testing.T) {
	t.Parallel()
	// Arrange
	expected := data.NewVec2(-2.0, math.Copysign(0, -1))

	// Act
	actual := data.Vec2FromPolar(0, -2)

	// Assert
	assert.Equal(t, test_helpers.PositionBits(expected), test_helpers.PositionBits(actual))
}
