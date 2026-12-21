package zoneLabelProvider_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services"
	"github.com/stretchr/testify/assert"
)

func TestWhenNoPlayerLabelsProvided_ReturnsBalancedNeutralRing(t *testing.T) {
	t.Parallel()
	// Arrange
	provider := zone_services.NewZoneLabelProvider()

	// Act
	ordered := provider.CreateBalancedRingZoneLabels(nil, mediumPlans("C", "D"))

	// Assert
	assert.Equal(t, []string{"C", "D"}, ordered)
}

func TestWhenNoNeutralZonesProvided_ReturnsPlayerLabelsUnchanged(t *testing.T) {
	t.Parallel()
	// Arrange
	provider := zone_services.NewZoneLabelProvider()

	// Act
	ordered := provider.CreateBalancedRingZoneLabels([]string{"A", "B"}, nil)

	// Assert
	assert.Equal(t, []string{"A", "B"}, ordered)
}

func TestWhenPlayersAndNeutralsProvided_InterleavesNeutralsIntoGaps(t *testing.T) {
	t.Parallel()
	// Arrange
	provider := zone_services.NewZoneLabelProvider()

	// Act
	ordered := provider.CreateBalancedRingZoneLabels([]string{"A", "B"}, mediumPlans("C", "D"))

	// Assert
	assert.Equal(t, []string{"A", "C", "B", "D"}, ordered)
}
