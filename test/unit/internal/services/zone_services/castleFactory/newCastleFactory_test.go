package castleFactory_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services"
	"github.com/stretchr/testify/assert"
)

func TestWhenConstructed_ReturnsFactory(t *testing.T) {
	t.Parallel()
	// Arrange

	// Act
	factory := zone_services.NewCastleFactory()

	// Assert
	assert.NotNil(t, factory)
}
