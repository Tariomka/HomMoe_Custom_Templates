package numericInterface_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/stretchr/testify/assert"
)

func TestWhenTypeIsASignedInteger_ReportsAnIntegerType(t *testing.T) {
	t.Parallel()
	// Arrange
	answers := []bool{}

	// Act
	answers = append(answers,
		data.IsIntegerType[int](),
		data.IsIntegerType[int8](),
		data.IsIntegerType[int16](),
		data.IsIntegerType[int32](),
		data.IsIntegerType[int64]())

	// Assert
	assert.Equal(t, []bool{true, true, true, true, true}, answers)
}

func TestWhenTypeIsAnUnsignedInteger_ReportsAnIntegerType(t *testing.T) {
	t.Parallel()
	// Arrange
	answers := []bool{}

	// Act
	answers = append(answers,
		data.IsIntegerType[uint](),
		data.IsIntegerType[uint8](),
		data.IsIntegerType[uint16](),
		data.IsIntegerType[uint32](),
		data.IsIntegerType[uint64]())

	// Assert
	assert.Equal(t, []bool{true, true, true, true, true}, answers)
}

func TestWhenTypeIsAFloat_ReportsNoIntegerType(t *testing.T) {
	t.Parallel()
	// Arrange
	answers := []bool{}

	// Act
	answers = append(answers, data.IsIntegerType[float32](), data.IsIntegerType[float64]())

	// Assert
	assert.Equal(t, []bool{false, false}, answers)
}

// A named type takes the answer of the type it is built on.
func TestWhenTypeIsDefinedOnAnInteger_ReportsAnIntegerType(t *testing.T) {
	t.Parallel()
	// Arrange
	type zoneCount int

	// Act
	answer := data.IsIntegerType[zoneCount]()

	// Assert
	assert.True(t, answer)
}
