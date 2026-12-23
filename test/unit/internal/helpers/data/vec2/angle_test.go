package vec2_test

import (
	"math"
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
)

func TestWhenVectorPointsAlongAnAxis_ReturnsTheExactAxisAngle(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		vector   data.Vec2[float64]
		expected float64
	}{
		{name: "PositiveX", vector: data.NewVec2(3.5, 0.0), expected: 0},
		{name: "PositiveY", vector: data.NewVec2(0.0, 2.25), expected: math.Pi / 2},
		{name: "NegativeX", vector: data.NewVec2(-7.0, 0.0), expected: math.Pi},
		{name: "NegativeY", vector: data.NewVec2(0.0, -0.5), expected: -math.Pi / 2},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name+"_ReturnsTheExactAxisAngle", func(t *testing.T) {
			t.Parallel()
			// Arrange
			vector := testCase.vector

			// Act
			actual := vector.Angle()

			// Assert
			assert.Equal(t, math.Float64bits(testCase.expected), math.Float64bits(actual))
		})
	}
}

func TestWhenVectorLiesInsideAQuadrant_ReturnsTheArcTangentOfYOverX(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name                   string
		xComponent, yComponent float64
	}{
		{name: "FirstQuadrant", xComponent: 3.5, yComponent: 1.25},
		{name: "SecondQuadrant", xComponent: -0.75, yComponent: 2.5},
		{name: "ThirdQuadrant", xComponent: -4.125, yComponent: -0.3},
		{name: "FourthQuadrant", xComponent: 0.6, yComponent: -7.0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name+"_ReturnsTheArcTangentOfYOverX", func(t *testing.T) {
			t.Parallel()
			// Arrange
			vector := data.NewVec2(testCase.xComponent, testCase.yComponent)
			expected := math.Atan2(testCase.yComponent, testCase.xComponent)

			// Act
			actual := vector.Angle()

			// Assert
			assert.Equal(t, math.Float64bits(expected), math.Float64bits(actual))
		})
	}
}

func TestWhenComponentsAreFuzzed_ReturnsTheArcTangentOfYOverX(t *testing.T) {
	t.Parallel()
	// Arrange
	xComponent := gofakeit.Float64Range(-100, 100)
	yComponent := gofakeit.Float64Range(-100, 100)
	vector := data.NewVec2(xComponent, yComponent)

	// Act
	actual := vector.Angle()

	// Assert
	assert.Equal(t, math.Float64bits(math.Atan2(yComponent, xComponent)), math.Float64bits(actual))
}

func TestWhenVectorIsZero_ReturnsZeroAngle(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(0.0, 0.0)

	// Act
	actual := vector.Angle()

	// Assert
	assert.Equal(t, math.Float64bits(0), math.Float64bits(actual))
}

func TestWhenXIsNegativeZero_ReturnsHalfTurn(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(math.Copysign(0, -1), 0.0)

	// Act
	actual := vector.Angle()

	// Assert
	assert.Equal(t, math.Float64bits(math.Pi), math.Float64bits(actual))
}

func TestWhenVectorIsIntegerAndPointsUp_ReturnsQuarterTurn(t *testing.T) {
	t.Parallel()
	// Arrange
	vector := data.NewVec2(0, 5)

	// Act
	actual := vector.Angle()

	// Assert
	assert.Equal(t, math.Float64bits(math.Pi/2), math.Float64bits(actual))
}
