package vec2_test

import (
	"math"
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers"
	"github.com/stretchr/testify/assert"
)

func TestWhenComponentsHaveFractions_RoundsEachToTheNearestInteger(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(2.4, -7.6)

	// Act
	actual := vector.Round()

	// Assert
	assert.Equal(t, test_helpers.PositionBits(data.NewVec2(2.0, -8.0)), test_helpers.PositionBits(actual))
}

func TestWhenComponentsArePositiveHalves_RoundsThemUp(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(0.5, 2.5)

	// Act
	actual := vector.Round()

	// Assert
	assert.Equal(t, test_helpers.PositionBits(data.NewVec2(1.0, 3.0)), test_helpers.PositionBits(actual))
}

func TestWhenComponentsAreNegativeHalves_RoundsThemAwayFromZero(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(-0.5, -2.5)

	// Act
	actual := vector.Round()

	// Assert
	assert.Equal(t, test_helpers.PositionBits(data.NewVec2(-1.0, -3.0)), test_helpers.PositionBits(actual))
}

func TestWhenComponentsAreWhole_ReturnsTheVectorUnchanged(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(math.Copysign(0, -1), 41.0)

	// Act
	actual := vector.Round()

	// Assert
	assert.Equal(t, test_helpers.PositionBits(vector), test_helpers.PositionBits(actual))
}

func TestWhenVectorIsSinglePrecision_RoundsEachComponent(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2[float32](1.5, -0.25)

	// Act
	actual := vector.Round()

	// Assert
	assert.Equal(t, data.NewVec2[float32](2, 0), actual)
}

// A signed 64-bit integer above 2^53 has no exact float64, so it must not take
// the detour through one.
func TestWhenVectorHoldsLargeSignedIntegers_ReturnsThemUnchanged(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2[int64](9007199254740993, math.MinInt64+1)

	// Act
	actual := vector.Round()

	// Assert
	assert.Equal(t, vector, actual)
}

func TestWhenVectorHoldsTheSignedExtremes_ReturnsThemUnchanged(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2[int64](math.MaxInt64, math.MinInt64)

	// Act
	actual := vector.Round()

	// Assert
	assert.Equal(t, vector, actual)
}

func TestWhenVectorHoldsLargeUnsignedIntegers_ReturnsThemUnchanged(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2[uint64](math.MaxUint64, 9007199254740993)

	// Act
	actual := vector.Round()

	// Assert
	assert.Equal(t, vector, actual)
}
