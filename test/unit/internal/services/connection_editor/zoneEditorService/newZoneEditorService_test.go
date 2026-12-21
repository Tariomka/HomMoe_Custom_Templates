package zoneEditorService_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/services/connection_editor"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services"
	"github.com/stretchr/testify/assert"
)

func TestWhenFactoriesAreProvided_ReturnsUsableService(t *testing.T) {
	t.Parallel()
	// Arrange
	castleFactory := zone_services.NewCastleFactory()
	roadFactory := zone_services.NewRoadFactory()

	// Act
	service := connection_editor.NewZoneEditorService(
		castleFactory,
		zone_services.NewRoadPolicyService(roadFactory),
		zone_services.NewZoneFactory(castleFactory, roadFactory),
		zone_services.NewZoneTierService(),
	)

	// Assert
	assert.NotNil(t, service)
}
