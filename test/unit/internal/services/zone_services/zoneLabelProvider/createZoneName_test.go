package zoneLabelProvider_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services"
	"github.com/stretchr/testify/assert"
)

func TestWhenLabelBelongsToPlayer_PrefixesSpawn(t *testing.T) {
	t.Parallel()
	// Arrange
	provider := zone_services.NewZoneLabelProvider()

	// Act
	zoneName := provider.CreateZoneName("B", []string{"A", "B"})

	// Assert
	assert.Equal(t, "Spawn-B", zoneName)
}

func TestWhenLabelIsNotAPlayerLabel_PrefixesNeutral(t *testing.T) {
	t.Parallel()
	// Arrange
	provider := zone_services.NewZoneLabelProvider()

	// Act
	zoneName := provider.CreateZoneName("C", []string{"A", "B"})

	// Assert
	assert.Equal(t, "Neutral-C", zoneName)
}
