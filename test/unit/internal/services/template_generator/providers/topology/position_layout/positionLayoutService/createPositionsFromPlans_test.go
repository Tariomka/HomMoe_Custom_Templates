package positionLayoutService_test

import (
	"math"
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/internal/models"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/template_generator/providers/topology/position_layout"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers"
	"github.com/stretchr/testify/assert"
)

func TestWhenNoLabelsAreProvided_ReturnsNil(t *testing.T) {
	t.Parallel()
	// Arrange
	service := position_layout.NewPositionLayoutService()
	var orderedLabels []string

	// Act
	positions := service.CreatePositionsFromPlans(orderedLabels, nil, neutral_zone.Plans{})

	// Assert
	assert.Nil(t, positions)
}

func TestWhenSinglePlayerLabelIsProvided_PlacesItOnPlayerRingRadius(t *testing.T) {
	t.Parallel()
	// Arrange
	service := position_layout.NewPositionLayoutService()
	orderedLabels := []string{"P1"}
	playerLabels := []string{"P1"}
	expected := models.Positions{data.NewVec2(
		0.5+math.Cos(-0.008)*0.38,
		0.5+math.Sin(-0.008)*0.38,
	)}

	// Act
	positions := service.CreatePositionsFromPlans(orderedLabels, playerLabels, neutral_zone.Plans{})

	// Assert
	assert.Equal(t, expected, positions)
}

func TestWhenLabelsSpanEveryTier_ReturnsOnePositionPerLabel(t *testing.T) {
	t.Parallel()
	// Arrange
	service := position_layout.NewPositionLayoutService()
	orderedLabels := []string{"P1", "P2", "L1", "M1", "H1"}
	playerLabels := []string{"P1", "P2"}
	plans := neutral_zone.Plans{
		{Label: "L1", Quality: neutral_zone.QualityLow},
		{Label: "M1", Quality: neutral_zone.QualityMedium},
		{Label: "H1", Quality: neutral_zone.QualityHigh},
	}

	// Act
	positions := service.CreatePositionsFromPlans(orderedLabels, playerLabels, plans)

	// Assert
	assert.Len(t, positions, 5)
}

func TestWhenManyLabelsArePlaced_ClampsEveryPositionInsideCanvasMargins(t *testing.T) {
	t.Parallel()
	// Arrange
	service := position_layout.NewPositionLayoutService()
	orderedLabels := []string{"P1", "P2", "P3", "L1", "L2", "M1", "M2", "H1", "H2"}
	playerLabels := []string{"P1", "P2", "P3"}
	plans := neutral_zone.Plans{
		{Label: "L1", Quality: neutral_zone.QualityLow},
		{Label: "L2", Quality: neutral_zone.QualityLow},
		{Label: "M1", Quality: neutral_zone.QualityMedium},
		{Label: "M2", Quality: neutral_zone.QualityMedium},
		{Label: "H1", Quality: neutral_zone.QualityHigh},
		{Label: "H2", Quality: neutral_zone.QualityHigh},
	}

	// Act
	positions := service.CreatePositionsFromPlans(orderedLabels, playerLabels, plans)

	// Assert
	outOfBoundsCount := 0
	for _, position := range positions {
		if position.X < 0.05 || position.X > 0.95 || position.Y < 0.05 || position.Y > 0.95 {
			outOfBoundsCount++
		}
	}
	assert.Zero(t, outOfBoundsCount)
}

// Medium plans form tier 2 (radius 0.16): three of them sit a third of a turn apart,
// rotated by tier * pi / count, each nudged by its 0.008 rad jitter.
func TestWhenATierHoldsThreeLabels_PlacesThemOnTheExactJitteredRingPoints(t *testing.T) {
	t.Parallel()
	// Arrange
	service := position_layout.NewPositionLayoutService()
	orderedLabels := []string{"M1", "M2", "M3"}
	plans := neutral_zone.Plans{
		{Label: "M1", Quality: neutral_zone.QualityMedium},
		{Label: "M2", Quality: neutral_zone.QualityMedium},
		{Label: "M3", Quality: neutral_zone.QualityMedium},
	}
	tier, radius, positionCount := 2.0, 0.16, 3.0
	offset := tier * math.Pi / positionCount
	expected := make(models.Positions, 0, len(orderedLabels))
	for index := range orderedLabels {
		angle := 2*math.Pi*float64(index)/positionCount + offset
		jitter := float64(index%3-1) * 0.008
		expected = append(expected, data.NewVec2(
			0.5+math.Cos(angle+jitter)*radius,
			0.5+math.Sin(angle+jitter)*radius))
	}

	// Act
	positions := service.CreatePositionsFromPlans(orderedLabels, nil, plans)

	// Assert
	assert.Equal(t, positionBits(expected), positionBits(positions))
}

func positionBits(positions models.Positions) [][2]uint64 {
	patterns := make([][2]uint64, 0, len(positions))
	for _, position := range positions {
		patterns = append(patterns, test_helpers.PositionBits(position))
	}

	return patterns
}
