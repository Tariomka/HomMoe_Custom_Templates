package roadPolicyService_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services"
	"github.com/stretchr/testify/assert"
)

func TestWhenRoadFactoryIsProvided_ReturnsUsableService(t *testing.T) {
	t.Parallel()
	// Arrange
	roadFactory := zone_services.NewRoadFactory()

	// Act
	service := zone_services.NewRoadPolicyService(roadFactory)

	// Assert
	assert.NotNil(t, service)
}
