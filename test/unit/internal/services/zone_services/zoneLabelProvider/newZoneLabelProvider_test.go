package zoneLabelProvider_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services"
	"github.com/stretchr/testify/assert"
)

func TestWhenProviderIsConstructed_ReturnsNonNilProvider(t *testing.T) {
	t.Parallel()
	// Arrange

	// Act
	provider := zone_services.NewZoneLabelProvider()

	// Assert
	assert.NotNil(t, provider)
}
